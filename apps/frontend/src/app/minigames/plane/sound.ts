import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {createSoundPlayer, type SoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {blastRig, click, detune, fall, filteredNoise, landBlast, refused, type Rig, shatter, spread, type Synth, tone, waterBlast} from "@clickplanet/globe/synths.ts"

const MINE_FUSE = 0.05

const mine: Synth = (ctx, at, {volume}) => {
    const rig = blastRig(ctx, volume, 0.15)
    const {bus} = rig
    const burst = at + MINE_FUSE

    filteredNoise(ctx, at, bus, {start: 0, length: 0.02, attack: 0.001, gain: 0.7, filter: "bandpass", from: 2500, q: 2})
    tone(ctx, burst, 1, {type: "sine", from: 110, to: 40, start: 0, length: 0.5, gain: 2}, bus)
    tone(ctx, burst, 1, {type: "square", from: 75, to: 40, start: 0, length: 0.25, gain: 0.35}, bus)
    filteredNoise(ctx, burst, bus, {start: 0, length: 0.6, attack: 0.002, gain: 1.7, filter: "lowpass", from: 2200, to: 150, q: 1.4})
    filteredNoise(ctx, burst, bus, {start: 0, length: 0.05, attack: 0.001, gain: 1, filter: "highpass", from: 2500})

    rig.release(burst + 0.8)
}

const rooms = new WeakMap<AudioContext, AudioNode>()

const bomb: Synth = (ctx, at, {volume, onWater}) => {
    let room = rooms.get(ctx)
    if (!room) {
        room = blastRig(ctx, 1, 0.45).bus
        rooms.set(ctx, room)
    }
    const bus = ctx.createGain()
    bus.gain.value = volume
    bus.connect(room)
    const rig: Rig = {bus, release: (lastsUntil) => window.setTimeout(() => bus.disconnect(), (lastsUntil - ctx.currentTime + 4.5) * 1000)}
    const impact = fall(ctx, at, bus)
    if (onWater) waterBlast(ctx, impact, rig)
    else landBlast(ctx, impact, rig)
}

const gun: Synth = (ctx, at, {volume}) => {
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.035, gain: 0.16 * volume, attack: 0.001, filter: "bandpass", from: 1800 * detune(0.1), q: 1.2})
    tone(ctx, at, volume, {type: "square", from: 220 * detune(0.05), to: 120, start: 0, length: 0.03, gain: 0.04})
}

const flak: Synth = (ctx, at, {volume}) => {
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.18, gain: 0.5 * volume, attack: 0.002, filter: "lowpass", from: 900, to: 120, q: 1})
    tone(ctx, at, volume, {type: "sine", from: 90, to: 45, start: 0, length: 0.16, gain: 0.35})
}

const hurt: Synth = (ctx, at, {volume}) => {
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.06, gain: 0.25 * volume, attack: 0.001, filter: "bandpass", from: 700, q: 2})
}

const loop: Synth = (ctx, at, {volume}) => {
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.5, gain: 0.3 * volume, attack: 0.12, filter: "bandpass", from: 500, to: 1600, q: 1.5})
}

const boost: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 300, to: 900, start: 0, length: 0.22, gain: 0.18})
}

export type BattleSound = "bomb" | "click" | "refused" | "shatter" | "mine" | "gun" | "flak" | "hurt" | "loop" | "boost" | "spread"

const MIN_GAP_MS: Record<BattleSound, number> = {bomb: 150, click: 35, refused: 250, shatter: 60, mine: 80, gun: 55, flak: 90, hurt: 90, loop: 200, boost: 200, spread: 200}

export const sound: SoundPlayer<BattleSound> = createSoundPlayer({
    synths: {bomb, click, refused, shatter, mine, gun, flak, hurt, loop, boost, spread},
    minGapMs: MIN_GAP_MS,
    isAudible: () => useSoundSettings.getState().settings.enabled,
})

export function buzz(ms: number | number[]) {
    if (!useSoundSettings.getState().settings.enabled || typeof navigator.vibrate !== "function") return
    navigator.vibrate(ms)
}
