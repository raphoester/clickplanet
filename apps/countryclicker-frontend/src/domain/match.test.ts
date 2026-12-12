import {describe, expect, it} from "vitest"
import {
    clickCost,
    leftOut,
    type Match,
    ordinal,
    type Result,
    ranking,
    shieldTapOf,
    showsResult,
    strikes,
    NO_CHARGES,
    withBlast,
    withClaim,
    withDropped,
    withKnockOut,
    withLoot,
    withPlacement,
    withRefill,
    withTake,
    yourCharges,
    nationsOf,
    yourNation,
    youAreOut,
    yourResult,
} from "./match.ts"

function match(): Match {
    return {
        id: "m",
        board: "d100",
        phase: "playing",
        nations: [{index: 0, flag: "fr", capital: 1, tiles: 1, out: false}, {index: 1, flag: "jp", capital: 4, tiles: 1, out: false}],
        seats: [{index: 0, name: "Guest 4821", nation: 0, bot: false, charges: NO_CHARGES, guest: "guest-4821", owner: true}, {index: 1, name: "Bot", nation: 1, bot: true, charges: NO_CHARGES, guest: "", owner: false}],
        seatCount: 2,
        seatsPerNation: 1,
        lengthMs: 600_000,
        bots: "normal", size: "medium", knockOut: "blank",
        stopped: false,
        you: 0,
        owners: Uint8Array.from([1, 0, 0, 2]),
        shields: new Map([[1, 10], [4, 2]]),
        bombRadius: 0.1,
        loot: {bombRange: 5, bombRings: 2, held: {refill: 1, spread: 8, enclose: 3, shield: 15, virus: 1, bomb: 1}, shieldPerTile: 5},
        boxes: new Set([2]),
        infected: new Set(),
        version: 2,
        owner: false,
        kicked: false, enemyCost: 2,
    }
}

describe("withTake", () => {
    it("paints a neutral tile and counts it", () => {
        const after = withTake(match(), {tile: 2, owner: 1, seat: 0, version: 3, shields: 0, cut: []})
        expect([...after.owners]).toEqual([1, 1, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 1])
        expect(after.version).toBe(3)
    })

    it("moves an enemy's tile from its count to the taker's", () => {
        const after = withTake({...match(), shields: new Map([[1, 10]])}, {tile: 4, owner: 1, seat: 0, version: 3, shields: 0, cut: []})
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 0])
    })

    it("strikes a shield and keeps the tile's owner when the take is its own owner", () => {
        const after = withTake(match(), {tile: 4, owner: 2, seat: 0, version: 3, shields: 1, cut: []})
        expect([...after.owners]).toEqual([1, 0, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([1, 1])
        expect(after.shields.get(4)).toBe(1)
    })

    it("only copies layers that change and leaves earlier snapshots intact", () => {
        const before = match()
        const hit = withTake(before, {tile: 4, owner: 2, seat: 0, version: 3, shields: 1, cut: []})
        expect(hit.owners).toBe(before.owners)
        expect(hit.nations).toBe(before.nations)
        expect(hit.infected).toBe(before.infected)
        expect(before.shields.get(4)).toBe(2)

        const taken = withTake(hit, {tile: 2, owner: 1, seat: 0, version: 4, shields: 0, cut: []})
        expect(taken.shields).toBe(hit.shields)
        expect(taken.infected).toBe(hit.infected)
        expect(hit.owners[1]).toBe(0)
        expect(hit.nations[0].tiles).toBe(1)
    })

    it("puts out a nation its last tile left", () => {
        const after = withTake(match(), {tile: 4, owner: 1, seat: 0, version: 3, shields: 0, cut: []})
        expect(after.nations[1].out).toBe(true)
        expect(after.shields.has(4)).toBe(false)
        expect(youAreOut({...after, you: 1})).toBe(true)
        expect(youAreOut(after)).toBe(false)
    })

    it("blanks the land the take cut off, with its shields and its infection, and leaves its boxes", () => {
        const before = {
            ...match(), owners: Uint8Array.from([1, 2, 2, 2]), shields: new Map([[1, 10], [3, 2]]), boxes: new Set([4]),
            infected: new Set([4]), nations: [{...match().nations[0], tiles: 1}, {...match().nations[1], tiles: 3}],
        }

        const after = withTake(before, {tile: 2, owner: 1, seat: 0, version: 3, shields: 0, cut: [3, 4]})

        expect([...after.owners]).toEqual([1, 1, 0, 0])
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 0])
        expect(after.shields.has(3)).toBe(false)
        expect(after.infected.has(4)).toBe(false)
        expect(after.boxes.has(4)).toBe(true)
        expect(after.version).toBe(3)
    })

    it("skips a take it already counts", () => {
        const before = match()
        expect(withTake(before, {tile: 2, owner: 1, seat: 0, version: 2, shields: 0, cut: []})).toBe(before)
    })
})

describe("withBlast", () => {
    it("blanks the tiles it cleared, strikes the shielded ones and spends the seat's bomb", () => {
        const before = {...match(), owners: Uint8Array.from([1, 1, 2, 2]), seats: match().seats.map((seat) => ({...seat, charges: {...NO_CHARGES, spread: 2, bomb: 1}}))}
        before.nations = [{...before.nations[0], tiles: 2}, {...before.nations[1], tiles: 2}]

        const after = withBlast(before, {tile: 3, seat: 0, version: 3, cleared: [2, 3], struck: [{tile: 4, shields: 1}], bombs: 0, cut: []})

        expect([...after.owners]).toEqual([1, 0, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([1, 1])
        expect(after.shields.get(4)).toBe(1)
        expect(yourCharges(after)).toEqual({...NO_CHARGES, spread: 2})
        expect(after.version).toBe(3)
    })

    it("blanks the land the blast cut off, the bomber's own included", () => {
        const before = {...match(), owners: Uint8Array.from([1, 1, 1, 2]), nations: [{...match().nations[0], tiles: 3}, match().nations[1]]}

        const after = withBlast(before, {tile: 2, seat: 0, version: 3, cleared: [2], struck: [], bombs: 0, cut: [3]})

        expect([...after.owners]).toEqual([1, 0, 0, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([1, 1])
    })

    it("puts out a nation whose capital the blast blanked and its land cut off", () => {
        const before = {...match(), owners: Uint8Array.from([1, 2, 2, 2]), nations: [match().nations[0], {...match().nations[1], tiles: 3}]}

        const after = withBlast(before, {tile: 4, seat: 0, version: 3, cleared: [4], struck: [], bombs: 0, cut: [2, 3]})

        expect([...after.owners]).toEqual([1, 0, 0, 0])
        expect(after.nations[1].out).toBe(true)
    })

    it("skips a blast it already counts", () => {
        const before = match()
        expect(withBlast(before, {tile: 1, seat: 0, version: 2, cleared: [1], struck: [], bombs: 0, cut: []})).toBe(before)
    })
})

describe("withKnockOut", () => {
    it("hands the land to the taker and puts the nation out", () => {
        const taken = withTake({...match(), shields: new Map()}, {tile: 4, owner: 1, seat: 0, version: 3, shields: 0, cut: []})
        const before = {...taken, owners: Uint8Array.from([1, 2, 2, 1]), nations: [{...taken.nations[0], tiles: 2}, {...taken.nations[1], tiles: 2, out: false}], infected: new Set([3])}
        const after = withKnockOut(before, {nation: 1, by: 0, seat: 0, tile: 4, version: 4, taken: [2, 3], cleared: [], cut: []})
        expect([...after.owners]).toEqual([1, 1, 1, 1])
        expect(after.nations.map((n) => n.tiles)).toEqual([4, 0])
        expect(after.nations[1].out).toBe(true)
        expect(after.infected.has(3)).toBe(false)
        expect(after.version).toBe(4)
    })

    it("blanks the land and puts the nation out", () => {
        const before = {
            ...match(), owners: Uint8Array.from([1, 2, 2, 1]), shields: new Map([[1, 10]]),
            nations: [{...match().nations[0], tiles: 2}, {...match().nations[1], tiles: 2}],
        }

        const after = withKnockOut(before, {nation: 1, by: 0, seat: 0, tile: 4, version: 4, taken: [], cleared: [2, 3], cut: []})

        expect([...after.owners]).toEqual([1, 0, 0, 1])
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 0])
        expect(after.nations[1].out).toBe(true)
    })

    it("blanks the taker's land the hand-over cut off", () => {
        const before = {...match(), owners: Uint8Array.from([1, 2, 2, 1]), nations: [{...match().nations[0], tiles: 2}, {...match().nations[1], tiles: 2}]}

        const after = withKnockOut(before, {nation: 1, by: 0, seat: 0, tile: 4, version: 4, taken: [2, 3], cleared: [], cut: [3]})

        expect([...after.owners]).toEqual([1, 1, 0, 1])
        expect(after.nations.map((n) => n.tiles)).toEqual([3, 0])
    })

    it("skips a knock-out it already counts", () => {
        const before = match()
        expect(withKnockOut(before, {nation: 1, by: 0, seat: 0, tile: 4, version: 2, taken: [], cleared: [], cut: []})).toBe(before)
    })
})

describe("withClaim", () => {
    it("takes every tile of a spread at its version and gives the seat what it holds", () => {
        const after = withClaim(match(), {
            kind: "spread", seat: 0, tile: 2, version: 3,
            takes: [{tile: 2, owner: 1, seat: 0, version: 3, shields: 0, cut: []}, {tile: 3, owner: 1, seat: 0, version: 3, shields: 0, cut: []}, {tile: 4, owner: 2, seat: 0, version: 3, shields: 1, cut: []}],
            infected: [], ended: false, charges: {...NO_CHARGES, spread: 3}, cut: [],
        })

        expect([...after.owners]).toEqual([1, 1, 1, 2])
        expect(after.nations.map((n) => n.tiles)).toEqual([3, 1])
        expect(after.shields.get(4)).toBe(1)
        expect(yourCharges(after).spread).toBe(3)
    })

    it("marks a virus's tiles while it spreads, and cures them when it ends", () => {
        const spreading = withClaim(match(), {
            kind: "virus", seat: 0, tile: 2, version: 3, takes: [{tile: 2, owner: 1, seat: 0, version: 3, shields: 0, cut: []}],
            infected: [2], ended: false, charges: NO_CHARGES, cut: [],
        })
        expect([...spreading.infected]).toEqual([2])

        const ended = withClaim(spreading, {kind: "virus", seat: 0, tile: 2, version: 4, takes: [], infected: [2], ended: true, charges: NO_CHARGES, cut: []})
        expect(ended.infected.size).toBe(0)
    })

    it("blanks the land a claim cut off", () => {
        const before = {...match(), owners: Uint8Array.from([1, 0, 2, 2]), nations: [match().nations[0], {...match().nations[1], tiles: 2}]}

        const after = withClaim(before, {
            kind: "spread", seat: 0, tile: 2, version: 3, takes: [{tile: 3, owner: 1, seat: 0, version: 3, shields: 0, cut: []}],
            infected: [], ended: false, charges: NO_CHARGES, cut: [4],
        })

        expect([...after.owners]).toEqual([1, 0, 1, 0])
        expect(after.nations.map((n) => n.tiles)).toEqual([2, 0])
    })

    it("cures an infected tile another take changes", () => {
        const infected = {...match(), owners: Uint8Array.from([1, 1, 0, 2]), infected: new Set([2])}
        const after = withTake(infected, {tile: 2, owner: 2, seat: 0, version: 3, shields: 0, cut: []})
        expect(after.infected.has(2)).toBe(false)
    })

    it("skips a claim it already counts", () => {
        const before = match()
        expect(withClaim(before, {kind: "enclose", seat: 0, tile: 2, version: 2, takes: [], infected: [], ended: false, charges: NO_CHARGES, cut: []})).toBe(before)
    })
})

describe("withLoot", () => {
    it("takes the box off the map and gives the seat what it holds", () => {
        const after = withLoot(match(), {tile: 2, seat: 0, kind: "bomb", gained: 1, charges: {...NO_CHARGES, bomb: 1}})
        expect(after.boxes.has(2)).toBe(false)
        expect(yourCharges(after).bomb).toBe(1)
    })
})

describe("withRefill", () => {
    it("sets the seat's charges and changes nothing else", () => {
        const before = {...match(), seats: match().seats.map((seat) => seat.index === 0 ? {...seat, charges: {...NO_CHARGES, refill: 1, bomb: 1}} : seat)}
        const after = withRefill(before, {seat: 0, charges: {...NO_CHARGES, bomb: 1}})
        expect(yourCharges(after)).toEqual({...NO_CHARGES, bomb: 1})
        expect(after.version).toBe(before.version)
        expect(after.owners).toBe(before.owners)
    })
})

describe("withPlacement", () => {
    it("sets the tile's shields and the placer's charges", () => {
        const charges = {...NO_CHARGES, shield: 2}
        const after = withPlacement(match(), {tile: 1, seat: 0, version: 3, shields: 11, charges})
        expect(after.shields.get(1)).toBe(11)
        expect(after.seats[0].charges).toEqual(charges)
        expect(after.version).toBe(3)
    })

    it("changes nothing for a placement the match already counts", () => {
        const before = match()
        expect(withPlacement(before, {tile: 1, seat: 0, version: 2, shields: 11, charges: NO_CHARGES})).toBe(before)
    })
})

describe("shieldTapOf", () => {
    const mine = (): Match => ({...match(), owners: Uint8Array.from([1, 1, 1, 2]), shields: new Map([[1, 10], [3, 4], [4, 2]])})

    it("places a shield on your own tile below the cap", () => {
        expect(shieldTapOf(mine(), 3)).toBe("place")
    })

    it("places nothing on your tile at the cap, nor on your capital above it", () => {
        expect(shieldTapOf({...mine(), shields: new Map([[3, 5]])}, 3)).toBe("full")
        expect(shieldTapOf(mine(), 1)).toBe("full")
    })

    it("opens a box on your land", () => {
        expect(shieldTapOf(mine(), 2)).toBe("open")
    })

    it("clicks a tile that is not yours", () => {
        expect(shieldTapOf(match(), 3)).toBe("click")
        expect(shieldTapOf(match(), 4)).toBe("click")
    })
})

describe("withDropped", () => {
    it("lays the boxes on the map", () => {
        expect([...withDropped(match(), [3]).boxes].sort()).toEqual([2, 3])
    })
})

describe("ranking", () => {
    it("puts the most tiles first, and the first seated among equals", () => {
        const nations = [
            {index: 0, flag: "fr", capital: 1, tiles: 3, out: false},
            {index: 1, flag: "jp", capital: 2, tiles: 5, out: false},
            {index: 2, flag: "br", capital: 3, tiles: 3, out: false},
        ]
        expect(ranking(nations).map((n) => n.flag)).toEqual(["jp", "fr", "br"])
    })
})

describe("yourNation", () => {
    it("is the nation of the caller's seat", () => {
        expect(yourNation(match())?.flag).toBe("fr")
    })

    it("is none for a caller with no seat", () => {
        expect(yourNation({...match(), you: undefined})).toBeUndefined()
    })
})

function result(you?: number): Result {
    return {
        reason: "time",
        winner: 0,
        ranking: [{nation: 0, tiles: 3, flag: "fr"}, {nation: 1, tiles: 1, flag: "jp"}],
        seats: [
            {seat: 1, name: "Bot 1", nation: 1, bot: true, taken: 5, nationRank: 1, matchRank: 1},
            {seat: 0, name: "Guest 4821", nation: 0, bot: false, taken: 2, nationRank: 1, matchRank: 2},
        ],
        you,
    }
}

describe("yourResult", () => {
    it("is your seat's line", () => {
        expect(yourResult(result(0))?.matchRank).toBe(2)
        expect(yourResult(result())).toBeUndefined()
    })
})

describe("showsResult", () => {
    const lobby = {...match(), phase: "countdown" as const}

    it("shows over the ended match and over a rematch lobby you have not joined", () => {
        expect(showsResult(result(0), {...match(), phase: "ended"})).toBe(true)
        expect(showsResult(result(0), {...lobby, you: undefined})).toBe(true)
    })

    it("gives way once you sit in the room's next match", () => {
        expect(showsResult(result(0), lobby)).toBe(false)
    })

    it("never shows a match you had no seat in", () => {
        expect(showsResult(result(), {...lobby, you: undefined})).toBe(false)
        expect(showsResult(undefined, lobby)).toBe(false)
    })
})

describe("leftOut", () => {
    const unseated = {...match(), you: undefined}

    it("is a guest with no seat once the match plays", () => {
        expect(leftOut(unseated, undefined)).toBe(true)
        expect(leftOut({...unseated, phase: "ended"}, undefined)).toBe(true)
    })

    it("is not a guest still picking a flag, nor a seated one", () => {
        expect(leftOut({...unseated, phase: "countdown"}, undefined)).toBe(false)
        expect(leftOut(match(), undefined)).toBe(false)
    })

    it("is not a guest whose result shows while the rematch plays without it", () => {
        expect(leftOut(unseated, result(0))).toBe(false)
    })
})

describe("nationsOf", () => {
    it("lists the nations at their places, each with its players and their takes added up", () => {
        const ended: Result = {
            ...result(),
            ranking: [{nation: 1, tiles: 7, flag: "jp"}, {nation: 0, tiles: 0, flag: "fr"}],
            seats: [
                {seat: 2, name: "Bot 2", nation: 1, bot: true, taken: 9, nationRank: 1, matchRank: 1},
                {seat: 1, name: "Bot 1", nation: 1, bot: true, taken: 5, nationRank: 2, matchRank: 2},
                {seat: 0, name: "Guest 4821", nation: 0, bot: false, taken: 2, nationRank: 1, matchRank: 3},
            ],
        }

        expect(nationsOf(ended).map(({place, flag, tiles, taken, seats}) => ({place, flag, tiles, taken, seats: seats.map((seat) => seat.seat)})))
            .toEqual([
                {place: 1, flag: "jp", tiles: 7, taken: 14, seats: [2, 1]},
                {place: 2, flag: "fr", tiles: 0, taken: 2, seats: [0]},
            ])
    })

    it("lists a nation whose seats took nothing with no players' takes", () => {
        const ended: Result = {...result(), ranking: [...result().ranking, {nation: 2, tiles: 0, flag: "de"}]}

        expect(nationsOf(ended)[2]).toMatchObject({place: 3, taken: 0, seats: []})
    })
})

describe("ordinal", () => {
    it("names a rank", () => {
        expect([1, 2, 3, 4, 11, 12, 13, 21, 22].map(ordinal)).toEqual(["1st", "2nd", "3rd", "4th", "11th", "12th", "13th", "21st", "22nd"])
    })
})

describe("strikes", () => {
    it("strikes a shield on another nation's shielded tile", () => {
        expect(strikes(match(), 4)).toBe(true)
    })

    it("strikes none on your own shielded tile, a bare one or the neutral ground", () => {
        expect(strikes(match(), 1)).toBe(false)
        expect(strikes({...match(), shields: new Map()}, 4)).toBe(false)
        expect(strikes(match(), 2)).toBe(false)
    })
})

describe("clickCost", () => {
    it("is one click on a tile of no flag or your own, and the enemy cost on another nation's", () => {
        expect(clickCost(match(), 2)).toBe(1)
        expect(clickCost(match(), 1)).toBe(1)
        expect(clickCost(match(), 4)).toBe(2)
        expect(clickCost({...match(), you: undefined}, 4)).toBe(1)
    })

    it("is nothing to open a box on your own land, as the server takes nothing for it", () => {
        expect(clickCost({...match(), boxes: new Set([1, 2])}, 1)).toBe(0)
        expect(clickCost({...match(), boxes: new Set([1, 2])}, 2)).toBe(1)
    })
})
