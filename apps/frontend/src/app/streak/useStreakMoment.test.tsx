// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook} from "@testing-library/react"
import {STREAK_SHOWN_STORAGE_KEY} from "../../domain/streakMoment.ts"
import {useBadges} from "../badges/badgesStore.ts"
import {useStreakMoment} from "./useStreakMoment.ts"

const ana = "0d6a2f4e-1111-4c3b-9a55-6b0f1c2d3e4f"

function shown(): unknown {
    const raw = window.localStorage.getItem(STREAK_SHOWN_STORAGE_KEY)
    return raw === null ? null : JSON.parse(raw)
}

function streakRead(streak: number) {
    act(() => useBadges.getState().setStreak(ana, streak))
}

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
    window.localStorage.clear()
    useBadges.getState().serve(undefined)
})

describe("useStreakMoment", () => {
    it("remembers the streak of a first visit and plays nothing", () => {
        const {result} = renderHook(() => useStreakMoment(ana))
        streakRead(5)

        expect(result.current.moment).toBeUndefined()
        expect(shown()).toEqual({accountId: ana, streak: 5})
    })

    it("plays the streak gone up, and remembers it once closed", () => {
        window.localStorage.setItem(STREAK_SHOWN_STORAGE_KEY, JSON.stringify({accountId: ana, streak: 4}))
        const {result} = renderHook(() => useStreakMoment(ana))
        streakRead(5)

        const moment = result.current.moment
        expect(moment).toEqual({kind: "extended", accountId: ana, from: 4, to: 5})
        expect(shown()).toEqual({accountId: ana, streak: 4})

        act(() => result.current.dismiss(moment!))
        expect(result.current.moment).toBeUndefined()
        expect(shown()).toEqual({accountId: ana, streak: 5})
    })

    it("plays the rise the day's first take brings", () => {
        window.localStorage.setItem(STREAK_SHOWN_STORAGE_KEY, JSON.stringify({accountId: ana, streak: 4}))
        const {result} = renderHook(() => useStreakMoment(ana))
        streakRead(4)
        expect(result.current.moment).toBeUndefined()

        streakRead(5)
        expect(result.current.moment).toEqual({kind: "extended", accountId: ana, from: 4, to: 5})
    })

    it("plays nothing for a broken streak, and remembers it", () => {
        window.localStorage.setItem(STREAK_SHOWN_STORAGE_KEY, JSON.stringify({accountId: ana, streak: 9}))
        const {result} = renderHook(() => useStreakMoment(ana))
        streakRead(1)

        expect(result.current.moment).toBeUndefined()
        expect(shown()).toEqual({accountId: ana, streak: 1})
    })

    it("plays nothing for a guest", () => {
        window.localStorage.setItem(STREAK_SHOWN_STORAGE_KEY, JSON.stringify({accountId: ana, streak: 4}))
        const {result} = renderHook(() => useStreakMoment(undefined))
        streakRead(5)

        expect(result.current.moment).toBeUndefined()
        expect(shown()).toEqual({accountId: ana, streak: 4})
    })

    it("plays nothing and breaks nothing when the browser keeps no storage", () => {
        vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
            throw new Error("denied")
        })
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
            throw new Error("denied")
        })
        const {result} = renderHook(() => useStreakMoment(ana))
        streakRead(5)

        expect(result.current.moment).toBeUndefined()
    })
})
