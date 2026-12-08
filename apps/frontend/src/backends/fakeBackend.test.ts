import {afterEach, describe, expect, it} from "vitest"
import {FakeBackend} from "./fakeBackend.ts"
import {FIXTURE_1} from "../testdata/boards.ts"
import type {Allegiance} from "../domain/allegiance.ts"
import {MoveOfferWaitsError, type MoveOffer, type Update} from "./backend.ts"

const backends: FakeBackend[] = []

function fakePlanet(): {backend: FakeBackend, held: () => Allegiance | undefined} {
    const backend = new FakeBackend(1_000, {board: FIXTURE_1, landmasses: () => new Promise(() => {})})
    backends.push(backend)
    let held: Allegiance | undefined
    backend.listenForAllegiance((allegiance) => held = allegiance)
    return {backend, held: () => held}
}

afterEach(() => backends.splice(0).forEach((backend) => backend.close()))

describe("the fake planet's flag held, when its flag closes", () => {
    it("answers it closed, with no wait, and takes another flag at once", async () => {
        const {backend, held} = fakePlanet()
        await backend.pledgeAllegiance("r-k3p9x2ma0b")

        backend.closeFlags(new Set(["r-k3p9x2ma0b"]))
        expect(held()).toEqual({countryId: "r-k3p9x2ma0b", closed: true})

        await backend.pledgeAllegiance("de")
        expect(held()).toEqual({countryId: "de"})
    })

    it("keeps it playable while the rules lock the flags, and says it closed once they do not", () => {
        const {backend, held} = fakePlanet()
        backend.lockFlags(true)
        void backend.pledgeAllegiance("r-k3p9x2ma0b")

        backend.closeFlags(new Set(["r-k3p9x2ma0b"]))
        expect(held()).toEqual({countryId: "r-k3p9x2ma0b", locked: true})

        backend.lockFlags(false)
        expect(held()?.closed).toBe(true)
    })

    it("refuses a pledge to a closed flag, and plays it again once it is back", async () => {
        const {backend, held} = fakePlanet()
        backend.closeFlags(new Set(["r-k3p9x2ma0b"]))
        await expect(backend.pledgeAllegiance("r-k3p9x2ma0b")).rejects.toThrow()

        backend.closeFlags(new Set())
        await backend.pledgeAllegiance("r-k3p9x2ma0b")
        expect(held()).toEqual({countryId: "r-k3p9x2ma0b"})
    })
})

describe("the fake planet's move offer", () => {
    const mapped = () => {
        const cut = {assignment: new Uint16Array(10).fill(1), count: 2}
        const backend = new FakeBackend(1_000, {board: FIXTURE_1, landmasses: async () => ({landmasses: cut, provinces: cut})})
        backends.push(backend)
        const offers: (MoveOffer | undefined)[] = []
        backend.listenForMoveOffer((offer) => offers.push(offer))
        let held: Allegiance | undefined
        backend.listenForAllegiance((allegiance) => held = allegiance)
        const updates: Update[] = []
        backend.listenForUpdates((update) => updates.push(update))
        return {backend, offers, held: () => held, updates}
    }

    it("offers the tiles the page's player holds, and refuses every play while it waits", async () => {
        const {backend, offers} = mapped()
        await new Promise(resolve => setTimeout(resolve, 0))
        await backend.clickTile(3, "de")
        await backend.clickTile(4, "de")

        backend.offerMove("gb-wls")

        expect(offers.at(-1)).toEqual({countryId: "gb-wls", tiles: 2})
        await expect(backend.clickTile(5, "de")).rejects.toBeInstanceOf(MoveOfferWaitsError)
        await expect(backend.placeShield(3, "de")).rejects.toBeInstanceOf(MoveOfferWaitsError)
    })

    it("moves the player's tiles to the flag, plays for it with no wait, and tells the move", async () => {
        const {backend, offers, held, updates} = mapped()
        await new Promise(resolve => setTimeout(resolve, 0))
        await backend.clickTile(3, "de")
        const moves: {countryId: string, tiles: number}[] = []
        backend.listenForMoves((moved) => moves.push(moved))
        backend.offerMove("gb-wls")

        await backend.moveTiles("gb-wls")

        expect(offers.at(-1)).toBeUndefined()
        expect(held()).toEqual({countryId: "gb-wls"})
        expect(updates.at(-1)).toMatchObject({tile: 3, previousCountry: "de", newCountry: "gb-wls", clicked: false})
        expect(moves).toEqual([{countryId: "gb-wls", tiles: 1}])
        await backend.clickTile(5, "gb-wls")
    })

    it("keeps the tiles and the flag, and lets the flag change at once", async () => {
        const {backend, offers, held} = mapped()
        await new Promise(resolve => setTimeout(resolve, 0))
        await backend.clickTile(3, "de")
        await backend.pledgeAllegiance("fr")
        expect(held()?.changeableAt).toBeDefined()
        backend.offerMove("gb-wls")

        await backend.keepTiles("gb-wls")

        expect(offers.at(-1)).toBeUndefined()
        expect(held()).toEqual({countryId: "fr"})
    })
})

describe("the fake planet's charges granted by a purchase", () => {
    it("keeps what the hand holds room for, and says how many", () => {
        const {backend} = fakePlanet()

        expect(backend.grantCharges("mine", 2)).toBe(2)
        expect(backend.grantCharges("mine", 2)).toBe(1)
        expect(backend.grantCharges("mine", 2)).toBe(0)
        expect(backend.grantCharges("shields", 20)).toBe(20)
    })
})
