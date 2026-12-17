import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {Clash, ClashPlayer, EndedClash} from "../../backends/clashes.ts"
import {closeBattle, endShown, flashKey, listedClashes, myClash, openClashes, rulesFlashKey, useClashes} from "./clashesStore.ts"

const ME = "acc-me"

function seat(accountId: string, country: string, ready = false): ClashPlayer {
    return {accountId, country, bet: {epicentre: 0, count: 0}, ready, short: false, stake: []}
}

function clash(id: string, version: number, players: ClashPlayer[], extra: Partial<Clash> = {}): Clash {
    return {
        id, version, organiser: players[0]?.accountId ?? "acc-org", board: "earth-2", province: 173, centre: 40,
        teamSize: 2, game: "plane", phase: "open", players, openedAt: 1_000, kicked: [], ...extra,
    }
}

describe("the clashes store", () => {
    beforeEach(() => {
        useClashes.setState(useClashes.getInitialState(), true)
        useClashes.getState().setMe(ME)
    })
    afterEach(() => {
        vi.useRealTimers()
    })

    it("holds the facts told before the list until the list is read, then plays the newer ones", () => {
        const {take, list} = useClashes.getState()
        take({kind: "joined", clashId: "l1", version: 2, accountId: "acc-old", country: "fr"})
        take({kind: "joined", clashId: "l1", version: 4, accountId: "acc-new", country: "de"})

        list([clash("l1", 3, [seat("acc-org", "fr"), seat("acc-old", "fr")])])

        expect(useClashes.getState().clashes.l1.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-old", "acc-new"])
        expect(useClashes.getState().clashes.l1.version).toBe(4)
    })

    it("takes the organiser's new game and team size and flashes them, once", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 3, [seat("acc-org", "fr", true), seat("acc-de", "de", true)])])

        take({kind: "changed", clashId: "l1", version: 4, game: "loop", teamSize: 3, wasGame: "plane", wasTeamSize: 2})
        take({kind: "readyCleared", clashId: "l1", version: 4})

        const {clashes, flashes} = useClashes.getState()
        expect(clashes.l1).toMatchObject({game: "loop", teamSize: 3, version: 4})
        expect(clashes.l1.players.every((p) => !p.ready)).toBe(true)
        expect(flashes[rulesFlashKey("l1")]).toBeDefined()

        useClashes.setState({flashes: {}})
        list([clash("l1", 4, [seat("acc-org", "fr"), seat("acc-de", "de")], {game: "loop", teamSize: 3})])
        take({kind: "changed", clashId: "l1", version: 4, game: "loop", teamSize: 3, wasGame: "plane", wasTeamSize: 2})
        expect(useClashes.getState().flashes[rulesFlashKey("l1")]).toBeUndefined()
    })

    it("keeps the level a player sat with, for its slot's badge", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 3, [seat("acc-org", "fr")])])
        take({kind: "joined", clashId: "l1", version: 4, accountId: "acc-new", country: "de", level: 14})

        expect(useClashes.getState().clashes.l1.players.find((p) => p.accountId === "acc-new")?.level).toBe(14)
    })

    it("drops an older fact, and changes nothing with a fact of the version it read", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 5, [seat("acc-org", "fr"), seat("acc-late", "de")])])

        take({kind: "joined", clashId: "l1", version: 5, accountId: "acc-late", country: "de"})
        take({kind: "joined", clashId: "l1", version: 3, accountId: "acc-older", country: "de"})

        expect(useClashes.getState().clashes.l1.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-late"])
        expect(useClashes.getState().rereads).toBe(0)
    })

    it("reads the clashes again after a gap in a clash's versions and after the stream reopened", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 2, [seat("acc-org", "fr")])])

        take({kind: "readyMarked", clashId: "l1", version: 5, accountId: "acc-org"})
        expect(useClashes.getState().rereads).toBe(1)
        expect(useClashes.getState().clashes.l1.players[0].ready).toBe(true)

        take({kind: "live"})
        expect(useClashes.getState().rereads).toBe(2)
    })

    it("seats the caller on its own join and lets it go on its own leave", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 1, [seat("acc-org", "fr")])])

        take({kind: "joined", clashId: "l1", version: 2, accountId: ME, country: "de"})
        expect(myClash(useClashes.getState())?.id).toBe("l1")

        take({kind: "left", clashId: "l1", version: 3, accountId: ME, reason: "chose"})
        expect(useClashes.getState().mine).toBeUndefined()
        expect(useClashes.getState().clashes.l1.players.map((p) => p.accountId)).toEqual(["acc-org"])
    })

    it("flashes a changed bet and clears every ready mark of the same change", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 4, [seat("acc-org", "fr", true), seat("acc-b", "de", true)])])

        take({kind: "betChanged", clashId: "l1", version: 5, accountId: "acc-b", bet: {epicentre: 77, count: 12}, stake: [77, 78], short: true})
        take({kind: "readyCleared", clashId: "l1", version: 5})

        const state = useClashes.getState()
        expect(state.clashes.l1.players.map((p) => p.ready)).toEqual([false, false])
        expect(state.clashes.l1.players[1].bet).toEqual({epicentre: 77, count: 12})
        expect(state.clashes.l1.players[1].stake).toEqual([77, 78])
        expect(state.clashes.l1.players[1].short).toBe(true)
        expect(state.flashes[flashKey("l1", "acc-b")]).toBeGreaterThan(0)
    })

    it("keeps other players ready through a fixed buy-in join, failed lock and recovery", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 1, [seat("acc-org", "fr", true)], {buyIn: 2})])
        const player = {clashId: "l1", accountId: ME}
        const bet = {count: 2, epicentre: 40}
        take({...player, kind: "joined", version: 2, country: "de"})
        take({...player, kind: "betChanged", version: 3, bet, stake: [3, 4], short: false})
        take({...player, kind: "readyMarked", version: 4})
        const ready = () => useClashes.getState().clashes.l1.players.map((p) => p.ready)
        expect(ready()).toEqual([true, true])

        take({kind: "locking", clashId: "l1", version: 5})
        take({...player, kind: "short", version: 6, count: 2, held: 1, stake: [3]})
        take({kind: "reopened", clashId: "l1", version: 7})
        expect(ready()).toEqual([true, false])
        take({...player, kind: "betChanged", version: 8, bet, stake: [3, 5], short: false})
        take({...player, kind: "readyMarked", version: 9})
        expect(ready()).toEqual([true, true])
        expect(useClashes.getState().shorts[flashKey("l1", ME)]).toBeUndefined()
    })

    it("marks a short bet, then opens the clash again once every lock is given back", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "short", clashId: "l1", version: 7, accountId: "acc-b", count: 40, held: 31, stake: [3, 4]})
        expect(useClashes.getState().clashes.l1.phase).toBe("reopening")
        expect(useClashes.getState().shorts[flashKey("l1", "acc-b")]).toEqual({count: 40, held: 31})

        take({kind: "reopened", clashId: "l1", version: 8})
        take({kind: "readyCleared", clashId: "l1", version: 8})
        const l1 = useClashes.getState().clashes.l1
        expect(l1.phase).toBe("open")
        expect(l1.players.map((p) => p.ready)).toEqual([false, false])
        expect(l1.players[1].short).toBe(true)
        expect(l1.players[1].stake).toEqual([3, 4])
    })

    it("keeps each player's locked tiles as its stake once the clash is locked", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "locked", clashId: "l1", version: 7, startsAt: 9_000, stakes: [{accountId: "acc-b", tiles: [8, 9]}]})
        const l1 = useClashes.getState().clashes.l1
        expect(l1.phase).toBe("locked")
        expect(l1.players.map((p) => p.stake)).toEqual([[], [8, 9]])
    })

    it("applies every fact of one version, and again on a clash read at that version without a second flash", () => {
        vi.useFakeTimers({now: 10_000})
        const {take, list} = useClashes.getState()
        const players = [seat("acc-org", "fr", true), seat("acc-b", "de", true), seat("acc-c", "it", true)]
        list([clash("l1", 6, players, {phase: "locking"})])

        const facts = [
            {kind: "left", clashId: "l1", version: 7, accountId: "acc-c", reason: "flagChanged"},
            {kind: "stopped", clashId: "l1", version: 7, reason: "flagChanged"},
            {kind: "readyCleared", clashId: "l1", version: 7},
        ] as const
        for (const fact of facts) take(fact)
        const told = useClashes.getState().clashes.l1
        expect(told.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-b"])
        expect(told.players.map((p) => p.ready)).toEqual([false, false])
        expect(told.phase).toBe("reopening")

        list([told])
        for (const fact of facts) take(fact)
        expect(useClashes.getState().clashes.l1).toEqual(told)

        take({kind: "betChanged", clashId: "l1", version: 8, accountId: "acc-b", bet: {epicentre: 5, count: 3}, stake: [5, 6, 7], short: false})
        const flashed = useClashes.getState().flashes[flashKey("l1", "acc-b")]
        vi.setSystemTime(flashed + 5_000)
        take({kind: "betChanged", clashId: "l1", version: 8, accountId: "acc-b", bet: {epicentre: 5, count: 3}, stake: [5, 6, 7], short: false})
        expect(useClashes.getState().flashes[flashKey("l1", "acc-b")]).toBe(flashed)
    })

    it("opens the clash again when the map takes no lock, with no bet short, until it locks again", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "stopped", clashId: "l1", version: 7, reason: "mapBusy"})
        take({kind: "readyCleared", clashId: "l1", version: 7})
        take({kind: "reopened", clashId: "l1", version: 8})
        const state = useClashes.getState()
        expect(state.clashes.l1.phase).toBe("open")
        expect(state.clashes.l1.players.some((p) => p.short)).toBe(false)
        expect(state.shorts).toEqual({})
        expect(state.stops.l1).toBe("mapBusy")

        take({kind: "locking", clashId: "l1", version: 9})
        expect(useClashes.getState().stops.l1).toBeUndefined()
    })

    it("closes the caller's room when it pledged another flag while the bets locked", () => {
        const {take, list, setMe} = useClashes.getState()
        setMe(ME)
        list([clash("l1", 6, [seat("acc-org", "fr", true), seat(ME, "de", true)], {phase: "locking"})])
        useClashes.setState({mine: "l1"})

        take({kind: "left", clashId: "l1", version: 7, accountId: ME, reason: "flagChanged"})
        expect(useClashes.getState().mine).toBe("l1")
        expect(useClashes.getState().closed.l1).toBe("flagChanged")

        useClashes.getState().dismiss()
        expect(useClashes.getState().mine).toBeUndefined()
        expect(useClashes.getState().closed.l1).toBeUndefined()
    })

    it("lets a caller that left by choice go back to the list at once", () => {
        const {take, list, setMe} = useClashes.getState()
        setMe(ME)
        list([clash("l1", 6, [seat("acc-org", "fr"), seat(ME, "de")])])
        useClashes.setState({mine: "l1"})

        take({kind: "left", clashId: "l1", version: 7, accountId: ME, reason: "chose"})
        expect(useClashes.getState().mine).toBeUndefined()
        expect(useClashes.getState().closed.l1).toBeUndefined()
    })

    it("follows a clash through its settling and a cancel through its cancelling", () => {
        const {take, list} = useClashes.getState()
        list([
            clash("l1", 9, [seat("acc-org", "fr")], {phase: "playing"}),
            clash("l2", 3, [seat("acc-x", "de")], {phase: "locked"}),
        ])
        take({kind: "settling", clashId: "l1", version: 10, ranking: ["fr", "de"]})
        take({kind: "cancelling", clashId: "l2", version: 4, reason: "switchedOff"})
        expect(useClashes.getState().clashes.l1.phase).toBe("settling")
        expect(useClashes.getState().clashes.l2.phase).toBe("cancelling")
    })

    it("keeps the caller's finished clash and its result until the caller saw them, and drops others' at once", () => {
        const {take, list, setMine, dismiss} = useClashes.getState()
        list([
            clash("mine", 9, [seat("acc-org", "fr"), seat(ME, "de")], {phase: "playing"}),
            clash("theirs", 3, [seat("acc-x", "it")], {phase: "playing"}),
        ])
        setMine(useClashes.getState().clashes.mine)

        const outcomes = [{accountId: ME, won: 0, lost: 12}, {accountId: "acc-org", won: 12, lost: 0}]
        take({kind: "finished", clashId: "mine", version: 10, ranking: ["fr", "de"], outcomes, gifts: []})
        take({kind: "cancelled", clashId: "theirs", version: 4, reason: "matchLost"})
        setMine(undefined)

        let state = useClashes.getState()
        expect(state.clashes.theirs).toBeUndefined()
        expect(myClash(state)?.phase).toBe("finished")
        expect(state.results.mine.outcomes).toEqual(outcomes)

        dismiss()
        state = useClashes.getState()
        expect(state.mine).toBeUndefined()
        expect(state.clashes.mine).toBeUndefined()
    })

    it("lists the open clashes newest first and the caller's own clash when it opens one", () => {
        const {take, list} = useClashes.getState()
        list([clash("old", 1, [seat("acc-a", "fr")], {openedAt: 1}), clash("locked", 1, [seat("acc-b", "fr")], {phase: "locked"})])

        take({kind: "opened", clash: clash("new", 1, [seat(ME, "de")], {openedAt: 5, organiser: ME})})

        expect(openClashes(useClashes.getState()).map((l) => l.id)).toEqual(["new", "old"])
        expect(useClashes.getState().mine).toBe("new")
    })

    it("lists the fighting clashes to watch after the open ones, and none that is settling or over", () => {
        useClashes.getState().list([
            clash("old", 1, [seat("acc-a", "fr")], {openedAt: 1}),
            clash("locked", 1, [seat("acc-b", "fr")], {phase: "locked", openedAt: 2}),
            clash("playing", 1, [seat("acc-c", "fr")], {phase: "playing", openedAt: 3}),
            clash("settling", 1, [seat("acc-d", "fr")], {phase: "settling", openedAt: 4}),
            clash("new", 1, [seat("acc-e", "fr")], {openedAt: 5}),
        ])

        expect(listedClashes(useClashes.getState()).map((l) => l.id)).toEqual(["new", "old", "playing", "locked"])
    })

    it("closes the room of a caller that was kicked, and keeps the clash for the others", () => {
        const {take, list, setMine} = useClashes.getState()
        list([clash("l1", 2, [seat("acc-org", "fr"), seat(ME, "de")])])
        setMine(useClashes.getState().clashes.l1)

        take({kind: "kicked", clashId: "l1", version: 3, accountId: ME})
        expect(useClashes.getState().closed.l1).toBe("kicked")

        setMine(undefined)
        expect(useClashes.getState().mine).toBe("l1")

        useClashes.getState().dismiss()
        expect(useClashes.getState().mine).toBeUndefined()
        expect(useClashes.getState().clashes.l1?.players.map((p) => p.accountId)).toEqual(["acc-org"])
    })

    it("lets the match's end card close the clash only once its result is known", () => {
        const {take, list, setMe} = useClashes.getState()
        setMe(ME)
        list([clash("l1", 9, [seat("acc-org", "fr"), seat(ME, "de")], {phase: "playing"})])
        useClashes.setState({mine: "l1"})

        expect(closeBattle()).toBe(false)
        expect(useClashes.getState().mine).toBe("l1")

        take({kind: "finished", clashId: "l1", version: 10, ranking: ["de", "fr"], outcomes: [{accountId: ME, won: 12, lost: 0}], gifts: []})
        expect(closeBattle()).toBe(true)
        expect(useClashes.getState().mine).toBeUndefined()
        expect(useClashes.getState().results.l1).toBeUndefined()
    })

    describe("the ends the caller missed", () => {
        const finished = (id: string): EndedClash => ({
            kind: "finished", clash: clash(id, 9, [seat(ME, "fr"), seat("acc-de", "de")], {phase: "finished"}),
            ranking: ["fr", "de"], outcomes: [{accountId: ME, won: 4, lost: 0}], gifts: [], awards: [{accountId: ME, tiles: [5, 6]}],
        })

        it("shows each one the server answers, the newest first, and its end card marks it seen", () => {
            const {arrive} = useClashes.getState()
            arrive([finished("end-new"), finished("end-old")])

            expect(useClashes.getState().mine).toBe("end-new")
            expect(useClashes.getState().results["end-new"].awards).toEqual([{accountId: ME, tiles: [5, 6]}])
            expect(endShown(useClashes.getState())).toBe("end-new")

            arrive([finished("end-new"), finished("end-old")])
            useClashes.getState().dismiss()
            expect(useClashes.getState().mine).toBe("end-old")
            useClashes.getState().dismiss()
            expect(useClashes.getState().mine).toBeUndefined()
        })

        it("tells a clash called off while the caller was away with its reason", () => {
            useClashes.getState().arrive([{kind: "cancelled", clash: clash("end-off", 5, [seat(ME, "fr")], {phase: "cancelled"}), reason: "operator"}])

            expect(useClashes.getState().mine).toBe("end-off")
            expect(useClashes.getState().closed["end-off"]).toBe("operator")
        })

        it("marks no end seen for a player sent out of a clash that goes on", () => {
            const {take, setMine} = useClashes.getState()
            setMine(clash("goes-on", 3, [seat("acc-org", "de"), seat(ME, "fr")]))
            take({kind: "kicked", clashId: "goes-on", version: 4, accountId: ME})

            expect(useClashes.getState().closed["goes-on"]).toBe("kicked")
            expect(endShown(useClashes.getState())).toBeUndefined()
        })

        it("waits behind the clash the caller sits in, and shows once the caller leaves it", () => {
            useClashes.getState().arrive([finished("end-wait")])
            useClashes.getState().setMine(clash("live", 2, [seat(ME, "fr")]))

            expect(useClashes.getState().mine).toBe("live")
            expect(useClashes.getState().results["end-wait"]).toBeUndefined()

            useClashes.getState().setMine(undefined)
            expect(useClashes.getState().mine).toBe("end-wait")
        })
    })

    it("keeps the players the organiser kicked", () => {
        const {take, list} = useClashes.getState()
        list([clash("l1", 3, [seat("acc-org", "fr"), seat("acc-out", "fr")])])
        take({kind: "kicked", clashId: "l1", version: 4, accountId: "acc-out"})

        expect(useClashes.getState().clashes.l1.kicked).toEqual(["acc-out"])
    })
})
