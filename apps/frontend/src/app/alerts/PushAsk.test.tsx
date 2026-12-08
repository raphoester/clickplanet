// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import PushAsk, {PUSH_THANKS_MS} from "./PushAsk.tsx"

afterEach(() => {
    cleanup()
    vi.useRealTimers()
})

describe("PushAsk", () => {
    it("thanks a yes, then goes", () => {
        vi.useFakeTimers()
        const answer = vi.fn(async () => {})
        const onDone = vi.fn()
        render(<PushAsk answer={answer} onDone={onDone}/>)
        expect(screen.getByRole("status").textContent).toContain("Alert me when someone attacks my land?")

        fireEvent.click(screen.getByRole("button", {name: "Yes"}))

        expect(answer).toHaveBeenCalledWith(true)
        expect(screen.getByRole("status").textContent).toBe("Thanks, coming soon")
        act(() => void vi.advanceTimersByTime(PUSH_THANKS_MS))
        expect(onDone).toHaveBeenCalledTimes(1)
    })

    it("goes at a no", () => {
        const answer = vi.fn(async () => {})
        const onDone = vi.fn()
        render(<PushAsk answer={answer} onDone={onDone}/>)

        fireEvent.click(screen.getByRole("button", {name: "No"}))

        expect(answer).toHaveBeenCalledWith(false)
        expect(onDone).toHaveBeenCalledTimes(1)
    })

    it("closes with no answer", () => {
        const answer = vi.fn(async () => {})
        const onDone = vi.fn()
        render(<PushAsk answer={answer} onDone={onDone}/>)

        fireEvent.click(screen.getByRole("button", {name: "Close"}))

        expect(answer).not.toHaveBeenCalled()
        expect(onDone).toHaveBeenCalledTimes(1)
    })
})
