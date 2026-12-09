// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {NO_CHARGES} from "../../domain/match.ts"
import {Inventory} from "./Inventory.tsx"

afterEach(cleanup)

describe("Inventory", () => {
    it("shows the shields held in ClickPlanet's order, after enclose", () => {
        render(<Inventory charges={{...NO_CHARGES, shield: 4}} armed={undefined} onToggle={vi.fn()}/>)

        expect(screen.getAllByRole("button").map((slot) => slot.getAttribute("aria-label"))).toEqual([
            "Spread: 0, Empty", "Enclose: 0, Empty", "Shield: 4, Ready", "Virus: 0, Empty", "Bomb: 0, Empty",
        ])
    })

    it("switches shield on with a press, and off with another", () => {
        const onToggle = vi.fn()
        const {rerender} = render(<Inventory charges={{...NO_CHARGES, shield: 4}} armed={undefined} onToggle={onToggle}/>)

        fireEvent.click(screen.getByRole("button", {name: "Shield: 4, Ready"}))
        rerender(<Inventory charges={{...NO_CHARGES, shield: 4}} armed="shield" onToggle={onToggle}/>)

        const on = screen.getByRole("button", {name: "Shield: 4, On"})
        expect(on.getAttribute("aria-pressed")).toBe("true")
        fireEvent.click(on)
        expect(onToggle.mock.calls).toEqual([["shield"], ["shield"]])
    })

    it("cannot switch shield on with none held", () => {
        const onToggle = vi.fn()
        render(<Inventory charges={NO_CHARGES} armed={undefined} onToggle={onToggle}/>)

        const slot = screen.getByRole("button", {name: "Shield: 0, Empty"})
        fireEvent.click(slot)

        expect((slot as HTMLButtonElement).disabled).toBe(true)
        expect(onToggle).not.toHaveBeenCalled()
    })
})
