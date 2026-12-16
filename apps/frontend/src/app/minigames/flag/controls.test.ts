// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {steerOn} from "./controls.ts"

describe("Flag Chase steering", () => {
    let surface: HTMLDivElement, stick: HTMLDivElement
    let stop: () => void
    const steer = vi.fn()

    beforeEach(() => {
        surface = document.createElement("div")
        stick = document.createElement("div")
        stick.hidden = true
        surface.append(stick)
        document.body.append(surface)

        // jsdom has no capture. Deliberately never emit lostpointercapture on release.
        let held: number | undefined
        surface.setPointerCapture = id => { held = id }
        surface.hasPointerCapture = id => held === id
        surface.releasePointerCapture = () => { held = undefined }
        stop = steerOn(surface, stick, steer)
    })

    afterEach(() => {
        stop()
        surface.remove()
        steer.mockClear()
    })

    function pointer(type: string, pointerId: number, x: number, y: number, options: PointerEventInit = {}, target: EventTarget = surface) {
        target.dispatchEvent(new PointerEvent(type, {
            pointerId, pointerType: "touch", isPrimary: true, clientX: x, clientY: y, bubbles: true, ...options,
        }))
    }

    it("spends one charge per key press and leaves the current drag alone", () => {
        stop()
        const activate = vi.fn()
        stop = steerOn(surface, stick, steer, activate)
        start()
        for (const code of ["Digit1", "Digit2", "Numpad3"]) {
            window.dispatchEvent(new KeyboardEvent("keydown", {code}))
            window.dispatchEvent(new KeyboardEvent("keydown", {code, repeat: true}))
            window.dispatchEvent(new KeyboardEvent("keyup", {code}))
            window.dispatchEvent(new KeyboardEvent("keydown", {code, ctrlKey: true}))
        }
        expect(activate.mock.calls).toEqual([["gust"], ["shield"], ["fire"]])
        expect(surface.hasPointerCapture(1)).toBe(true)
    })

    function start() {
        pointer("pointerdown", 1, 100, 100)
        pointer("pointermove", 1, 100, 80)
        expect(stick.hidden).toBe(false)
        expect(steer).toHaveBeenCalledWith(Math.PI / 2)
    }

    function resume() {
        steer.mockClear()
        expect(stick.hidden).toBe(true)
        pointer("pointermove", 1, 40, 100)
        expect(steer).not.toHaveBeenCalled()
        pointer("pointerdown", 2, 230, 300)
        pointer("pointermove", 2, 230, 320)
        expect(steer).toHaveBeenLastCalledWith(-Math.PI / 2)
        expect(stick.hidden).toBe(false)
    }

    it.each(["pointerup", "pointercancel"])("releases capture after %s without waiting for lostpointercapture", type => {
        start()
        expect(surface.hasPointerCapture(1)).toBe(true)
        pointer(type, 1, 100, 80)
        expect(surface.hasPointerCapture(1)).toBe(false)
        resume()
    })

    it("resets when only lostpointercapture arrives", () => {
        start()
        surface.releasePointerCapture(1)
        pointer("lostpointercapture", 1, 100, 80)
        resume()
    })

    it.each(["pointerup", "pointercancel"])("handles %s over another control when capture failed", type => {
        surface.setPointerCapture = () => { throw new DOMException("Pointer ended", "NotFoundError") }
        pointer("pointerdown", 1, 100, 100)
        document.body.addEventListener(type, e => e.stopPropagation(), {once: true})
        pointer("pointermove", 1, 100, 80, {}, document.body)
        expect(stick.hidden).toBe(false)
        pointer(type, 1, 100, 80, {}, document.body)
        resume()
    })

    it.each(["blur", "pagehide", "visibilitychange"])("resets the stick and keyboard on %s", type => {
        start()
        window.dispatchEvent(new KeyboardEvent("keydown", {code: "ArrowRight"}))
        const target = type === "visibilitychange" ? document : window
        target.dispatchEvent(new Event(type))
        expect(surface.hasPointerCapture(1)).toBe(false)
        steer.mockClear()
        window.dispatchEvent(new KeyboardEvent("keydown", {code: "ArrowUp"}))
        expect(steer).toHaveBeenCalledWith(Math.PI / 2)
        resume()
    })

    it.each(["touchend", "touchcancel"])("recovers from %s with no matching pointer event", type => {
        start()
        document.body.dispatchEvent(new TouchEvent(type, {touches: [], bubbles: true}))
        expect(surface.hasPointerCapture(1)).toBe(false)
        resume()
    })

    it.each([1, 2])("starts at the new primary press (%i) when every end event went missing", id => {
        start()
        pointer("pointerdown", id, 230, 300)
        expect(stick.hidden).toBe(true)
        expect(surface.hasPointerCapture(id)).toBe(true)
        if (id !== 1) pointer("lostpointercapture", 1, 100, 80)
        pointer("pointermove", id, 230, 320)
        expect(stick.hidden).toBe(false)
        expect(steer).toHaveBeenLastCalledWith(-Math.PI / 2)
    })

    it("keeps steering with the first finger while the second moves and lifts", () => {
        start()
        const second = {isPrimary: false}
        pointer("pointerdown", 2, 230, 300, second)
        pointer("pointermove", 2, 230, 320, second)
        pointer("pointerup", 2, 230, 320, second)
        const lift = new TouchEvent("touchend", {bubbles: true})
        Object.defineProperty(lift, "touches", {value: {length: 1}})
        document.body.dispatchEvent(lift)
        expect(steer).toHaveBeenCalledOnce()
        expect(stick.hidden).toBe(false)
        expect(surface.hasPointerCapture(1)).toBe(true)
        pointer("pointermove", 1, 100, 125)
        expect(steer).toHaveBeenLastCalledWith(-Math.PI / 2)
    })

    it("releases a mouse drag on the first move with no button held", () => {
        const mouse = {pointerType: "mouse", buttons: 1}
        pointer("pointerdown", 1, 100, 100, mouse)
        pointer("pointermove", 1, 100, 80, mouse)
        document.body.dispatchEvent(new TouchEvent("touchend", {touches: [], bubbles: true}))
        expect(stick.hidden).toBe(false)
        pointer("pointermove", 1, 100, 60, {...mouse, buttons: 0})
        expect(steer).toHaveBeenCalledOnce()
        resume()
    })

    it("hides the stick and stops steering on teardown", () => {
        start()
        stop()
        expect(stick.hidden).toBe(true)
        expect(surface.hasPointerCapture(1)).toBe(false)
        pointer("pointerdown", 2, 100, 100)
        pointer("pointermove", 2, 100, 120)
        expect(steer).toHaveBeenCalledOnce()
    })
})
