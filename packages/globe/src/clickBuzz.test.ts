import {describe, expect, it, vi} from "vitest"
import {createClickBuzz, isTouch, MIN_GAP_MS, PATTERNS, Vibrate} from "./clickBuzz.ts"

function setup(overrides: {on?: boolean, hidden?: boolean, vibrate?: Vibrate | null} = {}) {
    let clock = 1000
    const vibrate = vi.fn<Vibrate>(() => true)
    const buzz = createClickBuzz({
        isOn: () => overrides.on ?? true,
        vibrate: overrides.vibrate === null ? undefined : overrides.vibrate ?? vibrate,
        now: () => clock,
        isHidden: () => overrides.hidden ?? false,
    })
    return {buzz, vibrate, advance: (ms: number) => clock += ms}
}

describe("createClickBuzz", () => {
    it("ticks on a take or a hit and shakes on a shatter", () => {
        const {buzz, vibrate} = setup()
        buzz("tick", true)
        buzz("shatter", true)
        expect(vibrate.mock.calls).toEqual([[PATTERNS.tick], [PATTERNS.shatter]])
    })

    it("drops a tick that comes before the gap and plays the next after it", () => {
        const {buzz, vibrate, advance} = setup()
        buzz("tick", true)
        advance(MIN_GAP_MS.tick - 1)
        buzz("tick", true)
        expect(vibrate).toHaveBeenCalledTimes(1)
        advance(1)
        buzz("tick", true)
        expect(vibrate).toHaveBeenCalledTimes(2)
    })

    it("does nothing with the click effects off", () => {
        const {buzz, vibrate} = setup({on: false})
        buzz("tick", true)
        buzz("shatter", true)
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("does nothing in a hidden page", () => {
        const {buzz, vibrate} = setup({hidden: true})
        buzz("tick", true)
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("does nothing for a mouse", () => {
        const {buzz, vibrate} = setup()
        buzz("tick", false)
        buzz("shatter", false)
        expect(vibrate).not.toHaveBeenCalled()
    })

    it("does nothing where the browser cannot vibrate", () => {
        const {buzz} = setup({vibrate: null})
        expect(() => buzz("tick", true)).not.toThrow()
    })
})

describe("isTouch", () => {
    it("reads the pointer type of the click", () => {
        expect(isTouch({pointerType: "touch"} as unknown as MouseEvent)).toBe(true)
        expect(isTouch({pointerType: "pen"} as unknown as MouseEvent)).toBe(true)
        expect(isTouch({pointerType: "mouse"} as unknown as MouseEvent)).toBe(false)
    })

    it("asks the screen when the click has no pointer type", () => {
        vi.stubGlobal("matchMedia", (query: string) => ({matches: query === "(pointer: coarse)"}))
        expect(isTouch({} as MouseEvent)).toBe(true)
        vi.stubGlobal("matchMedia", () => ({matches: false}))
        expect(isTouch({} as MouseEvent)).toBe(false)
        vi.unstubAllGlobals()
    })
})
