import {describe, expect, it} from "vitest"
import {type Match, NO_CHARGES} from "./match.ts"
import {hasSeat, nationPicks, players, roomLink, roomOf, withoutRoom, yourFlag} from "./rooms.ts"

function lobby(you?: number): Match {
    return {
        id: "m",
        board: "d100",
        phase: "countdown",
        nations: [{index: 0, flag: "fr", capital: 1, tiles: 0, out: false}, {index: 1, flag: "jp", capital: 4, tiles: 0, out: false}],
        seats: [
            {index: 0, name: "Guest 1", nation: 0, bot: false, charges: NO_CHARGES, guest: "guest-1", owner: true},
            {index: 1, name: "Guest 2", nation: 0, bot: false, charges: NO_CHARGES, guest: "guest-2", owner: false},
            {index: 2, name: "Guest 3", nation: 1, bot: false, charges: NO_CHARGES, guest: "guest-3", owner: false},
        ],
        seatCount: 4,
        seatsPerNation: 2,
        lengthMs: 600_000,
        bots: "normal", size: "medium", knockOut: "blank",
        stopped: false,
        you,
        owners: new Uint8Array(4),
        shields: new Map(),
        bombRadius: 0,
        loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES, shieldPerTile: 5},
        boxes: new Set(),
        infected: new Set(),
        version: 0,
        owner: false,
        kicked: false, enemyCost: 2,
    }
}

describe("hasSeat", () => {
    it("is false for a full nation and for a new flag once every nation is taken", () => {
        expect(hasSeat(lobby(), "fr")).toBe(false)
        expect(hasSeat(lobby(), "jp")).toBe(true)
        expect(hasSeat(lobby(), "br")).toBe(false)
    })

    it("leaves your own seat out", () => {
        expect(hasSeat(lobby(0), "fr")).toBe(true)
        expect(hasSeat(lobby(2), "br")).toBe(true)
    })
})

describe("yourFlag", () => {
    it("is your nation's flag, or none without a seat", () => {
        expect(yourFlag(lobby(2))).toBe("jp")
        expect(yourFlag(lobby())).toBeUndefined()
    })
})

describe("the room link", () => {
    it("carries the room and keeps the page's other params out", () => {
        const link = roomLink(new URL("https://countryclicker.com/?f=fr&s=t"), "abc")
        expect(link).toBe("https://countryclicker.com/?r=abc")
        expect(roomOf(new URL(link))).toBe("abc")
        expect(roomOf(new URL("https://countryclicker.com/?r="))).toBeUndefined()
    })

    it("is dropped from the address once read", () => {
        expect(withoutRoom(new URL("https://countryclicker.com/?f=fr&r=abc"))).toBe("/?f=fr")
    })
})

describe("players", () => {
    it("lists the seats by nation, in the order the nations were seated", () => {
        const match = lobby()
        const late = {...match.seats[0], index: 3, name: "Guest 4"}

        expect(players({...match, seats: [match.seats[2], late, ...match.seats.slice(0, 2)]}).map((seat) => seat.name))
            .toEqual(["Guest 1", "Guest 2", "Guest 4", "Guest 3"])
    })
})

describe("nationPicks", () => {
    it("lists the nations in play with their seats taken, a full one closed", () => {
        expect(nationPicks(lobby())).toEqual([{flag: "fr", seated: 2, open: false}, {flag: "jp", seated: 1, open: true}])
    })

    it("leaves out a nation nobody sits in", () => {
        const match = lobby()
        const nations = [...match.nations, {index: 2, flag: "br", capital: 9, tiles: 0, out: false}]

        expect(nationPicks({...match, nations}).map((pick) => pick.flag)).toEqual(["fr", "jp"])
    })
})
