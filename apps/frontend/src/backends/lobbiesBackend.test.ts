import {describe, expect, it} from "vitest"
import {Code, ConnectError} from "@connectrpc/connect"
import {factOf, lobbyOf, refusalOf} from "./lobbiesBackend.ts"
import {LobbyRefused} from "./lobbies.ts"
import {CancelReason, Clash as LobbyPb, ClashEvent as LobbyEvent, LeaveReason, Phase, StopReason} from "../gen/grpc/clashes/v1/clashes_pb.ts"

const refused = (code: Code, message: string) => refusalOf(new ConnectError(message, code))

describe("the lobbies' refusals", () => {
    it("tell apart the refusals that share a code by their sentence", () => {
        expect(refused(Code.ResourceExhausted, "failed to join: the day's free clashes are used")).toEqual(new LobbyRefused("dailyLimit"))
        expect(refused(Code.ResourceExhausted, "the country's seats are all taken")).toEqual(new LobbyRefused("full"))
        expect(refused(Code.ResourceExhausted, "the clash holds as many countries as it may")).toEqual(new LobbyRefused("full"))
        expect(refused(Code.ResourceExhausted, "too many clash calls; wait a moment")).toEqual(new LobbyRefused("tooFast"))
        expect(refused(Code.FailedPrecondition, "the player's level is below the organisers' level")).toEqual(new LobbyRefused("mayNotOrganise"))
        expect(refused(Code.FailedPrecondition, "this region cannot hold a clash: 120 tiles")).toEqual(new LobbyRefused("mayNotOrganise"))
        expect(refused(Code.FailedPrecondition, "the player plays for no flag")).toEqual(new LobbyRefused("noFlag"))
        expect(refused(Code.FailedPrecondition, "the player is in a clash that is locked or plays")).toEqual(new LobbyRefused("busy"))
        expect(refused(Code.FailedPrecondition, "the clash is not open")).toEqual(new LobbyRefused("notOpen"))
        expect(refused(Code.PermissionDenied, "the player was kicked from this clash")).toEqual(new LobbyRefused("kicked"))
        expect(refused(Code.PermissionDenied, "a clash is for a signed-in player; sign in first")).toEqual(new LobbyRefused("signedOut"))
        expect(refused(Code.NotFound, "no such clash")).toEqual(new LobbyRefused("notOpen"))
        expect(refused(Code.InvalidArgument, "this bet cannot be placed: tile 9 is on no board")).toEqual(new LobbyRefused("mapChanged"))
    })

    it("leave any other error as it came", () => {
        const other = new ConnectError("every player must be ready", Code.FailedPrecondition)
        expect(refusalOf(other)).toBe(other)
        expect(refusalOf(new ConnectError("only the clash's organiser does that", Code.PermissionDenied))).toBeInstanceOf(ConnectError)
        const plain = new Error("network")
        expect(refusalOf(plain)).toBe(plain)
    })
})

describe("the lobbies' facts", () => {
    it("tell why a player left, why a locking stopped and why a battle is cancelled", () => {
        const left = new LobbyEvent({event: {case: "left", value: {clashId: "l-1", version: 3n, accountId: "a-1", reason: LeaveReason.ALLEGIANCE_CHANGED}}})
        expect(factOf(left)).toEqual({kind: "left", lobbyId: "l-1", version: 3, accountId: "a-1", reason: "flagChanged"})

        const stopped = new LobbyEvent({event: {case: "lockingStopped", value: {clashId: "l-1", version: 4n, reason: StopReason.MAP_BUSY}}})
        expect(factOf(stopped)).toEqual({kind: "stopped", lobbyId: "l-1", version: 4, reason: "mapBusy"})

        const reopened = new LobbyEvent({event: {case: "reopened", value: {clashId: "l-1", version: 5n}}})
        expect(factOf(reopened)).toEqual({kind: "reopened", lobbyId: "l-1", version: 5})

        const settling = new LobbyEvent({event: {case: "settling", value: {clashId: "l-1", version: 6n, ranking: ["fr", "de"]}}})
        expect(factOf(settling)).toEqual({kind: "settling", lobbyId: "l-1", version: 6, ranking: ["fr", "de"]})

        const cancelling = new LobbyEvent({event: {case: "cancelling", value: {clashId: "l-1", version: 7n, reason: CancelReason.SWITCHED_OFF}}})
        expect(factOf(cancelling)).toEqual({kind: "cancelling", lobbyId: "l-1", version: 7, reason: "switchedOff"})
    })

    it("carry each its lobby's version", () => {
        const joined = new LobbyEvent({event: {case: "joined", value: {clashId: "l-1", version: 7n, accountId: "a-1", countryId: "fr"}}})
        expect(factOf(joined)).toEqual({kind: "joined", lobbyId: "l-1", version: 7, accountId: "a-1", country: "fr"})

        const bet = new LobbyEvent({event: {case: "betChanged", value: {clashId: "l-1", version: 8n, accountId: "a-1", bet: {epicentreTileId: 42, count: 30}, stakeTileIds: [42, 43], short: true}}})
        expect(factOf(bet)).toEqual({kind: "betChanged", lobbyId: "l-1", version: 8, accountId: "a-1", bet: {epicentre: 42, count: 30}, stake: [42, 43], short: true})

        const locked = new LobbyEvent({event: {case: "locked", value: {clashId: "l-1", version: 9n, startsAtUnixMs: 5000n, stakes: [{accountId: "a-1", tileIds: [42]}]}}})
        expect(factOf(locked)).toEqual({kind: "locked", lobbyId: "l-1", version: 9, startsAt: 5000, stakes: [{accountId: "a-1", tiles: [42]}]})
    })

    it("are none for a heartbeat", () => {
        expect(factOf(new LobbyEvent({event: {case: "heartbeat", value: {}}}))).toBeUndefined()
    })

    it("read a phase this build does not know as unknown, never as open", () => {
        const lobby = lobbyOf(new LobbyPb({clashId: "l-1", version: 3n, phase: 99 as Phase, players: []}))
        expect(lobby.phase).toBe("unknown")
        expect(lobby.startsAt).toBeUndefined()
    })
})
