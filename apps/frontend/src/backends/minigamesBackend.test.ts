import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import {ConnectMinigamesBackend} from "./minigamesBackend.ts"
import {WatchRefused} from "./minigames.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {MinigameService} from "../gen/grpc/minigames/v1/minigames_connect.ts"
import {FlagPickupKind, MinigameEvent as MinigameEventPb} from "../gen/grpc/minigames/v1/minigames_pb.ts"

const session = (): SessionProvider => ({token: vi.fn(async () => "token-1"), held: vi.fn(() => "token-1"), identity: vi.fn(async () => "token-1"), heldIdentity: vi.fn(() => "token-1"), invalidate: vi.fn()})

function backendOf(...asks: ("missing" | "word" | "word then missing" | ConnectError)[]) {
    const watchMatch = vi.fn(async function* (_request: unknown, options: {signal: AbortSignal}) {
        const ask = asks[Math.min(watchMatch.mock.calls.length - 1, asks.length - 1)]
        if (ask instanceof ConnectError) throw ask
        if (ask === "missing") throw new ConnectError("no such match", Code.NotFound)
        yield new MinigameEventPb()
        if (ask === "word then missing") throw new ConnectError("no such match", Code.NotFound)
        await new Promise((resolve) => options.signal.addEventListener("abort", resolve))
    })
    const client = {watchMatch} as unknown as PromiseClient<typeof MinigameService>
    return {backend: new ConnectMinigamesBackend(client, session()), watchMatch}
}

describe("the pilot stream", () => {
    it("waits for a heartbeat after the rooms on the same connection before reporting a missing match", async () => {
        vi.useFakeTimers()
        const beat = new MinigameEventPb({event: {case: "heartbeat", value: {}}})
        const rooms = new MinigameEventPb({event: {case: "practice", value: {}}})
        const match = new MinigameEventPb({event: {case: "planeMatch", value: {matchId: "m"}}})
        let attempt = 0
        const listenForEvents = async function* () {
            const n = ++attempt
            yield beat
            yield rooms
            if (n === 1) return
            if (n === 2) {
                await new Promise(resolve => setTimeout(resolve, 5_000))
                yield match
                yield rooms
            }
            yield beat
            yield beat
        }
        const backend = new ConnectMinigamesBackend({listenForEvents} as unknown as PromiseClient<typeof MinigameService>, session())
        const kinds: string[] = []
        const stop = backend.follow(event => kinds.push(event.kind))
        try {
            await vi.advanceTimersByTimeAsync(5_999)
            expect(kinds).toEqual(["practice", "practice", "match", "practice"])
            await vi.advanceTimersByTimeAsync(1)
            expect(kinds.slice(4)).toEqual(["practice", "noMatch"])
        } finally {
            stop()
            vi.useRealTimers()
        }
    })
})

describe("reporting a match", () => {
    it("uses only the held session and makes a single attempt through the quiet client", async () => {
        const held = session()
        const reportMatchStats = vi.fn().mockRejectedValue(new Error("offline"))
        const client = {} as PromiseClient<typeof MinigameService>
        const backend = new ConnectMinigamesBackend(client, held, {reportMatchStats})
        const stats = {
            matchId: "round", touch: true, playedSeconds: 30, hiddenSeconds: 1.5,
            rttP50Ms: 42, rttP95Ms: 99, tickGapP50Ms: 33, tickGapP95Ms: 50, tickGapMaxMs: 341,
            tickGapsOver100Ms: 2, tickGapsOver250Ms: 1, fpsP50: 60, fpsP5: 30, framesOver50Ms: 12,
            knocks: 10, corrections: 3, correctionP50Tiles: 0.05, correctionP95Tiles: 0.1, correctionMaxTiles: 0.2, extrapolatedShare: 0.1, frozenShare: 0.05,
        }
        await expect(backend.reportMatchStats(stats)).rejects.toThrow("offline")
        expect(reportMatchStats).toHaveBeenCalledWith(stats, {headers: {[SESSION_HEADER]: "token-1"}})
        vi.mocked(held.heldIdentity).mockReturnValue(undefined)
        await backend.reportMatchStats(stats)
        expect(reportMatchStats).toHaveBeenCalledTimes(1)
        expect(held.token).not.toHaveBeenCalled()
    })
})

describe("watching a match", () => {
    beforeEach(() => vi.useFakeTimers())
    afterEach(() => vi.useRealTimers())

    it("encodes one optional activation with each Flag Chase heading", async () => {
        const sendFlagInputs = vi.fn()
        const backend = new ConnectMinigamesBackend({sendFlagInputs} as unknown as PromiseClient<typeof MinigameService>, session())
        await backend.sendFlagInputs("round", [
            {seq: 2, want: 1}, {seq: 3, want: 2, activate: "gust"},
            {seq: 4, want: 0, activate: "shield"}, {seq: 5, want: -1, activate: "fire"},
        ])
        expect(sendFlagInputs.mock.calls[0][0]).toEqual({matchId: "round", commands: [
            {seq: 2, want: 1}, {seq: 3, want: 2, activate: FlagPickupKind.GUST},
            {seq: 4, want: 0, activate: FlagPickupKind.SHIELD}, {seq: 5, want: -1, activate: FlagPickupKind.FIRE},
        ]})
    })

    it("asks again for a match not found before any word of it, as a clash plays a moment before its match is seated", async () => {
        const {backend, watchMatch} = backendOf("missing", "missing", "word")
        const refused = vi.fn()
        const stop = backend.watch("m-1", () => {}, refused)

        await vi.advanceTimersByTimeAsync(5_000)

        expect(watchMatch).toHaveBeenCalledTimes(3)
        expect(refused).not.toHaveBeenCalled()
        stop()
    })

    it("says a match never found is over after three asks", async () => {
        const {backend, watchMatch} = backendOf("missing")
        const refused = vi.fn()
        backend.watch("m-1", () => {}, refused)

        await vi.advanceTimersByTimeAsync(60_000)

        expect(watchMatch).toHaveBeenCalledTimes(3)
        expect(refused.mock.calls).toEqual([[new WatchRefused("over")]])
    })

    it("says a match is over at once when it is not found after a word of it", async () => {
        const {backend, watchMatch} = backendOf("word then missing")
        const refused = vi.fn()
        backend.watch("m-1", () => {}, refused)

        await vi.advanceTimersByTimeAsync(60_000)

        expect(watchMatch).toHaveBeenCalledTimes(1)
        expect(refused.mock.calls).toEqual([[new WatchRefused("over")]])
    })

    it("names why the server refused, in a line of its own", async () => {
        const refusals = [
            [new ConnectError("this match has as many watchers as it takes", Code.ResourceExhausted), "full"],
            [new ConnectError("this address holds as many watches as it takes", Code.ResourceExhausted), "network"],
            [new ConnectError("too many matches opened to watch in a second", Code.ResourceExhausted), "busy"],
            [new ConnectError("this account opened a newer watch", Code.Aborted), "elsewhere"],
            [new ConnectError("a pilot of this match", Code.FailedPrecondition), "pilot"],
        ] as const
        for (const [error, reason] of refusals) {
            const {backend} = backendOf(error)
            const refused = vi.fn()
            backend.watch("m-1", () => {}, refused)

            await vi.advanceTimersByTimeAsync(1_000)

            expect(refused.mock.calls).toEqual([[new WatchRefused(reason)]])
        }
    })
})

describe("Flag Chase stream", () => {
    it("keeps the hook, wall side, pickups, timed effects and winning trail for a late spectator", async () => {
        const state = {carrier: 0, hook: {x: 5, y: 4}, trailCount: 1}
        const gust = {x: -3.25, y: 12}
        const shields = [{x: 0, y: 7.25}, {x: 2, y: -5}]
        const volley = {x: 2.5, y: -4}
        const available = {
            ...state, gust, shields, volley,
            additional: [{carrier: 1, hook: gust, trailCount: 1, trail: [gust]}],
            pilots: [{side: -1}, {gustUntil: 90.75, pickupTick: 2670, pickupKind: FlagPickupKind.GUST}],
        }
        const active = {
            ...state, gustUntil: 91.25,
            pilots: [
                {side: -1, gustCharges: 2, shieldCharges: 4, fireCharges: 1, gustUntil: 91.25, shieldUntil: 92.5, pickupTick: 2698, pickupKind: FlagPickupKind.SHIELD},
                {gustUntil: 90.75, fireUntil: 95, pickupTick: 2700, pickupKind: FlagPickupKind.FIRE},
            ],
            shots: [{x: 7.5, y: -4, heading: -0.5, owner: 1, until: 91.25}],
        }
        const trail = [{x: 2, y: 1}, {x: 2, y: 3}]
        const watchMatch = async function* (_request: unknown, options: {signal: AbortSignal}) {
            yield new MinigameEventPb({event: {case: "flagMatch", value: {
                matchId: "flag-1", watching: true, pilots: [{team: 0}, {team: 1}], teams: [{countryId: "fr"}, {countryId: "jp"}],
                time: 89.5, state: available, trail: [state.hook], rules: {speed: 10.5, roundSeconds: 120},
            }}})
            yield new MinigameEventPb({event: {case: "flagTick", value: {
                state: active, watchers: 4, time: 90,
            }}})
            yield new MinigameEventPb({event: {case: "matchOver", value: {
                matchId: "flag-1", standings: [{countryId: "fr", kills: 2, tiles: 4, flagTrail: trail}],
            }}})
            await new Promise((resolve) => options.signal.addEventListener("abort", resolve))
        }
        const backend = new ConnectMinigamesBackend({watchMatch} as unknown as PromiseClient<typeof MinigameService>, session())
        const receive = vi.fn()
        const stop = backend.watch("flag-1", receive, vi.fn())
        try {
            await vi.waitFor(() => expect(receive).toHaveBeenCalledTimes(3))
            expect(receive.mock.calls[0][0]).toMatchObject({kind: "match", match: {
                game: "flag", watching: true, trail: [state.hook],
                state: {...available, shots: [], pilots: [
                    {side: -1, shieldUntil: 0, gustUntil: 0, pickupTick: 0, pickupKind: undefined},
                    {fireUntil: 0, gustUntil: 90.75, pickupTick: 2670, pickupKind: "gust"},
                ]},
            }})
            expect(receive.mock.calls[1][0]).toMatchObject({kind: "tick", tick: {
                game: "flag", watchers: 4,
                state: {...state, gust: undefined, shields: [], volley: undefined, shots: active.shots, pilots: [
                    {...active.pilots[0], pickupKind: "shield"},
                    {...active.pilots[1], pickupKind: "fire"},
                ]},
            }})
            expect(receive.mock.calls[1][0].tick.state).not.toHaveProperty("gustUntil")
            expect(receive.mock.calls[2][0]).toMatchObject({kind: "over", over: {
                standings: [{country: "fr", flagTrail: trail, tiles: 4, kills: 2}],
            }})
        } finally {
            stop()
        }
    })
})
