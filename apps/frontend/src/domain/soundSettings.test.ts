import {describe, expect, it} from "vitest"
import {
    DEFAULT_SOUND_SETTINGS,
    isAnthemAudible,
    isAudible,
    MUTED_SOUND_SETTINGS,
    parseSoundSettings,
    SOUNDS,
    switchOf,
    SWITCHES,
} from "./soundSettings.ts"

describe("parseSoundSettings", () => {
    it("starts with every sound on", () => {
        expect(parseSoundSettings(null)).toEqual(DEFAULT_SOUND_SETTINGS)
        expect(Object.values(DEFAULT_SOUND_SETTINGS.sounds).every(Boolean)).toBe(true)
    })

    it("reads back what was saved", () => {
        const saved = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, chat: false}}
        expect(parseSoundSettings(JSON.stringify(saved))).toEqual(saved)
    })

    it("falls back to the default for anything it cannot read", () => {
        expect(parseSoundSettings("not json")).toEqual(DEFAULT_SOUND_SETTINGS)
        expect(parseSoundSettings("42")).toEqual(DEFAULT_SOUND_SETTINGS)
        expect(parseSoundSettings(JSON.stringify({enabled: "yes", sounds: {click: 1}}))).toEqual(DEFAULT_SOUND_SETTINGS)
    })

    it("starts from the settings it is given when nothing readable was saved", () => {
        expect(parseSoundSettings(null, MUTED_SOUND_SETTINGS)).toEqual(MUTED_SOUND_SETTINGS)
        expect(parseSoundSettings("not json", MUTED_SOUND_SETTINGS)).toEqual(MUTED_SOUND_SETTINGS)
        expect(isAnthemAudible(MUTED_SOUND_SETTINGS)).toBe(false)
        expect(isAudible(MUTED_SOUND_SETTINGS, "click")).toBe(false)
    })

    it("keeps what was saved over the settings it is given", () => {
        const saved = JSON.stringify(DEFAULT_SOUND_SETTINGS)
        expect(parseSoundSettings(saved, MUTED_SOUND_SETTINGS)).toEqual(DEFAULT_SOUND_SETTINGS)
    })

    it("turns on a sound the saved settings do not know about", () => {
        const parsed = parseSoundSettings(JSON.stringify({enabled: false, sounds: {click: false}}))
        expect(parsed.enabled).toBe(false)
        expect(parsed.sounds.click).toBe(false)
        expect(parsed.sounds.bomb).toBe(true)
    })
})

describe("the anthem settings", () => {
    it("start on, quietly", () => {
        expect(DEFAULT_SOUND_SETTINGS.anthem).toEqual({on: true, volume: 0.3})
    })

    it("read back what was saved", () => {
        const saved = {...DEFAULT_SOUND_SETTINGS, anthem: {on: false, volume: 0.8}}
        expect(parseSoundSettings(JSON.stringify(saved))).toEqual(saved)
    })

    it("fall back field by field", () => {
        const stored = {enabled: true, sounds: {}, anthem: {on: false, volume: 7}}
        expect(parseSoundSettings(JSON.stringify(stored)).anthem).toEqual({on: false, volume: 0.3})
        expect(parseSoundSettings(JSON.stringify({enabled: true, sounds: {}})).anthem).toEqual({on: true, volume: 0.3})
    })

    it("are audible only with the master switch on and some volume", () => {
        expect(isAnthemAudible(DEFAULT_SOUND_SETTINGS)).toBe(true)
        expect(isAnthemAudible({...DEFAULT_SOUND_SETTINGS, enabled: false})).toBe(false)
        expect(isAnthemAudible({...DEFAULT_SOUND_SETTINGS, anthem: {on: true, volume: 0}})).toBe(false)
        expect(isAnthemAudible({...DEFAULT_SOUND_SETTINGS, anthem: {on: false, volume: 1}})).toBe(false)
    })
})

describe("isAudible", () => {
    it("needs both the master switch and the sound's own", () => {
        const chatOff = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, chat: false}}
        expect(isAudible(chatOff, "click")).toBe(true)
        expect(isAudible(chatOff, "chat")).toBe(false)
        expect(isAudible({...DEFAULT_SOUND_SETTINGS, enabled: false}, "click")).toBe(false)
    })

    it("lets the click switch cover every bonus click", () => {
        const clickOff = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, click: false}}
        for (const name of ["spread", "enclose"] as const) {
            expect(isAudible(DEFAULT_SOUND_SETTINGS, name)).toBe(true)
            expect(isAudible(clickOff, name)).toBe(false)
        }
    })

    it("lets the one quiz switch cover the banner and both answers", () => {
        const quizOff = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, quiz: false}}
        for (const name of ["quiz", "quizRight", "quizWrong"] as const) {
            expect(isAudible(DEFAULT_SOUND_SETTINGS, name)).toBe(true)
            expect(isAudible(quizOff, name)).toBe(false)
        }

        expect(isAudible(quizOff, "bonusSpawn")).toBe(true)
    })

    it("lets the bomb switch cover the mine and the trap", () => {
        const bombOff = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, bomb: false}}
        for (const name of ["bomb", "mine", "trap"] as const) {
            expect(isAudible(DEFAULT_SOUND_SETTINGS, name)).toBe(true)
            expect(isAudible(bombOff, name)).toBe(false)
        }
    })
})

describe("the buttons and menus switch", () => {
    it("covers the hover, the press and the panel", () => {
        const off = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, press: false}}
        for (const name of ["press", "hover", "panel"] as const) {
            expect(isAudible(DEFAULT_SOUND_SETTINGS, name)).toBe(true)
            expect(isAudible(off, name)).toBe(false)
        }
        expect(isAudible(off, "click")).toBe(true)
    })

    it("starts on for settings saved before it", () => {
        const parsed = parseSoundSettings(JSON.stringify({enabled: true, sounds: {click: true, chat: false}}))
        expect(parsed.sounds.press).toBe(true)
    })
})

describe("the switches and the sounds", () => {
    it("names every switch after a sound, so the panel can preview one by playing it", () => {
        for (const name of SWITCHES) {
            expect(SOUNDS).toContain(name)
        }
    })

    it("gives every sound a switch that exists", () => {
        for (const name of SOUNDS) {
            expect(SWITCHES).toContain(switchOf(name))
        }
    })
})
