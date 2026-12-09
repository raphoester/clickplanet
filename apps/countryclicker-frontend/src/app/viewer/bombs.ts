import * as THREE from "three"
import {type BlastUniforms, createBlasts} from "@clickplanet/globe/blasts.ts"
import {IMPACT_DELAY} from "@clickplanet/globe/domain/blast.ts"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import {HeldChanges, type TileLook, type Truth} from "../../domain/heldChanges.ts"

// ClickPlanet's: another seat's bomb is heard this loud, your own at 1.
const DISTANT_BOMB_VOLUME = 0.45
const SHAKE_SECONDS = 0.5

// A bomb that went off on a tile, at its version: the tiles it blanked, and the shielded ones it struck with the
// shields each kept.
export type BombDropped = {tile: number, version: number, cleared: readonly number[], struck: readonly {tile: number, shields: number}[]}

export type BombSound = "bomb"

export type Bombs = {
    readonly object: THREE.Object3D
    drop(bomb: BombDropped, centre: THREE.Vector3, radius: number, own: boolean, seconds: number, shown: (tile: number) => TileLook): void
    see(truth: Truth): void
    looks(): Map<number, TileLook>
    // The struck tiles of the clears that landed this frame; undefined when none did.
    update(seconds: number, camera: THREE.Camera): number[] | undefined
    // Added to the camera for one render, then taken off.
    shakeAt(seconds: number, zoom: number): THREE.Vector3
    prime(): void
    dispose(): void
}

// ClickPlanet's bomb as the stream tells it: the blast and the sound at once, the tiles when it lands, the dropper's
// screen shaken on impact.
export function createBombs(
    uniforms: BlastUniforms,
    pixelsPerRadian: THREE.IUniform<number>,
    pixelRatio: THREE.IUniform<number>,
    playSound: PlaySound<BombSound>,
    isHidden: () => boolean = () => document.hidden,
): Bombs {
    const blasts = createBlasts(uniforms, pixelsPerRadian, pixelRatio)
    const held = new HeldChanges()
    const shake = new THREE.Vector3()
    let shakeFrom: number | undefined

    return {
        object: blasts.object,
        drop(bomb, centre, radius, own, seconds, shown) {
            blasts.start(centre, radius, seconds)
            // A hidden tab draws no frames: there the clear is applied at once.
            const at = seconds + IMPACT_DELAY
            if (!isHidden()) held.hold(bomb.version, [
                ...bomb.cleared.map((tile) => ({tile, at, owner: 0, shields: 0})),
                ...bomb.struck.map(({tile, shields}) => ({tile, at, shields})),
            ], shown)
            if (own) shakeFrom = at
            playSound("bomb", {volume: own ? 1 : DISTANT_BOMB_VOLUME})
        },
        see: (truth) => held.see(truth),
        looks: () => held.looks(),
        update(seconds, camera) {
            blasts.update(seconds, camera)
            return held.land(seconds)
        },
        shakeAt(seconds, zoom) {
            shake.set(0, 0, 0)
            if (shakeFrom === undefined || uniforms.motion.value === 0) return shake
            const s = seconds - shakeFrom
            if (s > SHAKE_SECONDS) shakeFrom = undefined
            else if (s >= 0) {
                const amplitude = 0.015 * (1 - s / SHAKE_SECONDS) ** 2 / zoom
                shake.set(Math.random() - 0.5, Math.random() - 0.5, Math.random() - 0.5).multiplyScalar(amplitude)
            }
            return shake
        },
        prime: () => blasts.prime(),
        dispose: () => blasts.dispose(),
    }
}
