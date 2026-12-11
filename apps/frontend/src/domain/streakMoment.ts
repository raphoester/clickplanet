import {Guide} from "../backends/guides.ts"
import {keysOf, Marks, newestOf} from "./guides.ts"

// The shortest streak the moment plays for: a streak of 1 is a first day, or a streak started again.
export const MIN_STREAK_MOMENT = 2

// The moment's timing, in seconds: shorter than a title's reveal, as it can play every day.
export const STREAK_REVEAL = {impact: 0.7, ready: 1.4} as const

// A missed day saved: the ice falls on the flame, then breaks at the impact.
export const FREEZE_REVEAL = {impact: 1.3, ready: 2.1} as const

// A streak lost: no impact, only a fade.
export const BROKEN_REVEAL = {ready: 0.9} as const

// The streak the page last showed the account, and the last day a freeze kept on it that it showed.
export type StreakShown = {accountId: string, streak: number, frozen?: string}

// What progression says of the account's streak as of today: the days a freeze kept on it, as YYYY-MM-DD in order,
// the days missed since its last day too.
export type StreakRead = {streak: number, best: number, freezesHeld: number, frozenDays: readonly string[]}

// What the streak did since the page last showed it: it went up; a freeze kept it through days missed; or it broke.
export type StreakMoment =
    | {kind: "extended", accountId: string, from: number, to: number}
    | {kind: "frozen", accountId: string, from: number, to: number, freezesUsed: number, lastFrozen: string, freezesHeld: number}
    | {kind: "broken", accountId: string, from: number, to: number, best: number, freezesHeld: number}

// The streak marked last, whichever browser showed it, and the latest day frozen any showed. None marked: a first visit.
export function streakShownOf(marks: Marks, accountId: string): StreakShown | undefined {
    const newest = newestOf(marks, "streak")
    if (newest === undefined || !/^\d+$/.test(newest.key)) return undefined
    const frozen = [...keysOf(marks, "streakFreeze")].reduce<string | undefined>((last, day) => lastOf(last, day), undefined)
    return shownOf(accountId, Number(newest.key), frozen)
}

// The marks that keep a streak shown.
export function streakMarksOf(shown: StreakShown): [Guide, string][] {
    const marks: [Guide, string][] = [["streak", String(shown.streak)]]
    if (shown.frozen !== undefined) marks.push(["streakFreeze", shown.frozen])
    return marks
}

// Nothing on a first visit, and for another account than the one shown. Days frozen the page never showed come
// first; then a streak gone up; then a streak of 2 or more gone down.
export function streakMomentOf(shown: StreakShown | undefined, accountId: string, read: StreakRead): StreakMoment | undefined {
    if (shown === undefined || shown.accountId !== accountId) return undefined
    const frozen = read.frozenDays.filter((day) => shown.frozen === undefined || day > shown.frozen)
    if (frozen.length > 0 && read.streak > 0) {
        return {
            kind: "frozen", accountId, from: Math.min(shown.streak, read.streak), to: read.streak,
            freezesUsed: frozen.length, lastFrozen: frozen[frozen.length - 1], freezesHeld: read.freezesHeld,
        }
    }
    if (read.streak > shown.streak && read.streak >= MIN_STREAK_MOMENT) {
        return {kind: "extended", accountId, from: shown.streak, to: read.streak}
    }
    if (read.streak < shown.streak && shown.streak >= MIN_STREAK_MOMENT) {
        return {kind: "broken", accountId, from: shown.streak, to: read.streak, best: read.best, freezesHeld: read.freezesHeld}
    }
    return undefined
}

// What the browser keeps once the streak is read: the streak at once, but a moment's own streak only once it is
// closed, so a page that goes before the moment shows plays it on the next.
export function streakKept(shown: StreakShown | undefined, accountId: string, read: StreakRead): StreakShown | undefined {
    if (streakMomentOf(shown, accountId, read) !== undefined) return undefined
    const kept = shownOf(accountId, read.streak, lastOf(shown?.accountId === accountId ? shown.frozen : undefined, read.frozenDays.at(-1)))
    if (shown?.accountId === accountId && shown.streak === kept.streak && shown.frozen === kept.frozen) return undefined
    return kept
}

// What the browser keeps once a moment is closed: the days frozen it showed stay shown.
export function streakClosed(shown: StreakShown | undefined, moment: StreakMoment): StreakShown {
    const before = shown?.accountId === moment.accountId ? shown.frozen : undefined
    return shownOf(moment.accountId, moment.to, lastOf(before, moment.kind === "frozen" ? moment.lastFrozen : undefined))
}

export function streakMomentKeyOf(moment: StreakMoment): string {
    switch (moment.kind) {
        case "extended":
            return `extended:${moment.accountId}:${moment.to}`
        case "frozen":
            return `frozen:${moment.accountId}:${moment.lastFrozen}`
        case "broken":
            return `broken:${moment.accountId}:${moment.from}:${moment.to}`
    }
}

function shownOf(accountId: string, streak: number, frozen: string | undefined): StreakShown {
    return frozen === undefined ? {accountId, streak} : {accountId, streak, frozen}
}

function lastOf(a: string | undefined, b: string | undefined): string | undefined {
    if (a === undefined) return b
    if (b === undefined) return a
    return a > b ? a : b
}
