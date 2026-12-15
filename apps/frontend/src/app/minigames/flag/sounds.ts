import {createClickBuzz} from "@clickplanet/globe/clickBuzz.ts"
import {createSoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {filteredNoise, shatter, type Synth, tone} from "@clickplanet/globe/synths.ts"
import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {useMinigames} from "../minigamesStore.ts"
import {FLAG_HZ, type FlagFrame} from "./types.ts"

// A Shepard scale. Each step raises all four voices a semitone. As the highest
// fades out, a new one comes in below, so even the octave boundary rises.
const step: Synth = (ctx, at, {volume, pitch}) => {
    for (let octave = 0; octave < 4; octave++) {
        const height = octave + Math.log2(pitch)
        const gain = 0.115 * Math.sin(Math.PI * height / 4) ** 2
        if (gain < 0.001) continue
        const from = 130.81 * 2 ** height
        tone(ctx, at, volume, {type: "sine", from, start: 0, length: 0.3, gain})
    }
}

const tear: Synth = (ctx, at, options) => {
    const {volume} = options
    shatter(ctx, at, {...options, volume: volume * 0.45})
    tone(ctx, at, volume, {type: "sine", from: 190, to: 46, start: 0, length: 0.42, gain: 0.46})
    tone(ctx, at, volume, {type: "triangle", from: 283, to: 68, start: 0.012, length: 0.22, gain: 0.17})
    for (let i = 0; i < 4; i++) {
        filteredNoise(ctx, at, ctx.destination, {
            filter: "bandpass", from: 1800 - 320 * i, to: 240, q: 1.5,
            start: 0.026 * i, length: 0.1, attack: 0.002, gain: 0.4 * volume,
        })
    }
}

const capture: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 392, to: 523, start: 0, length: 0.12, gain: 0.14})
    tone(ctx, at, volume, {type: "sine", from: 1047, start: 0.075, length: 0.28, gain: 0.13})
}

const boost: Synth = (ctx, at, {volume}) => {
    filteredNoise(ctx, at, ctx.destination, {
        filter: "bandpass", from: 320, to: 2900, q: 1.2,
        start: 0, length: 0.44, attack: 0.09, gain: 0.33 * volume,
    })
    tone(ctx, at, volume, {type: "triangle", from: 155, to: 670, start: 0.06, length: 0.28, gain: 0.1})
}

const intercept: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 784, start: 0, length: 0.14, gain: 0.18})
    tone(ctx, at, volume, {type: "triangle", from: 1175, start: 0.055, length: 0.2, gain: 0.16})
    tone(ctx, at, volume, {type: "sine", from: 1568, start: 0.105, length: 0.28, gain: 0.08})
}

const STEP_TICKS = FLAG_HZ * 0.4

// Snapshot only the counters we hear. A local round can mutate its pilot in place.
function snapshot({time, carrier, streak, pilots}: FlagFrame, follow: number) {
    const {boosted, interceptions} = pilots[follow]
    return {time, carrier, follow, boosted, interceptions, beat: Math.floor(streak / STEP_TICKS)}
}

export function flagSounds() {
    const watching = useMinigames.getState().match?.watching
    const enabled = () => useSoundSettings.getState().settings.enabled
    const player = createSoundPlayer({
        synths: {step, tear, capture, boost, intercept},
        minGapMs: {step: 120, tear: 150, capture: 150, boost: 240, intercept: 120},
        isAudible: enabled,
    })
    const buzz = createClickBuzz({isOn: enabled})
    let previous: ReturnType<typeof snapshot> | undefined
    let disposed = false

    function update(frame: FlagFrame, follow: number) {
        if (disposed || document.hidden || !enabled() || !frame.pilots[follow]) return
        const last = previous
        const now = snapshot(frame, follow)
        previous = now
        // A join or reconnect gives us a baseline, never a burst of old events.
        if (!last || now.time <= last.time || now.time - last.time > 0.3) return

        const own = now.carrier === follow
        const changed = now.carrier !== last.carrier
        if (changed) {
            if (last.carrier >= 0) player.play("tear", {volume: last.carrier === follow ? 1 : own ? 0.65 : 0.35})
            if (now.carrier >= 0) player.play("capture", {volume: own ? 1 : 0.4})
        } else if (now.carrier >= 0 && now.beat > last.beat) {
            player.play("step", {volume: own ? 1 : 0.34, pitch: 2 ** ((now.beat % 12) / 12)})
        }

        // Auto-follow changes pilots on a steal. Keep the global cues above,
        // but never compare one pilot's counters with another's.
        if (follow !== last.follow) return
        const boosted = now.boosted && !last.boosted
        const intercepted = now.interceptions > last.interceptions
        if (boosted) player.play("boost")
        if (intercepted) player.play("intercept")
        if (!watching && (boosted || intercepted || (changed && own))) {
            buzz("tick", typeof matchMedia === "function" && matchMedia("(pointer: coarse)").matches)
        }
    }

    function silence() {
        previous = undefined
        player.dispose()
    }

    function unlock() {
        if (!document.hidden) player.unlock()
    }

    function sync() {
        if (document.hidden || !enabled()) silence()
        // A reloaded match can start before this page has seen any gesture.
        else if (navigator.userActivation?.hasBeenActive !== false) unlock()
    }

    const unsubscribe = useSoundSettings.subscribe(({settings}, before) => {
        if (settings.enabled !== before.settings.enabled) sync()
    })
    window.addEventListener("pointerdown", unlock, true)
    window.addEventListener("keydown", unlock, true)
    window.addEventListener("pagehide", silence)
    window.addEventListener("pageshow", sync)
    document.addEventListener("visibilitychange", sync)
    sync()

    return {
        update,
        dispose() {
            disposed = true
            unsubscribe()
            window.removeEventListener("pointerdown", unlock, true)
            window.removeEventListener("keydown", unlock, true)
            window.removeEventListener("pagehide", silence)
            window.removeEventListener("pageshow", sync)
            document.removeEventListener("visibilitychange", sync)
            silence()
        },
    }
}
