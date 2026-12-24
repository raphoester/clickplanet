import {afterEach, describe, expect, it, vi} from "vitest"
import type {VoidCell, VoidPatch} from "../../backends/backend.ts"
import {MapClock} from "../../domain/mapClock.ts"
import {WorldVoid} from "../../domain/worldVoid.ts"
import {VoidAdvances} from "./voidAdvances.ts"

const opening = {epoch: 11, seq: 47}
const cell = (tileId: number): VoidCell => ({
    tileId, hp: 1, born: 1, open: true, source: 1, core: 0, energyCapacity: 0,
    gestation: 0, dying: 0, contracting: false,
})

function front() {
    const world = new WorldVoid(new MapClock(), 10)
    const head: VoidPatch = {
        version: opening, opening, area: 1, hearts: 1, origin: 1, remainingBeats: 0,
        paused: false, support: {opening, cost: 4, left: 3}, cells: [cell(1)], freed: [],
    }
    world.apply(head)
    const taps = new VoidAdvances(world)
    let finish!: (placed: boolean) => void
    const reply = new Promise<boolean>(resolve => { finish = resolve })
    const first = taps.tap(2, opening, [1, 3], async () => {
        if (await reply) world.acceptAdvance({...head, version: {epoch: 11, seq: 48}, area: 2, cells: [cell(2)]})
    })
    const send = vi.fn(async () => {})
    const second = taps.tap(3, opening, [2, 4], send)
    return {taps, first, second, finish, send}
}

describe("extending the Void on a slow connection", () => {
    afterEach(() => { vi.useRealTimers() })

    it("waits for the adjoining tap only, never creating a chain of predictions", async () => {
        const {taps, first, second, finish, send} = front()
        await expect(taps.tap(4, opening, [3, 5], send)).resolves.toBe("detached")
        expect(send).not.toHaveBeenCalled()
        const separate = vi.fn(async () => {})
        await taps.tap(6, opening, [1], separate)
        expect(separate).toHaveBeenCalledOnce()
        finish(true)
        await first
        await expect(second).resolves.toBeUndefined()
        expect(send).toHaveBeenCalledOnce()
    })

    it("never spends on the second tile if the first one was not placed", async () => {
        const {first, second, finish, send} = front()
        finish(false)
        await first
        await expect(second).resolves.toBe("detached")
        expect(send).not.toHaveBeenCalled()
    })

    it("drops a waiting tap after sleep or a stream restart", async () => {
        const {taps, first, second, finish, send} = front()
        taps.reset()
        finish(true)
        await Promise.all([first, second])
        expect(send).not.toHaveBeenCalled()
    })

    it("does not charge a delayed tap when the connection catches up", async () => {
        vi.useFakeTimers()
        const {first, second, finish, send} = front()
        await vi.advanceTimersByTimeAsync(510)
        await expect(second).resolves.toBe("wait")
        finish(true)
        await first
        expect(send).not.toHaveBeenCalled()
    })
})
