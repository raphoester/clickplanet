import * as THREE from "three"
import {isBehindGlobe} from "./bonusBox.ts"
import "./clickPlates.css"

// Over the tile's middle, clear of its glint.
const ABOVE_PX = 16
// The room kept between two plates: a plate that would come nearer one already shown stays hidden.
const APART_PX = 2

// How long a plate stays over its point: whole, then fading out.
export type PlateTimes = {shownSeconds: number, fadeSeconds: number}

// A point of the globe, on the unit sphere.
export type PlatePoint = {x: number, y: number, z: number}

// "fading" while a plate in sight fades, so the next frame shows another opacity; "shown" while plates are up and none
// of them changes by the clock; "none" with no plate left.
export type PlatesState = "none" | "shown" | "fading"

export type ClickPlates = {
    // The plate of the key, moved to the point and whole again from now: the game writes what it shows in the element
    // handed back, which is new when `fresh`.
    show(key: string | number, point: PlatePoint, seconds: number): {element: HTMLElement, fresh: boolean}
    // width and height: the canvas's, in CSS pixels.
    update(seconds: number, camera: THREE.OrthographicCamera, width: number, height: number): PlatesState
    // The plate shown at a point of the canvas, in CSS pixels, where the last update put it. The plates take no pointer,
    // so a game whose plates answer a tap or a hover asks this.
    at(x: number, y: number): HTMLElement | undefined
    // Every plate off at once.
    clear(): void
    dispose(): void
}

// A plate's place on the screen, in CSS pixels.
export type PlateBox = {left: number, top: number, right: number, bottom: number}

// Which plates show, in the order they came: each one that keeps APART_PX from every plate shown before it.
export function shownPlates(boxes: readonly PlateBox[]): boolean[] {
    const placed: PlateBox[] = []
    return boxes.map((box) => {
        if (placed.some((other) => near(box, other))) return false
        placed.push(box)
        return true
    })
}

function near(a: PlateBox, b: PlateBox, across = APART_PX, down = APART_PX): boolean {
    return a.left < b.right + across && b.left < a.right + across
        && a.top < b.bottom + down && b.top < a.bottom + down
}

// How much of a plate shows at an age: whole, then fading, then 0 or less once gone.
export function plateOpacity(age: number, {shownSeconds, fadeSeconds}: PlateTimes): number {
    return age < shownSeconds ? 1 : 1 - (age - shownSeconds) / fadeSeconds
}

function inside(box: PlateBox, x: number, y: number): boolean {
    return x >= box.left && x <= box.right && y >= box.top && y <= box.bottom
}

// Sized once its content is written: measured again after each show, and as its content changes where the browser
// tells it. `box`: where the last update showed it, none while it is hidden.
type Plate = {
    element: HTMLElement, point: THREE.Vector3, at: number, width: number, height: number, sized: boolean,
    box: PlateBox | undefined, opacity: number,
}

// A small plate over the point each key clicked last, a while: a player's name in both games. One plate a key, and the
// oldest plates keep their place: a newer one that would cover one stays hidden until that one fades. An empty plate
// shows nothing and hides nothing. The plates take no pointer, so a drag that starts on one still turns the globe: a
// game whose plates answer a tap asks `at` where the tap fell.
// `onGone` is told each plate taken off, so the game can let go of what it wrote in it.
// Optional paint outside a plate, in pixels per side. If the paint would touch another shown plate's paint or
// the canvas edge, ask for compact styling. Neither style may change the measured box or the order of play.
export function createClickPlates(
    container: HTMLElement, times: PlateTimes, onGone: (element: HTMLElement) => void = () => {},
    overflow?: {x: number, y: number},
): ClickPlates {
    const layer = document.createElement("div")
    layer.className = "click-plates"
    container.appendChild(layer)
    const plates = new Map<string | number, Plate>()
    const byElement = new Map<Element, Plate>()
    const projected = new THREE.Vector3()
    const toCamera = new THREE.Vector3()
    const view = new THREE.Matrix4()
    const projection = new THREE.Matrix4()
    let lastWidth = 0
    let lastHeight = 0
    let needsLayout = true

    // Where the browser has it, a plate whose content came late (a name read after the click) is sized as it comes,
    // with no layout read in a frame.
    const observer = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver((entries) => {
        for (const entry of entries) {
            const plate = byElement.get(entry.target)
            if (plate) {
                plate.sized = false
                needsLayout = true
            }
        }
    })

    const drop = (key: string | number, plate: Plate) => {
        observer?.unobserve(plate.element)
        byElement.delete(plate.element)
        plate.element.remove()
        plates.delete(key)
        needsLayout = true
        onGone(plate.element)
    }

    // Finish measuring before writing transforms. Hit tests keep the same boxes until something moves.
    function layout(camera: THREE.OrthographicCamera, width: number, height: number) {
        view.copy(camera.matrixWorldInverse)
        projection.copy(camera.projectionMatrix)
        lastWidth = width
        lastHeight = height
        needsLayout = false
        const candidates: Plate[] = []
        const boxes: PlateBox[] = []
        for (const plate of plates.values()) {
            plate.box = undefined
            if (isBehindGlobe(plate.point, toCamera)) continue
            if (!plate.sized) {
                plate.width = plate.element.offsetWidth
                plate.height = plate.element.offsetHeight
                plate.sized = true
            }
            if (plate.width === 0) continue
            projected.copy(plate.point).project(camera)
            const x = (projected.x + 1) / 2 * width
            const y = (1 - projected.y) / 2 * height - ABOVE_PX
            candidates.push(plate)
            boxes.push({left: x - plate.width / 2, top: y - plate.height, right: x + plate.width / 2, bottom: y})
        }

        const shown = shownPlates(boxes)
        for (let i = 0; i < candidates.length; i++) {
            if (!shown[i]) continue
            const plate = candidates[i]
            const box = boxes[i]
            plate.box = box
            if (overflow) {
                const {x, y} = overflow
                const compact = box.left < x || box.right > width - x || box.top < y || box.bottom > height - y
                    || boxes.some((other, j) => shown[j] && i !== j && near(box, other, 2 * x + APART_PX, 2 * y + APART_PX))
                plate.element.classList.toggle("click-plate--compact", compact)
            }
            const x = (box.left + box.right) / 2
            plate.element.style.transform = `translate(${x.toFixed(1)}px, ${box.bottom.toFixed(1)}px) translate(-50%, -100%)`
        }
    }

    return {
        show(key, point, seconds) {
            needsLayout = true
            const made = plates.get(key)
            if (made) {
                made.point.set(point.x, point.y, point.z)
                made.at = seconds
                // Where the browser tells a change of size, a plate that only moved is not measured again: a read of
                // its width lays the page out.
                if (!observer) made.sized = false
                return {element: made.element, fresh: false}
            }
            const element = document.createElement("div")
            element.className = "click-plate"
            element.style.opacity = "0"
            layer.appendChild(element)
            const plate: Plate = {
                element, point: new THREE.Vector3(point.x, point.y, point.z), at: seconds, width: 0, height: 0, sized: false,
                box: undefined, opacity: 0,
            }
            plates.set(key, plate)
            byElement.set(element, plate)
            observer?.observe(element)
            return {element, fresh: true}
        },

        update(seconds, camera, width, height) {
            if (plates.size === 0) return "none"
            for (const [key, plate] of plates) {
                if (seconds - plate.at >= times.shownSeconds + times.fadeSeconds) drop(key, plate)
            }
            if (plates.size === 0) return "none"

            camera.getWorldDirection(toCamera).negate()
            if (needsLayout || width !== lastWidth || height !== lastHeight
                || !view.equals(camera.matrixWorldInverse) || !projection.equals(camera.projectionMatrix)) {
                layout(camera, width, height)
            }

            let fading = false
            for (const plate of plates.values()) {
                const opacity = plate.box ? plateOpacity(seconds - plate.at, times) : 0
                if (opacity > 0 && opacity < 1) fading = true
                if (opacity === plate.opacity) continue
                plate.element.style.opacity = String(opacity)
                plate.opacity = opacity
            }
            return fading ? "fading" : "shown"
        },

        // Two plates shown never touch, so one at most holds the point.
        at(x, y) {
            for (const plate of plates.values()) {
                if (plate.box && inside(plate.box, x, y)) return plate.element
            }
            return undefined
        },

        clear() {
            if (plates.size === 0) return
            for (const [key, plate] of [...plates]) drop(key, plate)
        },

        dispose() {
            this.clear()
            observer?.disconnect()
            layer.remove()
        },
    }
}
