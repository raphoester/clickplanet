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
        expect(container.ownerDocument.querySelectorAll(".clash-mode-panel:not([aria-hidden]) .clash-mode-controls li")).toHaveLength(4)

        fireEvent.click(loop)

        expect(loop.getAttribute("aria-checked")).toBe("true")
        expect(plane.getAttribute("aria-checked")).toBe("false")
        expect(container.ownerDocument.querySelector("video.clash-mode-clip")?.getAttribute("src")).toContain("loop")
        expect(container.ownerDocument.querySelectorAll(".clash-mode-panel:not([aria-hidden]) .clash-mode-controls li")).toHaveLength(3)

        fireEvent.click(flag)

        expect(flag.getAttribute("aria-checked")).toBe("true")
        expect(loop.getAttribute("aria-checked")).toBe("false")
        expect(container.ownerDocument.querySelector("video.clash-mode-clip")?.getAttribute("src")).toContain("flag")
        expect(container.ownerDocument.querySelectorAll(".clash-mode-panel:not([aria-hidden]) .clash-mode-controls li")).toHaveLength(4)
        expect(screen.getByText(/most time across all flags/)).toBeTruthy()
    })

    it("keeps every game in the card so its height does not change with the pick", () => {
        const {container} = render(<ClashModeCard game="loop" games={["plane", "loop", "flag"]} onClose={noop} onGotIt={noop}/>)
        const panels = container.ownerDocument.querySelectorAll(".clash-mode-panel")
        expect(panels).toHaveLength(3)
        expect([...panels].map((panel) => panel.getAttribute("aria-hidden"))).toEqual(["true", null, "true"])
        expect(container.ownerDocument.querySelectorAll("video")).toHaveLength(1)
    })

    it("shows one game and no switch for a clash's own game or a single offered game", () => {
        render(<ClashModeCard game="loop" onClose={noop} onGotIt={noop}/>)
        expect(screen.queryByRole("radiogroup")).toBeNull()
        cleanup()
        render(<ClashModeCard game="loop" games={["loop"]} onClose={noop} onGotIt={noop}/>)
        expect(screen.queryByRole("radiogroup")).toBeNull()
    })

    it("focuses the picked game on open, so a ring never sits on another game", () => {
        render(<ClashModeCard game="flag" games={["plane", "loop", "flag"]} onClose={noop} onGotIt={noop}/>)
        const [plane, loop, flag] = screen.getAllByRole("radio")
        expect(document.activeElement).toBe(flag)
        expect([plane, loop, flag].map((radio) => radio.tabIndex)).toEqual([-1, -1, 0])

        fireEvent.click(loop)

        expect(document.activeElement).toBe(loop)
        expect([plane, loop, flag].map((radio) => radio.tabIndex)).toEqual([-1, 0, -1])
    })

    it("moves the pick with the arrow keys", () => {
        render(<ClashModeCard game="plane" games={["plane", "loop", "flag"]} onClose={noop} onGotIt={noop}/>)
        const [plane, loop, flag] = screen.getAllByRole("radio")

        fireEvent.keyDown(plane, {key: "ArrowRight"})
        expect(loop.getAttribute("aria-checked")).toBe("true")
        expect(document.activeElement).toBe(loop)

        fireEvent.keyDown(loop, {key: "ArrowLeft"})
        fireEvent.keyDown(plane, {key: "ArrowLeft"})
        expect(flag.getAttribute("aria-checked")).toBe("true")
        expect(document.activeElement).toBe(flag)
    })
})
