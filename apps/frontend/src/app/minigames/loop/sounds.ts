import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {createSoundPlayer, type SoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {blastRig, click, detune, enclose, filteredNoise, shatter, type Synth, tone} from "@clickplanet/globe/synths.ts"


const fill: Synth = (ctx, at, {volume, pitch}) => {
    const p = detune(0.03)
    tone(ctx, at, volume, {type: "sine", from: 300 * p, to: 130 * p, start: 0, length: 0.11, gain: 0.32})
    const notes = pitch > 1.4 ? [660, 880, 1047, 1319, 1568] : pitch > 1.1 ? [660, 880, 1047, 1319] : [660, 880, 1047]
    notes.forEach((from, i) => {
        tone(ctx, at, volume, {type: "triangle", from: from * p, to: from * p * 1.25, start: 0.03 + i * 0.04, length: 0.08, gain: 0.09})
    })
}

const mine: Synth = (ctx, at, options) => {
    const rig = blastRig(ctx, options.volume, 0.15)
    const burst = at + 0.03
    filteredNoise(ctx, at, rig.bus, {start: 0, length: 0.02, attack: 0.001, gain: 0.7, filter: "bandpass", from: 2500, q: 2})
    tone(ctx, burst, 1, {type: "sine", from: 120, to: 40, start: 0, length: 0.4, gain: 2}, rig.bus)
    tone(ctx, burst, 1, {type: "square", from: 80, to: 40, start: 0, length: 0.2, gain: 0.35}, rig.bus)
    filteredNoise(ctx, burst, rig.bus, {start: 0, length: 0.4, attack: 0.002, gain: 1.5, filter: "lowpass", from: 2200, to: 150, q: 1.4})
    rig.release(burst + 0.6)
}

const kill: Synth = (ctx, at, options) => {
    mine(ctx, at, options)
    shatter(ctx, at, {...options, volume: options.volume * 0.6})
}

const fall: Synth = (ctx, at, {volume, pitch: length}) => {
    const p = detune(0.03)
    const notes = [1319, 1175, 1047, 880, 784, 659, 523, 440, 392, 330]
    notes.forEach((from, i) => {
        const start = (i / notes.length) * length
        tone(ctx, at, volume, {type: "triangle", from: from * p, to: from * p * 0.8, start, length: 0.07, gain: 0.08 * (1 - i / notes.length * 0.4)})
    })
    tone(ctx, at, volume, {type: "sine", from: 140 * p, to: 70 * p, start: length, length: 0.16, gain: 0.3})
}

const death: Synth = mine

const leave: Synth = (ctx, at, {volume}) => click(ctx, at, {volume: volume * 0.45, onWater: false, pitch: 1.35})

const danger: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "sine", from: 75, to: 50, start: 0, length: 0.09, gain: 0.55})
    tone(ctx, at, volume, {type: "sine", from: 70, to: 48, start: 0.14, length: 0.08, gain: 0.35})
}

const tick: Synth = (ctx, at, {volume}) => click(ctx, at, {volume: volume * 0.5, onWater: false, pitch: 1.8})

const win: Synth = enclose

const lose: Synth = (ctx, at, options) => {
    tone(ctx, at, options.volume, {type: "triangle", from: 392, to: 370, start: 0, length: 0.2, gain: 0.2})
    tone(ctx, at, options.volume, {type: "triangle", from: 311, to: 290, start: 0.2, length: 0.25, gain: 0.2})
    tone(ctx, at, options.volume, {type: "triangle", from: 233, to: 196, start: 0.45, length: 0.5, gain: 0.22})
}

const SYNTHS = {fill, fall, kill, death, far: mine, leave, danger, tick, win, lose, go: tick}
export type BattleSound = keyof typeof SYNTHS

const GAPS: Record<BattleSound, number> = {fill: 60, fall: 400, kill: 80, death: 200, far: 300, leave: 150, danger: 350, tick: 200, win: 500, lose: 500, go: 0}

export const sounds: SoundPlayer<BattleSound> = createSoundPlayer({
    synths: SYNTHS,
    minGapMs: GAPS,
    isAudible: () => useSoundSettings.getState().settings.enabled,
})

export function buzz(pattern: number | number[]) {
    if (!useSoundSettings.getState().settings.enabled || typeof navigator.vibrate !== "function") return
    navigator.vibrate(pattern)
}
