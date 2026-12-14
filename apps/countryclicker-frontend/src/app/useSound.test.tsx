// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, renderHook} from "@testing-library/react"

type Made = {isAudible: (name: string) => boolean}

const made = vi.hoisted(() => [] as Made[])

vi.mock("@clickplanet/globe/soundPlayer.ts", () => ({
    createSoundPlayer: (options: Made) => {
        made.push(options)
        return {play: () => undefined, preview: () => undefined, unlock: () => undefined, dispose: () => undefined}
    },
}))

afterEach(() => {
    cleanup()
    made.length = 0
    vi.unstubAllEnvs()
    vi.unstubAllGlobals()
    vi.resetModules()
})

const audible = async () => {
    const {useSound} = await import("./useSound.ts")
    renderHook(() => useSound())
    return made[0].isAudible("click")
}

const builtOn = (hostname: string) => {
    vi.stubEnv("DEV", false)
    vi.stubGlobal("location", {hostname})
}

describe("the sounds", () => {
    it("stay silent under the dev server, whatever the host", async () => {
        vi.stubGlobal("location", {hostname: "countryclicker.example"})

        expect(await audible()).toBe(false)
    })

    it("stay silent in a build served from this machine", async () => {
        builtOn("127.0.0.1")

        expect(await audible()).toBe(false)
    })

    it("play on a live host", async () => {
        builtOn("countryclicker.example")

        expect(await audible()).toBe(true)
    })
})
