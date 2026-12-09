// @vitest-environment jsdom
import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {blastUniforms} from "@clickplanet/globe/blasts.ts"
import {IMPACT_DELAY} from "@clickplanet/globe/domain/blast.ts"
import type {TileLook} from "../../domain/heldChanges.ts"
import {type BombSound, createBombs} from "./bombs.ts"

const RADIUS = 0.06
const SPAIN = 2
const CENTRE = new THREE.Vector3(0, 0, 1)

const bomb = {tile: 3, version: 5, cleared: [3], struck: [{tile: 4, shields: 1}]}
const shown = (tile: number): TileLook => ({owner: SPAIN, shields: tile === 4 ? 2 : 0, infected: false})

function setup({reducedMotion = false, hidden = false} = {}) {
    const uniforms = blastUniforms(reducedMotion, 0.004)
    const playSound = vi.fn<(name: BombSound, options?: {volume?: number}) => void>()
    const bombs = createBombs(uniforms, {value: 1000}, {value: 1}, playSound, () => hidden)
    const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
    camera.position.set(0, 0, 5)
    camera.updateMatrixWorld()
    const visible = () => bombs.object.children.filter((child) => child.visible)
    return {uniforms, playSound, bombs, camera, visible}
}

describe("createBombs", () => {
    it("draws ClickPlanet's blast where the bomb fell, from the moment the stream tells it", () => {
        const {uniforms, bombs, camera, visible} = setup()
        bombs.drop(bomb, CENTRE, RADIUS, false, 10, shown)

        expect(uniforms.blasts.value.some((blast) => blast.w === 10 && blast.z === 1)).toBe(true)
        expect(uniforms.blastRadii.value).toContain(RADIUS)

        bombs.update(10.2, camera)
        expect(visible().some((child) => child instanceof THREE.Sprite)).toBe(true)

        bombs.update(10 + IMPACT_DELAY + 0.1, camera)
        expect(visible().some((child) => child instanceof THREE.Points)).toBe(true)
    })

    it("plays ClickPlanet's bomb, quieter for another seat's", () => {
        const {playSound, bombs} = setup()
        bombs.drop(bomb, CENTRE, RADIUS, true, 10, shown)
        bombs.drop(bomb, CENTRE, RADIUS, false, 20, shown)

        expect(playSound.mock.calls).toEqual([["bomb", {volume: 1}], ["bomb", {volume: 0.45}]])
    })

    it("holds the tiles as they were until the explosion lands, then hits the struck ones", () => {
        const {bombs, camera} = setup()
        bombs.drop(bomb, CENTRE, RADIUS, false, 10, shown)
        bombs.see({owners: Uint8Array.from([0, 0, 0, SPAIN]), shields: new Map([[4, 1]]), version: 5})

        expect(bombs.update(10 + IMPACT_DELAY - 0.01, camera).struck).toBeUndefined()
        expect(bombs.looks().get(3)).toEqual({owner: SPAIN, shields: 0, infected: false})
        expect(bombs.looks().get(4)).toEqual({owner: SPAIN, shields: 2, infected: false})

        expect(bombs.update(10 + IMPACT_DELAY, camera).struck).toEqual([4])
        expect(bombs.looks().size).toBe(0)
    })

    it("clears at once in a hidden tab, which draws no frames", () => {
        const {bombs} = setup({hidden: true})
        bombs.drop(bomb, CENTRE, RADIUS, false, 10, shown)

        expect(bombs.looks().size).toBe(0)
    })

    it("shakes the dropper's screen from the impact, and nobody else's", () => {
        const own = setup()
        own.bombs.drop(bomb, CENTRE, RADIUS, true, 10, shown)
        expect(own.bombs.shake(10.5, own.camera)).toBe(false)
        expect(own.bombs.shake(10 + IMPACT_DELAY + 0.1, own.camera)).toBe(true)
        expect(own.camera.position.equals(new THREE.Vector3(0, 0, 5))).toBe(false)
        own.bombs.unshake(own.camera)
        expect(own.camera.position.equals(new THREE.Vector3(0, 0, 5))).toBe(true)
        expect(own.bombs.shake(10 + IMPACT_DELAY + 0.6, own.camera)).toBe(false)

        const other = setup()
        other.bombs.drop(bomb, CENTRE, RADIUS, false, 10, shown)
        expect(other.bombs.shake(10 + IMPACT_DELAY + 0.1, other.camera)).toBe(false)

        const still = setup({reducedMotion: true})
        still.bombs.drop(bomb, CENTRE, RADIUS, true, 10, shown)
        expect(still.bombs.shake(10 + IMPACT_DELAY + 0.1, still.camera)).toBe(false)
    })
})
