import type {Standing} from "../../../backends/minigames.ts"

export type TieBreak = "kills" | "deaths" | "lot"

// The server ranks the countries by land, then kills, then fewer planes lost, then a coin (planes/rank.go). When two
// hold the same land, the card says which of the others put the upper one first.
export function tieBreakOf(upper: Standing, lower: Standing): TieBreak | undefined {
    if (upper.tiles !== lower.tiles) return undefined
    if (upper.kills !== lower.kills) return "kills"
    if (upper.deaths !== lower.deaths) return "deaths"
    return "lot"
}

// Whole percents that add up as the land does: each share rounded alone can show 99 % in all. The points left over go
// to the largest remainders, which never puts a smaller share above a larger one; countries that hold the same land get
// one each or none, so equal land never reads apart.
export function wholePercents(held: number[], total: number): number[] {
    if (total <= 0) return held.map(() => 0)
    const exact = held.map((tiles) => tiles / total * 100)
    const shown = exact.map(Math.floor)
    let left = Math.round(exact.reduce((sum, share) => sum + share, 0)) - shown.reduce((sum, share) => sum + share, 0)
    const byRemainder = exact.map((_, k) => k).sort((a, b) => (exact[b] - shown[b]) - (exact[a] - shown[a]) || exact[b] - exact[a])
    for (let at = 0; at < byRemainder.length && left > 0;) {
        const same = byRemainder.slice(at).filter((k) => held[k] === held[byRemainder[at]])
        if (same.length > left) break
        for (const k of same) shown[k]++
        left -= same.length
        at += same.length
    }
    return shown
}

const MOST_DIGITS = 2

// The fewest decimals of a percent that keep apart two neighbours whose land differs, so two shares never read the same
// when one country holds more.
export function shareDigits(tiles: number[], total: number): number {
    for (let digits = 0; digits < MOST_DIGITS; digits++) {
        const scale = 100 * 10 ** digits
        const shown = tiles.map((held) => Math.round(held / total * scale))
        if (tiles.every((held, k) => k === 0 || held === tiles[k - 1] || shown[k] !== shown[k - 1])) return digits
    }
    return MOST_DIGITS
}
