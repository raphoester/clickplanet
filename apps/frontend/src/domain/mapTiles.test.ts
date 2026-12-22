import {describe, expect, it} from "vitest"
import type {MapVersion, Ownerships, Update} from "../backends/backend.ts"
import {MapClock} from "./mapClock.ts"
import {MapTiles, TileChanges, tileRanges} from "./mapTiles.ts"

const START = 1_790_000_000

const at = (seq: number, epoch = START): MapVersion => ({epoch, seq})

// Two ranges: tiles 1 to 4, and 5 to 6.
const tilesOf = () => new MapTiles(6, 4, new MapClock())

const changes = (): TileChanges => ({owners: [], shields: [], infections: [], mines: [], traps: []})

const batch = (start: number, end: number, version: MapVersion, owners: Record<number, string>, shields: Record<number, number> = {}, knockedOut: string[] = [], seats: Record<number, string> = {}): Ownerships => ({
    range: {start, end},
    version,
    bindings: new Map(Object.entries(owners).map(([tile, owner]) => [Number(tile), owner])),
    shields: new Map(Object.entries(shields).map(([tile, count]) => [Number(tile), count])),
    knockedOut,
    infected: new Map(),
    seats: new Map(Object.entries(seats).map(([tile, flag]) => [Number(tile), flag])),
})

const update = (tile: number, newCountry: string | undefined, version: MapVersion, shields = 0): Update =>
    ({tile, newCountry, previousCountry: undefined, clicked: true, shields, version})

const read = (tiles: MapTiles, ownerships: Ownerships) => {
    const taken = changes()
    const current = tiles.read(ownerships, taken)
    return {current, ...taken}
}

const live = (tiles: MapTiles, ...updates: Update[]) => {
    const taken = changes()
    tiles.applyUpdates(updates, taken)
    return taken
}

describe("tileRanges", () => {
    it("cuts the map into inclusive ranges that start at 1 and stop at its last tile", () => {
        expect(tileRanges(6, 4)).toEqual([{start: 1, end: 4}, {start: 5, end: 6}])
        expect(tileRanges(8, 4)).toEqual([{start: 1, end: 4}, {start: 5, end: 8}])
    })
})

describe("a tile takes a value only when its version is newer", () => {
    it("keeps what the stream said over a read that was older", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        live(tiles, update(1, "jp", at(12)))

        const {owners} = read(tiles, batch(1, 4, at(11), {1: "fr", 2: "fr"}))

        expect(owners).toEqual([{tile: 2, country: "fr"}])
        expect(tiles.ownership.ownerOf(1)).toBe("jp")
    })

    it("takes a read newer than what the stream said, and empties what it does not list", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        live(tiles, update(1, "jp", at(11)), update(2, "jp", at(11)))

        read(tiles, batch(1, 4, at(13), {1: "fr"}))

        expect(tiles.ownership.ownerOf(1)).toBe("fr")
        expect(tiles.ownership.ownerOf(2)).toBeUndefined()
    })

    it("drops a stream update older than the read already taken", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(14), {1: "fr"}))

        expect(live(tiles, update(1, "jp", at(13))).owners).toEqual([])
        expect(tiles.ownership.ownerOf(1)).toBe("fr")
    })

    it("lets a later update win over a bomb's clear that waited for its impact", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr"}))
        live(tiles, update(1, "jp", at(12)))

        const landed = changes()
        tiles.applyBlast([1, 2], [], at(11), landed)

        expect(landed.owners).toEqual([{tile: 2, country: undefined}])
        expect(tiles.ownership.ownerOf(1)).toBe("jp")
    })

    it("gives an enclosure's tiles to its flag and keeps what each struck tile kept, a later update winning", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr", 3: "de"}, {3: 3}))
        live(tiles, update(1, "it", at(12)))

        const enclosed = changes()
        tiles.applyEnclosure("jp", [1, 2], [{tile: 3, shields: 2}], at(11), enclosed)

        expect(enclosed.owners).toEqual([{tile: 2, country: "jp"}])
        expect(tiles.ownership.ownerOf(1)).toBe("it")
        expect(tiles.ownership.ownerOf(3)).toBe("de")
        expect(tiles.shields.shieldsOf(3)).toBe(2)
    })

    it("sets the shields a struck tile kept, however many times the strike is heard", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {3: "fr"}, {3: 3}))

        tiles.applyBlast([], [{tile: 3, shields: 2}], at(11), changes())
        tiles.applyBlast([], [{tile: 3, shields: 2}], at(11), changes())

        expect(tiles.shields.shieldsOf(3)).toBe(2)
    })

    it("knows a tile once anything brought it a value", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        live(tiles, update(5, "jp", at(11)))

        expect(tiles.known(5)).toBe(true)
        expect(tiles.known(6)).toBe(false)
    })
})

describe("what a read misses", () => {
    it("asks again for a range read before the stream's opening, or never read", () => {
        const tiles = tilesOf()
        read(tiles, batch(1, 4, at(9), {}))
        tiles.opened(at(10))

        expect(tiles.stale(tiles.ranges)).toEqual([{start: 1, end: 4}, {start: 5, end: 6}])

        expect(read(tiles, batch(1, 4, at(10), {})).current).toBe(true)
        expect(read(tiles, batch(5, 6, at(11), {})).current).toBe(true)
        expect(tiles.stale(tiles.ranges)).toEqual([])
        expect(tiles.settled()).toBe(true)
    })

    it("asks for every range again when the stream opens again past them, and for none when nothing moved", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {}))
        read(tiles, batch(5, 6, at(12), {}))

        tiles.opened(at(12))

        expect(tiles.stale(tiles.ranges)).toEqual([{start: 1, end: 4}])
        expect(tiles.currentAt(4)).toBe(false)
        expect(tiles.currentAt(5)).toBe(true)
        read(tiles, batch(1, 4, at(12), {4: "fr"}))
        expect(tiles.currentAt(4)).toBe(true)
    })

    it("reads nothing when the stream opens again with no write since the last thing it told", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {}))
        read(tiles, batch(5, 6, at(11), {}))
        live(tiles, update(2, "jp", at(14)))

        tiles.opened(at(14))
        expect(tiles.stale(tiles.ranges)).toEqual([])

        tiles.opened(at(15))
        expect(tiles.stale(tiles.ranges)).toHaveLength(2)
    })

    it("counts the share of the ranges read at least once", () => {
        const tiles = tilesOf()

        expect(tiles.readShare()).toBe(0)
        read(tiles, batch(5, 6, at(3), {}))
        expect(tiles.readShare()).toBe(0.5)
    })
})

describe("a server that started again", () => {
    it("forgets every version: a read of the new start replaces what the old one said, and the tiles stay drawn until then", () => {
        const tiles = tilesOf()
        tiles.opened(at(500))
        read(tiles, batch(1, 4, at(500), {1: "fr"}))

        expect(tiles.opened(at(3, START + 60))).toEqual({restarted: true})
        expect(tiles.ownership.ownerOf(1)).toBe("fr")
        expect(tiles.known(1)).toBe(false)
        expect(tiles.stale(tiles.ranges)).toHaveLength(2)

        read(tiles, batch(1, 4, at(3, START + 60), {1: "jp"}))
        expect(tiles.ownership.ownerOf(1)).toBe("jp")
    })

    it("takes no read nor update of another start", () => {
        const tiles = tilesOf()
        tiles.opened(at(10, START + 60))

        expect(read(tiles, batch(1, 4, at(900), {1: "fr"}))).toEqual({current: false, owners: [], shields: [], infections: [], mines: [], traps: []})
        expect(live(tiles, update(2, "fr", at(901))).owners).toEqual([])
    })

})

describe("a knock-out", () => {
    it("clears every tile the knock-out names and keeps the flag out", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr", 3: "de"}, {2: 3}))
        read(tiles, batch(5, 6, at(10), {}, {}))

        const knocked = changes()
        tiles.applyKnockOut("fr", [2], at(12), knocked)

        expect(knocked.owners).toEqual([{tile: 2, country: undefined}])
        expect(tiles.ownership.ownerOf(2)).toBeUndefined()
        expect(tiles.shields.shieldsOf(2)).toBe(0)
        expect(tiles.ownership.ownerOf(1)).toBe("fr")
        expect([...tiles.knockedOut]).toEqual(["fr"])
    })

    it("leaves a tile a later change already wrote", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {2: "fr"}, {}))
        live(tiles, update(2, "de", at(13)))

        tiles.applyKnockOut("fr", [2], at(12), changes())

        expect(tiles.ownership.ownerOf(2)).toBe("de")
    })

    it("adds the flags a read of the same start names, and forgets them with a new start", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        tiles.applyKnockOut("fr", [], at(12), changes())
        read(tiles, batch(1, 4, at(11), {}, {}, ["de"]))
        expect([...tiles.knockedOut].sort()).toEqual(["de", "fr"])

        tiles.opened(at(0, START + 60))
        read(tiles, batch(1, 4, at(0, START + 60), {}, {}, ["it"]))
        expect([...tiles.knockedOut]).toEqual(["it"])
    })
})

describe("the seats", () => {
    it("are the map's, a new map when a read brings one, forgotten with a new start", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {}, {}, [], {3: "gb-eng"}))
        const seated = tiles.seats
        expect([...seated]).toEqual([[3, "gb-eng"]])

        read(tiles, batch(5, 6, at(11), {}, {}, [], {3: "gb-eng"}))
        expect(tiles.seats).toBe(seated)

        tiles.opened(at(0, START + 60))
        read(tiles, batch(1, 4, at(0, START + 60), {}, {}, []))
        expect(tiles.seats.size).toBe(0)
    })
})

describe("a cut-off", () => {
    it("clears every tile the cut-off names and keeps no flag out", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr", 3: "de"}, {2: 3}))

        const cut = changes()
        tiles.applyCutOff([2], at(12), cut)

        expect(cut.owners).toEqual([{tile: 2, country: undefined}])
        expect(tiles.ownership.ownerOf(2)).toBeUndefined()
        expect(tiles.shields.shieldsOf(2)).toBe(0)
        expect(tiles.ownership.ownerOf(1)).toBe("fr")
        expect([...tiles.knockedOut]).toEqual([])
    })

    it("leaves a tile a later change already wrote", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {2: "fr"}, {}))
        live(tiles, update(2, "de", at(13)))

        tiles.applyCutOff([2], at(12), changes())

        expect(tiles.ownership.ownerOf(2)).toBe("de")
    })
})

describe("a fortify adds a shield to each tile of the landmass its flag holds", () => {
    const landmass = [1, 2, 5]

    it("raises at once the tiles read at the stream's opening or after, up to the most", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr"}, {2: 3}))
        read(tiles, batch(5, 6, at(10), {5: "fr"}))

        const raised = tiles.applyFortification(landmass, "fr", 3, at(11))

        expect(raised).toEqual([{tile: 1, shields: 1, was: 0}, {tile: 5, shields: 1, was: 0}])
        expect(tiles.shields.shieldsOf(2)).toBe(3)
    })

    it("raises a tile once, and not a tile whose read already holds it", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr"}))
        read(tiles, batch(5, 6, at(12), {5: "fr"}, {5: 1}))

        tiles.applyFortification(landmass, "fr", 3, at(11))
        tiles.applyFortification(landmass, "fr", 3, at(11))

        expect([1, 2, 5].map((tile) => tiles.shields.shieldsOf(tile))).toEqual([1, 1, 1])
    })

    it("waits for the read of a range older than the stream, then raises what that read does not hold", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr"}))
        read(tiles, batch(5, 6, at(8), {5: "de"}))

        expect(tiles.applyFortification(landmass, "fr", 3, at(12))).toHaveLength(2)
        expect(tiles.shields.shieldsOf(5)).toBe(0)

        const reread = read(tiles, batch(5, 6, at(11), {5: "fr"}))

        expect(reread.current).toBe(true)
        expect(reread.shields).toEqual([{tile: 5, shields: 1, was: 0}])
    })

    it("does not raise a waiting tile twice when its read came after the fortify", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr"}))
        tiles.applyFortification(landmass, "fr", 3, at(12))

        read(tiles, batch(5, 6, at(13), {5: "fr"}, {5: 1}))

        expect(tiles.shields.shieldsOf(5)).toBe(1)
    })
})

describe("a virus", () => {
    const spread = (version: MapVersion, taken: number[], ended = false, struck: {tile: number, shields: number}[] = []) =>
        ({virus: "v-1", countryId: "fr", victimCountryId: "de", taken, struck, ended, version})

    const opened = () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "de", 2: "de", 3: "de"}, {3: 2}))
        return tiles
    }

    it("gives the tiles it took to its flag and infects them, and strikes the shields it met", () => {
        const tiles = opened()

        const infected = changes()
        tiles.applyInfection(spread(at(11), [1, 2], false, [{tile: 3, shields: 1}]), infected)

        expect(infected.owners).toEqual([{tile: 1, country: "fr"}, {tile: 2, country: "fr"}])
        expect(infected.infections).toEqual([{tile: 1, virus: "v-1"}, {tile: 2, virus: "v-1"}])
        expect(tiles.shields.shieldsOf(3)).toBe(1)
        expect(tiles.infections.count()).toBe(2)
    })

    it("cures a tile at any change of its owner, and at no change of its shields", () => {
        const tiles = opened()
        tiles.applyInfection(spread(at(11), [1, 2]), changes())

        const cured = live(tiles,
            {...update(1, "de", at(12)), previousCountry: "fr"},
            {...update(2, "fr", at(13), 1), previousCountry: "fr", clicked: false})

        expect(cured.infections).toEqual([{tile: 1, virus: undefined}])
        expect(tiles.infections.virusOf(2)).toBe("v-1")
    })

    it("cures every tile it infects once it ended, and a read from before the end infects none again", () => {
        const tiles = opened()
        tiles.applyInfection(spread(at(11), [1]), changes())

        const ended = changes()
        tiles.applyInfection(spread(at(12), [2], true), ended)
        expect(tiles.infections.count()).toBe(0)
        expect(ended.owners).toEqual([{tile: 2, country: "fr"}])

        read(tiles, {...batch(1, 4, at(11), {1: "fr", 2: "de", 3: "de"}), infected: new Map([[1, "v-1"]])})
        expect(tiles.infections.count()).toBe(0)
    })

    it("reads the tiles a live virus infects with the map", () => {
        const tiles = tilesOf()
        tiles.opened(at(10))

        const taken = read(tiles, {...batch(1, 4, at(10), {1: "fr", 2: "fr"}), infected: new Map([[2, "v-1"]])})

        expect(taken.infections).toEqual([{tile: 2, virus: "v-1"}])
    })
})

describe("the flag's mines", () => {
    const opened = () => {
        const tiles = tilesOf()
        tiles.opened(at(10))
        read(tiles, batch(1, 4, at(10), {1: "fr", 2: "fr", 3: "fr", 4: "de"}))
        return tiles
    }

    const mines = (tiles: MapTiles) => tiles.mines.tiles().sort()

    it("reads the flag's mines, and a read replaces the ones known before it", () => {
        const tiles = opened()

        const first = changes()
        tiles.readMines({countryId: "fr", tiles: [1, 2], version: at(10)}, first)
        expect(first.mines).toEqual([{tile: 1, marked: true}, {tile: 2, marked: true}])

        const second = changes()
        tiles.readMines({countryId: "fr", tiles: [2, 3], version: at(11)}, second)
        expect(second.mines).toEqual([{tile: 1, marked: false}, {tile: 3, marked: true}])
        expect(mines(tiles)).toEqual([2, 3])
    })

    it("keeps a mine laid only while its tile has not changed since", () => {
        const tiles = opened()
        live(tiles, {...update(2, "fr", at(12), 1), previousCountry: "fr"})

        tiles.applyMineLaid({countryId: "fr", tile: 1, version: at(11)}, changes())
        tiles.applyMineLaid({countryId: "fr", tile: 2, version: at(11)}, changes())

        expect(mines(tiles)).toEqual([1])
    })

    it("takes a mine off at any change of its tile's owner after it, and at no change of its shields", () => {
        const tiles = opened()
        tiles.readMines({countryId: "fr", tiles: [1, 2, 3], version: at(10)}, changes())

        const taken = live(tiles,
            {...update(1, "de", at(11)), previousCountry: "fr"},
            {...update(2, "fr", at(12), 3), previousCountry: "fr", clicked: false})
        expect(taken.mines).toEqual([{tile: 1, marked: false}])

        const bombed = changes()
        tiles.applyBlast([], [{tile: 3, shields: 0}], at(13), bombed)
        expect(bombed.mines).toEqual([{tile: 3, marked: false}])
        expect(mines(tiles)).toEqual([2])
    })

    it("gives each blast's tiles to its flag, the last blast's when two took one, and takes every mine off", () => {
        const tiles = opened()
        tiles.readMines({countryId: "fr", tiles: [1, 3], version: at(10)}, changes())
        live(tiles, {...update(1, "de", at(11)), previousCountry: "fr"})

        const exploded = changes()
        tiles.applyExplosion({blasts: [
            {tile: 1, countryId: "fr", taken: [1, 2, 4], struck: []},
            {tile: 3, countryId: "fr", taken: [], struck: []},
            {tile: 4, countryId: "de", taken: [4], struck: []},
        ], version: at(12)}, exploded)

        expect(tiles.ownership.ownerOf(1)).toBe("fr")
        expect(tiles.ownership.ownerOf(4)).toBe("de")
        expect(mines(tiles)).toEqual([])
    })

    it("leaves a tile a blast struck with its flag and the shields the last blast left it", () => {
        const tiles = opened()
        live(tiles, update(5, "de", at(10), 3), update(6, "de", at(11), 1))

        const exploded = changes()
        tiles.applyExplosion({blasts: [
            {tile: 1, countryId: "fr", taken: [1], struck: [{tile: 5, shields: 2}, {tile: 6, shields: 0}]},
            {tile: 7, countryId: "fr", taken: [6], struck: [{tile: 5, shields: 1}]},
        ], version: at(12)}, exploded)

        expect(tiles.ownership.ownerOf(5)).toBe("de")
        expect(tiles.shields.shieldsOf(5)).toBe(1)
        expect(tiles.ownership.ownerOf(6)).toBe("fr")
        expect(tiles.shields.shieldsOf(6)).toBe(0)
        expect(exploded.shields).toContainEqual({tile: 5, shields: 1, was: 3})
    })

    it("forgets the mines of a map of another epoch", () => {
        const tiles = opened()
        tiles.readMines({countryId: "fr", tiles: [1], version: at(10)}, changes())

        tiles.opened(at(0, START + 1))
        const restarted = changes()
        tiles.applyMineLaid({countryId: "fr", tile: 2, version: at(0, START + 1)}, restarted)

        expect(restarted.mines).toEqual([{tile: 1, marked: false}, {tile: 2, marked: true}])
    })

    const traps = (tiles: MapTiles) => tiles.traps.tiles().sort()

    it("reads the flag's traps beside its mines, and a read of either leaves the other", () => {
        const tiles = opened()
        tiles.readMines({countryId: "fr", tiles: [1], version: at(10)}, changes())

        const read = changes()
        tiles.readTraps({countryId: "fr", tiles: [2, 3], version: at(10)}, read)
        tiles.readTraps({countryId: "fr", tiles: [3], version: at(11)}, read)

        expect(read.traps).toEqual([{tile: 2, marked: true}, {tile: 3, marked: true}, {tile: 2, marked: false}])
        expect(read.mines).toEqual([])
        expect(traps(tiles)).toEqual([3])
        expect(mines(tiles)).toEqual([1])
    })

    it("keeps a trap laid only while its tile has not changed since, and takes it off at a take or a bomb", () => {
        const tiles = opened()
        live(tiles, {...update(2, "fr", at(12), 1), previousCountry: "fr"})
        tiles.applyTrapLaid({countryId: "fr", tile: 1, version: at(11)}, changes())
        tiles.applyTrapLaid({countryId: "fr", tile: 2, version: at(11)}, changes())
        tiles.applyTrapLaid({countryId: "fr", tile: 3, version: at(12)}, changes())
        expect(traps(tiles)).toEqual([1, 3])

        const taken = live(tiles, {...update(1, "de", at(13)), previousCountry: "fr"})
        expect(taken.traps).toEqual([{tile: 1, marked: false}])

        const bombed = changes()
        tiles.applyBlast([], [{tile: 3, shields: 0}], at(14), bombed)
        expect(bombed.traps).toEqual([{tile: 3, marked: false}])
        expect(traps(tiles)).toEqual([])
    })

    it("disarms a Void defence without losing the flag, including over late reads and re-arming", () => {
        const tiles = opened()
        live(tiles, update(1, "fr", at(10)))
        tiles.applyMineLaid({countryId: "fr", tile: 1, version: at(11)}, changes())
        tiles.applyTrapLaid({countryId: "fr", tile: 2, version: at(11)}, changes())
        const sprung = changes()
        tiles.disarm([1, 2, 3], at(12), sprung)
        expect(sprung.mines).toEqual([{tile: 1, marked: false}])
        expect(sprung.traps).toEqual([{tile: 2, marked: false}])
        expect(tiles.ownership.ownerOf(1)).toBe("fr")
        tiles.readMines({countryId: "fr", tiles: [1, 3], version: at(11)}, changes())
        tiles.readTraps({countryId: "fr", tiles: [2], version: at(11)}, changes())
        expect(mines(tiles)).toEqual([])
        expect(traps(tiles)).toEqual([])
        tiles.applyTrapLaid({countryId: "fr", tile: 2, version: at(13)}, changes())
        tiles.disarm([2], at(12), changes())
        expect(traps(tiles)).toEqual([2])
    })

    it("forgets the mines and the traps when the page plays for another flag", () => {
        const tiles = opened()
        tiles.readMines({countryId: "fr", tiles: [1], version: at(10)}, changes())
        tiles.readTraps({countryId: "fr", tiles: [2], version: at(10)}, changes())

        const forgotten = changes()
        tiles.forgetMarks(forgotten)

        expect(forgotten.mines).toEqual([{tile: 1, marked: false}])
        expect(forgotten.traps).toEqual([{tile: 2, marked: false}])
    })
})
