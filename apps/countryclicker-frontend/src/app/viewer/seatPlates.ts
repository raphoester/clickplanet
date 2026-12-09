import * as THREE from "three"
import {isBehindGlobe} from "@clickplanet/globe/bonusBox.ts"

// How long a name stays over the tile its seat clicked: whole, then fading out.
const SHOWN_SECONDS = 1.6
const FADE_SECONDS = 0.6
// Over the tile's middle, clear of its glint.
const ABOVE_PX = 16
// The room kept between two plates: a plate that would come nearer one already shown stays hidden.
const APART_PX = 2

// The seat that clicked: its name, and whether a bot plays it.
export type Clicker = {seat: number, name: string, bot: boolean}

export type SeatPlates = {
    show(tile: number, clicker: Clicker, seconds: number): void
    // width and height: the canvas's, in CSS pixels. True while a plate is up: it fades by the clock.
    update(seconds: number, camera: THREE.OrthographicCamera, width: number, height: number): boolean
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

function near(a: PlateBox, b: PlateBox): boolean {
    return a.left < b.right + APART_PX && b.left < a.right + APART_PX
        && a.top < b.bottom + APART_PX && b.top < a.bottom + APART_PX
}

// Measured once its name is written: 0 until then.
type Plate = {element: HTMLElement, tile: number, at: number, width: number, height: number}

// A name over the tile each seat clicked last, a while: a bot's in the muted text, a player's in the text. One plate a
// seat, and the oldest plates keep their place: a newer one that would cover one stays hidden until that one fades.
export function createSeatPlates(container: HTMLElement, positions: Float32Array): SeatPlates {
    const layer = document.createElement("div")
    layer.className = "seat-plates"
    container.appendChild(layer)
    const plates = new Map<number, Plate>()
    const at = new THREE.Vector3()
    const toCamera = new THREE.Vector3()

    const plateOf = (seat: number): Plate => {
        const made = plates.get(seat)
        if (made) return made
        const element = document.createElement("div")
        element.className = "seat-plate"
        element.style.opacity = "0"
        layer.appendChild(element)
        const plate = {element, tile: 0, at: 0, width: 0, height: 0}
        plates.set(seat, plate)
        return plate
    }

    return {
        show(tile, {seat, name, bot}, seconds) {
            if ((tile - 1) * 3 + 2 >= positions.length || tile < 1) return
            const plate = plateOf(seat)
            if (plate.element.textContent !== name) {
                plate.element.textContent = name
                plate.width = 0
            }
            plate.element.classList.toggle("seat-plate-bot", bot)
            plate.tile = tile
            plate.at = seconds
        },

        update(seconds, camera, width, height) {
            camera.getWorldDirection(toCamera).negate()
            const seen: {plate: Plate, x: number, y: number, opacity: number}[] = []
            for (const [seat, plate] of plates) {
                const age = seconds - plate.at
                const opacity = age < SHOWN_SECONDS ? 1 : 1 - (age - SHOWN_SECONDS) / FADE_SECONDS
                if (opacity <= 0) {
                    plate.element.remove()
                    plates.delete(seat)
                    continue
                }
                const from = (plate.tile - 1) * 3
                at.set(positions[from], positions[from + 1], positions[from + 2])
                if (isBehindGlobe(at, toCamera)) {
                    plate.element.style.opacity = "0"
                    continue
                }
                at.project(camera)
                if (plate.width === 0) {
                    plate.width = plate.element.offsetWidth
                    plate.height = plate.element.offsetHeight
                }
                seen.push({plate, x: (at.x + 1) / 2 * width, y: (1 - at.y) / 2 * height - ABOVE_PX, opacity})
            }

            const shown = shownPlates(seen.map(({plate, x, y}) => ({
                left: x - plate.width / 2, top: y - plate.height, right: x + plate.width / 2, bottom: y,
            })))
            seen.forEach(({plate, x, y, opacity}, i) => {
                plate.element.style.opacity = shown[i] ? String(opacity) : "0"
                if (shown[i]) plate.element.style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) translate(-50%, -100%)`
            })
            return plates.size > 0
        },

        dispose() {
            layer.remove()
            plates.clear()
        },
    }
}
