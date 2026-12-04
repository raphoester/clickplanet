// @vitest-environment jsdom
import * as THREE from "three"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {STREAK_BREAK_MS} from "../../domain/clickStreak.ts"
import {createClickJuice} from "./clickJuice.ts"

const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
camera.position.set(0, 0, 5)
camera.updateMatrixWorld()
const tile = new THREE.Vector3(0, 0, 1)
const pointer = {x: 0.25, y: 0.75}

function setup(reducedMotion = false) {
    const container = document.createElement("div")
    const clock = {ms: 0}
    const juice = createClickJuice(container, () => reducedMotion, () => clock.ms)
    const streak = () => container.querySelector(".click-streak")
    return {container, clock, juice, streak}
}

describe("the click's juice", () => {
    beforeEach(() => {
        vi.useFakeTimers()
        Element.prototype.animate = vi.fn()
    })
    afterEach(() => vi.useRealTimers())

    it("puffs at the tile on every take, and shows the streak from the second", () => {
        const {container, juice, streak} = setup()

        expect(juice.take(tile, camera, pointer, "fr")).toBe(1)
        expect(container.querySelectorAll(".click-puff")).toHaveLength(1)
        expect(streak()).toBeNull()

        expect(juice.take(tile, camera, pointer, "fr")).toBe(2)
        expect(streak()?.textContent).toBe("×2")
        expect(streak()?.classList.contains("click-streak--gone")).toBe(false)
    })

    it("fades the streak after a pause and counts from 1 again", () => {
        const {clock, juice, streak} = setup()
        juice.take(tile, camera, pointer, "fr")
        juice.take(tile, camera, pointer, "fr")

        clock.ms += STREAK_BREAK_MS
        vi.advanceTimersByTime(STREAK_BREAK_MS)

        expect(streak()?.classList.contains("click-streak--gone")).toBe(true)
        expect(juice.take(tile, camera, pointer, "fr")).toBe(1)
    })

    it("breaks the streak on a refused click", () => {
        const {juice, streak} = setup()
        juice.take(tile, camera, pointer, "fr")
        juice.take(tile, camera, pointer, "fr")

        juice.break()

        expect(streak()?.classList.contains("click-streak--gone")).toBe(true)
        expect(juice.take(tile, camera, pointer, "fr")).toBe(1)
    })

    it("draws no particles and no bounce under reduced motion, and still counts", () => {
        const {container, juice, streak} = setup(true)
        juice.take(tile, camera, pointer, "fr")
        juice.take(tile, camera, pointer, "fr")

        expect(container.querySelector(".click-puff")).toBeNull()
        expect(streak()?.textContent).toBe("×2")
        expect(Element.prototype.animate).not.toHaveBeenCalled()
    })

    it("leaves nothing behind once disposed", () => {
        const {container, juice} = setup()
        juice.take(tile, camera, pointer, "fr")
        juice.take(tile, camera, pointer, "fr")

        juice.dispose()

        expect(container.children).toHaveLength(0)
    })
})
