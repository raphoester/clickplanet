// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {DEFAULT_SOUND_SETTINGS, MUTED_SOUND_SETTINGS, SOUND_SETTINGS_STORAGE_KEY} from "../../domain/soundSettings.ts"

const LOCAL_KEY = `${SOUND_SETTINGS_STORAGE_KEY}-local`

afterEach(() => {
    window.localStorage.clear()
    vi.unstubAllEnvs()
    vi.unstubAllGlobals()
    vi.resetModules()
})

const loaded = async () => (await import("./soundSettingsStore.ts")).useSoundSettings

const builtOn = (hostname: string) => {
    vi.stubEnv("DEV", false)
    vi.stubGlobal("location", {hostname})
}

describe("the sound settings", () => {
    it("start from what this browser saved", async () => {
        const saved = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, chat: false}}
        window.localStorage.setItem(LOCAL_KEY, JSON.stringify(saved))

        expect((await loaded()).getState().settings).toEqual(saved)
    })

    it("save each change in this browser", async () => {
        const sound = await loaded()

        sound.getState().setSettings(DEFAULT_SOUND_SETTINGS)

        expect(JSON.parse(window.localStorage.getItem(LOCAL_KEY)!)).toEqual(DEFAULT_SOUND_SETTINGS)
    })

    it("start muted under the dev server, whatever the host", async () => {
        vi.stubGlobal("location", {hostname: "clickplanet.lol"})
        window.localStorage.setItem(SOUND_SETTINGS_STORAGE_KEY, JSON.stringify(DEFAULT_SOUND_SETTINGS))

        expect((await loaded()).getState().settings).toEqual(MUTED_SOUND_SETTINGS)
    })

    it("start muted in a build served from this machine, whatever the live key holds", async () => {
        builtOn("127.0.0.1")
        window.localStorage.setItem(SOUND_SETTINGS_STORAGE_KEY, JSON.stringify(DEFAULT_SOUND_SETTINGS))

        expect((await loaded()).getState().settings).toEqual(MUTED_SOUND_SETTINGS)
    })

    it("start with sound on the live site", async () => {
        builtOn("clickplanet.lol")

        expect((await loaded()).getState().settings).toEqual(DEFAULT_SOUND_SETTINGS)
    })

    it("keep what a player saved on the live site", async () => {
        builtOn("clickplanet.lol")
        const saved = {...DEFAULT_SOUND_SETTINGS, sounds: {...DEFAULT_SOUND_SETTINGS.sounds, chat: false}}
        window.localStorage.setItem(SOUND_SETTINGS_STORAGE_KEY, JSON.stringify(saved))

        expect((await loaded()).getState().settings).toEqual(saved)
    })
})
