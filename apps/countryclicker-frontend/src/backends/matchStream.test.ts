import {Code, ConnectError} from "@connectrpc/connect"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {type Match, type Result, showsResult, withDropped, withLoot, withTake} from "../domain/match.ts"
import {
    BoxesDropped,
    MatchEnded,
    MatchEvent,
    MatchState,
    Phase,
    Seat,
    SeatResult,
    Standing,
    TileTaken,
} from "../gen/grpc/matches/v1/matches_pb.ts"
import {SILENCE_LIMIT_MS, WAKE_QUIET_MS, type Wakeups} from "@clickplanet/net/transport.ts"
import {listenToMatch, type MatchUpdate} from "./backends.ts"

type Opened = {signal: AbortSignal, push: (event: MatchEvent) => void, fail: (error: unknown) => void}

// The server's stream, opened as many times as the page asks: each opening is fed by the test.
function fakeServer() {
    const opened: Opened[] = []
    const open = (signal: AbortSignal): AsyncIterable<MatchEvent> => {
        const queue: MatchEvent[] = []
        let wake: (() => void) | undefined
        let done = false
        let failure: unknown
        const nudge = () => {
            wake?.()
            wake = undefined
        }
        opened.push({
            signal,
            push: (event) => {
                queue.push(event)
                nudge()
            },
            fail: (error) => {
                failure = error
                nudge()
            },
        })
        signal.addEventListener("abort", () => {
            done = true
            nudge()
        })
        return {
            async* [Symbol.asyncIterator]() {
                for (; ;) {
                    while (queue.length > 0) yield queue.shift() as MatchEvent
                    if (failure !== undefined) throw failure
                    if (done) return
                    await new Promise<void>((resolve) => {
                        wake = resolve
                    })
                }
            },
        }
    }
    return {open, opened, latest: () => opened[opened.length - 1]}
}

function fakeWakeups() {
    let listener: (() => void) | undefined
    const wakeups: Wakeups = (wake) => {
        listener = wake
        return () => {
            listener = undefined
        }
    }
    return {wakeups, wake: () => listener?.()}
}

// What the page keeps of the stream, as App.tsx does: the match, and the result once told.
function page() {
    let match: Match | undefined
    let result: Result | undefined
    return {
        take(update: MatchUpdate) {
            if (update.kind === "state") match = update.match
            if (update.kind === "take" && match !== undefined) match = withTake(match, update.take)
            if (update.kind === "dropped" && match !== undefined) match = withDropped(match, update.tiles)
            if (update.kind === "loot" && match !== undefined) match = withLoot(match, update.loot)
            if (update.kind === "ended") result = update.result
        },
        match: () => match,
        result: () => result,
    }
}

const YOU = new Seat({index: 0, name: "Guest 1", nation: 0})

function state(phase: Phase, version: bigint, owners: number[], boxes: number[]): MatchEvent {
    return new MatchEvent({
        event: {
            case: "state",
            value: new MatchState({matchId: "m", board: "d100", phase, owners: new Uint8Array(owners), boxes, version, seats: [YOU], you: 0}),
        },
    })
}

function dropped(tiles: number[]): MatchEvent {
    return new MatchEvent({event: {case: "boxesDropped", value: new BoxesDropped({tiles})}})
}

function taken(tile: number, owner: number, version: bigint): MatchEvent {
    return new MatchEvent({event: {case: "tileTaken", value: new TileTaken({tile, owner, version})}})
}

function ended(): MatchEvent {
    return new MatchEvent({
        event: {
            case: "ended",
            value: new MatchEnded({
                winner: 1,
                ranking: [new Standing({nation: 1, tiles: 3, flag: "de"}), new Standing({nation: 0, tiles: 0, flag: "fr"})],
                seats: [new SeatResult({seat: 0, name: "Guest 1", nation: 0, taken: 2, nationRank: 1, matchRank: 2})],
                you: 0,
            }),
        },
    })
}

const settle = () => vi.advanceTimersByTimeAsync(0)

// The page put away: its timers stop, and the clock goes on.
const away = (ms: number) => vi.setSystemTime(Date.now() + ms)

describe("a match's stream after the page was away", () => {
    beforeEach(() => {
        vi.useFakeTimers()
        vi.spyOn(console, "warn").mockImplementation(() => {})
    })
    afterEach(() => {
        vi.useRealTimers()
        vi.restoreAllMocks()
    })

    function playing() {
        const server = fakeServer()
        const {wakeups, wake} = fakeWakeups()
        const shown = page()
        const onGone = vi.fn()
        const onResumed = vi.fn()
        const stop = listenToMatch(server.open, shown.take, {onResumed, onGone}, wakeups)
        return {server, wake, shown, onGone, onResumed, stop}
    }

    it("shows the result of a match that ended while it was away", async () => {
        const {server, wake, shown, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2, 0, 0], [3]))
        server.latest().push(dropped([4]))
        await settle()
        expect(shown.match()?.boxes).toEqual(new Set([3, 4]))

        away(3 * 60_000)
        wake()
        expect(server.opened).toHaveLength(2)
        expect(server.opened[0].signal.aborted).toBe(true)
        server.latest().push(state(Phase.ENDED, 9n, [2, 2, 2, 0], []))
        server.latest().push(ended())
        await settle()

        expect(shown.match()?.phase).toBe("ended")
        expect(shown.match()?.boxes.size).toBe(0)
        expect(showsResult(shown.result(), shown.match())).toBe(true)
        stop()
    })

    it("shows the match as it is now when it still plays", async () => {
        const {server, wake, shown, onResumed, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2, 0, 0], [3, 4]))
        await settle()

        away(3 * 60_000)
        wake()
        server.latest().push(state(Phase.PLAYING, 9n, [2, 2, 1, 0], [4]))
        server.latest().push(taken(4, 1, 10n))
        await settle()
        expect(onResumed).toHaveBeenCalledTimes(1)

        const now = shown.match()
        expect(now?.phase).toBe("playing")
        expect([...now?.owners ?? []]).toEqual([2, 2, 1, 1])
        expect(now?.boxes).toEqual(new Set([4]))
        expect(now?.version).toBe(10)
        expect(shown.result()).toBeUndefined()
        stop()
    })

    it("reopens after a few seconds away too: a phone cuts the socket without a word", async () => {
        const {server, wake, shown, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2, 0, 0], [3]))
        await settle()

        away(5000)
        wake()
        wake()
        expect(server.opened).toHaveLength(2)
        server.latest().push(state(Phase.PLAYING, 6n, [1, 2, 2, 0], []))
        await settle()

        expect(shown.match()?.version).toBe(6)
        stop()
    })

    it("leaves a stream that talked a moment ago alone", async () => {
        const {server, wake, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2], []))
        await settle()

        await vi.advanceTimersByTimeAsync(WAKE_QUIET_MS - 1)
        wake()

        expect(server.opened).toHaveLength(1)
        stop()
    })

    it("says the room is gone, once, and asks for it no more", async () => {
        const {server, wake, onGone, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2], []))
        await settle()

        away(3 * 60_000)
        wake()
        server.latest().fail(new ConnectError("no such room", Code.NotFound))
        await settle()

        expect(onGone).toHaveBeenCalledTimes(1)
        await vi.advanceTimersByTimeAsync(120_000)
        wake()
        expect(server.opened).toHaveLength(2)
        stop()
    })

    it("opens a stream that went silent again by itself, the page still shown", async () => {
        const {server, shown, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2], []))
        await settle()

        await vi.advanceTimersByTimeAsync(SILENCE_LIMIT_MS)
        expect(server.opened).toHaveLength(2)
        server.latest().push(state(Phase.ENDED, 5n, [1, 2], []))
        server.latest().push(ended())
        await settle()

        expect(showsResult(shown.result(), shown.match())).toBe(true)
        stop()
    })

    it("opens the stream again after a drop, and takes the state it sends", async () => {
        const {server, shown, onGone, stop} = playing()
        server.latest().push(state(Phase.PLAYING, 4n, [1, 2], [1]))
        await settle()

        server.latest().fail(new ConnectError("the network went", Code.Unavailable))
        await vi.advanceTimersByTimeAsync(500)
        expect(server.opened).toHaveLength(2)
        server.latest().push(state(Phase.PLAYING, 6n, [2, 2], []))
        await settle()

        expect(onGone).not.toHaveBeenCalled()
        expect([...shown.match()?.owners ?? []]).toEqual([2, 2])
        expect(shown.match()?.boxes.size).toBe(0)
        stop()
    })
})
