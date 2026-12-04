// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {cleanup, render} from "@testing-library/react"
import {StrictMode} from "react"
import {listenForInterfaceSounds, usePanelSound} from "./interfaceSounds.ts"
import {createSoundPlayer} from "./soundPlayer.ts"
import {SoundName, SOUNDS} from "../../domain/soundSettings.ts"
import {Synth} from "./synths.ts"
import Modal from "../components/Modal.tsx"
import Sheet from "../hud/Sheet.tsx"

function pointer(type: string, pointerType: string, init: MouseEventInit = {}): MouseEvent {
    const event = new MouseEvent(type, {bubbles: true, button: 0, ...init})
    Object.defineProperty(event, "pointerType", {value: pointerType})
    return event
}

function Panel({open}: {open: boolean}) {
    usePanelSound(open)
    return null
}

describe("listenForInterfaceSounds", () => {
    let play: ReturnType<typeof vi.fn>
    let hover: boolean
    let stop: () => void

    beforeEach(() => {
        play = vi.fn()
        hover = true
        stop = listenForInterfaceSounds(play, () => hover)
        document.body.innerHTML = `
            <button class="button" id="play"><span id="label">Play</span></button>
            <button class="icon-button" id="off" disabled>x</button>
            <button class="menu-tile" id="aria-off" aria-disabled="true">y</button>
            <canvas id="globe"></canvas>`
    })

    afterEach(() => {
        stop()
        cleanup()
        document.body.innerHTML = ""
    })

    const el = (id: string) => document.getElementById(id)!

    it("thocks when a button is pressed, from its label too", () => {
        el("label").dispatchEvent(pointer("pointerdown", "touch"))
        expect(play).toHaveBeenCalledWith("press")
    })

    it("plays nothing for a disabled button, the globe or another mouse button", () => {
        el("off").dispatchEvent(pointer("pointerdown", "mouse"))
        el("aria-off").dispatchEvent(pointer("pointerdown", "mouse"))
        el("globe").dispatchEvent(pointer("pointerdown", "mouse"))
        el("play").dispatchEvent(pointer("pointerdown", "mouse", {button: 2}))
        el("off").dispatchEvent(pointer("pointerover", "mouse"))
        expect(play).not.toHaveBeenCalled()
    })

    it("ticks when a mouse enters a button, once", () => {
        el("play").dispatchEvent(pointer("pointerover", "mouse", {relatedTarget: document.body}))
        el("label").dispatchEvent(pointer("pointerover", "mouse", {relatedTarget: el("play")}))
        expect(play).toHaveBeenCalledTimes(1)
        expect(play).toHaveBeenCalledWith("hover")
    })

    it("never ticks for a touch, or where the pointer cannot hover finely", () => {
        el("play").dispatchEvent(pointer("pointerover", "touch"))
        el("play").dispatchEvent(pointer("pointerover", "pen"))
        hover = false
        el("play").dispatchEvent(pointer("pointerover", "mouse"))
        expect(play).not.toHaveBeenCalled()
    })

    it("plays the panel once when a panel opens, not while it stays open", () => {
        const {rerender} = render(<Panel open={false}/>)
        rerender(<Panel open/>)
        rerender(<Panel open/>)
        expect(play.mock.calls).toEqual([["panel"]])
    })

    it("plays the panel when a modal or a sheet opens", () => {
        render(<Modal title="Shop">body</Modal>)
        render(<Sheet title="Board" onClose={() => {}}>body</Sheet>)
        expect(play.mock.calls.filter(([name]) => name === "panel")).toHaveLength(2)
    })
})

describe("the panel sound through the player", () => {
    afterEach(() => cleanup())

    it("plays once for a panel StrictMode opens twice", () => {
        const synths = Object.fromEntries(SOUNDS.map((name) => [name, vi.fn<Synth>()])) as Record<SoundName, ReturnType<typeof vi.fn<Synth>>>
        const context = {state: "running", currentTime: 0, resume: vi.fn(async () => {}), suspend: vi.fn(async () => {}), close: vi.fn(async () => {})}
        const player = createSoundPlayer({
            isAudible: () => true,
            createContext: () => context as unknown as AudioContext,
            synths,
            now: () => 1000,
            isHidden: () => false,
        })
        player.unlock()
        const stop = listenForInterfaceSounds(player.play, () => true)

        render(<StrictMode><Panel open/></StrictMode>)
        expect(synths.panel).toHaveBeenCalledTimes(1)

        stop()
        player.dispose()
    })
})
