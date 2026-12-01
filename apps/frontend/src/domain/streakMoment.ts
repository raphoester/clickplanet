export const STREAK_SHOWN_STORAGE_KEY = "clickplanet-streak-shown"

// The shortest streak the moment plays for: a streak of 1 is a first day, or a streak started again.
export const MIN_STREAK_MOMENT = 2

// The moment's timing, in seconds: shorter than a title's reveal, as it can play every day.
export const STREAK_REVEAL = {impact: 0.7, ready: 1.4} as const

// The streak this browser last showed its account.
export type StreakShown = {accountId: string, streak: number}

// What the streak did since the page last showed it. The one kind for now: it went up, from the streak shown to the
// streak read.
export type StreakMoment = {kind: "extended", accountId: string, from: number, to: number}

export function streakShownOf(raw: string | null): StreakShown | undefined {
    if (raw === null) return undefined
    try {
        const parsed: unknown = JSON.parse(raw)
        if (typeof parsed !== "object" || parsed === null) return undefined
        const {accountId, streak} = parsed as {accountId?: unknown, streak?: unknown}
        if (typeof accountId !== "string" || accountId === "") return undefined
        if (typeof streak !== "number" || !Number.isInteger(streak) || streak < 0) return undefined
        return {accountId, streak}
    } catch {
        return undefined
    }
}

// Nothing on a first visit, for another account than the one shown, for a streak that did not rise, and for a streak
// started again.
export function streakMomentOf(shown: StreakShown | undefined, accountId: string, streak: number): StreakMoment | undefined {
    if (shown === undefined || shown.accountId !== accountId) return undefined
    if (streak <= shown.streak || streak < MIN_STREAK_MOMENT) return undefined
    return {kind: "extended", accountId, from: shown.streak, to: streak}
}

// What the browser keeps once the streak is read: the streak at once, but a moment's own streak only once it is
// closed, so a page that goes before the moment shows plays it on the next.
export function streakKept(shown: StreakShown | undefined, accountId: string, streak: number): StreakShown | undefined {
    if (streakMomentOf(shown, accountId, streak) !== undefined) return undefined
    if (shown?.accountId === accountId && shown.streak === streak) return undefined
    return {accountId, streak}
}

export function streakMomentKeyOf(moment: StreakMoment): string {
    return `${moment.kind}:${moment.accountId}:${moment.to}`
}
