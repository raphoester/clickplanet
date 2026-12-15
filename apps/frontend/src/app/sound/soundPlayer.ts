import {SoundName} from "../../domain/soundSettings.ts";
import {Synth, SynthOptions, SYNTHS} from "./synths.ts";
import {createSoundPlayer as createPlayer, SoundPlayer as Player} from "@clickplanet/globe/soundPlayer.ts";

export {SILENCE_MS} from "@clickplanet/globe/soundPlayer.ts";

export type PlaySound = (name: SoundName, options?: Partial<SynthOptions>) => void

export const MIN_GAP_MS: Record<SoundName, number> = {
    click: 35,
    refused: 250,
    bonusSpawn: 0,
    bonusCaught: 0,
    spread: 60,
    enclose: 200,
    bomb: 150,
    mine: 150,
    chat: 1500,
    quiz: 0,
    quizRight: 0,
    quizWrong: 0,
    title: 1000,
    fortify: 600,
    trap: 120,
    wave: 150,
    clang: 120,
    shatter: 60,
    press: 40,
    hover: 45,
    panel: 120,
    clashJoin: 150,
    clashBet: 120,
    clashReady: 150,
    clashAllReady: 600,
    clashTick: 300,
    clashSlam: 300,
    clashGo: 600,
}

export type SoundPlayerOptions = {
    isAudible: (name: SoundName) => boolean
    createContext?: () => AudioContext | undefined
    synths?: Record<SoundName, Synth>
    now?: () => number
    isHidden?: () => boolean
}

export type SoundPlayer = Player<SoundName>

export function createSoundPlayer({synths = SYNTHS, ...options}: SoundPlayerOptions): SoundPlayer {
    return createPlayer({...options, synths, minGapMs: MIN_GAP_MS})
}
