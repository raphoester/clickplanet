import type {
    MapVersion, MineLaid, Minefield, MinesExploded, Ownerships, TileRange, TrapLaid, Trapline, Update, VirusSpread,
} from "../backends/backend.ts"
import {MapClock} from "./mapClock.ts"
import {TileOwnership} from "@clickplanet/globe/domain/tileOwnership.ts"
import type {OwnerChange} from "@clickplanet/globe/domain/tileChanges.ts"
import {TileShields} from "./shields.ts"
import type {ShieldChange} from "@clickplanet/globe/domain/tileChanges.ts"
import {InfectionChange, TileInfections} from "./infections.ts"
import {FlagMarks, MarkChange} from "./flagMarks.ts"

export type TileChanges = {
    owners: OwnerChange[]
    shields: ShieldChange[]
    infections: InfectionChange[]
    mines: MarkChange[]
    traps: MarkChange[]
}

export function noTileChanges(): TileChanges {
    return {owners: [], shields: [], infections: [], mines: [], traps: []}
}

type Fortifying = {
    tiles: ArrayLike<number>
    flag: string
    seq: number
    most: number
}

const UNKNOWN = -1

// The server's end is inclusive, and a read past either end of the map is what the antibot calls a bot's walk.
export function tileRanges(size: number, batchSize: number): TileRange[] {
    const ranges: TileRange[] = []
    for (let start = 1; start <= size; start += batchSize) {
        ranges.push({start, end: Math.min(start + batchSize - 1, size)})
    }
    return ranges
}

// Every tile's flag, shields and virus, and the page's flag's mines and traps. Whatever brings a tile's value, a read or
// the stream, it is taken only when its version is newer than the tile's.
export class MapTiles {
    readonly ownership: TileOwnership
    readonly shields: TileShields
    readonly infections: TileInfections
    readonly mines: FlagMarks
    readonly traps: FlagMarks
    readonly ranges: readonly TileRange[]
    private readonly seen: Float64Array
    private readonly reads: (MapVersion | undefined)[]
    // The last version the stream told: it told every change up to it.
    private told: MapVersion | undefined
    // A fortify adds a shield: it waits for the read of a tile whose value may be older than the stream.
    private waiting: Fortifying[] = []
    // The flags knocked out, in the epoch they were heard in: they only grow until a new epoch.
    private out = new Set<string>()
    private outEpoch: number | undefined
    // The seats of the epoch's map, a new map whenever one is added, so a reader sees the change by identity.
    private seated: ReadonlyMap<number, string> = new Map()
    private seatsEpoch: number | undefined
    // The mines' and the traps' seqs are of this epoch's map.
    private marksEpoch: number | undefined
    // A defence may spring before the player's mine/trap lists arrive,
    // with no owner update to date the tile. Keep that clock separate.
    private readonly disarmed = new Map<number, number>()

    constructor(size: number, private readonly batchSize: number, private readonly clock: MapClock) {
        this.ownership = new TileOwnership(size)
        this.shields = new TileShields(size)
        this.infections = new TileInfections(size)
        this.mines = new FlagMarks(size)
        this.traps = new FlagMarks(size)
        this.ranges = tileRanges(size, batchSize)
        this.seen = new Float64Array(size + 1).fill(UNKNOWN)
        this.reads = new Array(this.ranges.length)
    }

    // A new start forgets every version: the tiles keep their flags until they are read again.
    public opened(version: MapVersion): {restarted: boolean} {
        const told = this.told
        if (told && told.epoch === version.epoch) {
            this.reads.forEach((read, index) => {
                if (read && this.current(index) && read.seq < told.seq) this.reads[index] = told
            })
        }
        const restarted = this.clock.opened(version)
        if (restarted) this.seen.fill(UNKNOWN)
        this.told = version
        this.settle()
        return {restarted}
    }

    // A range current when the stream opened stays current up to what the stream told since, as long as it stays open.
    public heard(version: MapVersion): void {
        if (!this.clock.counts(version)) return
        if (!this.told || this.told.epoch !== version.epoch || this.told.seq < version.seq) this.told = version
    }

    public known(tile: number): boolean {
        return this.seen[tile] > UNKNOWN
    }

    // What is older than the stream's opening, or of another start, or never read.
    public stale(ranges: readonly TileRange[]): TileRange[] {
        return ranges.filter(({start}) => !this.currentAt(start))
    }

    public currentAt(tile: number): boolean {
        const index = this.rangeOf(tile)
        return index !== undefined && this.current(index)
    }

    // The share of the ranges read at least once.
    public readShare(): number {
        return this.reads.filter((read) => read !== undefined).length / this.ranges.length
    }

    // Each range read at the stream's opening or after.
    public settled(): boolean {
        return this.ranges.every((_, index) => this.current(index))
    }

    public get knockedOut(): ReadonlySet<string> {
        return this.out
    }

    public get seats(): ReadonlyMap<number, string> {
        return this.seated
    }

    // Whether the range is current: else read it again.
    public read({range, version, bindings, shields, knockedOut, infected, seats}: Ownerships, changes: TileChanges): boolean {
        if (!this.clock.counts(version)) return false
        const index = this.rangeOf(range.start)
        if (index === undefined) return false
        this.knockOut(knockedOut, version)
        this.seat(seats, version)

        for (let tile = range.start; tile <= range.end; tile++) {
            if (!this.take(tile, version.seq)) continue
            const owner = bindings.get(tile)
            if (this.ownership.ownerOf(tile) !== owner) this.takeOffMarks(tile, version.seq, changes)
            this.ownership.take(tile, owner, changes.owners)
            this.shields.set(tile, shields.get(tile) ?? 0, changes.shields)
            this.infections.set(tile, infected.get(tile), changes.infections)
        }

        const was = this.reads[index]
        if (!was || was.epoch !== version.epoch || was.seq < version.seq) this.reads[index] = version

        const current = this.current(index)
        if (current) {
            for (const fortifying of this.waiting) {
                if (fortifying.seq > version.seq) this.raise(fortifying, changes.shields, range)
            }
            this.settle()
        }
        return current
    }

    public applyUpdates(updates: readonly Update[], changes: TileChanges): void {
        for (const {tile, previousCountry, newCountry, shields, version} of updates) {
            this.heard(version)
            if (!this.clock.counts(version) || !this.take(tile, version.seq)) continue
            this.ownership.set(tile, newCountry, changes.owners)
            this.shields.set(tile, shields, changes.shields)
            if (newCountry !== previousCountry) {
                this.infections.set(tile, undefined, changes.infections)
                this.takeOffMarks(tile, version.seq, changes)
            }
        }
    }

    public applyBlast(cleared: readonly number[], struck: readonly {tile: number, shields: number}[], version: MapVersion, changes: TileChanges): void {
        if (!this.clock.counts(version)) return
        for (const tile of cleared) {
            this.takeOffMarks(tile, version.seq, changes)
            if (!this.take(tile, version.seq)) continue
            this.ownership.set(tile, undefined, changes.owners)
            this.shields.set(tile, 0, changes.shields)
            this.infections.set(tile, undefined, changes.infections)
        }
        // A bomb takes off the mine and the trap of a tile it struck too.
        for (const {tile, shields} of struck) {
            this.takeOffMarks(tile, version.seq, changes)
            if (this.take(tile, version.seq)) this.shields.set(tile, shields, changes.shields)
        }
    }

    public applyEnclosure(flag: string, taken: readonly number[], struck: readonly {tile: number, shields: number}[], version: MapVersion, changes: TileChanges): void {
        this.applyTakes(flag, undefined, taken, struck, version, changes)
    }

    // A virus's use or tick: each tile it took is its flag's and infected. One that ended cures every tile it infects.
    public applyInfection(
        {virus, countryId, taken, struck, ended, version}: VirusSpread, changes: TileChanges,
    ): void {
        this.heard(version)
        this.applyTakes(countryId, virus, taken, struck, version, changes)
        if (!ended || !this.clock.counts(version)) return
        for (const tile of this.infections.tilesOf(virus)) {
            if (this.seen[tile] > version.seq) continue
            this.seen[tile] = version.seq
            this.infections.set(tile, undefined, changes.infections)
        }
    }

    private applyTakes(
        flag: string, virus: string | undefined, taken: readonly number[], struck: readonly {tile: number, shields: number}[],
        version: MapVersion, changes: TileChanges,
    ): void {
        if (!this.clock.counts(version)) return
        for (const tile of taken) {
            this.takeOffMarks(tile, version.seq, changes)
            if (!this.take(tile, version.seq)) continue
            this.ownership.set(tile, flag, changes.owners)
            this.shields.set(tile, 0, changes.shields)
            this.infections.set(tile, virus, changes.infections)
        }
        for (const {tile, shields} of struck) {
            if (this.take(tile, version.seq)) this.shields.set(tile, shields, changes.shields)
        }
    }

    public applyKnockOut(flag: string, cleared: readonly number[], version: MapVersion, changes: TileChanges): void {
        this.heard(version)
        if (!this.clock.counts(version)) return
        this.knockOut([flag], version)
        this.blank(cleared, version, changes)
    }

    // The land a take cut from its flag's capital: each tile blank, with no shield.
    public applyCutOff(cleared: readonly number[], version: MapVersion, changes: TileChanges): void {
        this.heard(version)
        if (!this.clock.counts(version)) return
        this.blank(cleared, version, changes)
    }

    private blank(cleared: readonly number[], {seq}: MapVersion, changes: TileChanges) {
        for (const tile of cleared) {
            this.takeOffMarks(tile, seq, changes)
            if (!this.take(tile, seq)) continue
            this.ownership.set(tile, undefined, changes.owners)
            this.shields.set(tile, 0, changes.shields)
            this.infections.set(tile, undefined, changes.infections)
        }
    }

    // The flag's mines as the server read them: they replace the ones known before, but a tile changed since keeps none.
    public readMines({tiles, version}: Minefield, changes: TileChanges): void {
        if (!this.clock.counts(version)) return
        this.marksIn(version, changes)
        const read = new Set(tiles)
        for (const tile of this.mines.tiles()) {
            if (!read.has(tile)) this.mines.takeOff(tile, version.seq + 1, changes.mines)
        }
        for (const tile of tiles) {
            if (this.canArm(tile, version.seq)) this.mines.lay(tile, version.seq, changes.mines)
        }
    }

    public applyMineLaid({tile, version}: MineLaid, changes: TileChanges): void {
        if (!this.clock.counts(version)) return
        this.marksIn(version, changes)
        if (this.canArm(tile, version.seq)) this.mines.lay(tile, version.seq, changes.mines)
    }

    // Every blast in order: a tile two blasts reached is as the last one left it. Each mine is gone.
    public applyExplosion({blasts, version}: MinesExploded, changes: TileChanges): void {
        this.heard(version)
        if (!this.clock.counts(version)) return
        const left = new Map<number, {flag?: string, shields: number}>()
        for (const {tile, countryId, taken, struck} of blasts) {
            this.takeOffMarks(tile, version.seq, changes)
            for (const each of taken) left.set(each, {flag: countryId, shields: 0})
            for (const {tile: each, shields} of struck) left.set(each, {flag: left.get(each)?.flag, shields})
        }
        for (const [tile, {flag, shields}] of left) {
            if (flag !== undefined) this.takeOffMarks(tile, version.seq, changes)
            if (!this.take(tile, version.seq)) continue
            if (flag !== undefined) {
                this.ownership.set(tile, flag, changes.owners)
                this.infections.set(tile, undefined, changes.infections)
            }
            this.shields.set(tile, shields, changes.shields)
        }
    }

    // The flag's traps as the server read them, as its mines are.
    public readTraps({tiles, version}: Trapline, changes: TileChanges): void {
        if (!this.clock.counts(version)) return
        this.marksIn(version, changes)
        const read = new Set(tiles)
        for (const tile of this.traps.tiles()) {
            if (!read.has(tile)) this.traps.takeOff(tile, version.seq + 1, changes.traps)
        }
        for (const tile of tiles) {
            if (this.canArm(tile, version.seq)) this.traps.lay(tile, version.seq, changes.traps)
        }
    }

    public applyTrapLaid({tile, version}: TrapLaid, changes: TileChanges): void {
        if (!this.clock.counts(version)) return
        this.marksIn(version, changes)
        if (this.canArm(tile, version.seq)) this.traps.lay(tile, version.seq, changes.traps)
    }

    // The Void can trigger a defence without ever taking the tile.
    public disarm(tiles: readonly number[], version: MapVersion, changes: TileChanges) {
        if (!this.clock.counts(version)) return
        this.marksIn(version, changes)
        for (const tile of tiles) {
            if (!this.canArm(tile, version.seq)) continue
            this.disarmed.set(tile, version.seq)
            this.takeOffMarks(tile, version.seq, changes)
        }
    }

    private canArm(tile: number, seq: number): boolean {
        return tile >= 1 && tile < this.seen.length && this.seen[tile] <= seq && (this.disarmed.get(tile) ?? UNKNOWN) < seq
    }

    // A mine or a trap on a tile that changed at seq is gone: a change of owner takes either off, as on the server.
    private takeOffMarks(tile: number, seq: number, changes: TileChanges) {
        this.mines.takeOff(tile, seq, changes.mines)
        this.traps.takeOff(tile, seq, changes.traps)
    }

    // The page plays for another flag, or none: the mines and traps known are another flag's.
    public forgetMarks(changes: TileChanges): void {
        this.mines.forget(changes.mines)
        this.traps.forget(changes.traps)
    }

    // A map of another epoch numbers its versions again: the mines and traps known before it are forgotten.
    private marksIn({epoch}: MapVersion, changes: TileChanges) {
        if (this.marksEpoch === epoch) return
        this.marksEpoch = epoch
        this.disarmed.clear()
        this.forgetMarks(changes)
    }

    // The server raised every tile of the landmass below the most: its flag held them all.
    public applyFortification(tiles: ArrayLike<number>, flag: string, most: number, version: MapVersion): ShieldChange[] {
        const changes: ShieldChange[] = []
        this.heard(version)
        if (!this.clock.counts(version)) return changes

        const fortifying = {tiles, flag, seq: version.seq, most}
        this.raise(fortifying, changes)
        if (!this.settled()) this.waiting.push(fortifying)
        return changes
    }

    private raise({tiles, flag, seq, most}: Fortifying, changes: ShieldChange[], within?: TileRange) {
        for (let i = 0; i < tiles.length; i++) {
            const tile = tiles[i]
            if (within && (tile < within.start || tile > within.end)) continue
            if (this.seen[tile] >= seq || !this.trusted(tile)) continue
            this.seen[tile] = seq
            const shields = this.shields.shieldsOf(tile)
            if (this.ownership.ownerOf(tile) === flag && shields < most) this.shields.set(tile, shields + 1, changes)
        }
    }

    private seat(seats: ReadonlyMap<number, string>, {epoch}: MapVersion) {
        const fresh = this.seatsEpoch !== epoch
        if (!fresh && [...seats].every(([tile, flag]) => this.seated.get(tile) === flag)) return
        this.seated = new Map([...(fresh ? [] : this.seated), ...seats])
        this.seatsEpoch = epoch
    }

    private knockOut(flags: readonly string[], {epoch}: MapVersion) {
        if (this.outEpoch !== epoch) {
            this.out = new Set()
            this.outEpoch = epoch
        }
        for (const flag of flags) this.out.add(flag)
    }

    private take(tile: number, seq: number): boolean {
        if (!(tile >= 1 && tile < this.seen.length) || this.seen[tile] >= seq) return false
        this.seen[tile] = seq
        if ((this.disarmed.get(tile) ?? Infinity) < seq) this.disarmed.delete(tile)
        return true
    }

    private trusted(tile: number): boolean {
        const index = this.rangeOf(tile)
        return this.known(tile) && index !== undefined && this.current(index)
    }

    private current(index: number): boolean {
        const read = this.reads[index]
        return read !== undefined && this.clock.current(read)
    }

    private settle() {
        if (this.waiting.length > 0 && this.settled()) this.waiting = []
    }

    private rangeOf(tile: number): number | undefined {
        const index = Math.floor((tile - 1) / this.batchSize)
        return index >= 0 && index < this.ranges.length ? index : undefined
    }
}
