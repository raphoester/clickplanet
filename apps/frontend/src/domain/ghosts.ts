export type GhostTake = {tile: number, flag: string, until: number}

type OwnerOf = (tile: number) => string | undefined

// The tiles ghosts took on this browser: painted over the server's flag, never sent and never counted by the server.
export class Ghosts {
    private readonly takes = new Map<number, GhostTake>()

    constructor(saved: readonly GhostTake[], now: number) {
        for (const take of saved) {
            if (take.until > now) this.takes.set(take.tile, take)
        }
    }

    public get size(): number {
        return this.takes.size
    }

    public flagOf(tile: number): string | undefined {
        return this.takes.get(tile)?.flag
    }

    public take(take: GhostTake): void {
        this.takes.set(take.tile, take)
    }

    public release(tiles: Iterable<number>): number[] {
        const freed: number[] = []
        if (this.takes.size === 0) return freed
        for (const tile of tiles) {
            if (this.takes.delete(tile)) freed.push(tile)
        }
        return freed
    }

    public expire(now: number): number[] {
        const freed: number[] = []
        for (const {tile, until} of this.takes.values()) {
            if (until <= now) freed.push(tile)
        }
        for (const tile of freed) this.takes.delete(tile)
        return freed
    }

    public countsOver(counts: ReadonlyMap<string, number>, ownerOf: OwnerOf): ReadonlyMap<string, number> {
        if (this.takes.size === 0) return counts
        const seen = new Map(counts)
        for (const {tile, flag} of this.takes.values()) {
            seen.set(flag, (seen.get(flag) ?? 0) + 1)
            const holder = ownerOf(tile)
            if (holder !== undefined) seen.set(holder, Math.max(0, (seen.get(holder) ?? 0) - 1))
        }
        return seen
    }

    public heldFrom(flag: string, ownerOf: OwnerOf): number {
        let held = 0
        for (const {tile} of this.takes.values()) {
            if (ownerOf(tile) === flag) held++
        }
        return held
    }

    public snapshot(): GhostTake[] {
        return [...this.takes.values()]
    }
}

export function ghostTakesOf(saved: unknown, size: number): GhostTake[] {
    if (!Array.isArray(saved)) return []
    return saved.filter((take): take is GhostTake =>
        typeof take === "object" && take !== null
        && Number.isInteger(take.tile) && take.tile >= 1 && take.tile <= size
        && typeof take.flag === "string" && take.flag !== ""
        && typeof take.until === "number" && Number.isFinite(take.until))
}

export type QuietProvince = {province: number, until: number}

export const QUIET_AFTER_CLASH_MS = 60 * 60 * 1000

// The provinces of clashes the page shows or saw end: no ghost raids them, so the end card's numbers match the map.
export class QuietProvinces {
    private readonly ended = new Map<number, number>()
    private pinned = new Set<number>()

    constructor(saved: readonly QuietProvince[], now: number) {
        for (const {province, until} of saved) {
            if (province > 0 && until > now) this.ended.set(province, Math.max(until, this.ended.get(province) ?? 0))
        }
    }

    public pin(provinces: Iterable<number>, now: number): void {
        const pinned = new Set([...provinces].filter((province) => province > 0))
        this.end([...this.pinned].filter((province) => !pinned.has(province)), now)
        this.pinned = pinned
    }

    public end(provinces: Iterable<number>, now: number): void {
        for (const province of provinces) {
            if (province > 0) this.ended.set(province, now + QUIET_AFTER_CLASH_MS)
        }
    }

    public has(province: number, now: number): boolean {
        return province > 0 && (this.pinned.has(province) || (this.ended.get(province) ?? 0) > now)
    }

    public snapshot(now: number): QuietProvince[] {
        return [...this.ended].filter(([, until]) => until > now).map(([province, until]) => ({province, until}))
    }
}

export function quietProvincesOf(saved: unknown): QuietProvince[] {
    if (!Array.isArray(saved)) return []
    return saved.filter((quiet): quiet is QuietProvince =>
        typeof quiet === "object" && quiet !== null
        && Number.isInteger(quiet.province) && quiet.province >= 1
        && typeof quiet.until === "number" && Number.isFinite(quiet.until))
}
