import {useCallback, useEffect, useState} from "react"
import {ProgressReader} from "../../backends/progression.ts"
import {
    STREAK_SHOWN_STORAGE_KEY,
    streakClosed,
    StreakMoment,
    streakKept,
    streakMomentOf,
    StreakShown,
    streakShownOf,
} from "../../domain/streakMoment.ts"
import {useBadge} from "../badges/badgesStore.ts"

// A signed-in account, and where its streak is read: its own progress, the freezes with it.
export type StreakAccount = {accountId: string, progress: ProgressReader}

function shownStreak(): StreakShown | undefined {
    try {
        return streakShownOf(window.localStorage.getItem(STREAK_SHOWN_STORAGE_KEY))
    } catch {
        return undefined
    }
}

function keepShown(shown: StreakShown) {
    try {
        window.localStorage.setItem(STREAK_SHOWN_STORAGE_KEY, JSON.stringify(shown))
    } catch {
        // A browser with no storage has no streak shown: it plays no moment.
    }
}

// The streak moment, due when the account's streak read differs from the one this browser last showed, or a freeze
// kept it through a day it never showed: see domain/streakMoment.ts. The account's progress is read once its badge is,
// and again each time the badge's streak changes: after the day's first take. A guest, or no account, passes none.
export function useStreakMoment(account: StreakAccount | undefined): {moment?: StreakMoment, dismiss: (moment: StreakMoment) => void} {
    const accountId = account?.accountId
    const progress = account?.progress
    const badgeStreak = useBadge(accountId ?? "")?.streak
    const [moment, setMoment] = useState<StreakMoment>()

    useEffect(() => {
        if (accountId === undefined || progress === undefined || badgeStreak === undefined) {
            setMoment(undefined)
            return
        }
        let stale = false
        progress.progress(accountId).then(
            (read) => {
                if (stale || read === undefined) return
                const streak = {streak: read.streakCurrent, best: read.streakBest, freezesHeld: read.freezesHeld, frozenDays: read.frozenDays}
                const shown = shownStreak()
                const kept = streakKept(shown, accountId, streak)
                if (kept) keepShown(kept)
                setMoment(streakMomentOf(shown, accountId, streak))
            },
            (e) => {
                if (!stale) console.error("Could not read the streak", e)
            },
        )
        return () => {
            stale = true
        }
    }, [accountId, progress, badgeStreak])

    const dismiss = useCallback((closed: StreakMoment) => {
        keepShown(streakClosed(shownStreak(), closed))
        setMoment(undefined)
    }, [])

    return {moment, dismiss}
}
