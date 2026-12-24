import {describe, expect, it} from "vitest"
import {flagCodeOf, regions} from "./atlas.ts"
import {FootprintField, FOOTPRINT_COLUMNS, MOST_FOOTPRINTS, type PaintedGrounds} from "./footprintField.ts"
import {flagNeedOf, type ScreenView} from "./slotNeed.ts"

const TEXEL = 4
const ROW = FOOTPRINT_COLUMNS * 2 * TEXEL
const LANDMASS_ROWS = (MOST_FOOTPRINTS / FOOTPRINT_COLUMNS) * ROW

function frameAt(field: FootprintField, id: number, landmasses = false): number[] {
    const values = field.frames.image.data as unknown as Float32Array
    const at = (landmasses ? LANDMASS_ROWS : 0) + id * 2 * TEXEL
    return Array.from(values.subarray(at, at + 2 * TEXEL))
}

describe("FootprintField", () => {
    // Four tiles on the equator; tile i at texel 3 - i. Provinces 1, 1, 2, 2, both on landmass 1.
    const positions = Float32Array.of(0, 0, 1, 0.1, 0, 1, 0.2, 0, 1, 0.3, 0, 1)
    const texels = Uint32Array.of(3, 2, 1, 0)
    const make = () => {
        const field = new FootprintField(positions, texels, 4)
        field.setFlags([0, 1, 2, 3], [1, 1, 1, 2])
        field.setGrounds(Uint16Array.of(1, 1, 2, 2), Uint16Array.of(0, 1, 1), 3, 2)
        return field
    }

    it("counts the flags set before the grounds, and writes each tile's province footprint at its texel", () => {
        const field = make()
        const ids = field.tileData.image.data as unknown as Uint16Array
        expect(ids[3]).toBe(ids[2])
        expect(ids[1]).not.toBe(ids[3])
        expect(ids[0]).not.toBe(ids[1])
        expect(frameAt(field, ids[3])[7]).toBe(2)
    })

    it("names each province footprint's landmass footprint, which counts the flag's tiles over both provinces", () => {
        const field = make()
        const ids = field.tileData.image.data as unknown as Uint16Array
        const parent = frameAt(field, ids[3])[5]
        expect(frameAt(field, ids[1])[5]).toBe(parent)
        expect(frameAt(field, ids[0])[5]).not.toBe(parent)
        expect(frameAt(field, parent, true)[7]).toBe(3)
    })

    describe("flagNeeds", () => {
        const view: ScreenView = {
            toward: {x: 0, y: 0, z: 1},
            right: {x: 1, y: 0, z: 0},
            up: {x: 0, y: 1, z: 0},
            origin: {x: 0, y: 0},
            pixelsPerRadian: 1000,
            width: 1000,
            height: 800,
        }
        const leader = flagCodeOf(1)!
        const other = flagCodeOf(2)!
        const ledBy = (holder: string | undefined): PaintedGrounds => ({holderOf: () => holder})
        const LEAST = 0.05
        // A tile that faces the camera is 100 pixels.
        const TILE_AREA = 1e-4
        const behind: ScreenView = {...view, toward: {x: 0, y: 0, z: -1}}

        it("asks for each flag that does not lead a ground in view, as wide as its footprint's frame on screen", () => {
            const needs = make().flagNeeds("countries", view, TILE_AREA, ledBy(leader), LEAST)
            const {width, height} = regions.get(other)!
            const aspect = width / height
            const centre = {x: 0.3 / Math.hypot(0.3, 1), y: 0, z: 1 / Math.hypot(0.3, 1)}
            expect([...needs.keys()]).toEqual([other])
            expect(needs.get(other)!.need).toBeCloseTo(flagNeedOf(centre, LEAST * aspect, LEAST, aspect, view))
            expect(needs.get(other)!.area).toBeCloseTo(100 * centre.z)
        })

        it("asks for every flag on a ground nobody leads, each with its own tiles' land", () => {
            const needs = make().flagNeeds("countries", view, TILE_AREA, ledBy(undefined), LEAST)
            expect(needs.get(leader)!.area).toBeGreaterThan(290)
            expect(needs.get(leader)!.area).toBeLessThan(300)
            expect(needs.get(other)!.area).toBeLessThan(100)
        })

        it("asks for nothing behind the earth, and reads the provinces' footprints past the provinces' line", () => {
            const field = make()
            expect(field.flagNeeds("countries", behind, TILE_AREA, ledBy(undefined), LEAST).size).toBe(0)
            const needs = field.flagNeeds("provinces", view, TILE_AREA, ledBy(undefined), LEAST)
            expect([...needs.keys()].sort()).toEqual([leader, other].sort())
            // A tile in each province: the frame is the wider of the two, not one over both.
            const both = field.flagNeeds("countries", view, TILE_AREA, ledBy(undefined), LEAST)
            expect(needs.get(leader)!.need).toBeLessThan(both.get(leader)!.need)
        })
    })

    it("clears a footprint's frame once its flag holds none of its tiles", () => {
        const field = make()
        const ids = field.tileData.image.data as unknown as Uint16Array
        const lone = ids[0]
        field.setFlags([3], [1])
        field.upload({copyTextureToTexture: () => undefined} as never)
        expect(frameAt(field, lone)).toEqual([0, 0, 0, 0, 0, 0, 0, 0])
        expect(ids[0]).toBe(ids[1])
    })
})
