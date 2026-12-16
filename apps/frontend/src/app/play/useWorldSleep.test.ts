// @vitest-environment jsdom
import {act, renderHook} from "@testing-library/react"
import {expect, it, vi} from "vitest"
import {isWorldAudioPaused} from "../sound/worldAudio.ts"
import {useWorldSleep} from "./useWorldSleep.ts"

it("pauses map drawing, streams and sounds together until the last layer leaves", () => {
    const draw = vi.fn(), streams = vi.fn()
    const {result, unmount} = renderHook(() => useWorldSleep(draw, streams))
    act(() => result.current.sleep(true))
    act(() => result.current.sleep(true))
    act(() => result.current.sleep(false))
    expect(result.current.asleep).toBe(true)
    expect(isWorldAudioPaused()).toBe(true)
    expect(streams.mock.calls).toEqual([[true]])
    act(() => result.current.sleep(false))
    expect(result.current.asleep).toBe(false)
    expect(isWorldAudioPaused()).toBe(false)
    expect(draw.mock.calls).toEqual([[true], [false]])
    expect(streams.mock.calls).toEqual(draw.mock.calls)
    act(() => result.current.sleep(true))
    unmount()
    expect(isWorldAudioPaused()).toBe(false)
    expect(streams).toHaveBeenLastCalledWith(false)
})
