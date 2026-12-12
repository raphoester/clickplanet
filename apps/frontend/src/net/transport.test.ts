import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError, createPromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {Message} from "@bufbuild/protobuf"
import {ClickService} from "../gen/grpc/planet/v1/planet_connect.ts"
import {ClickResponse} from "../gen/grpc/planet/v1/planet_pb.ts"
import {ScoringService} from "../gen/grpc/scoring/v1/scoring_connect.ts"
import {GetScoresResponse} from "../gen/grpc/scoring/v1/scoring_pb.ts"
import {openStream, retrying, retryingAtOnce, SILENCE_LIMIT_MS, WAKE_QUIET_MS, Wakeups} from "@clickplanet/net/transport.ts"

type Opened<T> = {
    signal: AbortSignal
    push: (value: T) => void
    end: () => void
    fail: (error: unknown) => void
}

function fakeSource<T>() {
    const opened: Opened<T>[] = []

    const open = (signal: AbortSignal): AsyncIterable<T> => {
        const queue: T[] = []
        let wake: (() => void) | undefined
        let done = false
        let failure: unknown

        const nudge = () => {
            wake?.()
            wake = undefined
        }

        const handle: Opened<T> = {
            signal,
            push: (value) => {
                queue.push(value)
                nudge()
            },
            end: () => {
                done = true
                nudge()
            },
            fail: (error) => {
                failure = error
                done = true
                nudge()
            },
        }

        opened.push(handle)
        signal.addEventListener("abort", handle.end)

        return {
            async* [Symbol.asyncIterator]() {
                for (; ;) {
                    while (queue.length > 0) yield queue.shift() as T
                    if (failure !== undefined) throw failure
                    if (done) return
                    await new Promise<void>(resolve => {
                        wake = resolve
                    })
                }
            },
        }
    }

    return {
        open,
        opened,
        latest: () => opened[opened.length - 1],
    }
}

function fakeWakeups() {
    let listener: (() => void) | undefined

    const wakeups: Wakeups = (wake) => {
        listener = wake
        return () => {
            listener = undefined
        }
    }

    return {
        wakeups,
        wake: () => listener?.(),
    }
}

describe("openStream", () => {
    beforeEach(() => vi.useFakeTimers())

    afterEach(() => {
        vi.useRealTimers()
        vi.restoreAllMocks()
    })

    const settle = () => vi.advanceTimersByTimeAsync(0)

    it("opens once and forwards what arrives", async () => {
        const source = fakeSource<string>()
        const received: string[] = []

        openStream(source.open, m => received.push(m), "test")
        await settle()

        expect(source.opened).toHaveLength(1)

        source.latest().push("one")
        source.latest().push("two")
        await settle()

        expect(received).toEqual(["one", "two"])
    })

    it("reopens after the stream ends", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test")
        await settle()

        source.latest().end()
        await vi.advanceTimersByTimeAsync(500)

        expect(source.opened).toHaveLength(2)
    })

    it("reopens after the stream fails", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})

        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test")
        await settle()

        source.latest().fail(new Error("connection reset"))
        await vi.advanceTimersByTimeAsync(500)

        expect(source.opened).toHaveLength(2)
    })

    it("stops for good on a refusal it is told to stop on, and says so once", async () => {
        const source = fakeSource<string>()
        const {wakeups, wake} = fakeWakeups()
        const onStopped = vi.fn()
        openStream(source.open, () => {}, "test", {
            wakeups,
            stopsOn: (e) => e instanceof ConnectError && e.code === Code.FailedPrecondition,
            onStopped,
        })
        await settle()

        source.latest().fail(new ConnectError("not in this room", Code.FailedPrecondition))
        await vi.advanceTimersByTimeAsync(SILENCE_LIMIT_MS * 10)
        wake()
        await settle()

        expect(source.opened).toHaveLength(1)
        expect(source.opened[0].signal.aborted).toBe(true)
        expect(onStopped).toHaveBeenCalledOnce()
    })

    it("still reopens after a failure it is not told to stop on", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})

        const source = fakeSource<string>()
        const onStopped = vi.fn()
        openStream(source.open, () => {}, "test", {
            stopsOn: (e) => e instanceof ConnectError && e.code === Code.FailedPrecondition,
            onStopped,
        })
        await settle()

        source.latest().fail(new ConnectError("connection reset", Code.Unavailable))
        await vi.advanceTimersByTimeAsync(500)

        expect(source.opened).toHaveLength(2)
        expect(onStopped).not.toHaveBeenCalled()
    })

    it("aborts a stream that failed, so its fetch does not stay open", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})

        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test")
        await settle()

        source.latest().fail(new Error("protocol error"))
        await settle()

        expect(source.opened[0].signal.aborted).toBe(true)
    })

    it("drops a message it cannot handle and keeps the stream", async () => {
        const errors = vi.spyOn(console, "error").mockImplementation(() => {})

        const source = fakeSource<string>()
        const received: string[] = []
        openStream(source.open, m => {
            if (m === "unknown kind") throw new Error("the turn has a kind this build does not know: 3")
            received.push(m)
        }, "test")
        await settle()

        source.latest().push("unknown kind")
        source.latest().push("heartbeat")
        await vi.advanceTimersByTimeAsync(30_000)

        expect(received).toEqual(["heartbeat"])
        expect(source.opened).toHaveLength(1)
        expect(source.latest().signal.aborted).toBe(false)
        expect(errors).toHaveBeenCalledOnce()
    })

    it("backs off exponentially while the backend stays down", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test")
        await settle()

        const delays = [500, 1000, 2000, 4000]
        for (const [i, delay] of delays.entries()) {
            source.latest().end()
            await settle()

            await vi.advanceTimersByTimeAsync(delay - 1)
            expect(source.opened, `retry ${i} fired early`).toHaveLength(i + 1)

            await vi.advanceTimersByTimeAsync(1)
            expect(source.opened, `retry ${i} did not fire`).toHaveLength(i + 2)
        }
    })

    it("caps the backoff", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test")
        await settle()

        for (let i = 0; i < 20; i++) {
            source.latest().end()
            await vi.advanceTimersByTimeAsync(30_000)
        }

        const before = source.opened.length
        source.latest().end()
        await vi.advanceTimersByTimeAsync(30_000)

        expect(source.opened).toHaveLength(before + 1)
    })

    it("resets the backoff once a message has come down the stream", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test")
        await settle()

        source.latest().end()
        await vi.advanceTimersByTimeAsync(500)
        source.latest().end()
        await vi.advanceTimersByTimeAsync(1000)

        source.latest().push("alive")
        await settle()

        const before = source.opened.length
        source.latest().end()
        await vi.advanceTimersByTimeAsync(500)

        expect(source.opened).toHaveLength(before + 1)
    })

    it("aborts the open stream when the caller stops listening", async () => {
        const source = fakeSource<string>()
        const close = openStream(source.open, () => {}, "test")
        await settle()

        expect(source.latest().signal.aborted).toBe(false)

        close()
        expect(source.latest().signal.aborted).toBe(true)
    })

    it("ignores buffered messages from an attempt replaced on wake", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        const seen: string[] = []
        const stop = openStream(source.open, m => seen.push(m), "test", {
            wakeups: page.wakeups, onResumed: () => seen.push("resumed"),
        })
        source.latest().push("first")
        await settle()

        vi.setSystemTime(Date.now() + SILENCE_LIMIT_MS)
        source.latest().push("late")
        page.wake()
        source.latest().push("current")
        await settle()

        expect(seen).toEqual(["first", "resumed", "current"])
        expect(vi.getTimerCount()).toBe(1)
        stop()
        expect(vi.getTimerCount()).toBe(0)
    })

    it("drops the remainder of a buffered batch when its handler stops listening", async () => {
        const source = fakeSource<string>()
        const seen: string[] = []
        const stop = openStream(source.open, message => {
            seen.push(message)
            stop()
        }, "test")
        source.latest().push("last")
        source.latest().push("stale")
        await settle()

        expect(seen).toEqual(["last"])
        expect(vi.getTimerCount()).toBe(0)
    })

    it("opens only once if subscribing to wakeups immediately reports a visible page", () => {
        const source = fakeSource<string>()
        const stop = openStream(source.open, () => {}, "test", {wakeups: wake => {
            wake()
            return () => {}
        }})
        expect(source.opened).toHaveLength(1)
        stop()
        expect(source.latest().signal.aborted).toBe(true)
        expect(vi.getTimerCount()).toBe(0)
    })

    it("does not reopen after the caller stops listening", async () => {
        const source = fakeSource<string>()
        const close = openStream(source.open, () => {}, "test")
        await settle()

        close()
        await vi.advanceTimersByTimeAsync(60_000)

        expect(source.opened).toHaveLength(1)
    })

    it("cancels a reopen that was already scheduled", async () => {
        const source = fakeSource<string>()
        const close = openStream(source.open, () => {}, "test")
        await settle()

        source.latest().end()
        await settle()
        close()

        await vi.advanceTimersByTimeAsync(60_000)

        expect(source.opened).toHaveLength(1)
    })

    it("does not report the caller's own cancellation as a failure", async () => {
        const errors = vi.spyOn(console, "error").mockImplementation(() => {})

        const source = fakeSource<string>()
        const close = openStream(source.open, () => {}, "test")
        await settle()

        source.latest().fail(new Error("aborted"))
        close()
        await vi.advanceTimersByTimeAsync(60_000)

        expect(errors).not.toHaveBeenCalled()
        expect(source.opened).toHaveLength(1)
    })
    it("tells the caller when a stream that was live comes back", async () => {
        const source = fakeSource<string>()
        const seen: string[] = []

        openStream(source.open, m => seen.push(m), "test", {onResumed: () => seen.push("resumed")})
        await settle()

        source.latest().push("one")
        await settle()
        source.latest().end()
        await vi.advanceTimersByTimeAsync(500)
        source.latest().push("two")
        await settle()

        expect(seen).toEqual(["one", "resumed", "two"])
    })

    it("does not call a stream that was never live resumed", async () => {
        const source = fakeSource<string>()
        const onResumed = vi.fn()

        openStream(source.open, () => {}, "test", {onResumed})
        await settle()

        source.latest().end()
        await vi.advanceTimersByTimeAsync(500)
        source.latest().push("first")
        await settle()

        expect(onResumed).not.toHaveBeenCalled()
    })

    it("reopens a stream that has gone silent", async () => {
        const source = fakeSource<string>()
        const onResumed = vi.fn()

        openStream(source.open, () => {}, "test", {onResumed, wakeups: fakeWakeups().wakeups})
        await settle()

        source.latest().push("alive")
        await vi.advanceTimersByTimeAsync(SILENCE_LIMIT_MS)

        expect(source.opened).toHaveLength(2)
        expect(source.opened[0].signal.aborted).toBe(true)

        source.latest().push("back")
        await settle()

        expect(onResumed).toHaveBeenCalledOnce()
    })

    it("keeps a stream that keeps hearing from the server", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test", {wakeups: fakeWakeups().wakeups})
        await settle()

        for (let i = 0; i < 6; i++) {
            source.latest().push("heartbeat")
            await vi.advanceTimersByTimeAsync(30_000)
        }

        expect(source.opened).toHaveLength(1)
    })

    it("retries at once on a wake instead of waiting out the backoff", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups})
        await settle()

        for (let i = 0; i < 5; i++) {
            source.latest().end()
            await vi.advanceTimersByTimeAsync(30_000)
        }
        source.latest().end()
        await settle()

        const before = source.opened.length
        page.wake()
        await settle()

        expect(source.opened).toHaveLength(before + 1)
    })

    it("reopens on a wake a stream that heard nothing while the page was frozen", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups})
        await settle()

        source.latest().push("alive")
        await settle()
        vi.setSystemTime(Date.now() + SILENCE_LIMIT_MS)

        page.wake()
        await settle()

        expect(source.opened).toHaveLength(2)
        expect(source.opened[0].signal.aborted).toBe(true)
    })

    it("leaves a healthy stream alone on a wake", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups})
        await settle()

        source.latest().push("alive")
        await settle()

        page.wake()
        await settle()

        expect(source.opened).toHaveLength(1)
    })

    it("leaves a stream silent for less than the limit alone on a wake", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups})
        await settle()

        source.latest().push("alive")
        await settle()
        vi.setSystemTime(Date.now() + SILENCE_LIMIT_MS - 1)

        page.wake()
        await settle()

        expect(source.opened).toHaveLength(1)
    })

    it("reopens on every wake a stream told to, however short the silence past a second", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        const onResumed = vi.fn()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups, reopenOnWake: true, onResumed})
        await settle()

        source.latest().push("the whole state")
        await settle()
        vi.setSystemTime(Date.now() + WAKE_QUIET_MS)

        page.wake()
        await settle()

        expect(source.opened).toHaveLength(2)
        expect(source.opened[0].signal.aborted).toBe(true)

        source.latest().push("the whole state, now")
        await settle()
        expect(onResumed).toHaveBeenCalledTimes(1)
    })

    it("reopens once for the several wake-ups of one return to the page", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups, reopenOnWake: true})
        await settle()

        source.latest().push("alive")
        await settle()
        vi.setSystemTime(Date.now() + 60_000)

        page.wake()
        page.wake()
        page.wake()
        await settle()

        expect(source.opened).toHaveLength(2)
    })

    it("leaves a stream told to reopen on a wake alone when it spoke within the second", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        openStream(source.open, () => {}, "test", {wakeups: page.wakeups, reopenOnWake: true})
        await settle()

        source.latest().push("alive")
        await settle()
        vi.setSystemTime(Date.now() + WAKE_QUIET_MS - 1)

        page.wake()
        await settle()

        expect(source.opened).toHaveLength(1)
    })

    it("takes a stream that has spoken for dead after its own silence limit", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test", {wakeups: fakeWakeups().wakeups, silenceLimitMs: 15_000})
        await settle()

        source.latest().push("alive")
        await settle()
        await vi.advanceTimersByTimeAsync(14_999)
        expect(source.opened).toHaveLength(1)

        await vi.advanceTimersByTimeAsync(1)
        expect(source.opened).toHaveLength(2)
        expect(source.opened[0].signal.aborted).toBe(true)
    })

    it("gives a stream that has not spoken yet the long limit, whatever its own", async () => {
        const source = fakeSource<string>()
        openStream(source.open, () => {}, "test", {wakeups: fakeWakeups().wakeups, silenceLimitMs: 15_000})
        await settle()

        await vi.advanceTimersByTimeAsync(SILENCE_LIMIT_MS - 1)
        expect(source.opened).toHaveLength(1)

        await vi.advanceTimersByTimeAsync(1)
        expect(source.opened).toHaveLength(2)
    })

    it("stops listening for wakes once closed", async () => {
        const source = fakeSource<string>()
        const page = fakeWakeups()
        const close = openStream(source.open, () => {}, "test", {wakeups: page.wakeups})
        await settle()

        source.latest().end()
        await settle()
        close()

        page.wake()
        await settle()

        expect(source.opened).toHaveLength(1)
    })
})

describe("retrying", () => {
    beforeEach(() => {
        vi.useFakeTimers()
        vi.spyOn(console, "error").mockImplementation(() => {})
    })

    afterEach(() => {
        vi.useRealTimers()
        vi.restoreAllMocks()
    })

    const timedOut = () => new ConnectError("the operation timed out", Code.DeadlineExceeded)

    it("waits longer before each later attempt, so a dropped connection has time to come back", async () => {
        const read = vi.fn().mockRejectedValue(new ConnectError("offline", Code.Unavailable))
        const result = retrying(read, "read").catch((e: unknown) => e)

        await vi.advanceTimersByTimeAsync(0)
        expect(read).toHaveBeenCalledTimes(2)

        await vi.advanceTimersByTimeAsync(999)
        expect(read).toHaveBeenCalledTimes(2)
        await vi.advanceTimersByTimeAsync(1)
        expect(read).toHaveBeenCalledTimes(3)

        await vi.advanceTimersByTimeAsync(2_000)
        expect(read).toHaveBeenCalledTimes(4)

        await vi.advanceTimersByTimeAsync(30_000)
        expect(read).toHaveBeenCalledTimes(8)
        expect(await result).toBeInstanceOf(Error)
    })

    it("stops waiting once the caller aborts", async () => {
        const controller = new AbortController()
        const read = vi.fn().mockRejectedValue(timedOut())
        const result = retrying(read, "read", controller.signal).catch((e: unknown) => e)

        await vi.advanceTimersByTimeAsync(0)
        controller.abort()
        await vi.advanceTimersByTimeAsync(60_000)

        expect(read).toHaveBeenCalledTimes(2)
        expect(await result).toBe(controller.signal.reason)
    })

    it("does not retry an unknown error the server sent", async () => {
        const read = vi.fn().mockRejectedValue(new ConnectError("boom", Code.Unknown))

        await expect(retrying(read, "read")).rejects.toThrow(/boom/)
        expect(read).toHaveBeenCalledTimes(1)
    })

    it("does not retry an answer the server chose to send", async () => {
        const read = vi.fn().mockRejectedValue(new ConnectError("nope", Code.InvalidArgument))

        await expect(retrying(read, "read")).rejects.toThrow(/nope/)
        expect(read).toHaveBeenCalledTimes(1)
    })
})

describe("retryingAtOnce", () => {
    afterEach(() => vi.restoreAllMocks())

    it("retries at once while the server cannot be reached", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const act = vi.fn()
            .mockRejectedValueOnce(new ConnectError("offline", Code.Unavailable))
            .mockResolvedValue("done")

        expect(await retryingAtOnce(act, "act")).toBe("done")
        expect(act).toHaveBeenCalledTimes(2)
    })
})

type Reply = (init: RequestInit | undefined) => Promise<Response>

const failedFetch: Reply = async () => {
    throw new TypeError("Failed to fetch")
}

const noAnswer: Reply = (init) => new Promise((_, reject) => {
    init?.signal?.addEventListener("abort", () => reject(init.signal?.reason))
})

const gateway = (status: number): Reply => async () => new Response("", {status})

const refusal = (code: string): Reply => async () => new Response(JSON.stringify({code}), {
    status: 429,
    headers: {"content-type": "application/json"},
})

const answer = (message: Message): Reply => async () => new Response(message.toBinary(), {
    headers: {"content-type": "application/proto"},
})

const scores = answer(new GetScoresResponse())

const clicked = answer(new ClickResponse())

function network(...replies: Reply[]) {
    const sent: RequestInit[] = []
    const fetch = (_: RequestInfo | URL, init?: RequestInit) => {
        sent.push(init ?? {})
        const reply = replies[Math.min(sent.length, replies.length) - 1]
        return reply(init)
    }

    const transport = createConnectTransport({
        baseUrl: "https://api.test",
        fetch,
        useBinaryFormat: true,
        useHttpGet: true,
        defaultTimeoutMs: 20,
    })

    return {
        scoring: createPromiseClient(ScoringService, transport),
        clicks: createPromiseClient(ClickService, transport),
        sent,
    }
}

describe("retrying over connect-web", () => {
    beforeEach(() => {
        vi.spyOn(console, "error").mockImplementation(() => {})
    })

    afterEach(() => vi.restoreAllMocks())

    it("retries a read whose fetch failed", async () => {
        const {scoring, sent} = network(failedFetch, scores)

        await expect(retrying(() => scoring.getScores({}), "GetScores")).resolves.toBeInstanceOf(GetScoresResponse)
        expect(sent).toHaveLength(2)
    })

    it("retries a read that timed out", async () => {
        const {scoring, sent} = network(noAnswer, scores)

        await expect(retrying(() => scoring.getScores({}), "GetScores")).resolves.toBeInstanceOf(GetScoresResponse)
        expect(sent).toHaveLength(2)
    })

    it.each([502, 503, 504])("retries a read the gateway answered %i", async (status) => {
        const {scoring, sent} = network(gateway(status), scores)

        await expect(retrying(() => scoring.getScores({}), "GetScores")).resolves.toBeInstanceOf(GetScoresResponse)
        expect(sent).toHaveLength(2)
    })

    it("never retries a read the server refused", async () => {
        const {scoring, sent} = network(refusal("resource_exhausted"), scores)

        await expect(retrying(() => scoring.getScores({}), "GetScores"))
            .rejects.toMatchObject({code: Code.ResourceExhausted})
        expect(sent).toHaveLength(1)
    })

    it("sends a click again when its fetch failed", async () => {
        const {clicks, sent} = network(failedFetch, clicked)

        await expect(retryingAtOnce(() => clicks.click({tileId: 1, countryId: "fr"}), "click"))
            .resolves.toBeInstanceOf(ClickResponse)
        expect(sent).toHaveLength(2)
    })

    it("sends a click once when it timed out", async () => {
        const {clicks, sent} = network(noAnswer, clicked)

        await expect(retryingAtOnce(() => clicks.click({tileId: 1, countryId: "fr"}), "click"))
            .rejects.toMatchObject({code: Code.DeadlineExceeded})
        expect(sent).toHaveLength(1)
    })

    it("never sends again a click the server refused", async () => {
        const {clicks, sent} = network(refusal("resource_exhausted"), clicked)

        await expect(retryingAtOnce(() => clicks.click({tileId: 1, countryId: "fr"}), "click"))
            .rejects.toMatchObject({code: Code.ResourceExhausted})
        expect(sent).toHaveLength(1)
    })
})
