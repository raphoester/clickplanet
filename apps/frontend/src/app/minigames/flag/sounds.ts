import {createClickBuzz} from "@clickplanet/globe/clickBuzz.ts"
import {createSoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {filteredNoise, shatter, type Synth, tone} from "@clickplanet/globe/synths.ts"
import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {useMinigames} from "../minigamesStore.ts"
import {FLAG_HZ, FLAG_RULES, type FlagFrame} from "./types.ts"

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

const shield: Synth = (ctx, at, {volume, pitch}) => {
    tone(ctx, at, volume, {type: "sine", from: 784 * pitch, to: 830 * pitch, start: 0, length: 0.19, gain: 0.18})
    tone(ctx, at, volume, {type: "sine", from: 1245 * pitch, start: 0.055, length: 0.3, gain: 0.15})
}

const pulse: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 970, to: 205, start: 0, length: 0.095, gain: 0.14})
    tone(ctx, at, volume, {type: "sine", from: 1520, to: 260, start: 0.015, length: 0.08, gain: 0.055})
}

// A short, low drum under the higher possession scale. The final three
// land a softer second stroke, leaving room for the result chord.
const clockPitch = (left: number) => 2 ** ((10 - left) / 12)

const clock: Synth = (ctx, at, {volume, pitch}) => {
    tone(ctx, at, volume, {type: "sine", from: 213 * pitch, to: 73, start: 0, length: 0.21, gain: 0.35})
    tone(ctx, at, volume, {type: "triangle", from: 529 * pitch, to: 230, start: 0, length: 0.08, gain: 0.13})
    if (pitch >= clockPitch(3)) tone(ctx, at, volume, {type: "sine", from: 182 * pitch, to: 95, start: 0.2, length: 0.15, gain: 0.21})
}

const collect: Synth = (ctx, at, {volume, pitch}) => {
    tone(ctx, at, volume, {type: "sine", from: 659 * pitch, start: 0, length: 0.11, gain: 0.15})
    tone(ctx, at, volume, {type: "sine", from: 988 * pitch, start: 0.05, length: 0.16, gain: 0.12})
}

const knockout: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 275, to: 62, start: 0, length: 0.21, gain: 0.34})
    filteredNoise(ctx, at, ctx.destination, {
        filter: "bandpass", from: 1250, to: 180, q: 1.2,
        start: 0, length: 0.15, attack: 0.003, gain: 0.42 * volume,
    })
}

// Resolve the rising possession notes into a chord as the medal lands.
// A loss has a short downward slide and the sound of the crest splitting.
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

const STEP_TICKS = FLAG_HZ * 0.4

// Snapshot only the counters we hear. A local round can mutate its pilot in place.
function snapshot({time, carrier, streak, pilots, shots}: FlagFrame, follow: number, index: number) {
    const {boosted, interceptions, spinUntil, pickupTick, pickupKind} = pilots[follow]
    const {shieldUntil = 0, gustUntil = 0, fireUntil = 0} = pilots[follow]
    const shot = shots?.find(s => s.owner === follow)?.until
    return {time, carrier, follow, index, boosted, pickupTick, pickupKind, interceptions, spinUntil,
        shieldUntil, gustUntil, fireUntil, shot, beat: Math.floor(streak / STEP_TICKS)}
}

export function flagSounds(roundSeconds = FLAG_RULES.roundSeconds) {
    const watching = useMinigames.getState().match?.watching
    const enabled = () => useSoundSettings.getState().settings.enabled
    const player = createSoundPlayer({
        synths: {step, tear, capture, boost, intercept, knockout, shield, pulse, collect, clock, victory, defeat},
        minGapMs: {step: 120, tear: 150, capture: 150, boost: 240, intercept: 120, knockout: 200, shield: 200,
            pulse: 100, collect: 100, clock: 400, victory: 0, defeat: 0},
        isAudible: enabled,
    })
    const buzz = createClickBuzz({isOn: enabled})
    let previous: ReturnType<typeof snapshot> | undefined
    let disposed = false
    let finished = false
    let lastSecond = 11

    function update(frame: FlagFrame, follow: number, index = 0) {
        if (disposed || finished || document.hidden || !enabled() || !frame.pilots[follow]) return
        const last = previous
        const now = snapshot(frame, follow, index)
        previous = now
        // A join or reconnect gives us a baseline, never a burst of old events.
        if (!last || now.time <= last.time || now.time - last.time > 0.3) return

        // Use the match clock, never a second wall timer. A resync or late join
        // cannot replay missed beats, even when the server clock moves backwards.
        const left = Math.ceil(roundSeconds - now.time)
        if (now.time >= 0 && left > 0 && left < lastSecond && left < Math.ceil(roundSeconds - last.time)) {
            lastSecond = left
            player.play("clock", {volume: 0.64 + (10 - left) * 0.04, pitch: clockPitch(left)})
        }

        const own = now.carrier === follow
        const sameFlag = now.index === last.index
        const changed = now.carrier !== last.carrier
        // A nearer flag can take focus without changing hands. Across flags
        // only a gain or loss by the same pilot counts.
        if (changed) {
            if (last.carrier >= 0 && (sameFlag || (follow === last.follow && last.carrier === follow))) {
                player.play("tear", {volume: last.carrier === follow ? 1 : own ? 0.65 : 0.35})
            }
            if (now.carrier >= 0 && (sameFlag || (follow === last.follow && own))) {
                player.play("capture", {volume: own ? 1 : 0.4})
            }
        } else if (sameFlag && now.carrier >= 0 && now.beat > last.beat) {
            player.play("step", {volume: own ? 1 : 0.34, pitch: 2 ** ((now.beat % 12) / 12)})
        }

        // Auto-follow changes pilots on a steal. Keep the global cues above,
        // but never compare one pilot's counters with another's.
        if (follow !== last.follow) return
        const pickup = now.pickupTick !== last.pickupTick && now.pickupKind
        const boosted = (now.boosted && !last.boosted) || (now.gustUntil > last.gustUntil && now.gustUntil > now.time)
        const shielded = now.shieldUntil > last.shieldUntil && now.shieldUntil > now.time
        const firing = now.fireUntil > last.fireUntil && now.fireUntil > now.time
        const hit = now.spinUntil > last.spinUntil
        const intercepted = now.interceptions > last.interceptions
        const blocked = !now.shieldUntil && last.shieldUntil > now.time
        if (pickup) player.play("collect", {pitch: pickup === "fire" ? 1.25 : pickup === "gust" ? 0.8 : 1})
        if (shielded) player.play("shield")
        if (firing || (now.shot && now.shot !== last.shot)) player.play("pulse")
        if (boosted) player.play("boost")
        if (intercepted) player.play("intercept")
        else if (hit || blocked) player.play("knockout", {volume: blocked ? 0.55 : 1})
        if (!watching && (hit || pickup || blocked || boosted || shielded || firing || intercepted || (changed && own))) {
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
        finish(won: boolean) {
            if (disposed || finished || watching) return
            finished = true
            player.play(won ? "victory" : "defeat")
        },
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
