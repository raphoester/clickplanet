import {describe, expect, it} from "vitest"
import {LandmassLeaders} from "./landmassLeaders.ts"

// Six tiles: the sea, then three on landmass 1 and two on landmass 2.
const ASSIGNMENT = Uint16Array.from([0, 1, 1, 1, 2, 2])

describe("LandmassLeaders", () => {
    it("leads each landmass with the flag that holds the most of its tiles", () => {
        const leaders = new LandmassLeaders(ASSIGNMENT, 3)

        leaders.count(Uint8Array.from([0, 1, 2, 2, 1, 0]), ["fr", "de"])

        expect(leaders.leaderOf(1)).toEqual({holder: "de", held: 2})
        expect(leaders.leaderOf(2)).toEqual({holder: "fr", held: 1})
    })

    it("gives a tie to the first code, as ClickPlanet's holdings do", () => {
        const leaders = new LandmassLeaders(ASSIGNMENT, 3)

        leaders.count(Uint8Array.from([0, 0, 0, 0, 1, 2]), ["fr", "de"])

        expect(leaders.leaderOf(2)).toEqual({holder: "de", held: 1})
    })

    it("leaves a landmass nobody holds without a leader, and counts no tile of the sea", () => {
        const leaders = new LandmassLeaders(ASSIGNMENT, 3)

        leaders.count(Uint8Array.from([1, 0, 0, 0, 2, 2]), ["fr", "de"])

        expect(leaders.leaderOf(1)).toBeUndefined()
        expect(leaders.leaderOf(2)).toEqual({holder: "de", held: 2})
    })

    it("names only the landmasses whose leader moved", () => {
        const leaders = new LandmassLeaders(ASSIGNMENT, 3)

        expect(leaders.count(Uint8Array.from([0, 1, 1, 0, 2, 0]), ["fr", "de"])).toEqual([1, 2])
        expect(leaders.count(Uint8Array.from([0, 1, 1, 0, 2, 0]), ["fr", "de"])).toEqual([])
        expect(leaders.count(Uint8Array.from([0, 1, 1, 1, 2, 0]), ["fr", "de"])).toEqual([1])
        expect(leaders.count(Uint8Array.from([0, 1, 1, 1, 2, 0]), ["es", "de"])).toEqual([1])
    })
})
