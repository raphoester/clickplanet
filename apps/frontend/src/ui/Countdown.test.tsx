// @vitest-environment jsdom
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import Countdown from "@clickplanet/ui/Countdown.tsx"
import {ENGLISH_TRANSLATOR, Translator} from "../i18n/translator.ts"

afterEach(cleanup)

const at = (elapsed: number, numbers = ENGLISH_TRANSLATOR) =>
    <Countdown duration={75} elapsed={elapsed} numbers={numbers}/>
const timer = () => screen.getByRole("timer")
const edge = () => document.querySelector<HTMLElement>(".countdown-time-edge")

describe("the round countdown", () => {
    it("counts down the lead-in without adding it to the round or starting a short round's dial", () => {
        const {rerender} = render(at(-2.2))
        expect(timer().textContent).toBe("1:15")
        expect(document.querySelector(".countdown-start")?.textContent).toBe("3")
        rerender(<Countdown duration={8} elapsed={-0.01} numbers={ENGLISH_TRANSLATOR}/>)
        expect(screen.getByText("1")).toBeTruthy()
        expect(timer().textContent).toBe("0:08")
        expect(edge()).toBeNull()
        rerender(at(0))
        expect(document.querySelector(".countdown-start")).toBeNull()
        expect(timer().textContent).toBe("1:15")
    })

    it("keeps the normal clock through 11, counts from 10 and clears at zero", () => {
        const {rerender} = render(at(64.999))
        expect(timer().textContent).toBe("0:11")
        expect(edge()).toBeNull()
        let opacity = 0
        for (let left = 10; left > 0; left--) {
            rerender(at(75 - left))
            expect(timer().textContent).toBe(String(left))
            expect(timer().getAttribute("aria-label")).toBe("0:" + String(left).padStart(2, "0"))
            expect(timer().querySelectorAll('path[stroke="var(--gold)"]')).toHaveLength(left)
            expect(timer().dataset.critical).toBe(String(left <= 3))
            expect(timer().querySelectorAll("g")).toHaveLength(left <= 3 ? 2 : 0)
            expect(Number(edge()?.style.opacity)).toBeGreaterThan(opacity)
            opacity = Number(edge()?.style.opacity)
        }
        rerender(at(74.999))
        expect(timer().textContent).toBe("1")
        for (const time of [75, 76]) {
            rerender(at(time))
            expect(timer().textContent).toBe("0:00")
            expect(edge()).toBeNull()
        }
    })

    it("keeps local digits and restarts the pulse on a new second only", () => {
        const ar = new Translator("ar", {}, "ar-EG")
        const {rerender} = render(at(65, ar))
        const digits = screen.getByText("١٠")
        const glow = edge()
        expect(timer().dir).toBe("ltr")
        expect(timer().getAttribute("aria-label")).toBe("٠:١٠")
        rerender(at(65.9, ar))
        expect(screen.getByText("١٠")).toBe(digits)
        expect(edge()).toBe(glow)
        rerender(at(66, ar))
        expect(screen.getByText("٩")).not.toBe(digits)
        expect(timer().getAttribute("aria-label")).toBe("٠:٠٩")
        expect(edge()).not.toBe(glow)
    })
})
