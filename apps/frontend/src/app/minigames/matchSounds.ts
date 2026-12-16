import {createSoundPlayer, type SoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {shatter, type Synth, tone} from "@clickplanet/globe/synths.ts"
import {CRITICAL_SECONDS, FINAL_SECONDS, type MatchClock, secondsLeft} from "@clickplanet/ui/matchClock.ts"
import {useSoundSettings} from "../sound/soundSettingsStore.ts"

// The low drum climbs a semitone per second. The last three get a softer second stroke.
const clockPitch = (left: number) => 2 ** ((FINAL_SECONDS - left) / 12)

const clock: Synth = (ctx, at, {volume, pitch}) => {
    tone(ctx, at, volume, {type: "sine", from: 213 * pitch, to: 73, start: 0, length: 0.21, gain: 0.35})
    tone(ctx, at, volume, {type: "triangle", from: 529 * pitch, to: 230, start: 0, length: 0.08, gain: 0.13})
    if (pitch >= clockPitch(CRITICAL_SECONDS)) tone(ctx, at, volume, {type: "sine", from: 182 * pitch, to: 95, start: 0.2, length: 0.15, gain: 0.21})
}

// Resolve into a chord as the medal lands, or a slide and the sound of the crest splitting.
const victory: Synth = (ctx, at, {volume}) => {
    for (const [i, from] of [392, 523.25, 659.25, 783.99, 1046.5].entries()) {
        tone(ctx, at, volume, {type: "triangle", from, start: i * 0.095, length: i < 2 ? 0.22 : 0.71, gain: 0.155})
    }
    tone(ctx, at, volume, {type: "sine", from: 130.81, start: 0.37, length: 0.62, gain: 0.27})
}

const defeat: Synth = (ctx, at, options) => {
    tone(ctx, at, options.volume, {type: "triangle", from: 311, to: 73, start: 0.06, length: 0.49, gain: 0.22})
    shatter(ctx, at + 0.36, {...options, volume: options.volume * 0.45})
    tone(ctx, at, options.volume, {type: "sine", from: 118, to: 42, start: 0.36, length: 0.62, gain: 0.41})
}

const enabled = () => useSoundSettings.getState().settings.enabled
const shared = {clock, victory, defeat}
type MatchSound = keyof typeof shared

// The round and the game's own effects use one context and one mute switch.
export function matchPlayer<Name extends string>(synths: Record<Name, Synth>, minGapMs: Record<Name, number>) {
    return createSoundPlayer<Name | MatchSound>({
        synths: {...synths, ...shared},
        minGapMs: {...minGapMs, clock: 400, victory: 0, defeat: 0},
        isAudible: enabled,
    })
}

export function matchSounds(player: SoundPlayer<MatchSound>, onReset?: () => void) {
    let lastTime: number | undefined
    let lowest = FINAL_SECONDS + 1
    let finished = false
    let disposed = false

    function resync() {
        lastTime = undefined
        onReset?.()
    }

    function silence() {
        resync()
        player.dispose()
    }

    function unlock() {
        if (!document.hidden && enabled()) player.unlock()
    }

    function sync() {
        if (document.hidden || !enabled()) silence()
        // A reloaded match can start before this page has seen any gesture.
        else if (navigator.userActivation?.hasBeenActive !== false) unlock()
    }

    const unsubscribe = useSoundSettings.subscribe(({settings}, before) => {
        if (settings.enabled !== before.settings.enabled) sync()
    })
    const listening = new AbortController()
    const {signal} = listening
    window.addEventListener("pointerdown", unlock, {capture: true, signal})
    window.addEventListener("keydown", unlock, {capture: true, signal})
    window.addEventListener("pagehide", silence, {signal})
    window.addEventListener("pageshow", sync, {signal})
    document.addEventListener("visibilitychange", sync, {signal})
    sync()

    return {
        resync,
        // Only a live crossing earns a beat. Joining, resyncing or returning
        // from the background establishes a baseline, even after a rewind.
        countdown(clock: MatchClock) {
            const {elapsed} = clock
            if (disposed || finished || document.hidden || !enabled()) return
            const last = lastTime
            lastTime = elapsed
            if (elapsed < 0) return
            const left = secondsLeft(clock)
            if (left >= lowest) return
            lowest = left
            if (left === 0 || last === undefined || elapsed - last > 0.3) return
            player.play("clock", {volume: 0.64 + (FINAL_SECONDS - left) * 0.04, pitch: clockPitch(left)})
        },
        finish(won: boolean) {
            if (disposed || finished) return
            finished = true
            if (!document.hidden && enabled()) player.play(won ? "victory" : "defeat")
        },
        dispose() {
            if (disposed) return
            disposed = true
            unsubscribe()
            listening.abort()
            silence()
        },
    }
}
