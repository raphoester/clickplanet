import {blastRig, bomb, fall, filteredNoise, reverb, Synth, tone} from "@clickplanet/globe/synths.ts";
import {SoundName} from "../../domain/soundSettings.ts";
import {TITLE_REVEAL} from "../../domain/titleReveal.ts";

export type {Synth, SynthOptions} from "@clickplanet/globe/synths.ts";

const detune = (spread: number) => 1 + (Math.random() * 2 - 1) * spread

// Detuned less in a streak, so each take is heard a step above the last.
const click: Synth = (ctx, at, {volume, pitch: rise}) => {
    const pitch = rise * detune(rise > 1 ? 0.01 : 0.08)
    tone(ctx, at, volume, {type: "sine", from: 720 * pitch, to: 260 * pitch, start: 0, length: 0.07, gain: 0.25})
}

const refused: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 240, to: 220, start: 0, length: 0.09, gain: 0.35})
    tone(ctx, at, volume, {type: "triangle", from: 170, to: 150, start: 0.1, length: 0.16, gain: 0.35})
}

const bonusSpawn: Synth = (ctx, at, {volume}) => {
    ;[1047, 1319, 1568, 2093].forEach((from, i) => {
        tone(ctx, at, volume, {type: "sine", from, start: i * 0.06, length: 0.22, gain: 0.14})
    })
}

const bonusCaught: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "square", from: 988, start: 0, length: 0.08, gain: 0.07})
    tone(ctx, at, volume, {type: "square", from: 1319, start: 0.08, length: 0.45, gain: 0.07})
}

const spread: Synth = (ctx, at, {volume}) => {
    const pitch = detune(0.05)
    tone(ctx, at, volume, {type: "sine", from: 320 * pitch, to: 140 * pitch, start: 0, length: 0.12, gain: 0.3})
    ;[660, 784, 880, 1047, 1175, 1319].forEach((from, i) => {
        tone(ctx, at, volume, {type: "sine", from: from * pitch, to: from * pitch * 1.6, start: 0.03 + i * 0.035, length: 0.06, gain: 0.1})
    })
}

const enclose: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 220, to: 880, start: 0, length: 0.5, gain: 0.12})
    ;[523, 659, 784, 1047].forEach((from) => {
        tone(ctx, at, volume, {type: "triangle", from, start: 0.5, length: 0.7, gain: 0.08})
    })
    for (let i = 0; i < 8; i++) {
        tone(ctx, at, volume, {type: "sine", from: 1568 + Math.random() * 1200, start: 0.52 + i * 0.055, length: 0.12, gain: 0.05})
    }
    tone(ctx, at, volume, {type: "sine", from: 262, start: 0.55, length: 0.9, gain: 0.2})
    tone(ctx, at, volume, {type: "sine", from: 196, start: 0.8, length: 1.1, gain: 0.18})
}

// After the fall, the water rising: a low rumble, then the wash rolling in over two seconds.
const wave: Synth = (ctx, at, {volume}) => {
    const rig = blastRig(ctx, volume, 0.4)
    const impact = fall(ctx, at, rig.bus)

    tone(ctx, impact, 1, {type: "sine", from: 70, to: 30, start: 0, length: 1.4, gain: 1.6}, rig.bus)
    filteredNoise(ctx, impact, rig.bus, {start: 0, length: 1.2, attack: 0.05, gain: 1.2, filter: "lowpass", from: 300, to: 70, q: 0.9})
    filteredNoise(ctx, impact, rig.bus, {start: 0.35, length: 2.2, attack: 0.8, gain: 1.1, filter: "bandpass", from: 500, to: 1800, q: 0.5})

    rig.release(impact + 2.6)
}

// The water striking a shield: a short clang of a few inharmonic partials.
const clang: Synth = (ctx, at, {volume}) => {
    const pitch = detune(0.05)
    ;[620, 1490, 2370].forEach((from, i) => {
        tone(ctx, at, volume, {type: "triangle", from: from * pitch, start: 0, length: 0.45 - i * 0.1, gain: 0.09})
    })
}

const MINE_FUSE = 0.05

// The pressure plate's click, then one short, dry thump. No fall: the take that set it off was the fall, so the thump
// lands with the blast drawn.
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

const quiz: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 784, start: 0, length: 0.1, gain: 0.16})
    tone(ctx, at, volume, {type: "triangle", from: 1047, start: 0.09, length: 0.1, gain: 0.16})
    tone(ctx, at, volume, {type: "triangle", from: 1319, to: 1661, start: 0.18, length: 0.3, gain: 0.14})
}

const quizRight: Synth = (ctx, at, {volume}) => {
    ;[523, 659, 784].forEach((from) => {
        tone(ctx, at, volume, {type: "triangle", from, start: 0, length: 0.32, gain: 0.06})
    })
    tone(ctx, at, volume, {type: "sine", from: 1047, start: 0.1, length: 0.5, gain: 0.08})
}

const quizWrong: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "sine", from: 440, to: 415, start: 0, length: 0.14, gain: 0.18})
    tone(ctx, at, volume, {type: "sine", from: 349, to: 311, start: 0.13, length: 0.34, gain: 0.15})
}

const chat: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "sine", from: 880, start: 0, length: 0.08, gain: 0.12})
    tone(ctx, at, volume, {type: "sine", from: 1175, start: 0.07, length: 0.14, gain: 0.12})
}

const ROLL = 18

const title: Synth = (ctx, at, {volume}) => {
    const hit = TITLE_REVEAL.impact

    const limiter = ctx.createDynamicsCompressor()
    limiter.threshold.value = -10
    limiter.ratio.value = 6
    const level = ctx.createGain()
    level.gain.value = volume
    const room = ctx.createConvolver()
    room.buffer = reverb(ctx)
    const wet = ctx.createGain()
    wet.gain.value = 0.3
    limiter.connect(level).connect(ctx.destination)
    level.connect(room).connect(wet).connect(ctx.destination)

    filteredNoise(ctx, at, limiter, {start: 0, length: hit, attack: hit * 0.95, gain: 0.12, filter: "bandpass", from: 400, to: 5000, q: 1.2})
    for (let i = 0; i < ROLL; i++) {
        const start = 0.2 + (hit - 0.24) * (1 - (1 - i / ROLL) ** 1.6)
        filteredNoise(ctx, at, limiter, {start, length: 0.05, attack: 0.002, gain: 0.05 + 0.25 * i / ROLL, filter: "bandpass", from: 2000, q: 0.8})
    }

    tone(ctx, at, 1, {type: "sine", from: 150, to: 40, start: hit, length: 0.9, gain: 0.7}, limiter)
    filteredNoise(ctx, at, limiter, {start: hit, length: 1.8, attack: 0.002, gain: 0.3, filter: "highpass", from: 2500})
    ;[262, 523, 659, 784].forEach((from) => {
        tone(ctx, at, 1, {type: "square", from, start: hit, length: 0.14, gain: 0.05}, limiter)
    })
    ;[523, 659, 784, 1047].forEach((from) => {
        tone(ctx, at, 1, {type: "triangle", from, start: hit + 0.16, length: 1.9, gain: 0.09}, limiter)
        tone(ctx, at, 1, {type: "square", from, start: hit + 0.16, length: 1.2, gain: 0.02}, limiter)
    })
    ;[1568, 2093, 2637, 3136].forEach((from, i) => {
        tone(ctx, at, 1, {type: "sine", from, start: hit + 0.2 + i * 0.06, length: 0.3, gain: 0.05}, limiter)
    })

    window.setTimeout(
        () => [limiter, level, room, wet].forEach((node) => node.disconnect()),
        (at + hit - ctx.currentTime + 6) * 1000,
    )
}

// A gate slamming shut, then the shields ringing in as the wave runs over the land.
const fortify: Synth = (ctx, at, {volume}) => {
    const out = ctx.createGain()
    out.gain.value = 1
    out.connect(ctx.destination)
    filteredNoise(ctx, at, out, {start: 0, length: 0.18, gain: 0.35 * volume, filter: "lowpass", from: 900, to: 120})
    tone(ctx, at, volume, {type: "sine", from: 110, to: 55, start: 0, length: 0.35, gain: 0.45}, out)
    tone(ctx, at, volume, {type: "triangle", from: 196, start: 0.02, length: 0.5, gain: 0.12}, out)
    ;[784, 988, 1175, 1568, 1976].forEach((from, i) => {
        tone(ctx, at, volume, {type: "sine", from, start: 0.18 + i * 0.16, length: 0.9, gain: 0.07}, out)
        tone(ctx, at, volume, {type: "sine", from: from * 2.76, start: 0.18 + i * 0.16, length: 0.35, gain: 0.025}, out)
    })
    window.setTimeout(() => out.disconnect(), (at - ctx.currentTime + 2.5) * 1000)
}

// Steel jaws slamming shut: a hard click of bright noise, the clang of the jaws' few inharmonic partials, and a short
// low thump, all under a quarter of a second.
const trap: Synth = (ctx, at, {volume}) => {
    const pitch = detune(0.04)
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.05, gain: 0.5 * volume, attack: 0.001, filter: "highpass", from: 3000})
    ;[1830, 2470, 3390, 4210].forEach((from, i) => {
        tone(ctx, at, volume, {type: "triangle", from: from * pitch, start: 0.002, length: 0.22 - i * 0.03, gain: 0.07})
    })
    tone(ctx, at, volume, {type: "sine", from: 140, to: 60, start: 0, length: 0.09, gain: 0.4})
}

// The last shield of a tile breaking: a dry crack of bright noise and a few high steel partials that drop as they ring,
// under a quarter of a second.
const shatter: Synth = (ctx, at, {volume}) => {
    const pitch = detune(0.05)
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.06, gain: 0.45 * volume, attack: 0.001, filter: "highpass", from: 2500})
    ;[2210, 3170, 4430].forEach((from, i) => {
        tone(ctx, at, volume, {type: "triangle", from: from * pitch, to: from * pitch * 0.85, start: 0.004 + i * 0.012, length: 0.2 - i * 0.04, gain: 0.06})
    })
}

// The interface's sounds sit well under the tile click, the loudest sound a player hears often.

// A button pressed: a soft, low wooden thock, a knock of dull noise over a sine that drops, under 70 ms.
const press: Synth = (ctx, at, {volume}) => {
    const pitch = detune(0.03)
    filteredNoise(ctx, at, ctx.destination, {start: 0, length: 0.025, gain: 0.05 * volume, attack: 0.001, filter: "bandpass", from: 1400, q: 1.5})
    tone(ctx, at, volume, {type: "sine", from: 300 * pitch, to: 150 * pitch, start: 0, length: 0.06, gain: 0.11})
}

// The pointer on a button: a tiny high tick, 20 ms.
const hover: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 2100, to: 1800, start: 0, length: 0.02, gain: 0.025})
}

// A panel opening: two short notes a fifth apart, rising, 150 ms.
const panel: Synth = (ctx, at, {volume}) => {
    tone(ctx, at, volume, {type: "triangle", from: 587, start: 0, length: 0.07, gain: 0.06})
    tone(ctx, at, volume, {type: "triangle", from: 880, start: 0.06, length: 0.09, gain: 0.06})
}

export const SYNTHS: Record<SoundName, Synth> = {
    click, refused, bonusSpawn, bonusCaught, spread, enclose, bomb, mine, chat, quiz, quizRight, quizWrong, title, fortify,
    trap, wave, clang, shatter,
    press, hover, panel,
}
