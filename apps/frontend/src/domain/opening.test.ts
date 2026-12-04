import {describe, expect, it} from "vitest"
import {farShotOf, Landing, Opening, OPENING_SECONDS, openingShotAt} from "./opening.ts"
import {Shot} from "./clip/camera.ts"

const LANDING: Shot = {direction: {x: 0, y: 0.6, z: 0.8}, zoom: 4}

function opening(still = false) {
    let now = 10
    const played = new Opening(() => now, still)
    const landings: Landing[] = []
    played.onLand((landing) => landings.push(landing))
    return {
        played,
        landings,
        wait: (seconds: number) => {
            now += seconds
        },
    }
}

describe("the opening's path", () => {
    it("starts far out, the globe a tenth of its landing size", () => {
        const from = farShotOf(LANDING)

        expect(from.zoom).toBeCloseTo(0.4)
        expect(openingShotAt(from, LANDING, 0)).toEqual(from)
    })

    it("ends on the landing", () => {
        const end = openingShotAt(farShotOf(LANDING), LANDING, 1)

        expect(end.zoom).toBeCloseTo(LANDING.zoom)
        expect(end.direction.y).toBeCloseTo(LANDING.direction.y)
        expect(end.direction.z).toBeCloseTo(LANDING.direction.z)
    })

    it("is eased: slow out of space, fast in the middle, slow onto the landing", () => {
        const from = farShotOf(LANDING)
        const zoomAt = (share: number) => Math.log(openingShotAt(from, LANDING, share).zoom)
        const first = zoomAt(0.1) - zoomAt(0)
        const middle = zoomAt(0.55) - zoomAt(0.45)
        const last = zoomAt(1) - zoomAt(0.9)

        expect(middle).toBeGreaterThan(first * 5)
        expect(middle).toBeGreaterThan(last * 5)
        expect(first).toBeCloseTo(last)
    })
})

describe("an opening", () => {
    it("flies from far out on the first tick, whatever the time the globe took to build", () => {
        const {played, wait} = opening()
        const first = played.begin(LANDING)
        wait(5)

        expect(played.next()).toEqual({shot: first, arrived: false})
        expect(played.flying).toBe(true)
        expect(played.landed).toBe(false)
    })

    it("comes down on the landing after its seconds, once, and lets go of the camera", () => {
        const {played, landings, wait} = opening()
        played.begin(LANDING)
        played.next()
        wait(OPENING_SECONDS)

        expect(played.next()).toEqual({shot: LANDING, arrived: true})
        expect(landings).toEqual(["arrived"])
        expect(played.landed).toBe(true)
        expect(played.next()).toBeUndefined()
    })

    it("is not played for a player who asks for reduced motion: the camera starts on the landing", () => {
        const {played, landings} = opening(true)

        expect(played.landed).toBe(true)
        expect(played.begin(LANDING)).toEqual(LANDING)
        expect(played.next()).toBeUndefined()
        expect(landings).toEqual([])
    })

    it("is not played again by a globe built after it", () => {
        const {played, wait} = opening()
        played.begin(LANDING)
        played.next()
        wait(OPENING_SECONDS)
        played.next()

        expect(played.begin(LANDING)).toEqual(LANDING)
        expect(played.next()).toBeUndefined()
    })
})

describe("an input during the opening", () => {
    it("anywhere but the globe shows the screen at once and sets the camera down where it was going", () => {
        const {played, landings, wait} = opening()
        played.begin(LANDING)
        played.next()
        wait(0.3)

        played.skip()

        expect(landings).toEqual(["skipped"])
        expect(played.landed).toBe(true)
        expect(played.next()).toEqual({shot: LANDING, arrived: false})
        expect(played.next()).toBeUndefined()
    })

    it("on the globe leaves the camera where the player grabbed it", () => {
        const {played, landings} = opening()
        played.begin(LANDING)
        played.next()

        played.grab()

        expect(landings).toEqual(["skipped"])
        expect(played.next()).toBeUndefined()
    })

    it("on the globe, after the same input reached the window, does not set the camera down", () => {
        const {played, landings} = opening()
        played.begin(LANDING)
        played.next()

        played.skip()
        played.grab()

        expect(landings).toEqual(["skipped"])
        expect(played.next()).toBeUndefined()
    })

    it("while the globe still loads, starts it on the landing", () => {
        const {played, landings} = opening()

        played.skip()

        expect(landings).toEqual(["skipped"])
        expect(played.begin(LANDING)).toEqual(LANDING)
        expect(played.next()).toBeUndefined()
    })

    it("after it is over changes nothing", () => {
        const {played, landings, wait} = opening()
        played.begin(LANDING)
        played.next()
        wait(OPENING_SECONDS)
        played.next()

        played.skip()
        played.grab()

        expect(landings).toEqual(["arrived"])
    })
})

describe("what waits for the camera to come down, as the front guide's flight", () => {
    it("runs on the tick after the landing, when the camera is on it", () => {
        const {played, wait} = opening()
        played.begin(LANDING)
        played.next()
        const ran: string[] = []
        played.whenDown(() => ran.push("front"))
        wait(OPENING_SECONDS)

        played.next()
        expect(ran).toEqual([])
        played.next()
        expect(ran).toEqual(["front"])
    })

    it("runs at once once the camera is down", () => {
        const {played} = opening(true)
        const ran: string[] = []

        played.whenDown(() => ran.push("front"))

        expect(ran).toEqual(["front"])
    })

    it("runs after the camera is set down by a skip", () => {
        const {played} = opening()
        played.begin(LANDING)
        played.next()
        const ran: string[] = []
        played.whenDown(() => ran.push("front"))

        played.skip()
        played.next()
        expect(ran).toEqual([])
        played.next()
        expect(ran).toEqual(["front"])
    })

    it("is dropped once the player took the globe", () => {
        const {played, wait} = opening()
        played.begin(LANDING)
        played.next()
        const ran: string[] = []
        played.whenDown(() => ran.push("front"))

        played.grab()
        wait(OPENING_SECONDS)
        played.next()
        played.next()

        expect(ran).toEqual([])
        played.whenDown(() => ran.push("later"))
        expect(ran).toEqual([])
    })
})
