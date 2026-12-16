// @vitest-environment jsdom
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import Countdown from "./Countdown.tsx"

afterEach(cleanup)

describe("Flag Chase countdown", () => {
    it("keeps the normal clock through 11, counts from 10 and clears at zero", () => {
        const {container, rerender} = render(<Countdown left={11} clock="0:11"/>)
        const timer = () => screen.getByRole("timer")
        expect(timer().className).toBe("fc-clock display")
        expect(timer().textContent).toBe("0:11")
        expect(container.querySelector(".fc-time-edge")).toBeNull()
        for (let left = 10; left > 0; left--) {
            const clock = "0:" + String(left).padStart(2, "0")
            rerender(<Countdown left={left} clock={clock}/>)
            expect(timer().textContent).toBe(String(left))
            expect(timer().getAttribute("aria-label")).toBe(clock)
            expect(timer().querySelectorAll('path[stroke="var(--gold)"]')).toHaveLength(left)
            expect(timer().dataset.critical).toBe(String(left <= 3))
        }
        rerender(<Countdown left={0} clock="0:00"/>)
        expect(timer().textContent).toBe("0:00")
        expect(container.querySelector(".fc-time-edge")).toBeNull()
    })

    it("keeps local digits and restarts the pulse on a new second only", () => {
        const {container, rerender} = render(<Countdown left={10} clock="٠:١٠"/>)
        const digits = screen.getByText("١٠")
        const edge = container.querySelector(".fc-time-edge")
        rerender(<Countdown left={10} clock="٠:١٠"/>)
        expect(screen.getByText("١٠")).toBe(digits)
        expect(container.querySelector(".fc-time-edge")).toBe(edge)
        rerender(<Countdown left={9} clock="٠:٠٩"/>)
        expect(screen.getByText("٩")).not.toBe(digits)
        expect(container.querySelector(".fc-time-edge")).not.toBe(edge)
    })
})
