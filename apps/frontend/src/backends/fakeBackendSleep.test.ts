import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FIXTURE_1} from "../testdata/boards.ts"
import {FakeBackend} from "./fakeBackend.ts"

const positions = new Float32Array([1, 0, 0, 1, 0, 0, 1, 0, 0, 1, 0, 0])
let backend: FakeBackend

function planet(tilePositions = async () => positions) {
    const cut = {assignment: new Uint16Array(4).fill(1), count: 2}
    backend = new FakeBackend(100, {
        board: FIXTURE_1, tilePositions,
        landmasses: async () => ({landmasses: cut, provinces: cut}),
    })
    return backend.getHoldings()
}

function events() {
    const handlers = {
        onMinesExploded: vi.fn(), onTrapSprung: vi.fn(), onEnclosed: vi.fn(), onVirusSpread: vi.fn(),
        onMines: vi.fn(), onMineLaid: vi.fn(), onTraps: vi.fn(), onTrapLaid: vi.fn(), onRallies: vi.fn(),
        onRallyCalled: vi.fn(), onSpread: vi.fn(), onCharges: vi.fn(), onRules: vi.fn(),
    }
    backend.listenForBonuses(handlers)
    return handlers
}

beforeEach(() => { vi.useFakeTimers() })
afterEach(() => {
    backend.close()
    vi.restoreAllMocks()
    vi.useRealTimers()
})

describe("the fake map behind a minigame", () => {
    it("lets a match interrupt an expensive map read and reopens the stream once on return", async () => {
        await planet()
        const opening = vi.fn()
        backend.listenForOpenings(opening)
        const signal = new AbortController()
        const received: number[] = []
        const ranges = [{start: 1, end: 2}, {start: 3, end: 4}]
        const clock = vi.spyOn(performance, "now").mockReturnValue(0)
        const read = backend.getOwnerships(ranges, ({range}) => {
            received.push(range.start)
            clock.mockReturnValue(10)
        }, signal.signal)
        await Promise.resolve()
        expect(received).toEqual([1])
        signal.abort()
        backend.sleepWorld(true)
        const cancelled = expect(read).rejects.toMatchObject({name: "AbortError"})
        await vi.advanceTimersByTimeAsync(1)
        await cancelled
        expect(received).toEqual([1])
        expect(opening).toHaveBeenCalledTimes(1)

        backend.sleepWorld(false)
        backend.sleepWorld(false)
        expect(opening).toHaveBeenCalledTimes(2)
        await backend.getOwnerships(ranges.slice(1), ({range}) => received.push(range.start))
        expect(received).toEqual([1, 3])
    })

    it("delays the initial map until the session resumes", async () => {
        const opening = planet()
        const received = vi.fn()
        const read = backend.getOwnerships([{start: 1, end: 4}], received)
        backend.sleepWorld(true)
        await vi.advanceTimersByTimeAsync(1_000)
        expect(received).not.toHaveBeenCalled()
        backend.sleepWorld(false)
        await Promise.all([opening, read])
        expect(received).toHaveBeenCalledTimes(1)
        expect(received.mock.calls[0][0].bindings.size).toBe(4)
    })

    it("stops every timer for a full round and restarts the crowd and infection without replaying missed events", async () => {
        await planet()
        const base = vi.getTimerCount()
        await backend.crowd(["alex", "kim"], 1)
        backend.grantBonus("virus")
        await backend.useVirus(2, "de")
        const {onVirusSpread} = events()
        const before = await backend.getHoldings()
        const active = vi.getTimerCount()
        expect(active).toBe(base + 2)

        const update = vi.fn(), batch = vi.fn(), counts = vi.fn(), bomb = vi.fn(), quiz = vi.fn(), box = vi.fn()
        backend.listenForUpdates(update)
        backend.listenForUpdatesBatch(batch)
        backend.listenForHoldings(counts)
        backend.listenForBombs(bomb)
        backend.listenForQuizzes(quiz)
        backend.listenForBoxes(box)
        backend.sleepWorld(true)
        backend.sleepWorld(true)
        expect(vi.getTimerCount()).toBe(0)
        await vi.advanceTimersByTimeAsync(120_000)
        expect(await backend.getHoldings()).toEqual(before)
        for (const listener of [update, batch, counts, bomb, quiz, box, onVirusSpread]) expect(listener).not.toHaveBeenCalled()

        backend.sleepWorld(false)
        backend.sleepWorld(false)
        expect(vi.getTimerCount()).toBe(active)
        await vi.advanceTimersByTimeAsync(39)
        expect(update).not.toHaveBeenCalled()
        await vi.advanceTimersByTimeAsync(30_000)
        for (const listener of [update, batch, counts, onVirusSpread]) expect(listener).toHaveBeenCalled()
        for (const listener of [bomb, quiz, box]) expect(listener).toHaveBeenCalledTimes(1)
        expect(update.mock.calls.some(([event]) => event.by === "alex" || event.by === "kim")).toBe(true)
        const withCrowd = vi.getTimerCount()
        backend.sleepWorld(true)
        await backend.crowd([], 1)
        backend.sleepWorld(false)
        expect(vi.getTimerCount()).toBe(withCrowd - 1)
    })

    it("discards a delayed bot event but keeps a player's accepted click", async () => {
        let finish!: (value: Float32Array) => void
        const loading = new Promise<Float32Array>(resolve => { finish = resolve })
        await planet(() => loading)
        const bomb = vi.fn(), update = vi.fn()
        backend.listenForBombs(bomb)
        backend.listenForUpdates(update)
        const bot = backend.botBomb(1, "it")
        const click = backend.clickTile(1, "de")
        backend.sleepWorld(true)
        finish(positions)
        await bot
        expect(bomb).not.toHaveBeenCalled()
        expect(update).not.toHaveBeenCalled()
        backend.sleepWorld(false)
        await click
        expect(bomb).not.toHaveBeenCalled()
        expect(update).toHaveBeenCalledTimes(1)
        expect(update).toHaveBeenCalledWith(expect.objectContaining({tile: 1, newCountry: "de"}))
    })

    it("waits to finish already triggered mines, traps and rewards and delivers each once", async () => {
        await planet()
        const {onMinesExploded: blast, onTrapSprung: sprung} = events()
        await backend.pledgeAllegiance("fr")
        backend.grantBonus("mine")
        backend.grantBonus("trap")
        await backend.layMine(1, "fr")
        await backend.layTrap(2, "fr")
        expect(backend.tripMine()).toBe(true)
        expect(backend.tripTrap()).toBe(true)
        const reward = vi.fn()
        const claim = backend.claimBox(backend.offerBox().token).then(reward)
        backend.sleepWorld(true)
        await vi.advanceTimersByTimeAsync(5_000)
        for (const listener of [blast, sprung, reward]) expect(listener).not.toHaveBeenCalled()
        backend.sleepWorld(false)
        await vi.advanceTimersByTimeAsync(1_500)
        await claim
        for (const listener of [blast, sprung, reward]) expect(listener).toHaveBeenCalledTimes(1)
    })

    it("never revives a closed world and releases its pending claims", async () => {
        await planet()
        const claim = backend.claimBox(backend.offerBox().token)
        backend.sleepWorld(true)
        backend.close()
        backend.sleepWorld(false)
        await expect(claim).resolves.toBeUndefined()
        expect(vi.getTimerCount()).toBe(0)
    })
})
