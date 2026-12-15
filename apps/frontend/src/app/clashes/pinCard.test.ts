import {describe, expect, it} from "vitest"
import {placeCard, whenOf} from "./pinCard.ts"

const free = {left: 8, top: 60, right: 1000, bottom: 700}
const card = {width: 200, height: 150}
const pinAt = (x: number, y: number) => ({left: x - 20, top: y - 46, right: x + 20, bottom: y})

describe("placeCard", () => {
    it("opens above the pin, centred on it, when there is room", () => {
        expect(placeCard(pinAt(500, 400), card, free)).toEqual({side: "above", x: 400, y: 400 - 46 - 8 - 150})
    })

    it("opens below a pin near the top bar", () => {
        const spot = placeCard(pinAt(500, 120), card, free)
        expect(spot.side).toBe("below")
        expect(spot.y).toBe(128)
    })

    it("opens beside a pin when neither above nor below has room", () => {
        const short = {left: 0, top: 0, right: 844, bottom: 390}
        const spot = placeCard(pinAt(300, 220), {width: 200, height: 220}, short)
        expect(spot.side).toBe("right")
        expect(spot.x).toBe(328)
        expect(spot.y).toBeGreaterThanOrEqual(0)
        expect(spot.y + 220).toBeLessThanOrEqual(390)
    })

    it("opens on the left of a pin by the right edge", () => {
        const short = {left: 0, top: 0, right: 844, bottom: 390}
        expect(placeCard(pinAt(800, 220), {width: 200, height: 220}, short).side).toBe("left")
    })

    it("never runs past the free area's edges", () => {
        for (const [x, y] of [[10, 400], [995, 400], [500, 62], [500, 700], [10, 62], [995, 700]]) {
            const spot = placeCard(pinAt(x, y), card, free)
            expect(spot.x).toBeGreaterThanOrEqual(free.left)
            expect(spot.x + card.width).toBeLessThanOrEqual(free.right)
            expect(spot.y).toBeGreaterThanOrEqual(free.top)
            expect(spot.y + card.height).toBeLessThanOrEqual(free.bottom)
        }
    })

    it("keeps clear of a side panel that pushed the free area in", () => {
        const beside = {...free, right: 700}
        const spot = placeCard(pinAt(690, 400), card, beside)
        expect(spot.x + card.width).toBeLessThanOrEqual(700)
    })

    it("pins the card to the top left of a free area too small for it", () => {
        const tiny = {left: 8, top: 60, right: 108, bottom: 100}
        const spot = placeCard(pinAt(50, 80), card, tiny)
        expect(spot.x).toBe(8)
        expect(spot.y).toBe(60)
    })
})

describe("whenOf", () => {
    const now = 1_000_000
    const clash = {openedAt: now - 600_000, startsAt: now - 10_000}

    it("counts a waiting clash from its opening", () => {
        expect(whenOf(clash, {kind: "waiting", taken: 3, seats: 8}, 10_000, now)).toEqual({kind: "opened", at: now - 600_000})
    })

    it("counts a fight from its lock", () => {
        expect(whenOf(clash, {kind: "fighting"}, 10_000, now)).toEqual({kind: "started", at: now - 20_000})
        expect(whenOf({openedAt: 0, startsAt: now - 110_000}, {kind: "fighting"}, 10_000, now)).toEqual({kind: "started", at: now - 120_000})
    })

    it("says a fight started now while its countdown runs", () => {
        expect(whenOf({openedAt: 0, startsAt: now + 5_000}, {kind: "fighting"}, 10_000, now)).toEqual({kind: "started", at: now - 5_000})
    })

    it("says the start is not known when the page has no start time", () => {
        expect(whenOf({openedAt: 0}, {kind: "fighting"}, 10_000, now)).toEqual({kind: "startUnknown"})
        expect(whenOf(clash, {kind: "fighting"}, undefined, now)).toEqual({kind: "startUnknown"})
    })

    it("counts an ended clash from its lock, or its opening when unknown", () => {
        expect(whenOf(clash, {kind: "ending", winner: "fr"}, 10_000, now)).toEqual({kind: "started", at: now - 20_000})
        expect(whenOf({openedAt: 5}, {kind: "ending", winner: "fr"}, 10_000, now)).toEqual({kind: "opened", at: 5})
    })
})
