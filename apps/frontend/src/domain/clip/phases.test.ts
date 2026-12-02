import {describe, expect, it} from "vitest"
import {TileChange} from "./changes.ts"
import {Point} from "./geometry.ts"
import {phasesOf} from "./phases.ts"

// Tiles on the equator, one every 0.01 rad: tile 1 at 0.01.
const pointOf = (tile: number): Point => ({x: Math.sin(tile / 100), y: 0, z: Math.cos(tile / 100)})

const takes = (to: string, from: string | undefined, tiles: readonly number[], at: number): TileChange[] =>
    tiles.map((tile, i) => ({tile, from, to, at: at + i}))

const range = (from: number, to: number) => Array.from({length: to - from + 1}, (_, i) => from + i)

describe("the phases of a front", () => {
    const groundOf = (tile: number) => tile <= 50 ? "gr" : "tr"

    it("is one phase when one flag took it all in one country", () => {
        const phases = phasesOf(takes("it", "gr", range(1, 40), 0), new Map(), pointOf, groundOf)

        expect(phases).toHaveLength(1)
        expect(phases[0]).toMatchObject({leader: "it", took: 40, tookFrom: {gr: 40}, countries: {gr: 40}})
    })

    it("turns where another flag takes the most", () => {
        const changes = [...takes("tr", "gr", range(1, 40), 0), ...takes("it", "tr", range(1, 40), 1000)]

        const phases = phasesOf(changes, new Map(), pointOf, groundOf)

        expect(phases.map(({leader}) => leader)).toEqual(["tr", "it"])
        expect(phases[1]).toMatchObject({took: 40, tookFrom: {tr: 40}, since: 1000, until: 1039})
    })

    it("turns where the same flag moves on to another country", () => {
        const changes = [...takes("sa", "tr", range(1, 40), 0), ...takes("sa", "tr", range(61, 100), 1000)]

        expect(phasesOf(changes, new Map(), pointOf, groundOf).map(({countries}) => countries)).toEqual([{gr: 40}, {tr: 40}])
    })

    it("leaves a short burst inside the phase around it", () => {
        const changes = [...takes("tr", "gr", range(1, 45), 0), ...takes("gr", "tr", range(1, 3), 100), ...takes("tr", "gr", range(46, 50), 200)]

        expect(phasesOf(changes, new Map(), pointOf, groundOf).map(({leader}) => leader)).toEqual(["tr"])
    })

    it("tells four phases at most", () => {
        const changes = ["a", "b", "c", "d", "e", "f"].flatMap((flag, i) => takes(flag, "gr", range(1, 30), i * 1000))

        expect(phasesOf(changes, new Map(), pointOf, groundOf).length).toBeLessThanOrEqual(4)
    })

    it("points the way the takes went", () => {
        const [phase] = phasesOf(takes("it", "gr", range(1, 40).reverse(), 0), new Map(), pointOf, groundOf)

        expect(phase.thrusts).toHaveLength(1)
        const {lanes, reach} = phase.thrusts[0]
        expect(lanes).toHaveLength(1)
        expect(lanes[0].from.x).toBeGreaterThan(lanes[0].to.x)
        expect(reach[0]).toBe(0)
        expect(reach.at(-1)).toBe(39)
    })

    it("goes in lanes side by side across a wide front", () => {
        const wide = (tile: number): Point => ({x: Math.sin(tile % 10 / 100), y: Math.floor(tile / 10) / 100, z: 1})
        const tiles = range(0, 99).sort((a, b) => a % 10 - b % 10)
        const [phase] = phasesOf(takes("it", "gr", tiles, 0), new Map(), (tile) => {
            const {x, y, z} = wide(tile)
            const length = Math.hypot(x, y, z)
            return {x: x / length, y: y / length, z: z / length}
        }, () => "gr")

        expect(phase.thrusts[0].lanes.length).toBeGreaterThan(1)
    })

    it("pushes in each place apart", () => {
        const changes = range(1, 30).flatMap((tile, i) => [{tile, from: "gr", to: "it", at: 2 * i}, {tile: tile + 200, from: "gr", to: "it", at: 2 * i + 1}])

        const [phase] = phasesOf(changes, new Map(), pointOf, () => "gr")

        expect(phase.thrusts).toHaveLength(2)
    })

    it("strikes from the leader's land when its takes went no way", () => {
        const tiles = range(1, 20).flatMap((tile) => [tile, 41 - tile])
        const opening = new Map([...range(1, 40).map((tile) => [tile, "gr"] as const), [70, "it"]])

        const [phase] = phasesOf(takes("it", "gr", tiles, 0), opening, pointOf, groundOf)

        expect(phase.thrusts).toHaveLength(1)
        expect(phase.thrusts[0].lanes).toHaveLength(1)
        expect(phase.thrusts[0].lanes[0].from.x).toBeCloseTo(Math.sin(0.7), 2)
    })

    it("is none with nothing taken", () => {
        expect(phasesOf([{tile: 1, from: "gr", to: undefined, at: 0}], new Map(), pointOf, groundOf)).toEqual([])
    })
})
