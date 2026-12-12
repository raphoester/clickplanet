// @vitest-environment jsdom
import {act, cleanup, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {describeEnd} from "../endTime.ts"
import {useMoveOffer} from "../moveOffer/moveOfferStore.ts"
import ShopMove from "./ShopMove.tsx"

const now = Date.UTC(2026, 11, 12, 12)
const seasonId = "current"
const rule = "One free move per season to any playable flag. Buying a flag never adds a move."

beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(now)
})

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    useMoveOffer.getState().serve(undefined)
})

describe("a move before paying for a flag", () => {
    it("keeps an unknown allowance out of the store", () => {
        const {container} = render(<ShopMove/>)
        expect(container.textContent).toBe("")
    })

    it("uses only the current tile count, discloses the free rule and stops at the deadline", () => {
        const closesAt = now + 5_000
        useMoveOffer.getState().receive({state: "available", seasonId, tiles: 1240, closesAt})
        render(<ShopMove/>)
        expect(screen.getByText("Bring your 1,240 tiles")).toBeTruthy()
        expect(screen.getByText(rule)).toBeTruthy()
        expect(screen.getByText(`Moves close at ${describeEnd(closesAt, now)}.`)).toBeTruthy()
        expect(screen.queryByRole("button")).toBeNull()
        act(() => vi.advanceTimersByTime(5_000))
        expect(screen.queryByText(/Bring your/)).toBeNull()
        expect(screen.getByText("Territory moves are paused right now.")).toBeTruthy()
    })

    it("never promises a move merely because the flag change timer has elapsed", () => {
        const changeableAt = now + 60_000
        const closesAt = now + 90_000
        useMoveOffer.getState().receive({state: "paused", seasonId, tiles: 1, changeableAt, closesAt})
        render(<ShopMove/>)
        expect(screen.getByText(`Next flag change at ${describeEnd(changeableAt, now)}.`)).toBeTruthy()
        expect(screen.getByText(`Moves close at ${describeEnd(closesAt, now)}.`)).toBeTruthy()
        act(() => vi.advanceTimersByTime(60_000))
        expect(screen.queryByText(/Bring your/)).toBeNull()
        act(() => useMoveOffer.getState().receive({state: "available", seasonId, tiles: 1, closesAt}))
        expect(screen.getByText("Bring your 1 tile")).toBeTruthy()
    })

    it.each([
        ["used", "You’ve used your territory move this season."],
        ["empty", "Take a tile to unlock your free territory move this season."],
    ] as const)("shows %s without an invitation to buy or move", (state, line) => {
        useMoveOffer.getState().receive({state, seasonId, tiles: 0})
        render(<ShopMove/>)
        expect(screen.getByText(line)).toBeTruthy()
        expect(screen.getByText(rule)).toBeTruthy()
        expect(screen.queryByText(/Bring your/)).toBeNull()
    })
})
