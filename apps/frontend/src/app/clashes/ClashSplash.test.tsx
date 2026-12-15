// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import type {Clash} from "../../backends/clashes.ts"
import ClashSplash, {GO_MS} from "./ClashSplash.tsx"

const NOW = 100_000

const clash: Clash & {startsAt: number} = {
    id: "l-1", version: 9, organiser: "a-1", board: "earth-2", province: 173, centre: 5, teamSize: 1, game: "plane", phase: "locked",
    players: [
        {accountId: "a-1", country: "fr", bet: {epicentre: 5, count: 30}, ready: true, short: false, stake: Array.from({length: 30}, (_, k) => k + 1)},
        {accountId: "a-2", country: "de", bet: {epicentre: 9, count: 12}, ready: true, short: false, stake: Array.from({length: 12}, (_, k) => k + 100)},
    ],
    openedAt: 1, kicked: [], startsAt: NOW + 5_000,
}

beforeEach(() => {
    vi.useFakeTimers({now: NOW})
})

afterEach(() => {
    cleanup()
    vi.useRealTimers()
})

const passTo = (at: number) => act(() => {
    vi.advanceTimersByTime(at - Date.now())
})

describe("the lock's splash", () => {
    it("slams the flags in, counts the last three seconds, says clash at the start, then goes", () => {
        const play = vi.fn()
        render(<ClashSplash clash={clash} accountId="a-1" play={play}/>)

        expect(screen.getByText("42")).toBeTruthy()
        expect(screen.queryByText("3")).toBeNull()
        expect(play.mock.calls).toEqual([["clashSlam"]])

        passTo(NOW + 2_100)
        expect(screen.getByText("3")).toBeTruthy()
        passTo(NOW + 3_100)
        expect(screen.getByText("2")).toBeTruthy()
        passTo(NOW + 4_100)
        expect(screen.getByText("1")).toBeTruthy()
        passTo(NOW + 5_000)
        expect(screen.getByText("Clash!")).toBeTruthy()
        expect(play.mock.calls).toEqual([["clashSlam"], ["clashTick"], ["clashTick"], ["clashTick"], ["clashGo"]])

        passTo(NOW + 5_000 + GO_MS)
        expect(screen.queryByText("Clash!")).toBeNull()
    })

    it("shows nothing to a page that comes back after the start", () => {
        vi.setSystemTime(NOW + 5_000 + GO_MS)
        const play = vi.fn()
        render(<ClashSplash clash={clash} accountId="a-1" play={play}/>)

        expect(screen.queryByRole("status")).toBeNull()
        expect(play).not.toHaveBeenCalled()
    })
})
