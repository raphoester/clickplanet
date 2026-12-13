import {describe, expect, it} from "vitest"
import {Code, ConnectError} from "@connectrpc/connect"
import {factOf, lobbyOf, refusalOf} from "./lobbiesBackend.ts"
import {LobbyRefused} from "./lobbies.ts"
import {Lobby as LobbyPb, LobbyEvent, Phase} from "../gen/grpc/lobbies/v1/lobbies_pb.ts"

const refused = (code: Code, message: string) => refusalOf(new ConnectError(message, code))

describe("the lobbies' refusals", () => {
    it("tell apart the refusals that share a code by their sentence", () => {
        expect(refused(Code.ResourceExhausted, "failed to join: the day's free battles are used")).toEqual(new LobbyRefused("dailyLimit"))
        expect(refused(Code.ResourceExhausted, "the country's seats are all taken")).toEqual(new LobbyRefused("full"))
        expect(refused(Code.ResourceExhausted, "the lobby holds as many countries as it may")).toEqual(new LobbyRefused("full"))
        expect(refused(Code.ResourceExhausted, "too many lobby calls; wait a moment")).toEqual(new LobbyRefused("tooFast"))
        expect(refused(Code.FailedPrecondition, "the player's level is below the organisers' level")).toEqual(new LobbyRefused("mayNotOrganise"))
        expect(refused(Code.FailedPrecondition, "this region cannot hold a battle: 120 tiles")).toEqual(new LobbyRefused("mayNotOrganise"))
        expect(refused(Code.FailedPrecondition, "the player plays for no flag")).toEqual(new LobbyRefused("noFlag"))
        expect(refused(Code.FailedPrecondition, "the player is in a lobby that is locked or plays")).toEqual(new LobbyRefused("busy"))
        expect(refused(Code.FailedPrecondition, "the lobby is not open")).toEqual(new LobbyRefused("notOpen"))
        expect(refused(Code.PermissionDenied, "the player was kicked from this lobby")).toEqual(new LobbyRefused("kicked"))
        expect(refused(Code.PermissionDenied, "a battle is for a signed-in player; sign in first")).toEqual(new LobbyRefused("signedOut"))
        expect(refused(Code.NotFound, "no such lobby")).toEqual(new LobbyRefused("notOpen"))
    })

    it("leave any other error as it came", () => {
        const other = new ConnectError("every player must be ready", Code.FailedPrecondition)
        expect(refusalOf(other)).toBe(other)
        expect(refusalOf(new ConnectError("only the lobby's organiser does that", Code.PermissionDenied))).toBeInstanceOf(ConnectError)
        const plain = new Error("network")
        expect(refusalOf(plain)).toBe(plain)
    })
})

describe("the lobbies' facts", () => {
    it("carry each its lobby's version", () => {
        const joined = new LobbyEvent({event: {case: "joined", value: {lobbyId: "l-1", version: 7n, accountId: "a-1", countryId: "fr"}}})
        expect(factOf(joined)).toEqual({kind: "joined", lobbyId: "l-1", version: 7, accountId: "a-1", country: "fr"})

        const bet = new LobbyEvent({event: {case: "betChanged", value: {lobbyId: "l-1", version: 8n, accountId: "a-1", bet: {epicentreTileId: 42, count: 30}}}})
        expect(factOf(bet)).toEqual({kind: "betChanged", lobbyId: "l-1", version: 8, accountId: "a-1", bet: {epicentre: 42, count: 30}})
    })

    it("are none for a heartbeat", () => {
        expect(factOf(new LobbyEvent({event: {case: "heartbeat", value: {}}}))).toBeUndefined()
    })

    it("read a phase this build does not know as unknown, never as open", () => {
        const lobby = lobbyOf(new LobbyPb({lobbyId: "l-1", version: 3n, phase: 99 as Phase, players: []}))
        expect(lobby.phase).toBe("unknown")
        expect(lobby.startsAt).toBeUndefined()
    })
})
