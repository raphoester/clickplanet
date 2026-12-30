import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {WornCosmetics} from "../../domain/cosmetics.ts"
import {useWorn, WORN_BATCH_MS, WORN_FRESH_MS, WORN_RETRY_MS} from "./wornStore.ts"

const store = useWorn.getState
const frame = () => vi.advanceTimersByTimeAsync(WORN_BATCH_MS)

function pendingRead() {
    let finish!: (found: Map<string, WornCosmetics>) => void
    const reading = new Promise<Map<string, WornCosmetics>>(resolve => {
        finish = resolve
    })
    const getWornCosmetics = vi.fn<(ids: readonly string[]) => Promise<Map<string, WornCosmetics>>>()
        .mockReturnValueOnce(reading)
        .mockResolvedValue(new Map())
    store().serve({getWornCosmetics})
    return {getWornCosmetics, finish}
}

beforeEach(() => {
    vi.useFakeTimers()
})
afterEach(() => {
    store().serve()
    vi.useRealTimers()
})

describe("public appearance", () => {
    it("publishes effect-only changes from a batch and keeps an unchanged appearance stable", async () => {
        const {finish, getWornCosmetics} = pendingRead()
        const look = {frame: "frame.pl", emotes: "emotes.pw", badge: "badge.3"}
        const worn = {...look, effect: "effect.pw"}
        store().learn("a", look)
        store().learn("b", {effect: "effect.pl"})
        store().expire("a")
        store().expire("b")
        await frame()
        expect(getWornCosmetics.mock.calls).toEqual([[["a", "b"]]])
        finish(new Map([["a", worn]]))
        await frame()
        expect(store().byAccount.get("a")).toEqual(worn)
        expect(store().byAccount.get("b")).toEqual({})
        store().learn("a", {...worn})
        expect(store().byAccount.get("a")).toBe(worn)
        store().learn("a", {...look, effect: "effect.pl"})
        expect(store().byAccount.get("a")?.effect).toBe("effect.pl")
        store().learn("a", look)
        expect(store().byAccount.get("a")).toEqual(look)
    })

    it("prefers a worn frame and falls back to the old nameplate without exposing a second slot", async () => {
        const {finish} = pendingRead()
        store().ask("a")
        store().ask("b")
        await frame()
        finish(new Map<string, WornCosmetics>([
            ["a", {nameplate: "nameplate.solar", frame: "frame.orbit", badge: "badge.3"}],
            ["b", {nameplate: "nameplate.pl", emotes: "emotes.pl"}],
        ]))
        await frame()
        expect(store().byAccount.get("a")).toEqual({frame: "frame.orbit", badge: "badge.3"})
        const previous = store().byAccount.get("b")
        expect(previous).toEqual({frame: "frame.pl", emotes: "emotes.pl"})
        store().learn("b", {frame: "frame.pl", emotes: "emotes.pl"})
        expect(store().byAccount.get("b")).toBe(previous)
        store().learn("a", {nameplate: "nameplate.aurora"})
        expect(store().byAccount.get("a")).toEqual({frame: "nameplate.aurora"})
    })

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
