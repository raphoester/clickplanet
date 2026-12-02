// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {STREAK_REVEAL} from "../../domain/streakMoment.ts"
import StreakMoment from "./StreakMoment.tsx"

beforeEach(() => {
    vi.useFakeTimers({shouldAdvanceTime: true})
})

afterEach(() => {
    cleanup()
    vi.useRealTimers()
})

const extended = {kind: "extended" as const, accountId: "a", from: 4, to: 5}

describe("StreakMoment", () => {
    it("says the streak reached and plays the reward sound", () => {
        const play = vi.fn()
        render(<StreakMoment moment={extended} play={play} onClose={vi.fn()}/>)

        expect(screen.getByRole("dialog", {name: "Streak extended! 5 days in a row"})).toBeDefined()
        expect(play).toHaveBeenCalledWith("title")
    })

    it("closes only once the count has turned", async () => {
        const onClose = vi.fn()
        render(<StreakMoment moment={extended} play={vi.fn()} onClose={onClose}/>)
        expect(screen.queryByRole("button")).toBeNull()

        act(() => vi.advanceTimersByTime(STREAK_REVEAL.ready * 1000))
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "OK"}))

        expect(onClose).toHaveBeenCalledTimes(1)
    })
})
