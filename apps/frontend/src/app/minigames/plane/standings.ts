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
