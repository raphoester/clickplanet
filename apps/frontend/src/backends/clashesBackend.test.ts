import {afterEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError} from "@connectrpc/connect"
import {ConnectClashesBackend, factOf, clashOf, endedOf, refusalOf} from "./clashesBackend.ts"
import {ClashRefused} from "./clashes.ts"
import {Game} from "../gen/grpc/minigames/v1/minigames_pb.ts"
import {Award, CancelReason, Clash as ClashPb, ClashEvent, EndedClash, Outcome, ClashRefusal, ClashRefusalReason, LeaveReason, Phase, StopReason} from "../gen/grpc/clashes/v1/clashes_pb.ts"

const refused = (code: Code, reason: ClashRefusalReason) =>
    refusalOf(new ConnectError("the server's English", code, undefined, [new ClashRefusal({reason})]))

describe("a clash's game", () => {
    it("keeps the offered order, sends Flag Chase on open and reads it back", async () => {
        const createClash = vi.fn().mockResolvedValue({clashId: "c1"})
        const getClashRules = async () => ({rules: {games: [Game.FLAG, 99, Game.LOOP]}})
        const backend = new ConnectClashesBackend(
            {clashes: {createClash, getClashRules}} as unknown as ConstructorParameters<typeof ConnectClashesBackend>[0],
            {token: async () => "token-1"} as unknown as ConstructorParameters<typeof ConnectClashesBackend>[1],
        )

        expect((await backend.rules()).games).toEqual(["flag", "loop"])
        await backend.create(173, "flag", 2, 10, "simple")
        expect(createClash.mock.calls[0][0]).toEqual({provinceId: 173, game: Game.FLAG, teamSize: 2, count: 10, fixedBuyIn: true})
        await backend.create(173, "flag", 2, 10, "custom")
        expect(createClash.mock.calls[1][0].fixedBuyIn).toBe(false)
        expect(clashOf(new ClashPb({game: Game.FLAG})).game).toBe("flag")
        expect(clashOf(new ClashPb()).game).toBe("plane")
    })

    it("echoes the buy-in at Join, keeping zero distinct from custom bets", async () => {
        const joinClash = vi.fn().mockResolvedValue({})
        const backend = new ConnectClashesBackend(
            {clashes: {joinClash}} as unknown as ConstructorParameters<typeof ConnectClashesBackend>[0],
            {token: async () => "token-1"} as unknown as ConstructorParameters<typeof ConnectClashesBackend>[1],
        )
        for (const buyIn of [undefined, 0, 25]) {
            const clash = clashOf(ClashPb.fromBinary(new ClashPb({clashId: "c1", buyIn}).toBinary()))
            expect(clash.buyIn).toBe(buyIn)
            await backend.join(clash.id, clash.buyIn)
            expect(joinClash.mock.lastCall?.[0]).toEqual({clashId: "c1", buyIn})
        }
    })
})

describe("the clashes' refusals", () => {
    it("name each refusal by its detail, whatever its sentence", () => {
        expect(refused(Code.ResourceExhausted, ClashRefusalReason.DAILY_LIMIT)).toEqual(new ClashRefused("dailyLimit"))
        expect(refused(Code.ResourceExhausted, ClashRefusalReason.FULL)).toEqual(new ClashRefused("full"))
        expect(refused(Code.ResourceExhausted, ClashRefusalReason.TOO_FAST)).toEqual(new ClashRefused("tooFast"))
        expect(refused(Code.PermissionDenied, ClashRefusalReason.KICKED)).toEqual(new ClashRefused("kicked"))
        expect(refused(Code.PermissionDenied, ClashRefusalReason.SIGNED_OUT)).toEqual(new ClashRefused("signedOut"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.NOT_OPEN)).toEqual(new ClashRefused("notOpen"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.MAY_NOT_ORGANISE)).toEqual(new ClashRefused("mayNotOrganise"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.NO_FLAG)).toEqual(new ClashRefused("noFlag"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.BUSY)).toEqual(new ClashRefused("busy"))
        expect(refused(Code.InvalidArgument, ClashRefusalReason.MAP_CHANGED)).toEqual(new ClashRefused("mapChanged"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.SHORT_BET)).toEqual(new ClashRefused("shortBet"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.NOT_READY)).toEqual(new ClashRefused("notReady"))
        expect(refused(Code.FailedPrecondition, ClashRefusalReason.TEAMS_NOT_FULL)).toEqual(new ClashRefused("teamsNotFull"))
        expect(refused(Code.InvalidArgument, ClashRefusalReason.SEATS_TAKEN)).toEqual(new ClashRefused("seatsTaken"))
        expect(refused(Code.InvalidArgument, ClashRefusalReason.GAME_NOT_OFFERED)).toEqual(new ClashRefused("gameNotOffered"))
        expect(refused(Code.PermissionDenied, ClashRefusalReason.SAME_NETWORK)).toEqual(new ClashRefused("sameNetwork"))
    })

    it("leave a refusal this build does not know as the error it came as", () => {
        const e = new ConnectError("refused", Code.InvalidArgument, undefined, [new ClashRefusal({reason: 99 as ClashRefusalReason})])
        expect(refusalOf(e)).toBe(e)
    })

    it("name the refusals whose code says it alone", () => {
        expect(refusalOf(new ConnectError("no such clash", Code.NotFound))).toEqual(new ClashRefused("notOpen"))
        expect(refusalOf(new ConnectError("no session", Code.Unauthenticated))).toEqual(new ClashRefused("signedOut"))
    })

    it("leave any other error as it came, even one whose sentence names a refusal", () => {
        const other = new ConnectError("the day's free clashes are used", Code.ResourceExhausted)
        expect(refusalOf(other)).toBe(other)
        const unknown = new ConnectError("a reason this page does not know", Code.FailedPrecondition, undefined, [new ClashRefusal({reason: 99 as ClashRefusalReason})])
        expect(refusalOf(unknown)).toBe(unknown)
        const plain = new Error("network")
        expect(refusalOf(plain)).toBe(plain)
    })
})

describe("the clashes' facts", () => {
    it("tell why a player left, why a locking stopped and why a clash is cancelled", () => {
        const left = new ClashEvent({event: {case: "left", value: {clashId: "l-1", version: 3n, accountId: "a-1", reason: LeaveReason.ALLEGIANCE_CHANGED}}})
        expect(factOf(left)).toEqual({kind: "left", clashId: "l-1", version: 3, accountId: "a-1", reason: "flagChanged"})

        const stopped = new ClashEvent({event: {case: "lockingStopped", value: {clashId: "l-1", version: 4n, reason: StopReason.MAP_BUSY}}})
        expect(factOf(stopped)).toEqual({kind: "stopped", clashId: "l-1", version: 4, reason: "mapBusy"})

        const reopened = new ClashEvent({event: {case: "reopened", value: {clashId: "l-1", version: 5n}}})
        expect(factOf(reopened)).toEqual({kind: "reopened", clashId: "l-1", version: 5})

        const settling = new ClashEvent({event: {case: "settling", value: {clashId: "l-1", version: 6n, ranking: ["fr", "de"]}}})
        expect(factOf(settling)).toEqual({kind: "settling", clashId: "l-1", version: 6, ranking: ["fr", "de"]})

        const cancelling = new ClashEvent({event: {case: "cancelling", value: {clashId: "l-1", version: 7n, reason: CancelReason.SWITCHED_OFF}}})
        expect(factOf(cancelling)).toEqual({kind: "cancelling", clashId: "l-1", version: 7, reason: "switchedOff"})
    })

    it("carry each its clash's version", () => {
        const joined = new ClashEvent({event: {case: "joined", value: {clashId: "l-1", version: 7n, accountId: "a-1", countryId: "fr", level: 12}}})
        expect(factOf(joined)).toEqual({kind: "joined", clashId: "l-1", version: 7, accountId: "a-1", country: "fr", level: 12})

        const bet = new ClashEvent({event: {case: "betChanged", value: {clashId: "l-1", version: 8n, accountId: "a-1", bet: {epicentreTileId: 42, count: 30}, stakeTileIds: [42, 43], short: true}}})
        expect(factOf(bet)).toEqual({kind: "betChanged", clashId: "l-1", version: 8, accountId: "a-1", bet: {epicentre: 42, count: 30}, stake: [42, 43], short: true})

        const locked = new ClashEvent({event: {case: "locked", value: {clashId: "l-1", version: 9n, startsAtUnixMs: 5000n, stakes: [{accountId: "a-1", tileIds: [42]}]}}})
        expect(factOf(locked)).toEqual({kind: "locked", clashId: "l-1", version: 9, startsAt: 5000, stakes: [{accountId: "a-1", tiles: [42]}]})
    })

    it("tell the organiser's change, old and new", () => {
        const changed = new ClashEvent({event: {case: "changed", value: {clashId: "l-1", version: 10n, game: Game.LOOP, teamSize: 3, wasGame: Game.PLANE, wasTeamSize: 2}}})
        expect(factOf(changed)).toEqual({kind: "changed", clashId: "l-1", version: 10, game: "loop", teamSize: 3, wasGame: "plane", wasTeamSize: 2})
    })

    it("are none for an event this build does not know, so an old tab skips it", () => {
        const unknown = ClashEvent.fromBinary(new Uint8Array([0x9a, 0x06, 0x00]))
        expect(factOf(unknown)).toBeUndefined()
    })

    it("are none for a heartbeat", () => {
        expect(factOf(new ClashEvent({event: {case: "heartbeat", value: {}}}))).toBeUndefined()
    })

    it("read a phase this build does not know as unknown, never as open", () => {
        const clash = clashOf(new ClashPb({clashId: "l-1", version: 3n, phase: 99 as Phase, players: []}))
        expect(clash.phase).toBe("unknown")
        expect(clash.startsAt).toBeUndefined()
    })
})

describe("the caller's ended clashes", () => {
    it("tell a finished clash's result with the tiles each winner took, and a cancelled one's reason", () => {
        const finished = endedOf(new EndedClash({
            clash: new ClashPb({clashId: "c1", phase: Phase.FINISHED, kickedAccountIds: ["a-9"]}),
            ranking: ["fr", "de"],
            outcomes: [new Outcome({accountId: "a-1", won: 3, lost: 0})],
            awards: [new Award({accountId: "a-1", tileIds: [7, 8, 9]})],
        }))
        const cancelled = endedOf(new EndedClash({clash: new ClashPb({clashId: "c2", phase: Phase.CANCELLED}), cancelReason: CancelReason.OPERATOR}))

        expect(finished).toMatchObject({
            kind: "finished", clash: {id: "c1", kicked: ["a-9"]}, ranking: ["fr", "de"],
            outcomes: [{accountId: "a-1", won: 3, lost: 0}], awards: [{accountId: "a-1", tiles: [7, 8, 9]}],
        })
        expect(cancelled).toMatchObject({kind: "cancelled", clash: {id: "c2"}, reason: "operator"})
    })

    it("leave out an end in a phase this page does not know as an end", () => {
        expect(endedOf(new EndedClash({clash: new ClashPb({clashId: "c3", phase: Phase.PLAYING})}))).toBeUndefined()
        expect(endedOf(new EndedClash({}))).toBeUndefined()
    })
})

describe("the caller's seen mark", () => {
    afterEach(() => {
        vi.useRealTimers()
    })

    const backend = (markResultSeen: ReturnType<typeof vi.fn>) => new ConnectClashesBackend(
        {clashes: {markResultSeen}, clicks: {}} as unknown as ConstructorParameters<typeof ConnectClashesBackend>[0],
        {token: async () => "token-1"} as unknown as ConstructorParameters<typeof ConnectClashesBackend>[1],
    )

    it("waits and asks again when the server refuses it for its pace", async () => {
        vi.useFakeTimers()
        const markResultSeen = vi.fn()
            .mockRejectedValueOnce(new ConnectError("too many clash calls", Code.ResourceExhausted))
            .mockResolvedValue({})

        const marked = backend(markResultSeen).markSeen("c1")
        await vi.advanceTimersByTimeAsync(1_000)
        await marked

        expect(markResultSeen).toHaveBeenCalledTimes(2)
        expect(markResultSeen.mock.calls[1][0]).toEqual({clashId: "c1"})
    })

    it("gives up on a clash the server says is not the caller's to mark", async () => {
        const markResultSeen = vi.fn().mockRejectedValue(new ConnectError("not over", Code.FailedPrecondition))

        await expect(backend(markResultSeen).markSeen("c1")).rejects.toThrow("not over")
        expect(markResultSeen).toHaveBeenCalledTimes(1)
    })
})
