// @vitest-environment jsdom
import {describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {EARTH_1_SCALE} from "@clickplanet/globe/domain/boardScale.ts"
import {FILL_FROM, FILL_SECONDS} from "@clickplanet/globe/enclosureEffect.ts"
import {SPREAD_THROW_FROM, SPREAD_TRAVEL_SECONDS} from "@clickplanet/globe/spreadEffect.ts"
import type {TileLook} from "../../domain/heldChanges.ts"
import type {TileGraph} from "../../domain/tileGraph.ts"
import {type ClaimSound, createClaims, type TilesClaimed} from "./claims.ts"

const FRANCE = 1
const SPAIN = 2
const STEP = 0.01

// Tile 1 with tiles 2 to 7 in a ring around it, each touching tile 1 and its two neighbours on the ring.
const around = Array.from({length: 6}, (_, i) => {
    const angle = (i * Math.PI) / 3
    return new THREE.Vector3(Math.cos(angle) * STEP, Math.sin(angle) * STEP, 1).normalize()
})
const positions = new Float32Array([0, 0, 1, ...around.flatMap((p) => [p.x, p.y, p.z])])
const lists = [[2, 3, 4, 5, 6, 7], ...around.map((_, i) => [1, 2 + (i + 1) % 6, 2 + (i + 5) % 6])]
const graph: TileGraph = {
    at: Uint32Array.from(lists.reduce((at, list) => [...at, at[at.length - 1] + list.length], [0])),
    to: Uint32Array.from(lists.flat()),
}

const shown = (tile: number): TileLook => ({owner: tile === 4 ? SPAIN : 0, shields: tile === 4 ? 2 : 0, infected: false})
const spread: TilesClaimed = {
    kind: "spread", tile: 1, version: 5, owner: FRANCE,
    takes: [{tile: 2, owner: FRANCE, shields: 0}, {tile: 3, owner: FRANCE, shields: 0}, {tile: 4, owner: SPAIN, shields: 1}],
}
const enclosure: TilesClaimed = {kind: "enclose", tile: 2, version: 5, owner: FRANCE, takes: [{tile: 1, owner: FRANCE, shields: 0}]}
const ringOwners = Uint8Array.from([0, 0, FRANCE, FRANCE, FRANCE, FRANCE, FRANCE])

function setup({hidden = false} = {}) {
    const playSound = vi.fn<(name: ClaimSound, options?: {volume?: number}) => void>()
    const claims = createClaims(positions, EARTH_1_SCALE, graph, playSound, () => hidden)
    const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
    camera.position.set(0, 0, 5)
    camera.updateMatrixWorld()
    const update = (seconds: number) => claims.update(seconds, camera, 800, 1)
    const points = () => claims.object.children.flatMap((group) => group.children).filter((child) => child instanceof THREE.Points)
    return {playSound, claims, update, points}
}

describe("createClaims", () => {
    it("throws ClickPlanet's sparks from the tile clicked, one to each tile the spread reached", () => {
        const {claims, update, points} = setup()
        claims.play(spread, false, 10, shown, ringOwners)
        update(10)

        expect(points()).toHaveLength(1)
        expect(points()[0].geometry.getAttribute("position").count).toBe(4)
    })

    it("holds each tile of a spread until its spark lands, then hits the one a shield kept", () => {
        const {claims, update} = setup()
        claims.play(spread, false, 10, shown, ringOwners)
        claims.see({owners: Uint8Array.from([FRANCE, FRANCE, FRANCE, SPAIN, 0, 0, 0]), shields: new Map([[4, 1]]), version: 5})

        expect(update(10 + SPREAD_THROW_FROM + SPREAD_TRAVEL_SECONDS - 0.01)).toBeUndefined()
        expect(claims.looks().get(2)).toEqual({owner: 0, shields: 0, infected: false})
        expect(claims.looks().get(4)).toEqual({owner: SPAIN, shields: 2, infected: false})

        const landed: number[] = []
        for (let seconds = 10.24; seconds < 10.6; seconds += 0.02) landed.push(...update(seconds) ?? [])
        expect(landed).toEqual([4])
        expect(claims.looks().size).toBe(0)
    })

    it("traces ClickPlanet's wall around an enclosure, read off the map, and fills it after", () => {
        const {claims, update, points} = setup()
        claims.play(enclosure, false, 10, shown, ringOwners)
        update(10)

        // The closing tile, the five tiles of the wall the map shows, and the tile filled.
        expect(points()[0].geometry.getAttribute("position").count).toBe(7)
        expect(update(10 + FILL_FROM - 0.01)).toBeUndefined()
        expect(claims.looks().has(1)).toBe(true)
        expect(update(10 + FILL_FROM + FILL_SECONDS)).toEqual([])
        expect(claims.looks().size).toBe(0)
    })

    it("plays ClickPlanet's sound for your own claim, and none for another seat's", () => {
        const {claims, playSound} = setup()
        claims.play(spread, true, 10, shown, ringOwners)
        claims.play(enclosure, true, 11, shown, ringOwners)
        claims.play(spread, false, 12, shown, ringOwners)

        expect(playSound.mock.calls).toEqual([["spread"], ["enclose"]])
    })

    it("changes the tiles at once in a hidden tab, which draws no frames", () => {
        const {claims, points} = setup({hidden: true})
        claims.play(spread, false, 10, shown, ringOwners)

        expect(claims.looks().size).toBe(0)
        expect(points()).toHaveLength(0)
    })
})
