// @vitest-environment jsdom
import {cleanup, fireEvent, renderHook} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {createSoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {DEFAULT_SOUND_SETTINGS, MUTED_SOUND_SETTINGS} from "../../domain/soundSettings.ts"
import {useSoundSettings} from "./soundSettingsStore.ts"
import {SYNTHS} from "./synths.ts"
import {useSound} from "./useSound.ts"
import {setWorldAudioPaused} from "./worldAudio.ts"

const close = vi.fn(async () => {})

beforeEach(() => {
    useSoundSettings.setState({settings: DEFAULT_SOUND_SETTINGS})
    vi.stubGlobal("AudioContext", class {
        state = "running"
        currentTime = 0
        close = close
    })
})

afterEach(() => {
    cleanup()
    setWorldAudioPaused(false)
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    close.mockClear()
})

describe("world audio during a match", () => {
    it("cuts off a running effect, drops world events and keeps the match's own player audible", () => {
        const bomb = vi.spyOn(SYNTHS, "bomb").mockImplementation(() => {})
        const quiz = vi.spyOn(SYNTHS, "quiz").mockImplementation(() => {})
        const {result} = renderHook(useSound)
        const {play, preview} = result.current
        fireEvent.keyDown(window)
        play("bomb")
        expect(bomb).toHaveBeenCalledOnce()

        setWorldAudioPaused(true)
        setWorldAudioPaused(true)
        expect(close).toHaveBeenCalledOnce()
        fireEvent.pointerDown(window)
        play("quiz")
        preview("quiz")
        expect(quiz).not.toHaveBeenCalled()
        expect(useSoundSettings.getState().settings).toBe(DEFAULT_SOUND_SETTINGS)

        const capture = vi.fn()
        const match = createSoundPlayer({synths: {capture}, minGapMs: {capture: 0}, isAudible: () => true})
        match.unlock()
        match.play("capture")
        expect(capture).toHaveBeenCalledOnce()
        match.dispose()

        setWorldAudioPaused(false)
        expect(quiz).not.toHaveBeenCalled()
        play("quiz")
        expect(quiz).toHaveBeenCalledOnce()
    })

    it("handles mounting asleep, changed preferences and leaving the page during play", () => {
        const quiz = vi.spyOn(SYNTHS, "quiz").mockImplementation(() => {})
        setWorldAudioPaused(true)
        const {result, unmount} = renderHook(useSound)
        const {play} = result.current
        fireEvent.pointerDown(window)
        play("quiz")
        expect(quiz).not.toHaveBeenCalled()

        useSoundSettings.setState({settings: MUTED_SOUND_SETTINGS})
        setWorldAudioPaused(false)
        play("quiz")
        expect(quiz).not.toHaveBeenCalled()
        useSoundSettings.setState({settings: DEFAULT_SOUND_SETTINGS})
        fireEvent.keyDown(window)
        play("quiz")
        expect(quiz).toHaveBeenCalledOnce()

        setWorldAudioPaused(true)
        unmount()
        setWorldAudioPaused(false)
        fireEvent.keyDown(window)
        play("quiz")
        expect(quiz).toHaveBeenCalledOnce()
    })
})
