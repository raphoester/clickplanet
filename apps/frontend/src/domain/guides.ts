import {Guide, GUIDES, KEPT_PER_GUIDE, KEY_BYTES, Mark} from "../backends/guides.ts"

// Each guide's marks: a key the guide showed, and when it last did.
export type Marks = ReadonlyMap<Guide, ReadonlyMap<string, number>>

export const NO_MARKS: Marks = new Map()

const NONE: ReadonlyMap<string, number> = new Map()

export function validKey(key: string): boolean {
    return key !== "" && new TextEncoder().encode(key).length <= KEY_BYTES
}

// As the server keeps them: each mark at the later of its times, and a guide's newest KEPT_PER_GUIDE.
export function withMarks(marks: Marks, given: readonly Mark[]): Marks {
    if (given.length === 0) return marks
    const next = new Map(marks)
    const touched = new Set<Guide>()
    for (const {guide, key, at} of given) {
        const kept = touched.has(guide) ? next.get(guide) as Map<string, number> : new Map(next.get(guide) ?? NONE)
        touched.add(guide)
        next.set(guide, kept)
        kept.set(key, Math.max(at, kept.get(key) ?? -Infinity))
    }
    for (const guide of touched) {
        const kept = next.get(guide) as Map<string, number>
        if (kept.size <= KEPT_PER_GUIDE) continue
        next.set(guide, new Map([...kept].sort(newestFirst).slice(0, KEPT_PER_GUIDE)))
    }
    return next
}

function newestFirst([a, aAt]: [string, number], [b, bAt]: [string, number]): number {
    if (aAt !== bAt) return bAt - aAt
    return a < b ? -1 : a > b ? 1 : 0
}

export function marksOf(marks: Marks): Mark[] {
    return [...marks].flatMap(([guide, kept]) => [...kept].map(([key, at]) => ({guide, key, at})))
}

export function keysOf(marks: Marks, guide: Guide): ReadonlySet<string> {
    return new Set((marks.get(guide) ?? NONE).keys())
}

export function marked(marks: Marks, guide: Guide, key: string): boolean {
    return (marks.get(guide) ?? NONE).has(key)
}

// The key a guide marked last: what it showed last, whichever browser showed it.
export function newestOf(marks: Marks, guide: Guide): {key: string, at: number} | undefined {
    const [newest] = [...(marks.get(guide) ?? NONE)].sort(newestFirst)
    return newest && {key: newest[0], at: newest[1]}
}

// What a browser keeps: the marks it read or made, and those the server has not taken yet.
export type KeptGuides = {marks: Marks, unsent: readonly Mark[]}

export function keptGuidesOf(raw: string | null): KeptGuides {
    if (raw === null) return {marks: NO_MARKS, unsent: []}
    try {
        const kept: unknown = JSON.parse(raw)
        if (typeof kept !== "object" || kept === null) return {marks: NO_MARKS, unsent: []}
        const {marks, unsent} = kept as {marks?: unknown, unsent?: unknown}
        return {marks: withMarks(NO_MARKS, readMarks(marks)), unsent: readMarks(unsent)}
    } catch {
        return {marks: NO_MARKS, unsent: []}
    }
}

export function keptGuidesText({marks, unsent}: KeptGuides): string {
    return JSON.stringify({marks: marksOf(marks), unsent})
}

function readMarks(raw: unknown): Mark[] {
    if (!Array.isArray(raw)) return []
    return raw.flatMap((mark: unknown) => {
        if (typeof mark !== "object" || mark === null) return []
        const {guide, key, at} = mark as Record<string, unknown>
        if (!GUIDES.includes(guide as Guide) || typeof key !== "string" || !validKey(key)) return []
        if (typeof at !== "number" || !Number.isFinite(at)) return []
        return [{guide: guide as Guide, key, at}]
    })
}
