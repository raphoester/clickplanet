// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook, waitFor} from "@testing-library/react"
import {NO_PROGRESS, Progress, ProgressReader} from "../../backends/progression.ts"
import {streakMarksOf, streakShownOf} from "../../domain/streakMoment.ts"
import {NO_MARKS, withMarks} from "../../domain/guides.ts"
import {useAnnouncements} from "../announcements/announcementsStore.ts"
import {useBadges} from "../badges/badgesStore.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {StreakAccount, useStreakMoment} from "./useStreakMoment.ts"

const ana = "0d6a2f4e-1111-4c3b-9a55-6b0f1c2d3e4f"

function shown(): unknown {
    return streakShownOf(useGuides.getState().marks, ana) ?? null
}

function keep(kept: {accountId: string, streak: number, frozen?: string}) {
    useGuides.setState({marks: withMarks(NO_MARKS, streakMarksOf(kept).map(([guide, key]) => ({guide, key, at: 1})))})
}

// The account's progress as the server reads it, and the badge that brings the read: the badge's streak changes as
// the progress's does.
function progression(start: Partial<Progress>) {
    let now: Progress = {...NO_PROGRESS, ...start}
    const reader: ProgressReader = {progress: vi.fn(async () => now)}
    const account: StreakAccount = {accountId: ana, progress: reader}
    return {
        account,
        reader,
        read: (next: Partial<Progress>) => {
            now = {...now, ...next}
            act(() => useBadges.getState().setStreak(ana, now.streakCurrent))
        },
    }
}

beforeEach(() => useGuides.setState({known: true, marks: NO_MARKS, unsent: []}))

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    useBadges.getState().serve(undefined)
    useWallet.setState(useWallet.getInitialState(), true)
    useAnnouncements.setState(useAnnouncements.getInitialState(), true)
})

describe("useStreakMoment", () => {
    it("remembers the streak of a first visit and plays nothing", async () => {
        const server = progression({streakCurrent: 5, frozenDays: ["2026-12-01"]})
        const {result} = renderHook(() => useStreakMoment(server.account))
        server.read({})

        await waitFor(() => expect(shown()).toEqual({accountId: ana, streak: 5, frozen: "2026-12-01"}))
        expect(result.current.moment).toBeUndefined()
    })

    it("plays the streak gone up, and remembers it once closed", async () => {
        keep({accountId: ana, streak: 4})
        const server = progression({streakCurrent: 5})
        const {result} = renderHook(() => useStreakMoment(server.account))
        server.read({})

        await waitFor(() => expect(result.current.moment).toEqual({kind: "extended", accountId: ana, from: 4, to: 5}))
        expect(shown()).toEqual({accountId: ana, streak: 4})

        act(() => result.current.dismiss(result.current.moment!))
        expect(result.current.moment).toBeUndefined()
        expect(shown()).toEqual({accountId: ana, streak: 5})
    })

    it("plays the rise the day's first take brings", async () => {
        keep({accountId: ana, streak: 4})
        const server = progression({streakCurrent: 4})
        const {result} = renderHook(() => useStreakMoment(server.account))
        server.read({})
        await waitFor(() => expect(server.reader.progress).toHaveBeenCalledTimes(1))
        expect(result.current.moment).toBeUndefined()

        server.read({streakCurrent: 5})
        await waitFor(() => expect(result.current.moment).toEqual({kind: "extended", accountId: ana, from: 4, to: 5}))
    })

    it("plays a missed day a freeze kept once, across reloads", async () => {
        keep({accountId: ana, streak: 9})
        const server = progression({streakCurrent: 10, freezesHeld: 1, frozenDays: ["2026-12-01"]})
        const first = renderHook(() => useStreakMoment(server.account))
        server.read({})

        const frozen = {kind: "frozen", accountId: ana, from: 9, to: 10, freezesUsed: 1, lastFrozen: "2026-12-01", freezesHeld: 1}
        await waitFor(() => expect(first.result.current.moment).toEqual(frozen))
        first.unmount()
        useBadges.getState().serve(undefined)

        const reloaded = renderHook(() => useStreakMoment(server.account))
        server.read({})
        await waitFor(() => expect(reloaded.result.current.moment).toEqual(frozen))

        act(() => reloaded.result.current.dismiss(reloaded.result.current.moment!))
        expect(shown()).toEqual({accountId: ana, streak: 10, frozen: "2026-12-01"})
        reloaded.unmount()
        useBadges.getState().serve(undefined)

        const again = renderHook(() => useStreakMoment(server.account))
        server.read({})
        await waitFor(() => expect(server.reader.progress).toHaveBeenCalledTimes(3))
        expect(again.result.current.moment).toBeUndefined()
    })

    it("does not repeat a dismissed loss on reload while the repair remains available", async () => {
        keep({accountId: ana, streak: 9})
        const server = progression({streakCurrent: 0, streakBest: 23, freezesHeld: 1})
        const repair = {days: 9, lostOn: new Date().toISOString().slice(0, 10), expiresAt: Date.now() + 60_000}
        useWallet.setState({buyerId: ana, repair})
        const {result, unmount} = renderHook(() => useStreakMoment(server.account))
        server.read({})

        await waitFor(() => expect(result.current.moment)
            .toEqual({kind: "broken", accountId: ana, from: 9, to: 0, best: 23, freezesHeld: 1}))
        act(() => result.current.dismiss(result.current.moment!))
        expect(shown()).toEqual({accountId: ana, streak: 0})
        unmount()
        useBadges.getState().serve(undefined)

        const again = renderHook(() => useStreakMoment(server.account))
        server.read({})
        await waitFor(() => expect(server.reader.progress).toHaveBeenCalledTimes(2))
        expect(again.result.current.moment).toBeUndefined()
        expect(useWallet.getState().repair).toEqual(repair)
    })

    it("retires a queued loss and refreshes the badge from fresh progress on verified repair", async () => {
        keep({accountId: ana, streak: 9})
        const server = progression({streakCurrent: 0})
        const {result} = renderHook(() => useStreakMoment(server.account))
        server.read({})
        await waitFor(() => expect(result.current.moment?.kind).toBe("broken"))
        useAnnouncements.getState().announce({kind: "streak", moment: result.current.moment!})
        vi.mocked(server.reader.progress).mockResolvedValue({...NO_PROGRESS, streakCurrent: 10})
        act(() => useWallet.setState({buyerId: ana, deliveredRepair: 1}))
        await waitFor(() => expect(useBadges.getState().badges[ana].streak).toBe(10))
        expect(server.reader.progress).toHaveBeenCalledWith(ana, true)
        expect(useAnnouncements.getState().queue).toHaveLength(0)
        expect(result.current.moment?.kind).toBe("extended")
    })

    it("plays nothing for a guest", async () => {
        keep({accountId: ana, streak: 4})
        const server = progression({streakCurrent: 5})
        const {result} = renderHook(() => useStreakMoment(undefined))
        server.read({})

        await Promise.resolve()
        expect(server.reader.progress).not.toHaveBeenCalled()
        expect(result.current.moment).toBeUndefined()
        expect(shown()).toEqual({accountId: ana, streak: 4})
    })

    it("plays nothing and keeps nothing before the account's marks are known", async () => {
        useGuides.setState({known: false})
        const server = progression({streakCurrent: 5, frozenDays: ["2026-12-01"]})
        const {result} = renderHook(() => useStreakMoment(server.account))
        server.read({})

        await Promise.resolve()
        expect(server.reader.progress).not.toHaveBeenCalled()
        expect(result.current.moment).toBeUndefined()
        expect(shown()).toBeNull()
    })
})
