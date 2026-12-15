import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {InputsRefused, type MinigamesBackend, type PlaneCommand} from "../../../backends/minigames.ts"
import {InputSender} from "./inputs.ts"

const command = (seq: number): PlaneCommand => ({seq, steers: [seq / 10], loop: false, bombs: 0, view: seq / 30})

function backendOf(answer: () => Promise<void>) {
    const calls: {matchId: string, seqs: number[]}[] = []
    const backend: MinigamesBackend = {
        follow: () => () => {},
        watch: () => () => {},
        joinPractice: () => Promise.resolve(),
        leavePractice: () => Promise.resolve(),
        sendLoopInputs: () => Promise.resolve(),
        sendFlagInputs: () => Promise.resolve(),
        sendInputs: (matchId, commands) => {
            calls.push({matchId, seqs: commands.map((c) => c.seq)})
            return answer()
        },
    }
    return {backend, calls}
}

describe("InputSender", () => {
    beforeEach(() => {
        vi.useFakeTimers({toFake: ["setTimeout", "clearTimeout", "performance"]})
    })

    afterEach(() => {
        vi.useRealTimers()
    })

    it("sends a call every 66 ms without waiting for the calls in flight", async () => {
        const {backend, calls} = backendOf(() => new Promise(() => {}))
        const sender = new InputSender(backend, "m1")

        sender.send(command(1))
        await vi.advanceTimersByTimeAsync(40)
        sender.send(command(2))
        sender.send(command(3))
        await vi.advanceTimersByTimeAsync(40)
        sender.send(command(4))
        await vi.advanceTimersByTimeAsync(100)

        expect(calls).toEqual([{matchId: "m1", seqs: [1]}, {matchId: "m1", seqs: [2, 3]}, {matchId: "m1", seqs: [4]}])
    })

    it("holds the commands while eight calls are in flight, then sends them together", async () => {
        const answers: (() => void)[] = []
        const {backend, calls} = backendOf(() => new Promise((resolve) => {
            answers.push(resolve)
        }))
        const sender = new InputSender(backend, "m1")

        for (let seq = 1; seq <= 10; seq++) {
            sender.send(command(seq))
            await vi.advanceTimersByTimeAsync(70)
        }
        expect(calls.length).toBe(8)

        answers[0]()
        await vi.advanceTimersByTimeAsync(70)
        expect(calls.at(-1)).toEqual({matchId: "m1", seqs: [9, 10]})
    })

    it("sends at most one call every 66 ms however fast the commands come", async () => {
        const {backend, calls} = backendOf(() => Promise.resolve())
        const sender = new InputSender(backend, "m1")

        for (let seq = 1; seq <= 30; seq++) {
            sender.send(command(seq))
            await vi.advanceTimersByTimeAsync(1000 / 30)
        }

        expect(calls.length).toBeLessThanOrEqual(16)
        expect(calls.flatMap((c) => c.seqs)).toEqual(Array.from({length: calls.flatMap((c) => c.seqs).length}, (_, k) => k + 1))
    })

    it("sends nothing once stopped", async () => {
        const {backend, calls} = backendOf(() => Promise.resolve())
        const sender = new InputSender(backend, "m1")
        sender.send(command(1))
        sender.send(command(2))

        sender.stop()
        sender.send(command(3))
        await vi.advanceTimersByTimeAsync(200)

        expect(calls).toEqual([{matchId: "m1", seqs: [1]}])
    })
})

function accountOf() {
    let tokens = 10
    let filledAt = performance.now()
    return (answerMs: number): Promise<void> => {
        const now = performance.now()
        tokens = Math.min(10, tokens + (now - filledAt) / 50)
        filledAt = now
        const taken = tokens >= 1
        if (taken) tokens--
        return new Promise((resolve, reject) => setTimeout(() => taken ? resolve() : reject(new InputsRefused()), answerMs))
    }
}

class Device {
    readonly refused: number[] = []
    readonly stoodDown: number[] = []
    readonly sender: InputSender

    constructor(account: (answerMs: number) => Promise<void>, after: number, answerMs = 40) {
        const backend: MinigamesBackend = {
            follow: () => () => {},
            watch: () => () => {},
            joinPractice: () => Promise.resolve(),
            leavePractice: () => Promise.resolve(),
            sendLoopInputs: () => Promise.resolve(),
            sendFlagInputs: () => Promise.resolve(),
            sendInputs: () => account(answerMs).catch((e: unknown) => {
                this.refused.push(performance.now())
                throw e
            }),
        }
        this.sender = new InputSender(backend, "m1", () => this.stoodDown.push(performance.now()))
        let seq = 0
        setTimeout(() => setInterval(() => this.sender.send(command(++seq)), 33), after)
    }
}

const OFFSETS = [0, 9, 18, 27, 36, 45, 54, 63]

describe("InputSender beside another sender of the account", () => {
    beforeEach(() => {
        vi.useFakeTimers({toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval", "performance"]})
    })

    afterEach(() => {
        vi.useRealTimers()
    })

    const refusedSince = (devices: Device[], since: number) => devices.flatMap((d) => d.refused).filter((at) => at >= since).length

    it("never stands down alone, claimed or not", async () => {
        const account = accountOf()
        const alone = new Device(account, 0)

        await vi.advanceTimersByTimeAsync(5_000)
        alone.sender.claim()
        await vi.advanceTimersByTimeAsync(60_000)

        expect(alone.refused).toEqual([])
        expect(alone.stoodDown).toEqual([])
        expect(alone.sender.calls).toBeGreaterThan(900)
    })

    it.each(OFFSETS)("of two senders, the one refused stands down, says so once and sends no more (%i ms apart)", async (offset) => {
        const account = accountOf()
        const devices = [new Device(account, 0), new Device(account, offset)]

        await vi.advanceTimersByTimeAsync(5_000)
        const down = devices.filter((d) => d.stoodDown.length > 0)
        expect(down.length).toBeGreaterThan(0)
        const calls = down.map((d) => d.sender.calls)
        const settled = performance.now()
        await vi.advanceTimersByTimeAsync(10_000)

        expect(devices.map((d) => d.stoodDown.length <= 1)).toEqual([true, true])
        expect(down.map((d) => d.sender.calls)).toEqual(calls)
        expect(refusedSince(devices, settled)).toBe(0)
    })

    it("stands both down when the refusals reach both before either stops; a tap then flies from that one", async () => {
        const account = accountOf()
        const near = new Device(account, 0)
        const far = new Device(account, 36, 200)

        await vi.advanceTimersByTimeAsync(5_000)
        expect([near.stoodDown.length, far.stoodDown.length]).toEqual([1, 1])
        const calls = [near.sender.calls, far.sender.calls]
        await vi.advanceTimersByTimeAsync(5_000)
        expect([near.sender.calls, far.sender.calls]).toEqual(calls)

        const tappedAt = performance.now()
        far.sender.claim()
        await vi.advanceTimersByTimeAsync(20_000)

        expect([near.stoodDown.length, far.stoodDown.length]).toEqual([1, 1])
        expect(near.sender.calls).toBe(calls[0])
        expect(far.sender.calls).toBeGreaterThan(calls[1] + 250)
        expect(refusedSince([near, far], tappedAt)).toBe(0)
    })

    it.each(OFFSETS)("a tap flies from that sender and the other one stands down (%i ms apart)", async (offset) => {
        const account = accountOf()
        const tapped = new Device(account, 0)
        const other = new Device(account, offset)
        tapped.sender.standDown()
        await vi.advanceTimersByTimeAsync(2_000)

        const tappedAt = performance.now()
        tapped.sender.claim()
        await vi.advanceTimersByTimeAsync(10_000)

        expect(tapped.stoodDown).toEqual([])
        expect(other.stoodDown.length).toBe(1)
        expect(other.stoodDown[0] - tappedAt).toBeLessThan(2_000)
        const calls = [tapped.sender.calls, other.sender.calls]
        const settled = performance.now()
        await vi.advanceTimersByTimeAsync(10_000)
        expect(tapped.sender.calls).toBeGreaterThan(calls[0] + 100)
        expect(other.sender.calls).toBe(calls[1])
        expect(refusedSince([tapped, other], settled)).toBe(0)
    })

    it.each(OFFSETS)("the last tap flies, and the plane never bounces between the two (%i ms apart)", async (offset) => {
        const account = accountOf()
        const a = new Device(account, 0)
        const b = new Device(account, offset)
        a.sender.standDown()
        await vi.advanceTimersByTimeAsync(2_000)

        a.sender.claim()
        await vi.advanceTimersByTimeAsync(6_000)
        expect([a.stoodDown.length, b.stoodDown.length]).toEqual([0, 1])
        b.sender.claim()
        await vi.advanceTimersByTimeAsync(6_000)
        expect([a.stoodDown.length, b.stoodDown.length]).toEqual([1, 1])
        a.sender.claim()
        await vi.advanceTimersByTimeAsync(1_000)
        b.sender.claim()
        await vi.advanceTimersByTimeAsync(10_000)
        expect([a.stoodDown.length, b.stoodDown.length]).toEqual([2, 2])

        const calls = [a.sender.calls, b.sender.calls]
        const settled = performance.now()
        await vi.advanceTimersByTimeAsync(30_000)
        expect([a.stoodDown.length, b.stoodDown.length]).toEqual([2, 2])
        expect(a.sender.calls).toBe(calls[0])
        expect(b.sender.calls).toBeGreaterThan(calls[1] + 400)
        expect(refusedSince([a, b], settled)).toBe(0)
    })
})

describe("InputSender's idle call", () => {
    beforeEach(() => {
        vi.useFakeTimers({toFake: ["setTimeout", "clearTimeout", "performance"]})
    })

    afterEach(() => {
        vi.useRealTimers()
    })

    it("sends one empty call after a second without a call, and times it apart from the game's round trip", async () => {
        const {backend, calls} = backendOf(() => new Promise((resolve) => setTimeout(resolve, 40)))
        const sender = new InputSender(backend, "m1")

        sender.send(command(1))
        await vi.advanceTimersByTimeAsync(100)
        const rtt = sender.rtt()
        sender.keepAlive()
        expect(calls.length).toBe(1)
        await vi.advanceTimersByTimeAsync(1_000)
        sender.keepAlive()
        sender.keepAlive()
        await vi.advanceTimersByTimeAsync(100)

        expect(calls).toEqual([{matchId: "m1", seqs: [1]}, {matchId: "m1", seqs: []}])
        expect(sender.rtt()).toBe(rtt)
        expect(sender.meter.read()).toBe(40)
    })

    it("sends nothing from a held tab nor after the match", async () => {
        const {backend, calls} = backendOf(() => Promise.resolve())
        const held = new InputSender(backend, "m1")
        held.standDown()
        held.keepAlive()
        const stopped = new InputSender(backend, "m2")
        stopped.stop()
        stopped.keepAlive()
        await vi.advanceTimersByTimeAsync(2_000)
        held.keepAlive()
        stopped.keepAlive()

        expect(calls).toEqual([])
    })

    it("does not count a refused empty call towards another sender", async () => {
        const {backend} = backendOf(() => Promise.reject(new InputsRefused()))
        const elsewhere = vi.fn()
        const sender = new InputSender(backend, "m1", elsewhere)

        for (let k = 0; k < 5; k++) {
            sender.keepAlive()
            await vi.advanceTimersByTimeAsync(1_000)
        }

        expect(elsewhere).not.toHaveBeenCalled()
    })
})
