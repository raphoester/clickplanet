import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {Lobby, LobbyPlayer} from "../../backends/lobbies.ts"
import {closeBattle, flashKey, myLobby, openLobbies, useLobbies} from "./lobbiesStore.ts"

const ME = "acc-me"

function seat(accountId: string, country: string, ready = false): LobbyPlayer {
    return {accountId, country, bet: {epicentre: 0, count: 0}, ready, short: false, stake: []}
}

function lobby(id: string, version: number, players: LobbyPlayer[], extra: Partial<Lobby> = {}): Lobby {
    return {
        id, version, organiser: players[0]?.accountId ?? "acc-org", board: "earth-2", province: 173, centre: 40,
        teamSize: 2, phase: "open", players, openedAt: 1_000, ...extra,
    }
}

describe("the lobbies store", () => {
    beforeEach(() => {
        useLobbies.setState(useLobbies.getInitialState(), true)
        useLobbies.getState().setMe(ME)
    })
    afterEach(() => {
        vi.useRealTimers()
    })

    it("holds the facts told before the list until the list is read, then plays the newer ones", () => {
        const {take, list} = useLobbies.getState()
        take({kind: "joined", lobbyId: "l1", version: 2, accountId: "acc-old", country: "fr"})
        take({kind: "joined", lobbyId: "l1", version: 4, accountId: "acc-new", country: "de"})

        list([lobby("l1", 3, [seat("acc-org", "fr"), seat("acc-old", "fr")])])

        expect(useLobbies.getState().lobbies.l1.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-old", "acc-new"])
        expect(useLobbies.getState().lobbies.l1.version).toBe(4)
    })

    it("drops an older fact, and changes nothing with a fact of the version it read", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 5, [seat("acc-org", "fr"), seat("acc-late", "de")])])

        take({kind: "joined", lobbyId: "l1", version: 5, accountId: "acc-late", country: "de"})
        take({kind: "joined", lobbyId: "l1", version: 3, accountId: "acc-older", country: "de"})

        expect(useLobbies.getState().lobbies.l1.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-late"])
        expect(useLobbies.getState().rereads).toBe(0)
    })

    it("reads the lobbies again after a gap in a lobby's versions and after the stream reopened", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 2, [seat("acc-org", "fr")])])

        take({kind: "readyMarked", lobbyId: "l1", version: 5, accountId: "acc-org"})
        expect(useLobbies.getState().rereads).toBe(1)
        expect(useLobbies.getState().lobbies.l1.players[0].ready).toBe(true)

        take({kind: "live"})
        expect(useLobbies.getState().rereads).toBe(2)
    })

    it("seats the caller on its own join and lets it go on its own leave", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 1, [seat("acc-org", "fr")])])

        take({kind: "joined", lobbyId: "l1", version: 2, accountId: ME, country: "de"})
        expect(myLobby(useLobbies.getState())?.id).toBe("l1")

        take({kind: "left", lobbyId: "l1", version: 3, accountId: ME, reason: "chose"})
        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().lobbies.l1.players.map((p) => p.accountId)).toEqual(["acc-org"])
    })

    it("flashes a changed bet and clears every ready mark of the same change", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 4, [seat("acc-org", "fr", true), seat("acc-b", "de", true)])])

        take({kind: "betChanged", lobbyId: "l1", version: 5, accountId: "acc-b", bet: {epicentre: 77, count: 12}, stake: [77, 78], short: true})
        take({kind: "readyCleared", lobbyId: "l1", version: 5})

        const state = useLobbies.getState()
        expect(state.lobbies.l1.players.map((p) => p.ready)).toEqual([false, false])
        expect(state.lobbies.l1.players[1].bet).toEqual({epicentre: 77, count: 12})
        expect(state.lobbies.l1.players[1].stake).toEqual([77, 78])
        expect(state.lobbies.l1.players[1].short).toBe(true)
        expect(state.flashes[flashKey("l1", "acc-b")]).toBeGreaterThan(0)
    })

    it("marks a short bet, then opens the lobby again once every lock is given back", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "short", lobbyId: "l1", version: 7, accountId: "acc-b", count: 40, held: 31, stake: [3, 4]})
        expect(useLobbies.getState().lobbies.l1.phase).toBe("reopening")
        expect(useLobbies.getState().shorts[flashKey("l1", "acc-b")]).toEqual({count: 40, held: 31})

        take({kind: "reopened", lobbyId: "l1", version: 8})
        take({kind: "readyCleared", lobbyId: "l1", version: 8})
        const l1 = useLobbies.getState().lobbies.l1
        expect(l1.phase).toBe("open")
        expect(l1.players.map((p) => p.ready)).toEqual([false, false])
        expect(l1.players[1].short).toBe(true)
        expect(l1.players[1].stake).toEqual([3, 4])
    })

    it("keeps each player's locked tiles as its stake once the clash is locked", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "locked", lobbyId: "l1", version: 7, startsAt: 9_000, stakes: [{accountId: "acc-b", tiles: [8, 9]}]})
        const l1 = useLobbies.getState().lobbies.l1
        expect(l1.phase).toBe("locked")
        expect(l1.players.map((p) => p.stake)).toEqual([[], [8, 9]])
    })

    it("applies every fact of one version, and again on a lobby read at that version without a second flash", () => {
        vi.useFakeTimers({now: 10_000})
        const {take, list} = useLobbies.getState()
        const players = [seat("acc-org", "fr", true), seat("acc-b", "de", true), seat("acc-c", "it", true)]
        list([lobby("l1", 6, players, {phase: "locking"})])

        const facts = [
            {kind: "left", lobbyId: "l1", version: 7, accountId: "acc-c", reason: "flagChanged"},
            {kind: "stopped", lobbyId: "l1", version: 7, reason: "flagChanged"},
            {kind: "readyCleared", lobbyId: "l1", version: 7},
        ] as const
        for (const fact of facts) take(fact)
        const told = useLobbies.getState().lobbies.l1
        expect(told.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-b"])
        expect(told.players.map((p) => p.ready)).toEqual([false, false])
        expect(told.phase).toBe("reopening")

        list([told])
        for (const fact of facts) take(fact)
        expect(useLobbies.getState().lobbies.l1).toEqual(told)

        take({kind: "betChanged", lobbyId: "l1", version: 8, accountId: "acc-b", bet: {epicentre: 5, count: 3}, stake: [5, 6, 7], short: false})
        const flashed = useLobbies.getState().flashes[flashKey("l1", "acc-b")]
        vi.setSystemTime(flashed + 5_000)
        take({kind: "betChanged", lobbyId: "l1", version: 8, accountId: "acc-b", bet: {epicentre: 5, count: 3}, stake: [5, 6, 7], short: false})
        expect(useLobbies.getState().flashes[flashKey("l1", "acc-b")]).toBe(flashed)
    })

    it("opens the lobby again when the map takes no lock, with no bet short, until it locks again", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "stopped", lobbyId: "l1", version: 7, reason: "mapBusy"})
        take({kind: "readyCleared", lobbyId: "l1", version: 7})
        take({kind: "reopened", lobbyId: "l1", version: 8})
        const state = useLobbies.getState()
        expect(state.lobbies.l1.phase).toBe("open")
        expect(state.lobbies.l1.players.some((p) => p.short)).toBe(false)
        expect(state.shorts).toEqual({})
        expect(state.stops.l1).toBe("mapBusy")

        take({kind: "locking", lobbyId: "l1", version: 9})
        expect(useLobbies.getState().stops.l1).toBeUndefined()
    })

    it("closes the caller's room when it pledged another flag while the bets locked", () => {
        const {take, list, setMe} = useLobbies.getState()
        setMe(ME)
        list([lobby("l1", 6, [seat("acc-org", "fr", true), seat(ME, "de", true)], {phase: "locking"})])
        useLobbies.setState({mine: "l1"})

        take({kind: "left", lobbyId: "l1", version: 7, accountId: ME, reason: "flagChanged"})
        expect(useLobbies.getState().mine).toBe("l1")
        expect(useLobbies.getState().closed.l1).toBe("flagChanged")

        useLobbies.getState().dismiss()
        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().closed.l1).toBeUndefined()
    })

    it("lets a caller that left by choice go back to the list at once", () => {
        const {take, list, setMe} = useLobbies.getState()
        setMe(ME)
        list([lobby("l1", 6, [seat("acc-org", "fr"), seat(ME, "de")])])
        useLobbies.setState({mine: "l1"})

        take({kind: "left", lobbyId: "l1", version: 7, accountId: ME, reason: "chose"})
        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().closed.l1).toBeUndefined()
    })

    it("follows a battle through its settling and a cancel through its cancelling", () => {
        const {take, list} = useLobbies.getState()
        list([
            lobby("l1", 9, [seat("acc-org", "fr")], {phase: "playing"}),
            lobby("l2", 3, [seat("acc-x", "de")], {phase: "locked"}),
        ])
        take({kind: "settling", lobbyId: "l1", version: 10, ranking: ["fr", "de"]})
        take({kind: "cancelling", lobbyId: "l2", version: 4, reason: "switchedOff"})
        expect(useLobbies.getState().lobbies.l1.phase).toBe("settling")
        expect(useLobbies.getState().lobbies.l2.phase).toBe("cancelling")
    })

    it("keeps the caller's finished lobby and its result until the caller saw them, and drops others' at once", () => {
        const {take, list, setMine, dismiss} = useLobbies.getState()
        list([
            lobby("mine", 9, [seat("acc-org", "fr"), seat(ME, "de")], {phase: "playing"}),
            lobby("theirs", 3, [seat("acc-x", "it")], {phase: "playing"}),
        ])
        setMine(useLobbies.getState().lobbies.mine)

        const outcomes = [{accountId: ME, won: 0, lost: 12}, {accountId: "acc-org", won: 12, lost: 0}]
        take({kind: "finished", lobbyId: "mine", version: 10, ranking: ["fr", "de"], outcomes, gifts: []})
        take({kind: "cancelled", lobbyId: "theirs", version: 4, reason: "matchLost"})
        setMine(undefined)

        let state = useLobbies.getState()
        expect(state.lobbies.theirs).toBeUndefined()
        expect(myLobby(state)?.phase).toBe("finished")
        expect(state.results.mine.outcomes).toEqual(outcomes)

        dismiss()
        state = useLobbies.getState()
        expect(state.mine).toBeUndefined()
        expect(state.lobbies.mine).toBeUndefined()
    })

    it("lists the open lobbies newest first and the caller's own lobby when it opens one", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("old", 1, [seat("acc-a", "fr")], {openedAt: 1}), lobby("locked", 1, [seat("acc-b", "fr")], {phase: "locked"})])

        take({kind: "opened", lobby: lobby("new", 1, [seat(ME, "de")], {openedAt: 5, organiser: ME})})

        expect(openLobbies(useLobbies.getState()).map((l) => l.id)).toEqual(["new", "old"])
        expect(useLobbies.getState().mine).toBe("new")
    })

    it("closes the room of a caller that was kicked, and keeps the lobby for the others", () => {
        const {take, list, setMine} = useLobbies.getState()
        list([lobby("l1", 2, [seat("acc-org", "fr"), seat(ME, "de")])])
        setMine(useLobbies.getState().lobbies.l1)

        take({kind: "kicked", lobbyId: "l1", version: 3, accountId: ME})
        expect(useLobbies.getState().closed.l1).toBe("kicked")

        // The server seats the caller nowhere now: the card stays until it is seen.
        setMine(undefined)
        expect(useLobbies.getState().mine).toBe("l1")

        useLobbies.getState().dismiss()
        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().lobbies.l1?.players.map((p) => p.accountId)).toEqual(["acc-org"])
    })

    it("lets the battle's end card close the lobby only once its result is known", () => {
        const {take, list, setMe} = useLobbies.getState()
        setMe(ME)
        list([lobby("l1", 9, [seat("acc-org", "fr"), seat(ME, "de")], {phase: "playing"})])
        useLobbies.setState({mine: "l1"})

        expect(closeBattle()).toBe(false)
        expect(useLobbies.getState().mine).toBe("l1")

        take({kind: "finished", lobbyId: "l1", version: 10, ranking: ["de", "fr"], outcomes: [{accountId: ME, won: 12, lost: 0}], gifts: []})
        expect(closeBattle()).toBe(true)
        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().results.l1).toBeUndefined()
    })
})
