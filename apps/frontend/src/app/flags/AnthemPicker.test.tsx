// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {DEFAULT_SOUND_SETTINGS, MUTED_SOUND_SETTINGS, SOUND_SETTINGS_STORAGE_KEY} from "../../domain/soundSettings.ts"

const LOCAL_KEY = `${SOUND_SETTINGS_STORAGE_KEY}-local`
const LIVE = {hostname: "clickplanet.lol", host: "clickplanet.lol", origin: "https://clickplanet.lol", protocol: "https:", href: "https://clickplanet.lol/play", pathname: "/play", search: "", hash: ""}

let aloud: boolean[] = []

beforeEach(() => {
    aloud = []
    vi.spyOn(HTMLMediaElement.prototype, "play").mockImplementation(function (this: HTMLMediaElement) {
        aloud.push(!this.muted)
        return Promise.resolve()
    })
    vi.spyOn(HTMLMediaElement.prototype, "pause").mockImplementation(() => undefined)
})

afterEach(() => {
    cleanup()
    window.localStorage.clear()
    vi.restoreAllMocks()
    vi.unstubAllEnvs()
    vi.unstubAllGlobals()
    vi.resetModules()
})

const listen = async () => {
    const {default: AnthemPicker} = await import("./AnthemPicker.tsx")
    render(<AnthemPicker value="fr" onChange={() => undefined}/>)
    await act(async () => {
        fireEvent.click(screen.getByRole("button"))
    })
    return aloud
}

describe("the anthem preview", () => {
    it("shows the recording's credit only while it is selected", async () => {
        const {default: AnthemPicker} = await import("./AnthemPicker.tsx")
        const {rerender} = render(<AnthemPicker value="aq" onChange={() => undefined}/>)
        expect(screen.getByRole("option", {name: "Antarctica: Aurora", selected: true})).toBeTruthy()
        expect(screen.getByRole("link", {name: "Scott Buckley"})).toBeTruthy()
        expect(screen.getByRole("link", {name: "CC BY 4.0"})).toBeTruthy()

        rerender(<AnthemPicker value="fr" onChange={() => undefined}/>)
        expect(screen.queryByRole("link")).toBeNull()
    })

    it("stops a preview when a match begins and leaves it stopped on return", async () => {
        const {setWorldAudioPaused} = await import("../sound/worldAudio.ts")
        await listen()
        act(() => setWorldAudioPaused(true))
        expect(HTMLMediaElement.prototype.pause).toHaveBeenCalledOnce()
        expect(screen.getByRole("button").getAttribute("aria-pressed")).toBe("false")
        fireEvent.click(screen.getByRole("button"))
        act(() => setWorldAudioPaused(false))
        expect(aloud).toHaveLength(1)
    })

    it("plays muted on a local page while sound is off", async () => {
        expect(await listen()).toEqual([false])
    })

    it("plays muted under the dev server, whatever the host", async () => {
        vi.stubGlobal("location", LIVE)

        expect(await listen()).toEqual([false])
    })

    it("plays aloud on a local page once sound is on", async () => {
        window.localStorage.setItem(LOCAL_KEY, JSON.stringify(DEFAULT_SOUND_SETTINGS))

        expect(await listen()).toEqual([true])
    })

    it("plays aloud on the live site even with sound off", async () => {
        vi.stubEnv("DEV", false)
        vi.stubGlobal("location", LIVE)
        window.localStorage.setItem(SOUND_SETTINGS_STORAGE_KEY, JSON.stringify(MUTED_SOUND_SETTINGS))

        expect(await listen()).toEqual([true])
    })
})
