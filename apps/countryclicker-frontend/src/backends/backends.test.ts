import {Code, ConnectError} from "@connectrpc/connect"
import {describe, expect, it} from "vitest"
import {Timestamp} from "@bufbuild/protobuf"
import {MatchEvent, MatchState, Phase, Room} from "../gen/grpc/matches/v1/matches_pb.ts"
import {listingOf, refusalOf, seatingOf, updateOf} from "./backends.ts"

describe("refusalOf", () => {
    it("names a click too fast, out of reach, or else missed", () => {
        expect(refusalOf(new ConnectError("slow down", Code.ResourceExhausted))).toBe("fast")
        expect(refusalOf(new ConnectError("not next to yours", Code.FailedPrecondition))).toBe("reach")
        expect(refusalOf(new ConnectError("gone", Code.Unavailable))).toBe("other")
    })
})

describe("seatingOf", () => {
    it("names a full flag, a match already playing and a room gone", () => {
        expect(seatingOf(new ConnectError("full", Code.ResourceExhausted))).toEqual({kind: "full"})
        expect(seatingOf(new ConnectError("started", Code.FailedPrecondition))).toEqual({kind: "started"})
        expect(seatingOf(new ConnectError("gone", Code.NotFound))).toEqual({kind: "gone"})
    })

    it("throws anything else", () => {
        expect(() => seatingOf(new ConnectError("down", Code.Unavailable))).toThrow()
    })
})

describe("listingOf", () => {
    it("reads a room of the list", () => {
        const ends = new Date("2026-12-08T12:00:00Z")
        const room = new Room({
            matchId: "m", phase: Phase.COUNTDOWN, countdownEndsAt: Timestamp.fromDate(ends), seatCount: 12,
            seatsPerNation: 3, nations: [{flag: "fr", humans: 2}], humans: 2,
        })
        expect(listingOf(room)).toEqual({
            id: "m", phase: "countdown", countdownEndsAt: ends, seatCount: 12, seatsPerNation: 3,
            nations: [{flag: "fr", humans: 2}], humans: 2,
        })
    })
})

describe("updateOf", () => {
    it("reads a state, with no seat for a caller who has none", () => {
        const state = new MatchState({matchId: "m", board: "small", phase: Phase.PLAYING, owners: new Uint8Array([0, 1]), version: 7n})
        const update = updateOf(new MatchEvent({event: {case: "state", value: state}}))
        expect(update?.kind).toBe("state")
        if (update?.kind !== "state") return
        expect(update.match.phase).toBe("playing")
        expect(update.match.version).toBe(7)
        expect(update.match.you).toBeUndefined()
    })

    it("reads the caller's seat", () => {
        const state = new MatchState({matchId: "m", phase: Phase.COUNTDOWN, you: 0})
        const update = updateOf(new MatchEvent({event: {case: "state", value: state}}))
        expect(update?.kind === "state" && update.match.you).toBe(0)
    })

    it("reads a take", () => {
        const update = updateOf(new MatchEvent({event: {case: "tileTaken", value: {tile: 3, owner: 2, version: 9n}}}))
        expect(update).toEqual({kind: "take", take: {tile: 3, owner: 2, version: 9}})
    })

    it("skips a heartbeat", () => {
        expect(updateOf(new MatchEvent({event: {case: "heartbeat", value: {}}}))).toBeUndefined()
    })
})
