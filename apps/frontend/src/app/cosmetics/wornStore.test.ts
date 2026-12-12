import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {WornCosmetics} from "../../domain/cosmetics.ts"
import {useWorn, WORN_BATCH_MS, WORN_FRESH_MS, WORN_RETRY_MS} from "./wornStore.ts"

const store = useWorn.getState
const frame = () => vi.advanceTimersByTimeAsync(WORN_BATCH_MS)

beforeEach(() => {
    vi.useFakeTimers()
})
afterEach(() => {
    store().serve()
    vi.useRealTimers()
})

describe("public appearance", () => {
    it("batches even before the feed starts, deduplicates, caps at 100 and keeps omitted accounts fresh", async () => {
        const getWornCosmetics = vi.fn<(ids: readonly string[]) => Promise<Map<string, WornCosmetics>>>()
            .mockResolvedValue(new Map())
        const ids = Array.from({length: 203}, (_, i) => String(i))
        store().ask("")
        for (const id of ids) store().ask(id)
        store().serve({getWornCosmetics})
        store().ask("0")
        await frame()
        expect(getWornCosmetics.mock.calls.map(([batch]) => batch.length)).toEqual([100, 100, 3])
        expect(getWornCosmetics.mock.calls.flat(2)).toEqual(ids)
        expect(store().byAccount.get("0")).toEqual({})
        store().ask("0")
        await frame()
        expect(getWornCosmetics).toHaveBeenCalledTimes(3)
    })

    it("keeps unchanged objects and old data on failure, then waits a minute to retry", async () => {
        const getWornCosmetics = vi.fn(async () => new Map([["a", {frame: "frame.pl"}]]))
        store().serve({getWornCosmetics})
        store().ask("a")
        await frame()
        const previous = store().byAccount.get("a")
        vi.advanceTimersByTime(WORN_FRESH_MS)
        store().ask("a")
        await frame()
        expect(store().byAccount.get("a")).toBe(previous)
        getWornCosmetics.mockRejectedValueOnce(new Error("offline"))
        store().expire("a")
        await frame()
        expect(store().byAccount.get("a")).toBe(previous)
        store().ask("a")
        await frame()
        expect(getWornCosmetics).toHaveBeenCalledTimes(3)
        vi.advanceTimersByTime(WORN_RETRY_MS)
        store().ask("a")
        await frame()
        expect(getWornCosmetics).toHaveBeenCalledTimes(4)
    })

    it("keeps own changes over an older read in the very same millisecond, and forgets late reads after cleanup", async () => {
        let finish!: (found: Map<string, WornCosmetics>) => void
        const getWornCosmetics = vi.fn(() => new Promise<Map<string, WornCosmetics>>((done) => { finish = done }))
        store().serve({getWornCosmetics})
        store().ask("a")
        store().ask("b")
        await frame()
        store().ask("a")
        store().learn("a", {badge: "badge.3"})
        finish(new Map([["a", {badge: "badge.2"}], ["b", {frame: "frame.pl"}]]))
        await frame()
        expect(getWornCosmetics).toHaveBeenCalledTimes(1)
        expect(store().byAccount.get("a")).toEqual({badge: "badge.3"})
        expect(store().byAccount.get("b")).toEqual({frame: "frame.pl"})
        store().expire("b")
        await frame()
        store().serve()
        finish(new Map([["b", {frame: "frame.pl"}]]))
        await frame()
        expect(store().byAccount.size).toBe(0)
    })
})
