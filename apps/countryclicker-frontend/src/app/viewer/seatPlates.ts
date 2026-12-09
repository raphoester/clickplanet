import * as THREE from "three"
import {createClickPlates} from "@clickplanet/globe/clickPlates.ts"

// How long a name stays over the tile its seat clicked: whole, then fading out.
const SHOWN_SECONDS = 1.6
const FADE_SECONDS = 0.6

// The seat that clicked: its name, and whether a bot plays it.
export type Clicker = {seat: number, name: string, bot: boolean}

export type SeatPlates = {
    show(tile: number, clicker: Clicker, seconds: number): void
    // width and height: the canvas's, in CSS pixels. True while a plate is up: it fades by the clock.
    update(seconds: number, camera: THREE.OrthographicCamera, width: number, height: number): boolean
    dispose(): void
}

// A name over the tile each seat clicked last, a while: a bot's in the muted text, a player's in the text. The plate
// is the one both games draw (@clickplanet/globe/clickPlates.ts): one a seat, and the oldest keep their place.
export function createSeatPlates(container: HTMLElement, positions: Float32Array): SeatPlates {
    const plates = createClickPlates(container, {shownSeconds: SHOWN_SECONDS, fadeSeconds: FADE_SECONDS})

    return {
        show(tile, {seat, name, bot}, seconds) {
            const from = (tile - 1) * 3
            if (from + 2 >= positions.length || tile < 1) return
            const {element} = plates.show(seat, {x: positions[from], y: positions[from + 1], z: positions[from + 2]}, seconds)
            if (element.textContent !== name) element.textContent = name
            element.classList.toggle("click-plate-muted", bot)
        },

        update(seconds, camera, width, height) {
            return plates.update(seconds, camera, width, height) !== "none"
        },

        dispose() {
            plates.dispose()
        },
    }
}
