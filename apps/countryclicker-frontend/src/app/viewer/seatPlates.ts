import * as THREE from "three"
import {isBehindGlobe} from "@clickplanet/globe/bonusBox.ts"

// How long a name stays over the tile its seat clicked: whole, then fading out.
const SHOWN_SECONDS = 1.6
const FADE_SECONDS = 0.6
// Over the tile's middle, clear of its glint.
const ABOVE_PX = 16

// The seat that clicked: its name, and whether a bot plays it.
export type Clicker = {seat: number, name: string, bot: boolean}

export type SeatPlates = {
    show(tile: number, clicker: Clicker, seconds: number): void
    // width and height: the canvas's, in CSS pixels.
    update(seconds: number, camera: THREE.OrthographicCamera, width: number, height: number): void
    dispose(): void
}

type Plate = {element: HTMLElement, name: HTMLElement, bot: HTMLElement, tile: number, at: number}

// A name over the tile each seat clicked last, a while; a bot's tagged "bot".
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
        const name = document.createElement("span")
        const bot = document.createElement("span")
        bot.className = "seat-plate-bot"
        bot.textContent = "bot"
        element.append(name, bot)
        layer.appendChild(element)
        const plate = {element, name, bot, tile: 0, at: 0}
        plates.set(seat, plate)
        return plate
    }

    return {
        show(tile, {seat, name, bot}, seconds) {
            if ((tile - 1) * 3 + 2 >= positions.length || tile < 1) return
            const plate = plateOf(seat)
            plate.name.textContent = name
            plate.bot.hidden = !bot
            plate.tile = tile
            plate.at = seconds
        },

        update(seconds, camera, width, height) {
            camera.getWorldDirection(toCamera).negate()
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
                const x = (at.x + 1) / 2 * width
                const y = (1 - at.y) / 2 * height - ABOVE_PX
                plate.element.style.opacity = String(opacity)
                plate.element.style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) translate(-50%, -100%)`
            }
        },

        dispose() {
            layer.remove()
            plates.clear()
        },
    }
}
