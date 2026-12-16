// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import ClashModeCard from "./ClashModeCard.tsx"

afterEach(cleanup)

const noop = () => undefined

describe("the clash's mode card", () => {
    it("swaps the game's clip, step and controls from the switch when opened from the list", () => {
        const {container} = render(<ClashModeCard game="plane" games={["plane", "loop", "flag"]} onClose={noop} onGotIt={noop}/>)
        const [plane, loop, flag] = screen.getAllByRole("radio")
        expect(plane.getAttribute("aria-checked")).toBe("true")
        expect(container.ownerDocument.querySelectorAll(".clash-mode-controls li")).toHaveLength(4)

        fireEvent.click(loop)

        expect(loop.getAttribute("aria-checked")).toBe("true")
        expect(plane.getAttribute("aria-checked")).toBe("false")
        expect(container.ownerDocument.querySelector(".clash-mode-clip")?.getAttribute("src")).toContain("loop")
        expect(container.ownerDocument.querySelectorAll(".clash-mode-controls li")).toHaveLength(3)

        fireEvent.click(flag)

        expect(flag.getAttribute("aria-checked")).toBe("true")
        expect(loop.getAttribute("aria-checked")).toBe("false")
        expect(container.ownerDocument.querySelector(".clash-mode-clip")?.getAttribute("src")).toContain("flag")
        expect(container.ownerDocument.querySelectorAll(".clash-mode-controls li")).toHaveLength(4)
        expect(screen.getByText(/most time across all flags/)).toBeTruthy()
    })

    it("shows one game and no switch for a clash's own game or a single offered game", () => {
        render(<ClashModeCard game="loop" onClose={noop} onGotIt={noop}/>)
        expect(screen.queryByRole("radiogroup")).toBeNull()
        cleanup()
        render(<ClashModeCard game="loop" games={["loop"]} onClose={noop} onGotIt={noop}/>)
        expect(screen.queryByRole("radiogroup")).toBeNull()
    })
})
