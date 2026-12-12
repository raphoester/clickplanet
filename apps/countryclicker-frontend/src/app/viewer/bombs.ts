import * as THREE from "three"
import {type BlastUniforms, createBlasts} from "@clickplanet/globe/blasts.ts"
import {createBlastShake, DISTANT_BOMB_VOLUME} from "@clickplanet/globe/blastShake.ts"
import {IMPACT_DELAY} from "@clickplanet/globe/domain/blast.ts"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import {HeldChanges, type TileLook, type Truth} from "../../domain/heldChanges.ts"

// A bomb that went off on a tile, at its version: the tiles it blanked, and the shielded ones it struck with the
// shields each kept.
export type BombDropped = {tile: number, version: number, cleared: readonly number[], struck: readonly {tile: number, shields: number}[]}

export type BombSound = "bomb"

export type Bombs = {
    readonly object: THREE.Object3D
    drop(bomb: BombDropped, centre: THREE.Vector3, radius: number, own: boolean, seconds: number, shown: (tile: number) => TileLook): void
    see(truth: Truth): void
    looks(): ReadonlyMap<number, TileLook>
    // The stream opened again after a gap: no tile waits for a blast any more, the state it sends is the map.
    reset(): void
    // ClickPlanet's aim ring on centre, a point on the sphere, with the arc the bomb clears; none puts it away.
    aim(centre: THREE.Vector3 | undefined, radius: number): void
    // The aim just set: gold where the bomb may fall, red out of range.
    inRange(inRange: boolean): void
    // How far the hold that drops the bomb has come, 0 to 1.
    charge(progress: number): void
    // drawing: a blast or the aim is on screen. struck: the struck tiles of the clears that landed this frame, undefined
    // when none did.
    update(seconds: number, camera: THREE.Camera): {drawing: boolean, struck: number[] | undefined}
    // The dropper's shake, on the camera for one render: true while it shakes. unshake takes it off after the render.
    shake(seconds: number, camera: THREE.OrthographicCamera): boolean
    unshake(camera: THREE.Camera): void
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
    const shake = createBlastShake()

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
            if (own) shake.startAt(at)
            playSound("bomb", {volume: own ? 1 : DISTANT_BOMB_VOLUME})
        },
        see: (truth) => held.see(truth),
        looks: () => held.looks(),
        reset: () => held.clear(),
        aim: (centre, radius) => blasts.setAim(centre, radius),
        inRange: (inRange) => blasts.setInRange(inRange),
        charge: (progress) => blasts.setCharge(progress),
        update(seconds, camera) {
            const drawing = blasts.update(seconds, camera)
            return {drawing, struck: held.land(seconds)}
        },
        shake: (seconds, camera) => shake.apply(seconds, camera, uniforms.motion.value),
        unshake: (camera) => shake.undo(camera),
        prime: () => blasts.prime(),
        dispose: () => blasts.dispose(),
    }
}
