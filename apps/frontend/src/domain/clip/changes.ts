import {BoardScale, scaledCount} from "@clickplanet/globe/domain/boardScale.ts"

export type TileChange = {
    tile: number
    from: string | undefined
    to: string | undefined
    at: number
}

export function ownersAfter(opening: ReadonlyMap<number, string>, changes: readonly TileChange[]): Map<number, string> {
    const owners = new Map(opening)
    for (const {tile, to} of changes) {
        if (to === undefined) owners.delete(tile)
        else owners.set(tile, to)
    }
    return owners
}

export function tally<T>(values: Iterable<T>): Map<T, number> {
    const counts = new Map<T, number>()
    for (const value of values) counts.set(value, (counts.get(value) ?? 0) + 1)
    return counts
}

// Most first, and by code on a tie, so a clip comes out the same twice.
export function ranked(counts: ReadonlyMap<string, number>): [string, number][] {
    return [...counts].sort(([a, x], [b, y]) => y - x || a.localeCompare(b))
}

// A country fought over this many tiles of earth-1 is a story of its own, told on its own ground, besides the wars across
// the map: as much ground on another board.
const FOUGHT_OVER_LEAST = 400

export function foughtOverLeast(scale: BoardScale): number {
    return scaledCount(FOUGHT_OVER_LEAST, scale)
}

const MOST_COUNTRIES = 12

// The countries whose ground was taken from one flag by another the most between two times, the most first.
export function foughtOver(
    changes: readonly TileChange[],
    groundOf: (tile: number) => string | undefined,
    since: number,
    until: number,
    scale: BoardScale,
): string[] {
    const least = foughtOverLeast(scale)
    const grounds = tally(changes.flatMap(({tile, from, to, at}) => {
        const ground = groundOf(tile)
        return at < since || at > until || from === undefined || to === undefined || ground === undefined ? [] : [ground]
    }))
    return ranked(grounds).filter(([, count]) => count >= least).slice(0, MOST_COUNTRIES).map(([country]) => country)
}
