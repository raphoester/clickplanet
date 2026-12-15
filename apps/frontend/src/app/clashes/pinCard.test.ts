import {describe, expect, it} from "vitest"
import {type Box, placeCard, whenOf} from "./pinCard.ts"

type Direction = "ltr" | "rtl"

const free = {left: 8, top: 60, right: 1000, bottom: 700}
const card = {width: 200, height: 150}
const head = (x: number, y: number) => ({left: x - 18, top: y - 44, right: x + 18, bottom: y})
const pinAt = (x: number, y: number, direction: Direction = "ltr") => {
    const badge = direction === "ltr"
        ? {left: x + 12, top: y - 50, right: x + 46, bottom: y - 30}
        : {left: x - 46, top: y - 50, right: x - 12, bottom: y - 30}
    const own = head(x, y)
    return {
        head: own,
        whole: {left: Math.min(own.left, badge.left), top: badge.top, right: Math.max(own.right, badge.right), bottom: own.bottom},
    }
}
const shadowed = (spot: {x: number, y: number}, size: {width: number, height: number}) =>
    ({left: spot.x, top: spot.y, right: spot.x + size.width + 5, bottom: spot.y + size.height + 8})
const overlaps = (a: Box, b: Box) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom

describe("placeCard", () => {
    it("opens above the pin, centred on its head, clear of its seats and of its own shadow", () => {
        const pin = pinAt(500, 400)
        expect(placeCard(pin, card, free)).toEqual({side: "above", x: 400, y: 400 - 50 - 8 - 8 - 150})
        expect(overlaps(shadowed(placeCard(pin, card, free), card), pin.whole)).toBe(false)
    })

    it("opens below a pin near the top bar", () => {
        const spot = placeCard(pinAt(500, 120), card, free)
        expect(spot).toEqual({side: "below", x: 400, y: 128})
    })

    it("opens beside a pin when neither above nor below has room, past the seats on the right", () => {
        const short = {left: 0, top: 0, right: 844, bottom: 390}
        const spot = placeCard(pinAt(300, 220), {width: 200, height: 220}, short)
        expect(spot.side).toBe("right")
        expect(spot.x).toBe(300 + 46 + 8)
        expect(spot.y).toBeGreaterThanOrEqual(0)
        expect(spot.y + 220).toBeLessThanOrEqual(390)
    })

    it("opens on the left of a pin by the right edge, its shadow clear of the head", () => {
        const short = {left: 0, top: 0, right: 844, bottom: 390}
        const spot = placeCard(pinAt(800, 220), {width: 200, height: 220}, short)
        expect(spot).toMatchObject({side: "left", x: 800 - 18 - 8 - 5 - 200})
    })

    it("opens on the left past the seats of a right-to-left pin", () => {
        const short = {left: 0, top: 0, right: 844, bottom: 390}
        const spot = placeCard(pinAt(800, 220, "rtl"), {width: 200, height: 220}, short)
        expect(spot).toMatchObject({side: "left", x: 800 - 46 - 8 - 5 - 200})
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

    const screens = [
        {name: "390x844", free: {left: 8, top: 64, right: 382, bottom: 760}, card: {width: 240, height: 200}},
        {name: "360x780", free: {left: 8, top: 64, right: 352, bottom: 696}, card: {width: 240, height: 200}},
        {name: "844x390", free: {left: 72, top: 8, right: 836, bottom: 382}, card: {width: 240, height: 200}},
        {name: "1280x800", free: {left: 340, top: 64, right: 1272, bottom: 792}, card: {width: 260, height: 210}},
    ]
    for (const screen of screens) {
        for (const direction of ["ltr", "rtl"] as const) {
            it(`never covers its own pin or seats, whole on screen, at ${screen.name} ${direction}`, () => {
                const {free: area, card: size} = screen
                for (let x = area.left + 24; x <= area.right - 24; x += 6) {
                    for (let y = area.top + 52; y <= area.bottom; y += 6) {
                        const pin = pinAt(x, y, direction)
                        const spot = placeCard(pin, size, area)
                        expect(overlaps(shadowed(spot, size), pin.whole), `${spot.side} card at ${spot.x},${spot.y} over the pin at ${x},${y}`).toBe(false)
                        expect(spot.x).toBeGreaterThanOrEqual(area.left)
                        expect(spot.x + size.width).toBeLessThanOrEqual(area.right)
                        expect(spot.y).toBeGreaterThanOrEqual(area.top)
                        expect(spot.y + size.height).toBeLessThanOrEqual(area.bottom)
                    }
                }
            })
        }
    }

    it("stays centred on the head above or below where the screen has room", () => {
        const pin = pinAt(195, 500)
        const spot = placeCard(pin, {width: 240, height: 200}, screens[0].free)
        expect(spot.side).toBe("above")
        expect(spot.x + 120).toBe(195)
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
