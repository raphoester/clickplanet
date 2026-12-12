import type {Match, Take} from "./match.ts"

// All tile changes in one event share a version. The globe can skip an unchanged layer by identity,
// so copy it only on the first write. A tile taken and then cut in the same event moves twice.
export class BoardChange {
    private owners?: Uint8Array
    private shields?: Map<number, number>
    private infected?: Set<number>
    private moved?: Map<number, number>

    constructor(private readonly before: Match) {}

    take({tile, owner, shields}: Take) {
        if (tile < 1 || tile > this.before.owners.length) return
        if (this.move(tile, owner)) this.infect(tile, false)
        this.shield(tile, shields)
    }

    // Cleared or transferred land loses shields and infections even if its owner stays the same.
    reset(tiles: readonly number[], owner = 0) {
        for (const tile of tiles) {
            this.move(tile, owner)
            this.shield(tile, 0)
            this.infect(tile, false)
        }
    }

    private move(tile: number, owner: number): boolean {
        const previous = (this.owners ?? this.before.owners)[tile - 1]
        if (previous === undefined || previous === owner) return false
        this.owners ??= this.before.owners.slice()
        this.owners[tile - 1] = owner
        this.moved ??= new Map()
        this.moved.set(previous, (this.moved.get(previous) ?? 0) - 1)
        this.moved.set(owner, (this.moved.get(owner) ?? 0) + 1)
        return true
    }

    shield(tile: number, count: number) {
        if (((this.shields ?? this.before.shields).get(tile) ?? 0) === count) return
        this.shields ??= new Map(this.before.shields)
        if (count > 0) this.shields.set(tile, count)
        else this.shields.delete(tile)
    }

    infect(tile: number, on: boolean) {
        if ((this.infected ?? this.before.infected).has(tile) === on) return
        this.infected ??= new Set(this.before.infected)
        if (on) this.infected.add(tile)
        else this.infected.delete(tile)
    }

    finish(version: number, {seats, knockedOut}: {seats?: Match["seats"], knockedOut?: number} = {}): Match {
        const {before, moved} = this
        const nations = !moved && knockedOut === undefined ? before.nations : before.nations.map(nation => {
            const change = moved?.get(nation.index + 1) ?? 0
            if (change === 0 && nation.index !== knockedOut) return nation
            const tiles = nation.tiles + change
            const out = nation.out || nation.index === knockedOut || (before.phase === "playing" && tiles === 0)
            return {...nation, tiles, out}
        })
        return {
            ...before, version, nations,
            seats: seats ?? before.seats,
            owners: this.owners ?? before.owners,
            shields: this.shields ?? before.shields,
            infected: this.infected ?? before.infected,
        }
    }
}
