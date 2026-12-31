import {afterEach, describe, expect, it, vi} from "vitest"
import {FakeBackend} from "./fakeBackend.ts"
import {CHARGE_FIELDS} from "../domain/bonus.ts"
import {FIXTURE_1} from "../testdata/boards.ts"
import type {Allegiance} from "../domain/allegiance.ts"
import {type MoveOffer, type Update} from "./backend.ts"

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
        backend.listenForMoveStatus((status) => offers.push(status?.offer))
        let held: Allegiance | undefined
        backend.listenForAllegiance((allegiance) => held = allegiance)
        const updates: Update[] = []
        backend.listenForUpdates((update) => updates.push(update))
        return {backend, offers, held: () => held, updates}
    }

    it("offers a move without blocking play", async () => {
        const {backend, offers} = mapped()
        await new Promise(resolve => setTimeout(resolve, 0))
        await backend.clickTile(3, "de")
        await backend.clickTile(4, "de")

        backend.offerMove("gb-wls")

        expect(offers.at(-1)).toEqual({countryId: "gb-wls", tiles: 2})
        await backend.clickTile(5, "de")
        expect((await backend.getMoveStatus()).tiles).toBe(3)
    })

    it("moves the player's tiles to any flag once and starts the wait", async () => {
        const {backend, offers, held, updates} = mapped()
        await new Promise(resolve => setTimeout(resolve, 0))
        await backend.clickTile(3, "de")
        const moves: {countryId: string, tiles: number}[] = []
        backend.listenForMoves((moved) => moves.push(moved))
        backend.offerMove("gb-wls")

        await backend.moveTiles("gb-wls", "fake")

        expect(offers.at(-1)).toBeUndefined()
        expect(held()).toMatchObject({countryId: "gb-wls", changeableAt: expect.any(Number)})
        backend.offerMove("es")
        await expect(backend.moveTiles("es", "fake")).rejects.toThrow()
        expect(updates.at(-1)).toMatchObject({tile: 3, previousCountry: "de", newCountry: "gb-wls", clicked: false})
        expect(moves).toEqual([{countryId: "gb-wls", tiles: 1}])
        await backend.clickTile(5, "gb-wls")
    })

    it("keeps the tiles and the flag without releasing the wait", async () => {
        const {backend, offers, held} = mapped()
        await new Promise(resolve => setTimeout(resolve, 0))
        await backend.clickTile(3, "de")
        await backend.pledgeAllegiance("fr")
        expect(held()?.changeableAt).toBeDefined()
        backend.offerMove("gb-wls")

        await backend.keepTiles("gb-wls")

        expect(offers.at(-1)).toBeUndefined()
        expect(held()?.changeableAt).toBeDefined()
        await expect(backend.pledgeAllegiance("es")).rejects.toThrow()
    })
})

describe("the fake planet's charges granted by a purchase", () => {
    it("fills extra slots only with later rewards, independently for each bonus", () => {
        const {backend} = fakePlanet()
        expect(backend.grantCharges("shields", 99)).toBe(60)
        expect(backend.expandCapacity("shields", 2)).toBe(false)
        expect(backend.expandCapacity("shields", 1)).toBe(true)
        expect(backend.expandCapacity("shields", 1)).toBe(false)
        expect(backend.grantCharges("shields", 20)).toBe(3)
        expect(backend.expandCapacity("shields", 2)).toBe(true)
        expect(backend.expandCapacity("shields", 3)).toBe(true)
        expect(backend.expandCapacity("shields", 4)).toBe(false)
        expect(backend.grantCharges("shields", 20)).toBe(6)
        expect(backend.grantCharges("spreadClicks", 20)).toBe(16)
        backend.unlimitSpreads(true, 1)
        expect(backend.expandCapacity("spreadClicks", 1)).toBe(false)
        backend.unlimitSpreads(false, 1)
        expect(backend.expandCapacity("spreadClicks", 1)).toBe(true)
        expect(backend.expandCapacity("spreadClicks", 2)).toBe(true)
        expect(backend.grantCharges("spreadClicks", 8)).toBe(4)
    })

    it.each([2, 4, 6, 8])("draws %i spread clicks and caps the reward at the space available", (clicks) => {
        const {backend} = fakePlanet()
        const random = vi.spyOn(Math, "random").mockReturnValue((clicks - 1) / 8)
        try {
            expect(backend.grantBonus("spreadClicks").reward).toEqual({kind: "spreadClicks", clicks})
            expect(backend.grantCharges("spreadClicks", 15 - clicks)).toBe(15 - clicks)
            expect(backend.grantBonus("spreadClicks").reward).toEqual({kind: "spreadClicks", clicks: 1})
        } finally {
            random.mockRestore()
        }
    })

    it("offers one more slot for each new kind and applies it to rewards", () => {
        const {backend} = fakePlanet()
        backend.unlimitEnclosures(true)
        expect(backend.expandCapacity("encloseClicks", 1)).toBe(false)
        backend.unlimitEnclosures(false)
        for (const kind of ["encloseClicks", "mine", "trap", "rally", "refill", "virus", "bomb"] as const) {
            const base = ["refill", "virus", "bomb"].includes(kind) ? 1 : 3
            expect(backend.grantCharges(kind, 10)).toBe(base)
            expect(backend.expandCapacity(kind, 1)).toBe(true)
            const {charges} = kind === "bomb" ? backend.grantBomb() : backend.grantBonus(kind)
            expect(charges.storageLevels?.[kind]).toBe(1)
            expect(charges[CHARGE_FIELDS[kind]]).toBe(base + 1)
            expect(backend.grantCharges(kind, 1)).toBe(0)
        }
    })

    it("keeps what the hand holds room for, and says how many", () => {
        const {backend} = fakePlanet()

        expect(backend.grantCharges("mine", 2)).toBe(2)
        expect(backend.grantCharges("mine", 2)).toBe(1)
        expect(backend.grantCharges("mine", 2)).toBe(0)
        expect(backend.grantCharges("shields", 20)).toBe(20)
    })
})
