import {describe, expect, it} from "vitest"
import {edgeOf, groupArrows, stageBoxOf, stakeArrowAt} from "./stakeArrows.ts"

// A 390 x 800 phone, the sheet over its bottom 60%: the stage is the top 320 pixels but the bar.
const box = stageBoxOf({width: 390, height: 800}, 0.6)
const disc = {x: 195, y: 400, radius: 2000}

describe("stageBoxOf", () => {
    it("keeps the stage above the sheet and below the bar", () => {
        expect(box).toEqual({left: 16, top: 72, right: 374, bottom: 304})
    })

    it("starts right of the desktop menu", () => {
        expect(stageBoxOf({width: 1280, height: 800}, 0, 312)).toEqual({left: 328, top: 72, right: 1264, bottom: 784})
    })
})

describe("edgeOf", () => {
    it("meets the side the way out crosses first", () => {
        const {x, y, angle} = edgeOf(2000, 188, box)

        expect(x).toBeCloseTo(374, 6)
        expect(y).toBeCloseTo(188, 6)
        expect(angle).toBeCloseTo(0, 6)
    })

    it("meets the bottom for a point under the sheet", () => {
        const {x, y, angle} = edgeOf(195, 700, box)

        expect(x).toBeCloseTo(195, 6)
        expect(y).toBeCloseTo(304, 6)
        expect(angle).toBeCloseTo(Math.PI / 2, 6)
    })
})

describe("stakeArrowAt", () => {
    it("shows no arrow for a stake on the stage", () => {
        expect(stakeArrowAt({x: 200, y: 150}, false, disc, box)).toBeUndefined()
    })

    it("puts the flag inside the edge, its arrow toward the stake", () => {
        const place = stakeArrowAt({x: 900, y: 188}, false, disc, box)

        expect(place?.x).toBeCloseTo(374 - 34, 6)
        expect(place?.y).toBeCloseTo(188, 6)
        expect(place?.angle).toBeCloseTo(0, 6)
    })

    it("points down at a stake under the sheet", () => {
        const place = stakeArrowAt({x: 195, y: 600}, false, disc, box)

        expect(place?.y).toBeCloseTo(304 - 34, 6)
        expect(place?.angle).toBeCloseTo(Math.PI / 2, 6)
    })

    it("points round the globe's edge at a stake behind it while that edge is seen", () => {
        const small = {x: 195, y: 188, radius: 80}
        const place = stakeArrowAt({x: 245, y: 188}, true, small, box)

        expect(place?.x).toBeCloseTo(195 + 80 + 22, 6)
        expect(place?.y).toBeCloseTo(188, 6)
        expect(place?.angle).toBeCloseTo(0, 6)
    })

    it("holds a stake behind a globe bigger than the screen at the edge on its side", () => {
        const place = stakeArrowAt({x: 195, y: 100}, true, disc, box)

        expect(place?.y).toBeCloseTo(72 + 34, 6)
        expect(place?.angle).toBeCloseTo(-Math.PI / 2, 6)
    })

    it("keeps every flag inside the stage whichever way the stake is", () => {
        for (let step = 0; step < 360; step++) {
            const angle = step / 360 * 2 * Math.PI
            const place = stakeArrowAt({x: 195 + Math.cos(angle) * 3000, y: 188 + Math.sin(angle) * 3000}, false, disc, box)

            expect(place).toBeDefined()
            expect(place!.x).toBeGreaterThan(16)
            expect(place!.x).toBeLessThan(374)
            expect(place!.y).toBeGreaterThan(72)
            expect(place!.y).toBeLessThan(304)
        }
    })
})

describe("groupArrows", () => {
    const down = Math.PI / 2

    it("makes one arrow of stakes closer than 40 pixels, whatever their flags, in their order", () => {
        expect(groupArrows([
            {key: "a", country: "de", place: {x: 200, y: 500, angle: down}},
            {key: "b", country: "fr", place: {x: 230, y: 500, angle: down}},
            {key: "c", country: "de", place: {x: 210, y: 520, angle: down}},
        ])).toEqual([{place: {x: 200, y: 500, angle: down}, keys: ["a", "b", "c"], countries: ["de", "fr", "de"]}])
    })

    it("keeps arrows 40 pixels apart or more apart, and a stake on the stage without one", () => {
        expect(groupArrows([
            {key: "a", country: "de", place: {x: 100, y: 500, angle: down}},
            {key: "b", country: "de"},
            {key: "c", country: "fr", place: {x: 140, y: 500, angle: down}},
        ])).toEqual([
            {place: {x: 100, y: 500, angle: down}, keys: ["a"], countries: ["de"]},
            {place: {x: 140, y: 500, angle: down}, keys: ["c"], countries: ["fr"]},
        ])
    })
})
