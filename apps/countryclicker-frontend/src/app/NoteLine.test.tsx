// @vitest-environment jsdom
import {useRef} from "react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import {BUBBLE_MS} from "@clickplanet/ui/Bubble.tsx"
import {NoteLine} from "./NoteLine.tsx"

function Noted({text}: {text?: string}) {
    const anchor = useRef<HTMLButtonElement>(null)
    return <><button ref={anchor}>Play</button><NoteLine text={text} anchor={anchor}/></>
}

const said = () => screen.queryByRole("status")?.textContent

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
    cleanup()
    vi.useRealTimers()
})

describe("NoteLine", () => {
    it("shows a note for as long as ClickPlanet's bubble, past the moment the page drops it", () => {
        const {rerender} = render(<Noted text="Link copied"/>)
        rerender(<Noted/>)

        act(() => void vi.advanceTimersByTime(BUBBLE_MS - 100))
        expect(said()).toBe("Link copied")

        act(() => void vi.advanceTimersByTime(100))
        expect(said()).toBeUndefined()
    })

    it("shows the newest note, then the one it covered", () => {
        const {rerender} = render(<Noted text="+1 Bomb"/>)
        rerender(<Noted text="France knocked out Japan"/>)
        expect(said()).toBe("France knocked out Japan")

        act(() => void vi.advanceTimersByTime(BUBBLE_MS))
        expect(said()).toBe("+1 Bomb")

        act(() => void vi.advanceTimersByTime(BUBBLE_MS))
        expect(said()).toBeUndefined()
    })

    it("shows a note told again once, from the start", () => {
        const {rerender} = render(<Noted text="Out of reach"/>)
        act(() => void vi.advanceTimersByTime(BUBBLE_MS - 100))
        rerender(<Noted/>)
        rerender(<Noted text="Out of reach"/>)

        act(() => void vi.advanceTimersByTime(BUBBLE_MS - 100))
        expect(screen.getAllByRole("status")).toHaveLength(1)
    })
})
