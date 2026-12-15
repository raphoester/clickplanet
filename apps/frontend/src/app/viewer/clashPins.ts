import * as THREE from "three"
import {isBehindGlobe} from "@clickplanet/globe/bonusBox.ts"
import {offScreen} from "./bonusPointer.ts"

export type ClashPinSpot = {key: string, tile: number, element: HTMLElement}

export type ClashPins = {
    show(spots: readonly {element: HTMLElement, centre: THREE.Vector3}[]): void
    update(camera: THREE.OrthographicCamera, far: boolean): void
    holds(target: EventTarget | null): boolean
    opened(): boolean
    dispose(): void
}

type Placed = {centre: THREE.Vector3, left?: string, top?: string, far?: boolean, y?: number}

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
                each.y = ndc.y
                const left = `${((ndc.x * 0.5 + 0.5) * 100).toFixed(3)}%`
                const top = `${((-ndc.y * 0.5 + 0.5) * 100).toFixed(3)}%`
                if (left === each.left && top === each.top) continue
                each.left = left
                each.top = top
                element.style.left = left
                element.style.top = top
            }
            frontLowest(placed, container)
        },

        holds(target) {
            if (!(target instanceof Node)) return false
            for (const element of placed.keys()) if (element.contains(target)) return true
            return false
        },

        opened() {
            for (const element of placed.keys()) if (!element.hidden && element.querySelector(".clash-pin--open")) return true
            return false
        },

        dispose() {
            for (const element of placed.keys()) element.remove()
            placed.clear()
        },
    }
}

function frontLowest(placed: Map<HTMLElement, Placed>, container: HTMLElement) {
    const shown = [...placed].filter(([element]) => !element.hidden).sort(([, a], [, b]) => (b.y ?? 0) - (a.y ?? 0))
    for (let i = 1; i < shown.length; i++) {
        if (shown[i - 1][0].compareDocumentPosition(shown[i][0]) & Node.DOCUMENT_POSITION_PRECEDING) {
            for (const [element] of shown) container.append(element)
            return
        }
    }
}
