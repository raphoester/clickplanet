import type {PlaneMatch, Standing} from "../../../backends/minigames.ts"

export type TieBreak = "kills" | "deaths" | "lot"

// Must match the server's ranking (planes/rank.go): land, kills, fewer planes lost, then a coin.
export function tieBreakOf(upper: Standing, lower: Standing): TieBreak | undefined {
    if (upper.tiles !== lower.tiles) return undefined
    if (upper.kills !== lower.kills) return "kills"
    if (upper.deaths !== lower.deaths) return "deaths"
    return "lot"
}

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

export function shownShares(held: number[], total: number): {percents: number[], digits: number} {
    const most = mostDigits(total)
    for (let digits = shareDigits([...held].sort((a, b) => b - a), total); ; digits++) {
        const percents = wholePercents(held, total, digits)
        const apart = held.every((tiles, a) => held.every((other, b) => tiles === other || percents[a] !== percents[b]))
        if (apart || digits >= most) return {percents, digits}
    }
}

function mostDigits(total: number): number {
    return Math.max(0, Math.ceil(Math.log10(total)) - 2)
}

export function shareDigits(tiles: number[], total: number): number {
    const most = mostDigits(total)
    for (let digits = 0; digits < most; digits++) {
        const scale = 100 * 10 ** digits
        const shown = tiles.map((held) => Math.round(held / total * scale))
        if (tiles.every((held, k) => k === 0 || held === tiles[k - 1] || shown[k] !== shown[k - 1])) return digits
    }
    return most
}

export function leaderOf(match: Pick<PlaneMatch, "teams" | "owners" | "pilots">): number {
    const held = match.teams.map(() => 0)
    for (const owner of match.owners) if (owner > 0) held[owner - 1]++
    const team = held.indexOf(Math.max(...held))
    return Math.max(0, match.pilots.findIndex((pilot) => pilot.team === team))
}
