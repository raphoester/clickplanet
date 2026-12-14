import * as THREE from "three"
import {reached, type WavePlan, wavePlan} from "@clickplanet/globe/domain/fortifyWave.ts"
import {createRallyPops} from "./rallyPops.ts"
import "./clashPayoff.css"

// The "+40" rises this long: its animation's length in clashPayoff.css.
const POP_MS = 1_600

// A clash's end on the globe: the tiles the winners took, each painted in its loser's flag until the wave reaches it,
// from the region's centre. delta: the player's own tiles won, less those lost.
export type Payoff = {centre: number, winner: string, tiles: readonly {tile: number, from: string}[], delta: number}

export type PayoffWave = {
    // The wave starts at `seconds`, after the flight to the region: its plan is the tiles still to turn.
    start(tiles: readonly number[], centre: number, seconds: number, delta: number): void
    // True while the wave runs, so its frames are drawn.
    update(seconds: number, camera: THREE.Camera): boolean
    dispose(): void
}

type Running = {plan: WavePlan, startsAt: number, shown: number, centre: THREE.Vector3, delta: number, popped: boolean}

// As a fortification's wave shows its shields (fortifyWaves.ts): the tiles in the order the front reaches them, each
// turned through `reveal`; the "+40" rises from the centre as the front leaves it, as a rally's "2×" from its tile.
export function createPayoffWave(container: HTMLElement, positions: Float32Array, reveal: (tiles: readonly number[]) => void, text: (delta: number) => string): PayoffWave {
    const gains = createRallyPops(container, {className: "clash-payoff-pop clash-payoff-pop--gain", ms: POP_MS})
    const losses = createRallyPops(container, {className: "clash-payoff-pop clash-payoff-pop--loss", ms: POP_MS})
    let running: Running | undefined

    const show = (wave: Running, upTo: number) => {
        if (upTo <= wave.shown) return
        reveal(Array.from(wave.plan.tiles.subarray(wave.shown, upTo)))
        wave.shown = upTo
    }

    return {
        start(tiles, centre, seconds, delta) {
            if (running) show(running, running.plan.tiles.length)
            const at = (centre - 1) * 3
            running = {
                plan: wavePlan(tiles, positions, centre),
                startsAt: seconds,
                shown: 0,
                centre: new THREE.Vector3(positions[at], positions[at + 1], positions[at + 2]),
                delta,
                popped: false,
            }
        },

        update(seconds, camera) {
            const wave = running
            if (!wave) return false
            const elapsed = seconds - wave.startsAt
            if (elapsed < 0) return true
            if (!wave.popped) {
                wave.popped = true
                if (wave.delta !== 0) (wave.delta > 0 ? gains : losses).pop(wave.centre, camera, text(wave.delta))
            }
            show(wave, reached(wave.plan, elapsed))
            if (wave.shown >= wave.plan.tiles.length) running = undefined
            return true
        },

        dispose() {
            running = undefined
            gains.dispose()
            losses.dispose()
        },
    }
}
