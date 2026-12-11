import {CHARGE_KINDS, ChargeKind} from "./bonus.ts"
import {keysOf, Marks} from "./guides.ts"

export const LEARNING_USES = 3

export type BonusGuide = {
    won: readonly ChargeKind[]
    uses: Readonly<Partial<Record<ChargeKind, number>>>
}

export const FRESH_GUIDE: BonusGuide = {won: [], uses: {}}

// Before the account's marks are known: every charge learned, so nothing is called new to a player who knows it.
export const LEARNED_GUIDE: BonusGuide = {
    won: CHARGE_KINDS,
    uses: Object.fromEntries(CHARGE_KINDS.map((kind) => [kind, LEARNING_USES])),
}

// A charge's uses are marked one by one, "bomb:1" to "bomb:3", so two browsers' uses add up to the most either saw.
export function usedKeyOf(kind: ChargeKind, use: number): string {
    return `${kind}:${use}`
}

export function bonusGuideOf(marks: Marks): BonusGuide {
    const won = keysOf(marks, "bonusWon")
    const used = keysOf(marks, "bonusUsed")
    const uses: Partial<Record<ChargeKind, number>> = {}
    for (const kind of CHARGE_KINDS) {
        let count = 0
        while (count < LEARNING_USES && used.has(usedKeyOf(kind, count + 1))) count++
        if (count > 0) uses[kind] = count
    }
    return {won: CHARGE_KINDS.filter((kind) => won.has(kind)), uses}
}

export function parseBonusGuide(raw: string | null): BonusGuide {
    if (raw === null) return FRESH_GUIDE

    let stored: unknown
    try {
        stored = JSON.parse(raw)
    } catch {
        return FRESH_GUIDE
    }
    if (typeof stored !== "object" || stored === null) return FRESH_GUIDE

    const {won, uses} = stored as {won?: unknown, uses?: unknown}
    return {
        won: Array.isArray(won) ? CHARGE_KINDS.filter(kind => won.includes(kind)) : [],
        uses: usesFrom(uses),
    }
}

function usesFrom(raw: unknown): Partial<Record<ChargeKind, number>> {
    if (typeof raw !== "object" || raw === null) return {}

    const uses: Partial<Record<ChargeKind, number>> = {}
    for (const kind of CHARGE_KINDS) {
        const count = (raw as Record<string, unknown>)[kind]
        if (typeof count === "number" && Number.isInteger(count) && count > 0) uses[kind] = Math.min(count, LEARNING_USES)
    }
    return uses
}

export function usesOf(guide: BonusGuide, kind: ChargeKind): number {
    return guide.uses[kind] ?? 0
}

export function isNew(guide: BonusGuide, kind: ChargeKind): boolean {
    return usesOf(guide, kind) === 0
}

export function isLearning(guide: BonusGuide, kind: ChargeKind): boolean {
    return usesOf(guide, kind) < LEARNING_USES
}

export function isFirstWin(guide: BonusGuide, kind: ChargeKind): boolean {
    return !guide.won.includes(kind)
}
