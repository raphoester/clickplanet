// What a tile shows: its owner (0 neutral, else the nation's index plus one), its shields, and a virus on it.
export type TileLook = {owner: number, shields: number, infected: boolean}

// The map as the stream told it at one version.
export type Truth = {owners: Uint8Array, shields: ReadonlyMap<number, number>, version: number}

// A bomb's change at its version: the tiles it blanked, and the shielded ones it struck with the shields each kept.
export type BombClear = {version: number, cleared: readonly number[], struck: readonly {tile: number, shields: number}[]}

// A struck tile keeps its owner and the shields it was left; a cleared one has neither.
type Hold = {look: TileLook, left?: number}

type Clear = {at: number, version: number, tiles: Map<number, Hold>}

// ClickPlanet's clear that waits for the explosion: a tile shows what it showed until then, or until a later change.
export class HeldClears {
    private clears: Clear[] = []

    hold(at: number, bomb: BombClear, shown: (tile: number) => TileLook): void {
        const tiles = new Map<number, Hold>()
        for (const tile of bomb.cleared) tiles.set(tile, {look: shown(tile)})
        for (const {tile, shields} of bomb.struck) tiles.set(tile, {look: shown(tile), left: shields})
        this.clears.push({at, version: bomb.version, tiles})
    }

    // An older truth is what a tile shows till the bomb lands; a newer one unlike the bomb's result won the tile.
    see(truth: Truth): void {
        for (const clear of this.clears) {
            for (const [tile, hold] of clear.tiles) {
                const owner = truth.owners[tile - 1] ?? 0
                const shields = truth.shields.get(tile) ?? 0
                if (truth.version < clear.version) {
                    hold.look = {...hold.look, owner, shields}
                    continue
                }
                const changed = hold.left === undefined ? owner !== 0 : owner !== hold.look.owner || shields !== hold.left
                if (changed) clear.tiles.delete(tile)
            }
        }
    }

    looks(): Map<number, TileLook> {
        const looks = new Map<number, TileLook>()
        for (const clear of this.clears) {
            for (const [tile, {look}] of clear.tiles) looks.set(tile, look)
        }
        return looks
    }

    // The clears whose explosion landed by seconds let their tiles go: undefined when none did, else the struck tiles.
    land(seconds: number): number[] | undefined {
        const due = this.clears.filter((clear) => clear.at <= seconds)
        if (due.length === 0) return undefined
        this.clears = this.clears.filter((clear) => clear.at > seconds)
        return due.flatMap((clear) => [...clear.tiles].filter(([, {left}]) => left !== undefined).map(([tile]) => tile))
    }
}
