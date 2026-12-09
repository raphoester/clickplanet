// @vitest-environment jsdom
import * as THREE from "three"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {STREAK_BREAK_MS} from "@clickplanet/globe/domain/clickStreak.ts"
import {createClickJuice} from "@clickplanet/globe/clickJuice.ts"

const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
camera.position.set(0, 0, 5)
camera.updateMatrixWorld()
const tile = new THREE.Vector3(0, 0, 1)

function setup(reducedMotion = false) {
    const container = document.createElement("div")
    const clock = {ms: 0}
    const juice = createClickJuice(container, {reducedMotion: () => reducedMotion, colours: async () => [], number: String, now: () => clock.ms})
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

        expect(juice.take(tile, camera, "fr")).toBe(1)
        expect(container.querySelectorAll(".click-puff")).toHaveLength(1)
        expect(streak()).toBeNull()

        expect(juice.take(tile, camera, "fr")).toBe(2)
        expect(streak()?.textContent).toBe("2")
        expect(streak()?.classList.contains("click-streak--gone")).toBe(false)
    })

    it("fades the streak after a pause and counts from 1 again", () => {
        const {clock, juice, streak} = setup()
        juice.take(tile, camera, "fr")
        juice.take(tile, camera, "fr")

        clock.ms += STREAK_BREAK_MS
        vi.advanceTimersByTime(STREAK_BREAK_MS)

        expect(streak()?.classList.contains("click-streak--gone")).toBe(true)
        expect(juice.take(tile, camera, "fr")).toBe(1)
    })

    it("breaks the streak on a refused click", () => {
        const {juice, streak} = setup()
        juice.take(tile, camera, "fr")
        juice.take(tile, camera, "fr")

        juice.break()

        expect(streak()?.classList.contains("click-streak--gone")).toBe(true)
        expect(juice.take(tile, camera, "fr")).toBe(1)
    })

    it("draws no particles and no bounce under reduced motion, and still counts", () => {
        const {container, juice, streak} = setup(true)
        juice.take(tile, camera, "fr")
        juice.take(tile, camera, "fr")

        expect(container.querySelector(".click-puff")).toBeNull()
        expect(streak()?.textContent).toBe("2")
        expect(Element.prototype.animate).not.toHaveBeenCalled()
    })

    it("keeps the puff and the streak on their tile as the globe turns, and hides them behind it", () => {
        const {container, juice, streak} = setup()
        const turning = camera.clone()
        juice.take(tile, turning, "fr")
        juice.take(tile, turning, "fr")
        const puff = () => container.querySelector<HTMLElement>(".click-puff")
        expect(streak()?.getAttribute("style")).toContain("left: 50%")

        turning.position.set(5 * Math.sin(0.5), 0, 5 * Math.cos(0.5))
        turning.lookAt(0, 0, 0)
        turning.updateMatrixWorld()
        juice.update(turning)

        expect(streak()?.getAttribute("style")).not.toContain("left: 50%")
        expect(puff()?.style.left).toBe((streak() as HTMLElement).style.left)

        turning.position.set(0, 0, -5)
        turning.lookAt(0, 0, 0)
        turning.updateMatrixWorld()
        juice.update(turning)

        expect((streak() as HTMLElement).style.visibility).toBe("hidden")
        expect(puff()?.style.visibility).toBe("hidden")
    })

    it("counts a shield struck in the streak, with a puff in steel, and breaks the last one in more pieces", () => {
        const {container, juice, streak} = setup()
        expect(juice.take(tile, camera, "fr")).toBe(1)
        expect(juice.hit(tile, camera, false)).toBe(2)
        expect(juice.hit(tile, camera, true)).toBe(3)

        const [taken, struck, broken] = container.querySelectorAll(".click-puff")
        expect(taken.classList.contains("click-puff--steel")).toBe(false)
        expect(struck.classList.contains("click-puff--steel")).toBe(true)
        expect(struck.classList.contains("click-puff--shatter")).toBe(false)
        expect(broken.classList.contains("click-puff--shatter")).toBe(true)
        expect(broken.children.length).toBeGreaterThan(struck.children.length)
        expect(streak()?.textContent).toBe("3")
    })

    it("leaves nothing behind once disposed", () => {
        const {container, juice} = setup()
        juice.take(tile, camera, "fr")
        juice.take(tile, camera, "fr")

        juice.dispose()

        expect(container.children).toHaveLength(0)
    })
})
