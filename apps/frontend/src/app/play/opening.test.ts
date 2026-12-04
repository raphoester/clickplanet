// @vitest-environment jsdom
import {describe, expect, it} from "vitest"
import {hudStageOf, listenForSkips} from "./opening.ts"
import {Landing, Opening} from "../../domain/opening.ts"

const LANDING = {direction: {x: 0, y: 0, z: 1}, zoom: 1}

function flying() {
    const played = new Opening(() => 0, false)
    const landings: Landing[] = []
    played.onLand((landing) => landings.push(landing))
    played.begin(LANDING)
    played.next()
    const listening = new AbortController()
    listenForSkips(window, played, listening.signal)
    return {played, landings, listening}
}

describe("the inputs that cut the opening short", () => {
    it.each([
        ["a press", () => new PointerEvent("pointerdown")],
        ["a wheel", () => new WheelEvent("wheel")],
        ["a key", () => new KeyboardEvent("keydown", {key: "Escape"})],
        ["a touch", () => new Event("touchstart")],
    ])("%s anywhere on the page shows the screen at once", (_, input) => {
        const {played, landings, listening} = flying()

        document.body.dispatchEvent(input())

        expect(landings).toEqual(["skipped"])
        expect(played.landed).toBe(true)
        listening.abort()
    })

    it("even one a panel stops", () => {
        const {landings, listening} = flying()
        const panel = document.createElement("div")
        document.body.appendChild(panel)
        panel.addEventListener("pointerdown", (event) => event.stopPropagation())

        panel.dispatchEvent(new PointerEvent("pointerdown", {bubbles: true}))

        expect(landings).toEqual(["skipped"])
        listening.abort()
    })

    it("not a mouse moving over the page", () => {
        const {played, landings, listening} = flying()

        document.body.dispatchEvent(new PointerEvent("pointermove"))

        expect(landings).toEqual([])
        expect(played.flying).toBe(true)
        listening.abort()
    })
})

describe("the screen's zones during the opening", () => {
    it("wait off the screen while the camera comes in", () => {
        expect(hudStageOf(undefined, true, false)).toBe("out")
        expect(hudStageOf(undefined, false, false)).toBe("out")
    })

    it("slide in once the camera is down and they are drawn", () => {
        expect(hudStageOf("arrived", true, false)).toBe("in")
    })

    it("wait to be drawn, and slide in then, when the camera came down first", () => {
        expect(hudStageOf("arrived", false, false)).toBeUndefined()
        expect(hudStageOf("arrived", true, false)).toBe("in")
    })

    it("show at once when an input cut the opening short, or with reduced motion", () => {
        expect(hudStageOf("skipped", true, false)).toBeUndefined()
        expect(hudStageOf("skipped", false, false)).toBeUndefined()
    })

    it("stay in place once they slid in", () => {
        expect(hudStageOf("arrived", true, true)).toBeUndefined()
    })
})
