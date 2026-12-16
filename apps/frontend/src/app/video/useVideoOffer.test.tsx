// @vitest-environment jsdom
import {Code, ConnectError} from "@connectrpc/connect"
import {act, cleanup, renderHook} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import {ConnectRecentHistory} from "../../backends/recentHistory.ts"
import {dayOf} from "../../domain/video/dots.ts"
import {acceptedClicks} from "../clicks/acceptedClicks.ts"
import {useVideoOffer} from "./useVideoOffer.ts"
import {readHistory, useVideo} from "./videoStore.ts"

vi.mock("../../video/job.ts", () => ({encoderConfig: async () => ({})}))

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.restoreAllMocks()
})

it("offers nothing while history is unavailable and never polls for it", async () => {
    vi.useFakeTimers()
    const errors = vi.spyOn(console, "error")
    const getRecentMapHistory = vi.fn().mockRejectedValue(new ConnectError("building", Code.Unavailable))
    const source = new ConnectRecentHistory({getRecentMapHistory} as never)
    const {listenForClicks} = acceptedClicks()
    useVideo.getState().clickedOn(dayOf(Date.now()))
    const {result, rerender} = renderHook(() => useVideoOffer({source, ready: true, flag: "pl", allowed: true, listenForClicks}))

    await act(async () => {})
    await act(async () => vi.advanceTimersByTimeAsync(11_000))
    rerender()
    await act(async () => vi.advanceTimersByTimeAsync(120_000))

    expect(result.current.offered).toBe(false)
    expect(result.current.dot).toBe(false)
    expect(getRecentMapHistory).toHaveBeenCalledOnce()
    expect(errors).not.toHaveBeenCalled()
})

it("drops a previous read when opening the maker finds no safe history", async () => {
    useVideo.getState().learn({history: {frames: [], hits: [], eras: []}, ground: {tiles: 1, groundOf: () => "pl"}})
    const getRecentMapHistory = vi.fn().mockRejectedValue(new ConnectError("building", Code.Unavailable))
    const source = new ConnectRecentHistory({getRecentMapHistory} as never)
    await expect(readHistory(source)).resolves.toBeUndefined()
    expect(useVideo.getState().read).toBeUndefined()
    expect(getRecentMapHistory).toHaveBeenCalledOnce()
})
