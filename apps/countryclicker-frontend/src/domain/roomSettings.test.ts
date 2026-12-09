import {describe, expect, it} from "vitest"
import {perNationOf, seatCountsOf, type Offer, type Settings, withSeatCount, minutesOf} from "./roomSettings.ts"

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

    it("falls to the nearest seats a nation below when the new count has not the old one", () => {
        expect(withSeatCount(offer, settings, 4)).toEqual({...settings, seatCount: 4, seatsPerNation: 2})
    })

    it("names a length in minutes", () => {
        expect(minutesOf(180_000)).toBe("3 min")
    })
})
