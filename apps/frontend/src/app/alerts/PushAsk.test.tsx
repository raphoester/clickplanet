// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import PushAsk, {PUSH_RESULT_MS} from "./PushAsk.tsx"
import type {TurnedOn} from "./webPush.ts"

afterEach(() => {
    cleanup()
    vi.useRealTimers()
})

function asked(turned: TurnedOn) {
    const answer = vi.fn(async () => {})
    const turnOn = vi.fn(async () => turned)
    const onDone = vi.fn()
    render(<PushAsk answer={answer} turnOn={turnOn} onDone={onDone}/>)
    return {answer, turnOn, onDone}
}

describe("PushAsk", () => {
    it("asks the browser after a yes, says the alerts are on, then goes", async () => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        const {answer, turnOn, onDone} = asked("on")
        expect(screen.getByRole("status").textContent).toContain("Alert me when someone attacks my land?")

        fireEvent.click(screen.getByRole("button", {name: "Yes"}))

        expect(answer).toHaveBeenCalledWith(true)
        expect(turnOn).toHaveBeenCalledWith(answer.mock.results[0].value)
        await waitFor(() => expect(screen.getByRole("status").textContent).toBe("Attack alerts on"))
        act(() => void vi.advanceTimersByTime(PUSH_RESULT_MS))
        expect(onDone).toHaveBeenCalledTimes(1)
    })

    it("says the browser blocks them when its prompt is denied", async () => {
        const {onDone} = asked("blocked")

        fireEvent.click(screen.getByRole("button", {name: "Yes"}))

        await waitFor(() => expect(screen.getByRole("status").textContent).toBe("Blocked in your browser"))
        expect(onDone).not.toHaveBeenCalled()
    })

    it("goes with no line when the prompt is closed with no answer", async () => {
        const {onDone} = asked("dismissed")

        fireEvent.click(screen.getByRole("button", {name: "Yes"}))

        await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1))
    })

    it("goes at a no, and never asks the browser", () => {
        const {answer, turnOn, onDone} = asked("on")

        fireEvent.click(screen.getByRole("button", {name: "No"}))

        expect(answer).toHaveBeenCalledWith(false)
        expect(turnOn).not.toHaveBeenCalled()
        expect(onDone).toHaveBeenCalledTimes(1)
    })

    it("closes with no answer", () => {
        const {answer, turnOn, onDone} = asked("on")

        fireEvent.click(screen.getByRole("button", {name: "Close"}))

        expect(answer).not.toHaveBeenCalled()
        expect(turnOn).not.toHaveBeenCalled()
        expect(onDone).toHaveBeenCalledTimes(1)
    })
})
