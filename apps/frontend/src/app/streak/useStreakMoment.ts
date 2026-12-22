import {useCallback, useEffect, useState} from "react"
import {ProgressReader} from "../../backends/progression.ts"
import {
    streakClosed,
    StreakMoment,
    streakKept,
    streakMarksOf,
    streakMomentOf,
    StreakShown,
    streakShownOf,
} from "../../domain/streakMoment.ts"
import {useAnnouncements} from "../announcements/announcementsStore.ts"
import {useBadge, useBadges} from "../badges/badgesStore.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {useFreezeSource} from "./freezeStore.ts"

// A signed-in account, and where its streak is read: its own progress, the freezes with it.
export type StreakAccount = {accountId: string, progress: ProgressReader}

function keepShown(shown: StreakShown) {
    const {mark} = useGuides.getState()
    for (const [guide, key] of streakMarksOf(shown)) mark(guide, key)
}

// The streak moment, due when the account's streak read differs from the one the page last showed it in any browser,
// or a freeze kept it through a day never shown: see domain/streakMoment.ts. The account's progress is read once its
// badge is and its marks are known, and again each time the badge's streak changes: after the day's first take. A
// guest, or no account, passes none.
export function useStreakMoment(account: StreakAccount | undefined): {moment?: StreakMoment, dismiss: (moment: StreakMoment) => void} {
    const accountId = account?.accountId
    const progress = account?.progress
    useFreezeSource(accountId, progress)
    const badgeStreak = useBadge(accountId ?? "")?.streak
    const repaired = useWallet(s => s.buyerId === accountId ? s.deliveredRepair : 0)
    const known = useGuides((guides) => guides.known)
    const [moment, setMoment] = useState<StreakMoment>()

    // Delivery can arrive on a fresh page with the loss still queued behind the receipt.
    useEffect(() => {
        if (!repaired || !accountId) return
        useBadges.getState().expire(accountId)
        useAnnouncements.setState(({queue}) => ({
            queue: queue.filter(item => item.kind !== "streak" || item.moment.kind !== "broken" || item.moment.accountId !== accountId),
        }))
    }, [accountId, repaired])

    useEffect(() => {
        if (accountId === undefined || progress === undefined || badgeStreak === undefined || !known) {
            setMoment(undefined)
            return
        }
        let stale = false
        progress.progress(accountId, repaired > 0).then(
            (read) => {
                if (stale || read === undefined) return
                if (repaired && read.streakCurrent !== badgeStreak) useBadges.getState().setStreak(accountId, read.streakCurrent)
                const streak = {streak: read.streakCurrent, best: read.streakBest, freezesHeld: read.freezesHeld, frozenDays: read.frozenDays}
                const shown = streakShownOf(useGuides.getState().marks, accountId)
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
    }, [accountId, progress, badgeStreak, known, repaired])

    const dismiss = useCallback((closed: StreakMoment) => {
        keepShown(streakClosed(streakShownOf(useGuides.getState().marks, closed.accountId), closed))
        setMoment(undefined)
    }, [])

    return {moment, dismiss}
}
