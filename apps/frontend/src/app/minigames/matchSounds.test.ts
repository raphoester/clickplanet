// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {useSoundSettings} from "../sound/soundSettingsStore.ts"
import {matchSounds} from "./matchSounds.ts"

const original = useSoundSettings.getState().settings
const enable = (enabled: boolean) => useSoundSettings.getState().setSettings({...original, enabled})
const player = {play: vi.fn(), preview: vi.fn(), unlock: vi.fn(), dispose: vi.fn()}
let audio: ReturnType<typeof matchSounds>
const sample = (...times: number[]) => times.forEach(elapsed => audio.countdown({duration: 60, elapsed}))

describe("match sounds", () => {
    beforeEach(() => {
        enable(true)
        audio = matchSounds(player)
    })

    afterEach(() => {
        audio.dispose()
        useSoundSettings.getState().setSettings(original)
        vi.restoreAllMocks()
        vi.clearAllMocks()
    })

    it("only beats on a new live second, even across a late join, rewind, jump and resync", () => {
        sample(50.5, 50.9, 51, 51.08, 50.9, 51.1)
        expect(player.play.mock.calls).toEqual([["clock", expect.any(Object)]])
        sample(56, 56.9)
        audio.resync()
        sample(57, 57.1, 57.9)
        expect(player.play).toHaveBeenCalledTimes(1)
        sample(58, 58.2, 59.9, 60, 60.1)
        expect(player.play).toHaveBeenCalledTimes(2)
    })

    it("waits for play to start in a short round", () => {
        const tick = (elapsed: number) => audio.countdown({duration: 8, elapsed})
        tick(-1)
        tick(-0.1)
        expect(player.play).not.toHaveBeenCalled()
        tick(0)
        tick(0.1)
        expect(player.play).toHaveBeenCalledOnce()
    })

    it("keeps the first sample after unmute or returning to the page silent", () => {
        sample(49.9)
        enable(false)
        sample(50)
        enable(true)
        sample(50.1, 50.9)
        const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true)
        document.dispatchEvent(new Event("visibilitychange"))
        sample(51)
        hidden.mockReturnValue(false)
        document.dispatchEvent(new Event("visibilitychange"))
        sample(51.1, 51.9)
        expect(player.dispose).toHaveBeenCalledTimes(2)
        expect(player.play).not.toHaveBeenCalled()
        sample(52)
        expect(player.play).toHaveBeenCalledOnce()
    })

    it("stops the clock on the first result and starts fresh next round", () => {
        sample(49.9)
        audio.finish(false)
        audio.finish(true)
        sample(50)
        expect(player.play.mock.calls).toEqual([["defeat"]])
        audio.dispose()
        audio = matchSounds(player)
        sample(-1, 0, 49.9, 50)
        audio.finish(true)
        expect(player.play.mock.calls.map(([name]) => name)).toEqual(["defeat", "clock", "victory"])
    })

    it("releases the context, gesture handlers and settings listener on cancellation", () => {
        sample(49.9)
        audio.dispose()
        player.unlock.mockClear()
        sample(50)
        audio.finish(true)
        window.dispatchEvent(new Event("pointerdown"))
        window.dispatchEvent(new Event("keydown"))
        window.dispatchEvent(new Event("pageshow"))
        enable(false)
        enable(true)
        expect(player.unlock).not.toHaveBeenCalled()
        expect(player.play).not.toHaveBeenCalled()
        expect(player.dispose).toHaveBeenCalledOnce()
    })
})
