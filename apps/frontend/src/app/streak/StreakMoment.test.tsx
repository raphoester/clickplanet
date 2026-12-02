// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {BROKEN_REVEAL, FREEZE_REVEAL, STREAK_REVEAL} from "../../domain/streakMoment.ts"
import StreakMoment from "./StreakMoment.tsx"

beforeEach(() => {
    vi.useFakeTimers({shouldAdvanceTime: true})
})

afterEach(() => {
    cleanup()
    vi.useRealTimers()
})

const extended = {kind: "extended" as const, accountId: "a", from: 4, to: 5}
const frozen = {kind: "frozen" as const, accountId: "a", from: 9, to: 10, freezesUsed: 1, lastFrozen: "2026-12-01", freezesHeld: 1}
const broken = {kind: "broken" as const, accountId: "a", from: 9, to: 0, best: 23, freezesHeld: 0}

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

    it("says a freeze saved the streak, with the freezes left, and closes once the ice broke", async () => {
        const onClose = vi.fn()
        render(<StreakMoment moment={frozen} play={vi.fn()} onClose={onClose}/>)

        expect(screen.getByRole("dialog", {name: "Streak saved! 10 days in a row"})).toBeDefined()
        expect(screen.getByLabelText("1 streak freeze left")).toBeDefined()

        act(() => vi.advanceTimersByTime(STREAK_REVEAL.ready * 1000))
        expect(screen.queryByRole("button")).toBeNull()
        act(() => vi.advanceTimersByTime((FREEZE_REVEAL.ready - STREAK_REVEAL.ready) * 1000))
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "OK"}))
        expect(onClose).toHaveBeenCalledTimes(1)
    })

    it("says a streak was lost quietly, with the best one and no freeze", () => {
        const play = vi.fn()
        render(<StreakMoment moment={broken} play={play} onClose={vi.fn()}/>)

        expect(screen.getByRole("dialog", {name: "Streak lost Best: 23 days"})).toBeDefined()
        expect(screen.queryByLabelText(/streak freeze/)).toBeNull()
        expect(play).not.toHaveBeenCalled()

        act(() => vi.advanceTimersByTime(BROKEN_REVEAL.ready * 1000))
        expect(screen.getByRole("button", {name: "OK"})).toBeDefined()
    })
})
