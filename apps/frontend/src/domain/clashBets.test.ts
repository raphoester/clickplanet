import {describe, expect, it} from "vitest"
import {betTiles, mostBetOf, nearestFirst, organisableRegions, regionCentre} from "./clashBets.ts"

// Tile n at longitude n × 10° on the equator, as planet's nearest_test.go places them; tile 9 sits on tile 2.
function onTheEquator(tiles: number): Float64Array {
    const positions = new Float64Array(tiles * 3)
    for (let tile = 1; tile <= tiles; tile++) {
        const longitude = (tile * 10 * Math.PI) / 180
        positions.set([Math.cos(longitude), 0, Math.sin(longitude)], (tile - 1) * 3)
    }
    return positions
}

describe("a bet's tiles", () => {
    it("are the player's nearest the epicentre in planet's order, a tie going to the lower id", () => {
        const positions = onTheEquator(9)
        positions.set(positions.subarray(3, 6), 8 * 3)

        expect(nearestFirst(positions, 1, [4, 9, 3, 2])).toEqual([2, 9, 3, 4])
    })

    it("are the first of the server's answer, as many as the count", () => {
        const server = [2, 9, 3, 4]

        expect(betTiles(server, 3)).toEqual([2, 9, 3])
        expect(betTiles(server, 0)).toEqual([])
        expect(betTiles(server, 10)).toEqual(server)
    })

    it("count no more than the rules' most, nor the tiles held", () => {
        expect(mostBetOf(1000, 312)).toBe(312)
        expect(mostBetOf(1000, 5000)).toBe(1000)
        expect(mostBetOf(1000, 0)).toBe(0)
    })
})

describe("the regions a player may organise over", () => {
    const rules = {organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 200}
    // Tiles 1-300 are province 1 (300 tiles), 301-400 province 2 (100 tiles), 401-1000 province 3 (600 tiles).
    const province = new Uint16Array(1000).map((_, i) => i < 300 ? 1 : i < 400 ? 2 : 3)
    const ground = {province, provinceTiles: new Uint32Array([0, 300, 100, 600])}
    const range = (from: number, to: number) => Array.from({length: to - from + 1}, (_, i) => from + i)

    it("are the provinces of 200 tiles or more where it holds more than half, most held first", () => {
        const held = [...range(1, 151), ...range(301, 400), ...range(401, 701)]

        expect(organisableRegions(held, ground, rules, 12)).toEqual([
            {province: 3, held: 301, tiles: 600},
            {province: 1, held: 151, tiles: 300},
        ])
    })

    it("leave out a province held at exactly half", () => {
        expect(organisableRegions(range(1, 150), ground, rules, 30)).toEqual([])
    })

    it("are none under the organisers' level", () => {
        expect(organisableRegions(range(1, 300), ground, rules, 11)).toEqual([])
    })
})

describe("a region's centre", () => {
    it("is its tile nearest the middle of its tiles, a tie going to the lower id, as the server picks it", () => {
        const positions = onTheEquator(6)
        positions.copyWithin(4 * 3, 3 * 3, 4 * 3)
        const province = new Uint16Array([1, 1, 1, 2, 2, 1])

        expect(regionCentre(positions, province, 1)).toBe(3)
        expect(regionCentre(positions, province, 2)).toBe(4)
        expect(regionCentre(positions, province, 3)).toBeUndefined()
    })
})
