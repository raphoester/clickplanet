// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {filteredNoise, shatter, tone} from "@clickplanet/globe/synths.ts"
import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {useMinigames} from "../minigamesStore.ts"
import {flagSounds} from "./sounds.ts"
import {FLAG_HZ, type FlagFrame} from "./types.ts"

vi.mock("@clickplanet/globe/synths.ts", () => ({tone: vi.fn(), shatter: vi.fn(), filteredNoise: vi.fn()}))

const vibrate = vi.fn()
const created = vi.fn()
const closed = vi.fn(async () => {})
const originalSettings = useSoundSettings.getState().settings
let audio: ReturnType<typeof flagSounds>
let frame: FlagFrame

function muted(mute: boolean) {
    useSoundSettings.getState().setSettings({...originalSettings, enabled: !mute})
}

function tick(follow = 0) {
    vi.advanceTimersByTime(34)
    frame.time += 1 / FLAG_HZ
    if (frame.carrier >= 0) frame.streak++
    audio.update(frame, follow)
}

describe("Flag Chase audio", () => {
    beforeEach(() => {
        vi.useFakeTimers()
        vi.spyOn(performance, "now").mockImplementation(() => frame.time * 1000)
        vi.stubGlobal("AudioContext", class {
            state = "running"
            currentTime = 0
            close = closed
            constructor() { created() }
        })
        vi.stubGlobal("navigator", {vibrate})
        vi.stubGlobal("matchMedia", () => ({matches: true}))
        muted(false)
        frame = {
            time: 0, carrier: -1, safeUntil: 0, streak: 0, hook: {x: 0, y: 0}, trail: [], trailCount: 0,
            halfWidth: 1, scores: [], pilots: [0, 1].map(() => ({
                x: 0, y: 0, heading: 0, want: 0, boosted: false, spinUntil: 0, interceptions: 0, steals: 0, side: 0,
            })),
        }
    })
    afterEach(() => {
        audio.dispose()
        useSoundSettings.getState().setSettings(originalSettings)
        useMinigames.setState({match: undefined})
        vi.restoreAllMocks()
        vi.clearAllMocks()
        vi.unstubAllGlobals()
        vi.useRealTimers()
    })

    it("keeps rising for two full minutes without repeating, then starts low on the next capture", () => {
        audio = flagSounds(150) // Keep the final countdown outside the run.
        tick()
        frame.carrier = 0
        tick()
        expect(vibrate).toHaveBeenCalledOnce()
        const root = vi.mocked(tone).mock.calls[1][3].from
        let last = root
        for (let n = 0; n < 300; n++) {
            vi.mocked(tone).mockClear()
            for (let i = 0; i < FLAG_HZ * 0.4; i++) tick()
            const note = vi.mocked(tone).mock.calls[0][3].from
            expect(note).toBeGreaterThan(last)
            last = note
        }
        expect(last).toBeGreaterThan(4 * root)
        expect(last).toBeLessThan(8 * root)
        expect(vibrate).toHaveBeenCalledOnce()
        frame.carrier = 1
        frame.streak = 0
        tick()
        expect(shatter).toHaveBeenCalledOnce()
        vi.mocked(tone).mockClear()
        for (let i = 0; i < FLAG_HZ * 2; i++) tick()
        expect(tone).not.toHaveBeenCalled()
        frame.carrier = 0
        frame.streak = 0
        tick()
        expect(vi.mocked(tone).mock.calls[1][3].from).toBe(root)
        expect(shatter).toHaveBeenCalledOnce()
    })

    it("stays quiet while other pilots claim, hold and steal the closest flag", () => {
        audio = flagSounds()
        frame.pilots.push({...frame.pilots[0]})
        tick()
        for (const carrier of [1, 2, 1]) {
            frame.carrier = carrier
            frame.streak = 0
            for (let i = 0; i < FLAG_HZ; i++) tick()
        }
        expect(tone).not.toHaveBeenCalled()
        expect(shatter).not.toHaveBeenCalled()
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("sounds once per second from ten, with a second drum stroke only for the last three", () => {
        audio = flagSounds(18)
        for (let tick = 0; tick <= 18 * FLAG_HZ; tick++) {
            frame.time = tick / FLAG_HZ
            audio.update(frame, 0)
        }
        const notes = vi.mocked(tone).mock.calls
        const beats = notes.filter(([, , , note]) => note.to === 73)
        expect(beats).toHaveLength(10)
        expect(notes.filter(([, , , note]) => note.start === 0.2)).toHaveLength(3)
        expect(beats[9][2]).toBeGreaterThan(beats[0][2])
        expect(beats[9][3].from).toBeGreaterThan(beats[0][3].from)
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("shares the clock with spectators but never plays missed time on rejoin or unmute", () => {
        useMinigames.setState({match: {watching: true} as ReturnType<typeof useMinigames.getState>["match"]})
        audio = flagSounds(60)
        tick()
        frame.time = 54.5
        tick()
        expect(tone).not.toHaveBeenCalled()
        for (let i = 0; i < FLAG_HZ; i++) tick()
        expect(tone).toHaveBeenCalledTimes(2)
        muted(true)
        for (let i = 0; i < FLAG_HZ; i++) tick()
        muted(false)
        tick()
        expect(tone).toHaveBeenCalledTimes(2)
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("does not mistake switching flags for a steal or a leap in possession time", () => {
        audio = flagSounds()
        frame.pilots.push({...frame.pilots[0]})
        frame.carrier = 0
        audio.update(frame, 1, 0)
        frame.time += 1 / FLAG_HZ
        frame.carrier = 2
        frame.streak = FLAG_HZ * 5
        audio.update(frame, 1, 1)
        expect(tone).not.toHaveBeenCalled()
        expect(shatter).not.toHaveBeenCalled()
        frame.time += 1 / FLAG_HZ
        frame.carrier = 1
        audio.update(frame, 1, 1)
        expect(tone).toHaveBeenCalledTimes(2)
        expect(shatter).not.toHaveBeenCalled()
        expect(vibrate).toHaveBeenCalledOnce()
    })

    it("still hears the followed pilot take and lose a flag across focus changes", () => {
        audio = flagSounds()
        frame.carrier = 1
        audio.update(frame, 0, 0)
        frame.time += 1 / FLAG_HZ
        frame.carrier = 0
        audio.update(frame, 0, 1)
        expect(tone).toHaveBeenCalledTimes(2)
        expect(shatter).not.toHaveBeenCalled()
        expect(vibrate).toHaveBeenCalledOnce()
        frame.time += 1 / FLAG_HZ
        frame.carrier = 1
        audio.update(frame, 0, 0)
        expect(shatter).toHaveBeenCalledOnce()
        expect(tone).toHaveBeenCalledTimes(4)
    })

    it.each(["gust", "shield", "fire"] as const)("separates storing %s from spending it", kind => {
        audio = flagSounds()
        tick()
        const pilot = frame.pilots[0]
        pilot.pickupKind = kind
        pilot.pickupTick = 2
        tick()
        expect(tone).toHaveBeenCalledTimes(2)
        expect(filteredNoise).not.toHaveBeenCalled()
        expect(vibrate).toHaveBeenCalledOnce()
        for (let i = 0; i < FLAG_HZ; i++) tick()
        vi.mocked(tone).mockClear()
        pilot[`${kind}Until`] = frame.time + 5
        if (kind === "fire") frame.shots = [{owner: 0, heading: 0, x: 0, y: 0, until: frame.time + 0.8}]
        for (let i = 0; i < FLAG_HZ; i++) tick()
        expect(tone).toHaveBeenCalledTimes(kind === "gust" ? 1 : 2)
        expect(vi.mocked(tone).mock.calls[0][3].from).toBe({gust: 155, shield: 784, fire: 970}[kind])
        expect(vibrate).toHaveBeenCalledTimes(2)
    })

    it("plays the celebration once and respects mute on defeat", () => {
        audio = flagSounds()
        audio.finish(true)
        audio.finish(false)
        expect(tone).toHaveBeenCalledTimes(6)
        expect(shatter).not.toHaveBeenCalled()
        audio.dispose()
        muted(true)
        audio = flagSounds()
        audio.finish(false)
        expect(shatter).not.toHaveBeenCalled()
    })

    it("breaks the shield on defeat", () => {
        audio = flagSounds()
        audio.finish(false)
        expect(shatter).toHaveBeenCalledOnce()
    })

    it("plays one impact before the first pickup and one boost on collecting lightning", () => {
        audio = flagSounds()
        tick()
        frame.pilots[0].spinUntil = 0.7
        for (let i = 0; i < FLAG_HZ; i++) tick()
        expect(filteredNoise).toHaveBeenCalledOnce()
        expect(vibrate).toHaveBeenCalledOnce()
        frame.carrier = 0
        for (let i = 0; i < 10; i++) tick()
        vi.mocked(filteredNoise).mockClear()
        vibrate.mockClear()
        frame.pilots[0].pickupKind = "gust"
        frame.pilots[0].pickupTick = Math.round(frame.time * FLAG_HZ)
        frame.pilots[0].gustUntil = frame.time + 1.2
        for (let i = 0; i < FLAG_HZ; i++) tick()
        expect(filteredNoise).toHaveBeenCalledOnce()
        expect(vibrate).toHaveBeenCalledOnce()
    })

    it("buzzes once per boost or interception, never for a held boost or a reconnect", () => {
        audio = flagSounds()
        tick()
        frame.pilots[0].boosted = true
        for (let i = 0; i < FLAG_HZ; i++) tick()
        expect(filteredNoise).toHaveBeenCalledOnce()
        expect(vibrate).toHaveBeenCalledOnce()
        frame.pilots[0].interceptions++
        tick()
        tick()
        expect(vibrate).toHaveBeenCalledTimes(2)
        frame.time += 5
        frame.pilots[0].interceptions++
        frame.carrier = 0
        tick()
        expect(vibrate).toHaveBeenCalledTimes(2)
    })

    it("keeps the tear on auto-follow without inheriting the new pilot's actions or buzzing spectators", () => {
        useMinigames.setState({match: {watching: true} as ReturnType<typeof useMinigames.getState>["match"]})
        audio = flagSounds()
        frame.carrier = 0
        for (let i = 0; i < FLAG_HZ; i++) tick()
        frame.pilots[1].interceptions = 5
        frame.pilots[1].boosted = true
        tick(1)
        expect(tone).not.toHaveBeenCalled()
        frame.carrier = 1
        tick(0)
        expect(shatter).toHaveBeenCalledOnce()
        frame.pilots[0].boosted = true
        tick()
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("waits for a gesture when a reload opens directly into a match", () => {
        vi.stubGlobal("navigator", {userActivation: {hasBeenActive: false}})
        audio = flagSounds()
        tick()
        frame.carrier = 0
        tick()
        expect(created).not.toHaveBeenCalled()
        window.dispatchEvent(new Event("pointerdown"))
        expect(created).toHaveBeenCalledOnce()
        expect(tone).not.toHaveBeenCalled()
    })

    it("closes immediately on mute, page hide and teardown and removes the gesture listeners", () => {
        muted(true)
        audio = flagSounds()
        tick()
        window.dispatchEvent(new Event("pointerdown"))
        expect(created).not.toHaveBeenCalled()
        muted(false)
        tick()
        expect(created).toHaveBeenCalledOnce()
        muted(true)
        expect(closed).toHaveBeenCalledOnce()
        muted(false)
        const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true)
        document.dispatchEvent(new Event("visibilitychange"))
        window.dispatchEvent(new Event("keydown"))
        frame.carrier = 0
        tick()
        expect(closed).toHaveBeenCalledTimes(2)
        hidden.mockReturnValue(false)
        document.dispatchEvent(new Event("visibilitychange"))
        tick()
        expect(tone).not.toHaveBeenCalled()
        expect(vibrate).not.toHaveBeenCalled()
        window.dispatchEvent(new Event("pagehide"))
        expect(closed).toHaveBeenCalledTimes(3)
        window.dispatchEvent(new Event("pageshow"))
        audio.dispose()
        window.dispatchEvent(new Event("pointerdown"))
        muted(true)
        muted(false)
        expect(created).toHaveBeenCalledTimes(4)
        expect(closed).toHaveBeenCalledTimes(4)
        vi.advanceTimersByTime(1) // Flush the settings store's localStorage events.
        expect(vi.getTimerCount()).toBe(0)
    })
})
