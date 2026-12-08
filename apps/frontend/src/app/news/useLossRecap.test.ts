// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook, waitFor} from "@testing-library/react"
import {StrictMode} from "react"
import {LossRecap, LossRecaps} from "../../backends/lossRecaps.ts"
import {AWAY_MS} from "../../domain/away.ts"
import {useNews} from "./newsStore.ts"
import {LAST_SEEN_KEY, useLossRecap} from "./useLossRecap.ts"

const NOW = Date.UTC(2026, 11, 4, 9)
const RECAP: LossRecap = {tiles: 40, takers: [{flag: "de", tiles: 40, tile: 7}], board: "earth-1"}

const recapped = () => useNews.getState().told.find((news) => news.kind === "recap")

function seen(at: number, flag = "fr") {
    window.localStorage.setItem(LAST_SEEN_KEY, JSON.stringify({at, flag}))
}

function returning(answer: LossRecap | undefined, board = "earth-1") {
    const source: LossRecaps = {recap: vi.fn(async () => answer)}
    const shown = Promise.resolve({name: board})
    renderHook(() => useLossRecap(source, true, "fr", shown), {wrapper: StrictMode})
    return source
}

describe("useLossRecap", () => {
    beforeEach(() => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        vi.setSystemTime(NOW)
    })
    afterEach(() => {
        cleanup()
        vi.restoreAllMocks()
        vi.useRealTimers()
        window.localStorage.clear()
        useNews.setState(useNews.getInitialState(), true)
    })

    it("asks what the flag played then lost since the page was last seen, and tells it", async () => {
        seen(NOW - 8 * 3_600_000)

        const source = returning(RECAP)

        await waitFor(() => expect(recapped()).toBeDefined())
        expect(source.recap).toHaveBeenCalledTimes(1)
        expect(source.recap).toHaveBeenCalledWith(NOW - 8 * 3_600_000, "fr")
        expect(useNews.getState().recapped).toBe(true)
    })

    it("asks nothing on a first visit or after a short look away", () => {
        expect(returning(RECAP).recap).not.toHaveBeenCalled()

        seen(NOW - AWAY_MS + 1)
        expect(returning(RECAP).recap).not.toHaveBeenCalled()
    })

    it("keeps the time it was seen, so one stay away is told once", () => {
        seen(NOW - 8 * 3_600_000)
        returning(RECAP)

        expect(JSON.parse(window.localStorage.getItem(LAST_SEEN_KEY)!)).toEqual({at: NOW, flag: "fr"})
    })

    it("tells nothing of another board", async () => {
        seen(NOW - 8 * 3_600_000)

        const source = returning(RECAP, "earth-2")

        await waitFor(() => expect(source.recap).toHaveBeenCalled())
        await act(async () => {})
        expect(recapped()).toBeUndefined()
    })

    it("asks nothing once the push ask showed in this page", () => {
        seen(NOW - 8 * 3_600_000)
        act(() => useNews.getState().tellPush())

        expect(returning(RECAP).recap).not.toHaveBeenCalled()
    })

    it("asks again when a tab hidden long enough comes back", async () => {
        const source = returning(undefined)
        expect(source.recap).not.toHaveBeenCalled()

        vi.spyOn(document, "visibilityState", "get").mockReturnValue("hidden")
        act(() => document.dispatchEvent(new Event("visibilitychange")))
        vi.setSystemTime(NOW + 2 * AWAY_MS)
        vi.spyOn(document, "visibilityState", "get").mockReturnValue("visible")
        act(() => document.dispatchEvent(new Event("visibilitychange")))

        await waitFor(() => expect(source.recap).toHaveBeenCalledWith(expect.any(Number), "fr"))
    })
})
