import {describe, expect, it} from "vitest"
import {Replay} from "./replay.ts"
import {FLAG_HZ} from "./types.ts"

describe("Flag Chase input replay", () => {
    it("fills up to three unsent commands with the previous heading and no activation", () => {
        const replay = new Replay()
        const first = {seq: 1, want: 0.3, activate: "shield" as const}
        replay.push(first)
        replay.sent([first])
        for (let seq = 2; seq <= 5; seq++) replay.push({seq, want: 1, activate: "gust"})
        const last = replay.plan(0).inputs[4]
        replay.sent([last])
        replay.sent([last])
        expect(replay.plan(0).inputs).toEqual([first, ...[2, 3, 4].map(seq => ({seq, want: 0.3})), last])
    })

    it("drops a longer hole once, including when a later batch repeats the same tail", () => {
        const replay = new Replay()
        const commands = Array.from({length: 8}, (_, i) => ({seq: i + 1, want: 1}))
        commands.forEach(c => replay.push(c))
        replay.sent(commands.slice(0, 2))
        replay.sent(commands.slice(6, 7))
        replay.sent(commands.slice(6))
        expect(replay.plan(0).inputs.map(c => c.seq)).toEqual([1, 2, 7, 8])
        expect(replay.plan(0.5, 7).steps).toBe(3.5)
        replay.receive(7, 0)
        expect(replay.plan(0).inputs).toEqual([commands[7]])
    })

    it("counts a step flown without an input once and restores the lead gradually", () => {
        const replay = new Replay()
        for (let seq = 1; seq <= 16; seq++) {
            replay.push({seq, want: 0})
            replay.receive(0, 0)
            expect(replay.plan(0).steps).toBe(Math.min(15, seq))
        }
        replay.receive(2, 0)
        expect(replay.plan(0).steps).toBe(13)
        replay.resume(1 / FLAG_HZ)
        expect(replay.plan(0).steps).toBe(13.5)
    })
})
