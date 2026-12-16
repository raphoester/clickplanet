// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import Inventory from "./Inventory.tsx"
import {FLAG_HZ, SHIELD_DURATION, type FlagPilot} from "./types.ts"

const pilot: FlagPilot = {
    x: 0, y: 0, heading: 0, want: 0, side: 1, boosted: false, spinUntil: 0, interceptions: 0, steals: 0,
}

afterEach(cleanup)

describe("Flag Chase inventory", () => {
    it("shows each capacity and accepts a second thumb without repeating its click", () => {
        const activate = vi.fn()
        render(<Inventory pilot={{...pilot, gustCharges: 2, shieldCharges: 1, fireCharges: 3}} time={0} activate={activate}/>)
        const boost = screen.getByRole("button", {name: "Turbo! 2/2"})
        const shield = screen.getByRole("button", {name: "Shield 1/5"})
        const fire = screen.getByRole("button", {name: "Auto-fire 3/3"})
        expect([boost, shield, fire].map(el => el.getAttribute("aria-keyshortcuts"))).toEqual(["1", "2", "3"])
        fireEvent.pointerDown(boost, {button: 0, pointerType: "touch", isPrimary: false})
        expect(activate.mock.calls).toEqual([["gust"]])
        fireEvent.click(boost, {detail: 1})
        fireEvent.pointerDown(fire, {button: 2})
        fireEvent.click(shield, {detail: 0})
        expect(activate.mock.calls).toEqual([["gust"], ["shield"]])
    })

    it("blocks countdown, knockout and empty slots and unlocks each bonus on its deadline", () => {
        const activate = vi.fn()
        const stocked = {...pilot, spinUntil: 2, shieldUntil: 2 + SHIELD_DURATION, gustCharges: 1, shieldCharges: 2}
        const draw = (time: number) => <Inventory pilot={stocked} time={time} activate={activate}/>
        const view = render(<Inventory pilot={{...pilot, gustCharges: 1}} time={-1} activate={activate}/>)
        const [gust, shield, fire] = screen.getAllByRole("button")
        fireEvent.pointerDown(gust, {button: 0})
        view.rerender(draw(1))
        fireEvent.pointerDown(gust, {button: 0})
        view.rerender(draw(2))
        fireEvent.pointerDown(fire, {button: 0})
        fireEvent.pointerDown(shield, {button: 0})
        expect(activate).not.toHaveBeenCalled()
        fireEvent.click(gust)
        view.rerender(draw(2 + SHIELD_DURATION))
        fireEvent.click(shield)
        expect(activate.mock.calls).toEqual([["gust"], ["shield"]])
    })

    it("plays a single pickup pulse and decreases the active gauge without hiding the stock", () => {
        const draw = (time: number) => <Inventory time={time} activate={vi.fn()} pilot={{
            ...pilot, shieldCharges: 2, pickupTick: FLAG_HZ, pickupKind: "shield", shieldUntil: 1 + SHIELD_DURATION,
        }}/>
        const view = render(draw(1))
        const shield = screen.getByRole("button", {name: "Shield 2/5"})
        const pulse = shield.querySelector(".fc-bonus-pulse")
        expect(pulse).not.toBeNull()
        view.rerender(draw(1.1))
        expect(shield.querySelector(".fc-bonus-pulse")).toBe(pulse)
        view.rerender(draw(1 + SHIELD_DURATION / 2))
        expect(shield.querySelector(".fc-bonus-pulse")).toBeNull()
        expect(shield.querySelector<HTMLElement>(".fc-duration > span")?.style.transform).toBe("scaleX(0.5)")
    })
})
