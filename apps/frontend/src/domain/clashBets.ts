export type RegionRules = {organiserLevel: number, regionSharePercent: number, leastRegionTiles: number}

// A tile's index is its id minus 1.
export type ProvinceGround = {province: ArrayLike<number>, provinceTiles: ArrayLike<number>}

export type Region = {province: number, held: number, tiles: number}

export function organisableRegions(held: readonly number[], ground: ProvinceGround, rules: RegionRules, level: number): Region[] {
    if (level < rules.organiserLevel) return []
    const counts = new Map<number, number>()
    for (const tile of held) {
        const province = ground.province[tile - 1]
        if (province === undefined || province === 0) continue
        counts.set(province, (counts.get(province) ?? 0) + 1)
    }
    const regions: Region[] = []
    for (const [province, count] of counts) {
        const tiles = ground.provinceTiles[province] ?? 0
        if (tiles < rules.leastRegionTiles) continue
        if (count * 100 <= tiles * rules.regionSharePercent) continue
        regions.push({province, held: count, tiles})
    }
    return regions.sort((a, b) => b.held - a.held || a.province - b.province)
}

export function mostBetOf(mostBet: number, held: number): number {
    return Math.max(0, Math.min(mostBet, held))
}

// Must match the server's order (planet's NearestFirst): a tie goes to the lower id.
export function nearestFirst(positions: ArrayLike<number>, epicentre: number, tiles: readonly number[]): number[] {
    const at = (epicentre - 1) * 3
    const cx = positions[at], cy = positions[at + 1], cz = positions[at + 2]
    const along = new Map<number, number>()
    for (const tile of tiles) {
        const p = (tile - 1) * 3
        along.set(tile, positions[p] * cx + positions[p + 1] * cy + positions[p + 2] * cz)
    }
    return [...tiles].sort((a, b) => along.get(b)! - along.get(a)! || a - b)
}

export function betTiles(nearest: readonly number[], count: number): readonly number[] {
    return nearest.slice(0, Math.max(0, count))
}

// Must match the server's epicentre (clash.RegionOf): a tie goes to the lower id.
export function regionCentre(positions: ArrayLike<number>, province: ArrayLike<number>, region: number): number | undefined {
    let sx = 0, sy = 0, sz = 0
    for (let i = 0; i < province.length; i++) {
        if (province[i] !== region) continue
        sx += positions[i * 3]
        sy += positions[i * 3 + 1]
        sz += positions[i * 3 + 2]
    }
    let centre: number | undefined, best = -Infinity
    for (let i = 0; i < province.length; i++) {
        if (province[i] !== region) continue
        const along = positions[i * 3] * sx + positions[i * 3 + 1] * sy + positions[i * 3 + 2] * sz
        if (along > best) {
            best = along
            centre = i + 1
        }
    }
    return centre
}
