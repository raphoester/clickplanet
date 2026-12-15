import * as THREE from "three"
import {isBehindGlobe} from "@clickplanet/globe/bonusBox.ts"
import {offScreen} from "./bonusPointer.ts"

// A clash's pin: the page draws it in its own element, and the globe stands that element on the clash's centre tile.
export type ClashPinSpot = {key: string, tile: number, element: HTMLElement}

export type ClashPins = {
    show(spots: readonly {element: HTMLElement, centre: THREE.Vector3}[]): void
    // far: the camera is in orbit, and the pins are drawn small.
    update(camera: THREE.OrthographicCamera, far: boolean): void
    dispose(): void
}

type Placed = {centre: THREE.Vector3, left?: string, top?: string, far?: boolean}

// The rally pin's way (rallyMarks.ts): DOM over the canvas, placed on each tick the globe runs, drawn frame or idle tick,
// so a pin asks for no frame of the globe. Its beat and its burst are CSS animations, which the loop never sees. A pin on
// the far side of the globe hides, as a rally pin does.
export function createClashPins(container: HTMLElement): ClashPins {
    const placed = new Map<HTMLElement, Placed>()
    const projected = new THREE.Vector3()
    const toCamera = new THREE.Vector3()

    return {
        show(spots) {
            const listed = new Set(spots.map((spot) => spot.element))
            for (const element of placed.keys()) {
                if (listed.has(element)) continue
                element.remove()
                placed.delete(element)
            }
            for (const {element, centre} of spots) {
                const known = placed.get(element)
                if (known) {
                    known.centre = centre
                    continue
                }
                element.hidden = true
                container.append(element)
                placed.set(element, {centre})
            }
        },

        update(camera, far) {
            if (placed.size === 0) return
            camera.getWorldDirection(toCamera).negate()
            for (const [element, each] of placed) {
                const ndc = projected.copy(each.centre).project(camera)
                const hidden = isBehindGlobe(each.centre, toCamera) || offScreen(ndc)
                if (element.hidden !== hidden) element.hidden = hidden
                if (hidden) continue
                if (far !== each.far) {
                    each.far = far
                    element.toggleAttribute("data-far", far)
                }
                const left = `${((ndc.x * 0.5 + 0.5) * 100).toFixed(3)}%`
                const top = `${((-ndc.y * 0.5 + 0.5) * 100).toFixed(3)}%`
                if (left === each.left && top === each.top) continue
                each.left = left
                each.top = top
                element.style.left = left
                element.style.top = top
            }
        },

        dispose() {
            for (const element of placed.keys()) element.remove()
            placed.clear()
        },
    }
}
