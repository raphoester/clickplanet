import {useCallback, useEffect, useState} from "react"
import {
    STREAK_SHOWN_STORAGE_KEY,
    StreakMoment,
    streakKept,
    streakMomentOf,
    StreakShown,
    streakShownOf,
} from "../../domain/streakMoment.ts"
import {useBadge} from "../badges/badgesStore.ts"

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

// The streak moment, due when the account's streak read is higher than the one this browser last showed: see
// domain/streakMoment.ts. The streak is the account's badge, read at load and again after the day's first take. A
// guest, or no account, passes none.
export function useStreakMoment(accountId: string | undefined): {moment?: StreakMoment, dismiss: (moment: StreakMoment) => void} {
    const streak = useBadge(accountId ?? "")?.streak
    const [moment, setMoment] = useState<StreakMoment>()

    useEffect(() => {
        if (accountId === undefined || streak === undefined) {
            setMoment(undefined)
            return
        }
        const shown = shownStreak()
        const kept = streakKept(shown, accountId, streak)
        if (kept) keepShown(kept)
        setMoment(streakMomentOf(shown, accountId, streak))
    }, [accountId, streak])

    const dismiss = useCallback((closed: StreakMoment) => {
        keepShown({accountId: closed.accountId, streak: closed.to})
        setMoment(undefined)
    }, [])

    return {moment, dismiss}
}
