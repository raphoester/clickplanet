import type {PlaneMatch, Standing} from "../../../backends/minigames.ts"

export type TieBreak = "kills" | "deaths" | "lot"

// The server ranks the countries by land, then kills, then fewer planes lost, then a coin (planes/rank.go). When two
// hold the same land, the card says which of the others put the upper one first.
export function tieBreakOf(upper: Standing, lower: Standing): TieBreak | undefined {
    if (upper.tiles !== lower.tiles) return undefined
    if (upper.kills !== lower.kills) return "kills"
    if (upper.deaths !== lower.deaths) return "deaths"
    return "lot"
}

// Percents at `digits` decimals that add up as the land does: each share rounded alone can show 99 % in all. The units
// left over go to the largest remainders, which never puts a smaller share above a larger one; countries that hold the
// same land get one each or none, so equal land never reads apart.
export function wholePercents(held: number[], total: number, digits = 0): number[] {
    if (total <= 0) return held.map(() => 0)
    const unit = 10 ** digits
    const exact = held.map((tiles) => tiles / total * 100 * unit)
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
    return shown.map((units) => units / unit)
}

// The one rule for a share the page shows, in the match's top bar and on its end card alike, so that both name the
// same leader: percents that add up (wholePercents) at the fewest decimals that keep two different lands apart
// (shareDigits). held is in any order.
export function shownShares(held: number[], total: number): {percents: number[], digits: number} {
    const most = mostDigits(total)
    for (let digits = shareDigits([...held].sort((a, b) => b - a), total); ; digits++) {
        const percents = wholePercents(held, total, digits)
        const apart = held.every((tiles, a) => held.every((other, b) => tiles === other || percents[a] !== percents[b]))
        if (apart || digits >= most) return {percents, digits}
    }
}

// The decimals at which one tile is a whole unit of the last one: no two lands round alike there, however large the
// region.
function mostDigits(total: number): number {
    return Math.max(0, Math.ceil(Math.log10(total)) - 2)
}

// The fewest decimals of a percent that keep apart two neighbours whose land differs, so two shares never read the same
// when one country holds more; at most mostDigits. tiles are in order, the most land first.
export function shareDigits(tiles: number[], total: number): number {
    const most = mostDigits(total)
    for (let digits = 0; digits < most; digits++) {
        const scale = 100 * 10 ** digits
        const shown = tiles.map((held) => Math.round(held / total * scale))
        if (tiles.every((held, k) => k === 0 || held === tiles[k - 1] || shown[k] !== shown[k - 1])) return digits
    }
    return most
}

// The pilot a watcher follows first: one of the country holding the most land, the first in the server's order on a tie.
export function leaderOf(match: Pick<PlaneMatch, "teams" | "owners" | "pilots">): number {
    const held = match.teams.map(() => 0)
    for (const owner of match.owners) if (owner > 0) held[owner - 1]++
    const team = held.indexOf(Math.max(...held))
    return Math.max(0, match.pilots.findIndex((pilot) => pilot.team === team))
}
