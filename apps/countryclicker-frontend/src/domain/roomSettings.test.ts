import {describe, expect, it} from "vitest"
import {NO_CHARGES, type Match} from "./match.ts"
import {changedSetting, perNationOf, refusalWords, sameSettings, seatCountsOf, type Offer, type Settings, withSeatCount, minutesOf} from "./roomSettings.ts"

const offer: Offer = {
    lengthsMs: [180_000, 600_000],
    plans: [
        {seatCount: 4, seatsPerNation: 1}, {seatCount: 4, seatsPerNation: 2},
        {seatCount: 12, seatsPerNation: 4}, {seatCount: 12, seatsPerNation: 3}, {seatCount: 12, seatsPerNation: 2},
    ],
    difficulties: ["easy", "normal", "hard"], sizes: ["tiny", "small", "medium", "big", "huge"], knockOuts: ["blank", "taker"],
}

const settings: Settings = {lengthMs: 600_000, seatCount: 12, seatsPerNation: 3, bots: "normal", size: "medium", knockOut: "blank"}

describe("room settings", () => {
    it("lists each seat count once, smallest first", () => {
        expect(seatCountsOf(offer)).toEqual([4, 12])
    })

    it("lists the seats a nation the offer pairs with a seat count", () => {
        expect(perNationOf(offer, 12)).toEqual([2, 3, 4])
    })

    it("keeps the seats a nation the new seat count allows", () => {
        expect(withSeatCount(offer, {...settings, seatCount: 4, seatsPerNation: 2}, 12).seatsPerNation).toBe(2)
    })

    it("takes the nearest seats a nation when the new count has not the old one", () => {
        expect(withSeatCount(offer, settings, 4)).toEqual({...settings, seatCount: 4, seatsPerNation: 2})
        expect(withSeatCount(offer, {...settings, seatCount: 4, seatsPerNation: 1}, 12).seatsPerNation).toBe(2)
    })

    it("takes the smaller of two seats a nation as near", () => {
        const pairs: Offer = {...offer, plans: [{seatCount: 8, seatsPerNation: 2}, {seatCount: 8, seatsPerNation: 4}]}
        expect(withSeatCount(pairs, settings, 8).seatsPerNation).toBe(2)
    })

    it("goes back to the seats a nation the owner asked for once a count holds them", () => {
        const small = withSeatCount(offer, settings, 4, 3)
        expect(small.seatsPerNation).toBe(2)
        expect(withSeatCount(offer, small, 12, 3).seatsPerNation).toBe(3)
    })

    it("has a seats a nation for every seat count the server offers", () => {
        const served: Offer = {...offer, plans: [...offer.plans, {seatCount: 16, seatsPerNation: 4}]}
        expect(perNationOf(served, 16)).toEqual([4])
        expect(withSeatCount(served, {...settings, seatsPerNation: 2}, 16, 2)).toEqual({...settings, seatCount: 16, seatsPerNation: 4})
    })

    it("tells two settings apart, and names the one a pick changed", () => {
        expect(sameSettings(settings, {...settings})).toBe(true)
        expect(sameSettings(settings, {...settings, knockOut: "taker"})).toBe(false)
        expect(changedSetting(settings, {...settings, seatCount: 4, seatsPerNation: 2})).toBe("seatCount")
        expect(changedSetting(settings, {...settings, bots: "hard"})).toBe("bots")
        expect(changedSetting(settings, settings)).toBeUndefined()
    })

    it("says why the room refused a pick, from the seats it shows", () => {
        const seat = {index: 0, name: "A", nation: 0, bot: false, charges: NO_CHARGES, guest: "a", owner: true}
        const nation = {index: 0, flag: "fr", capital: 1, tiles: 0, out: false}
        const match: Match = {
            id: "m", board: "d100", phase: "countdown",
            nations: [nation, {...nation, index: 1, flag: "de"}, {...nation, index: 2, flag: "it"}],
            seats: [seat, {...seat, index: 1, guest: "b", owner: false}, {...seat, index: 2, nation: 1, guest: "c", owner: false}, {...seat, index: 3, nation: 2, guest: "d", owner: false}],
            ...settings, stopped: true, owners: new Uint8Array(), shields: new Map(), bombRadius: 0,
            loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES, shieldPerTile: 5}, boxes: new Set(), infected: new Set(), version: 0,
            owner: true, kicked: false, enemyCost: 2,
        }

        expect(refusalWords(match, {...settings, seatCount: 4, seatsPerNation: 2}, "refused")).toBe("3 nations are seated, not 2")
        expect(refusalWords(match, {...settings, seatCount: 4, seatsPerNation: 1}, "refused")).toBe("A nation has 2 players seated")
        expect(refusalWords(match, {...settings, size: "tiny"}, "refused")).toBe("A nation has no place on that map")
        expect(refusalWords(match, {...settings, bots: "hard"}, "refused")).toBe("The room did not take it")
        expect(refusalWords(match, settings, "limited")).toBe("Too many changes. Wait a moment")
        expect(refusalWords(match, settings, "lost")).toBe("No answer. Check your network")
    })

    it("names a length in minutes", () => {
        expect(minutesOf(180_000)).toBe("3 min")
    })
})
