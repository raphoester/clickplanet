import {beforeEach, describe, expect, it} from "vitest"
import type {Lobby, LobbyPlayer} from "../../backends/lobbies.ts"
import {flashKey, myLobby, openLobbies, useLobbies} from "./lobbiesStore.ts"

const ME = "acc-me"

function seat(accountId: string, country: string, ready = false): LobbyPlayer {
    return {accountId, country, bet: {epicentre: 0, count: 0}, ready, short: false}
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

    it("holds the facts told before the list until the list is read, then plays the newer ones", () => {
        const {take, list} = useLobbies.getState()
        take({kind: "joined", lobbyId: "l1", version: 2, accountId: "acc-old", country: "fr"})
        take({kind: "joined", lobbyId: "l1", version: 4, accountId: "acc-new", country: "de"})

        list([lobby("l1", 3, [seat("acc-org", "fr"), seat("acc-old", "fr")])])

        expect(useLobbies.getState().lobbies.l1.players.map((p) => p.accountId)).toEqual(["acc-org", "acc-old", "acc-new"])
        expect(useLobbies.getState().lobbies.l1.version).toBe(4)
    })

    it("drops a fact it applied already or an older one", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 5, [seat("acc-org", "fr")])])

        take({kind: "joined", lobbyId: "l1", version: 5, accountId: "acc-late", country: "de"})
        take({kind: "joined", lobbyId: "l1", version: 3, accountId: "acc-older", country: "de"})

        expect(useLobbies.getState().lobbies.l1.players).toHaveLength(1)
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

        take({kind: "left", lobbyId: "l1", version: 3, accountId: ME})
        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().lobbies.l1.players.map((p) => p.accountId)).toEqual(["acc-org"])
    })

    it("flashes a changed bet and clears every ready mark of the same change", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 4, [seat("acc-org", "fr", true), seat("acc-b", "de", true)])])

        take({kind: "betChanged", lobbyId: "l1", version: 5, accountId: "acc-b", bet: {epicentre: 77, count: 12}})
        take({kind: "readyCleared", lobbyId: "l1", version: 5})

        const state = useLobbies.getState()
        expect(state.lobbies.l1.players.map((p) => p.ready)).toEqual([false, false])
        expect(state.lobbies.l1.players[1].bet).toEqual({epicentre: 77, count: 12})
        expect(state.flashes[flashKey("l1", "acc-b")]).toBeGreaterThan(0)
    })

    it("marks a short bet, then opens the lobby again once every ready mark is cleared", () => {
        const {take, list} = useLobbies.getState()
        list([lobby("l1", 6, [seat("acc-org", "fr", true), seat("acc-b", "de", true)], {phase: "locking"})])

        take({kind: "short", lobbyId: "l1", version: 7, accountId: "acc-b", count: 40, held: 31})
        expect(useLobbies.getState().lobbies.l1.phase).toBe("reopening")
        expect(useLobbies.getState().shorts[flashKey("l1", "acc-b")]).toEqual({count: 40, held: 31})

        take({kind: "readyCleared", lobbyId: "l1", version: 8})
        const l1 = useLobbies.getState().lobbies.l1
        expect(l1.phase).toBe("open")
        expect(l1.players[1].short).toBe(true)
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

    it("tells the caller it was kicked", () => {
        const {take, list, setMine} = useLobbies.getState()
        list([lobby("l1", 2, [seat("acc-org", "fr"), seat(ME, "de")])])
        setMine(useLobbies.getState().lobbies.l1)

        take({kind: "kicked", lobbyId: "l1", version: 3, accountId: ME})

        expect(useLobbies.getState().mine).toBeUndefined()
        expect(useLobbies.getState().refused).toBe("kicked")
    })
})
