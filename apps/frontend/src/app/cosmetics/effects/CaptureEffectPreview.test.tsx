// @vitest-environment jsdom
import {cleanup, render} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {captureEffect} from "./captureEffect.ts"
import {CaptureEffectPreview} from "./index.ts"

afterEach(cleanup)

describe("capture effects", () => {
    it.each([
        ["effect.pl", ".capture-wing", ".capture-eagle"],
        ["effect.pw", ".capture-moon", ".capture-surf"],
        ["effect.void", ".capture-coil", ".capture-heart"],
    ])("previews the actual take and streak for %s", (design, mark, crest) => {
        const {container, rerender} = render(<CaptureEffectPreview design={design} size="showcase"/>)
        const [take, streak] = container.querySelectorAll("svg")
        expect(take.querySelector(mark)).not.toBeNull()
        expect(streak.querySelector(crest)).not.toBeNull()
        expect(take.outerHTML).toBe(captureEffect(design, 1)?.outerHTML)
        expect(streak.outerHTML).toBe(captureEffect(design, 3)?.outerHTML)
        expect(take.outerHTML).not.toBe(streak.outerHTML)
        expect(container.firstElementChild?.getAttribute("aria-hidden")).toBe("true")

        rerender(<CaptureEffectPreview design={design} size="showcase"/>)
        expect(container.querySelector("svg")).toBe(take)
        rerender(<CaptureEffectPreview design={design} size="tag"/>)
        expect(container.querySelector("svg")?.outerHTML).toBe(take.outerHTML)
        rerender(<CaptureEffectPreview design={design} size="tag" play={false}/>)
        expect(container.querySelectorAll("svg")).toHaveLength(1)
        expect(container.querySelector("svg")?.outerHTML).toBe(streak.outerHTML)
        rerender(<CaptureEffectPreview design={design} size="thumbnail"/>)
        expect(container.querySelectorAll("svg")).toHaveLength(1)
        expect(container.querySelector("svg")?.outerHTML).toBe(streak.outerHTML)
    })

    it("uses a fresh copy for each click and brings out the crest once per three streak steps", () => {
        const takes = Array.from({length: 7}, (_, i) => captureEffect("effect.pl", i + 1)!)
        expect(takes.map(node => !!node.querySelector(".capture-eagle")))
            .toEqual([false, false, true, false, false, true, false])
        takes[0].replaceChildren()
        expect(takes[1].querySelector(".capture-wing")).toBeTruthy()
        expect(captureEffect("effect.pl", 1)?.querySelector(".capture-wing")).toBeTruthy()
    })

    it("falls back to the ordinary puff for missing, unknown or misplaced items", () => {
        for (const id of [undefined, "", "effect.unknown", "frame.pl", "emotes.pw"]) {
            expect(captureEffect(id, 3)).toBeUndefined()
        }
        const {container} = render(<CaptureEffectPreview design="effect.unknown" size="tag"/>)
        expect(container.childElementCount).toBe(0)
    })
})
