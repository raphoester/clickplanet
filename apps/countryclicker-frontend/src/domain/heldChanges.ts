// What a tile shows: its owner (0 neutral, else the nation's index plus one), its shields, and a virus on it.
export type TileLook = {owner: number, shields: number, infected: boolean}

// The map as the stream told it at one version.
export type Truth = {owners: Uint8Array, shields: ReadonlyMap<number, number>, version: number}

// A tile an animation changes, shown once its part of the animation plays, at `at`: its owner and its shields after
// it. No owner: a shield took the hit, and the tile keeps the owner it has.
export type HeldTile = {tile: number, at: number, owner?: number, shields: number}

type Hold = {look: TileLook, at: number, owner?: number, shields: number}

type Change = {version: number, tiles: Map<number, Hold>}

const NO_LOOKS: ReadonlyMap<number, TileLook> = new Map()

// ClickPlanet's change that waits for its animation: a tile shows what it showed until then, or until a later change.
export class HeldChanges {
    private changes: Change[] = []

    hold(version: number, held: readonly HeldTile[], shown: (tile: number) => TileLook): void {
        const tiles = new Map<number, Hold>()
        for (const {tile, at, owner, shields} of held) tiles.set(tile, {look: shown(tile), at, owner, shields})
        this.changes.push({version, tiles})
    }

    // An older truth is what a tile shows till its time comes; a newer one unlike the change's result won the tile.
    see(truth: Truth): void {
        for (const change of this.changes) {
            for (const [tile, hold] of change.tiles) {
                const owner = truth.owners[tile - 1] ?? 0
                const shields = truth.shields.get(tile) ?? 0
                if (truth.version < change.version) {
                    hold.look = {...hold.look, owner, shields}
                    continue
                }
                const changed = hold.owner === undefined
                    ? owner !== hold.look.owner || shields !== hold.shields
                    : owner !== hold.owner || (owner !== 0 && shields !== hold.shields)
                if (changed) change.tiles.delete(tile)
            }
        }
    }

    // Every tile let go, with no animation left to wait for: the truth read next is the map as it is.
    clear(): void {
        this.changes = []
    }

    looks(): ReadonlyMap<number, TileLook> {
        if (this.changes.length === 0) return NO_LOOKS
        const looks = new Map<number, TileLook>()
        for (const change of this.changes) {
            for (const [tile, {look}] of change.tiles) looks.set(tile, look)
        }
        return looks
    }

    // The tiles whose time came by seconds are let go: undefined when none was, else the ones among them that a
    // shield kept.
    land(seconds: number): number[] | undefined {
        if (this.changes.length === 0) return undefined
        const struck: number[] = []
        let landed = false
        for (const change of this.changes) {
            for (const [tile, hold] of change.tiles) {
                if (hold.at > seconds) continue
                landed = true
                change.tiles.delete(tile)
                if (hold.owner === undefined) struck.push(tile)
            }
        }
        if (this.changes.some(change => change.tiles.size === 0)) {
            this.changes = this.changes.filter(change => change.tiles.size > 0)
        }
        return landed ? struck : undefined
    }
}

// A normal update can display the server's immutable layers directly. While an effect holds tiles,
// only the display gets copies. Claims take precedence over a blast on the same tile.
export function visibleTiles(
    truth: Truth,
    infected: ReadonlySet<number>,
    blasts: ReadonlyMap<number, TileLook>,
    claims: ReadonlyMap<number, TileLook>,
) {
    if (!blasts.size && !claims.size) return {owners: truth.owners, shields: truth.shields, infected}

    const owners = truth.owners.slice()
    const shields = new Map(truth.shields)
    const marked = new Set(infected)
    for (const held of [blasts, claims]) {
        for (const [tile, look] of held) {
            if (tile >= 1 && tile <= owners.length) owners[tile - 1] = look.owner
            if (look.shields > 0) shields.set(tile, look.shields)
            else shields.delete(tile)
            if (look.infected) marked.add(tile)
            else marked.delete(tile)
        }
    }
    return {owners, shields, infected: marked}
}
