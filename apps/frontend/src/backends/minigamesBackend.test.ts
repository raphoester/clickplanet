import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import {ConnectMinigamesBackend} from "./minigamesBackend.ts"
import {WatchRefused} from "./minigames.ts"
import {SessionProvider} from "./session.ts"
import {MinigameService} from "../gen/grpc/minigames/v1/minigames_connect.ts"
import {MinigameEvent as MinigameEventPb} from "../gen/grpc/minigames/v1/minigames_pb.ts"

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

describe("watching a match", () => {
    beforeEach(() => vi.useFakeTimers())
    afterEach(() => vi.useRealTimers())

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
    it("keeps the active hook, wall side and winning trail for a late spectator", async () => {
        const state = {carrier: 0, hook: {x: 5, y: 4}, pilots: [{side: -1}], trailCount: 1}
        const trail = [{x: 2, y: 1}, {x: 2, y: 3}]
        const watchMatch = async function* (_request: unknown, options: {signal: AbortSignal}) {
            yield new MinigameEventPb({event: {case: "flagMatch", value: {
                matchId: "flag-1", watching: true, pilots: [{team: 0}], teams: [{countryId: "fr"}],
                state, trail: [state.hook], rules: {speed: 10.5, roundSeconds: 120},
            }}})
            yield new MinigameEventPb({event: {case: "flagTick", value: {state, watchers: 4, time: 90}}})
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
                game: "flag", watching: true, trail: [state.hook], state: {pilots: [{side: -1}]},
            }})
            expect(receive.mock.calls[1][0]).toMatchObject({kind: "tick", tick: {game: "flag", watchers: 4, state}})
            expect(receive.mock.calls[2][0]).toMatchObject({kind: "over", over: {
                standings: [{country: "fr", flagTrail: trail, tiles: 4, kills: 2}],
            }})
        } finally {
            stop()
        }
    })
})
