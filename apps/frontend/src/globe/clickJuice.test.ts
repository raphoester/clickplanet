// @vitest-environment jsdom
import * as THREE from "three"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {STREAK_BREAK_MS} from "@clickplanet/globe/domain/clickStreak.ts"
import {type ClickJuiceOptions, createClickJuice} from "@clickplanet/globe/clickJuice.ts"

const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
camera.position.set(0, 0, 5)
camera.updateMatrixWorld()
const tile = new THREE.Vector3(0, 0, 1)

function setup(reducedMotion = false, takeEffect?: ClickJuiceOptions["takeEffect"]) {
    const container = document.createElement("div")
    const clock = {ms: 0}
    const juice = createClickJuice(container, {reducedMotion: () => reducedMotion, colours: async () => [], number: String, now: () => clock.ms, takeEffect})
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
        const takeEffect = vi.fn()
        const {container, juice, streak} = setup(true, takeEffect)
        juice.take(tile, camera, "fr")
        juice.take(tile, camera, "fr")

        expect(container.querySelector(".click-puff")).toBeNull()
        expect(takeEffect).not.toHaveBeenCalled()
        expect(streak()?.textContent).toBe("2")
        expect(Element.prototype.animate).not.toHaveBeenCalled()
    })

    it("replaces only the particles of a take and samples the current effect each time", () => {
        const takeEffect = vi.fn<(count: number) => Element | undefined>().mockReturnValueOnce(document.createElement("i"))
        const {container, juice, streak} = setup(false, takeEffect)
        juice.take(tile, camera, "pl")
        juice.hit(tile, camera, false)
        juice.hit(tile, camera, true)
        juice.take(tile, camera, "pw")
        const [own, struck, broken, plain] = container.querySelectorAll(".click-puff")
        expect(takeEffect.mock.calls).toEqual([[1], [4]])
        expect(own.firstElementChild?.tagName).toBe("I")
        expect(own.querySelector(".click-puff-particle")).toBeNull()
        expect(own.getAttribute("aria-hidden")).toBe("true")
        expect(struck.classList.contains("click-puff--steel")).toBe(true)
        expect(broken.classList.contains("click-puff--shatter")).toBe(true)
        expect(plain.querySelector(".click-puff-particle")).toBeTruthy()
        expect(streak()?.textContent).toBe("4")
    })

    it("keeps at most four replacement puffs and clears their timers even during a burst", () => {
        const takeEffect = vi.fn(() => document.createElement("i"))
        const {container, juice} = setup(false, takeEffect)
        juice.take(new THREE.Vector3(2, 0, 1), camera, "pl")
        expect(takeEffect).not.toHaveBeenCalled()
        for (let i = 0; i < 12; i++) juice.take(tile, camera, "pl")
        expect(container.querySelectorAll(".click-puff i")).toHaveLength(4)
        expect(vi.getTimerCount()).toBe(5) // Four puffs and the streak.
        vi.advanceTimersByTime(500)
        expect(container.querySelector(".click-puff")).toBeNull()
        juice.take(tile, camera, "pl")
        juice.dispose()
        expect(vi.getTimerCount()).toBe(0)
    })

    it("waits for a replacement to fade even if a piece stops moving first", () => {
        const effect = document.createElement("span")
        const piece = document.createElement("i")
        effect.append(piece)
        const {container, juice} = setup(false, () => effect)
        juice.take(tile, camera, "pl")
        piece.dispatchEvent(new Event("animationend", {bubbles: true}))
        expect(container.contains(effect)).toBe(true)
        effect.dispatchEvent(new Event("animationend", {bubbles: true}))
        expect(container.childElementCount).toBe(0)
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
