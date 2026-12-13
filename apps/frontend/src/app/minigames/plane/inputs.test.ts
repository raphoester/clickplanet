import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {MinigamesBackend, PlaneCommand} from "../../../backends/minigames.ts"
import {InputSender} from "./inputs.ts"

const command = (seq: number): PlaneCommand => ({seq, steers: [seq / 10], loop: false, bombs: 0, view: seq / 30})

function backendOf(answer: () => Promise<void>) {
    const calls: {matchId: string, seqs: number[]}[] = []
    const backend: MinigamesBackend = {
        follow: () => () => {},
        joinPractice: () => Promise.resolve(),
        leavePractice: () => Promise.resolve(),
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

    it("keeps one call in flight and sends what queued meanwhile in the next one", async () => {
        let answer = () => {}
        const {backend, calls} = backendOf(() => new Promise((resolve) => {
            answer = resolve
        }))
        const sender = new InputSender(backend, "m1")

        sender.send(command(1))
        sender.send(command(2))
        sender.send(command(3))
        expect(calls).toEqual([{matchId: "m1", seqs: [1]}])

        answer()
        await vi.advanceTimersByTimeAsync(100)
        expect(calls).toEqual([{matchId: "m1", seqs: [1]}, {matchId: "m1", seqs: [2, 3]}])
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
