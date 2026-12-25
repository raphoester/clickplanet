import type {MapVersion, Ownerships, VoidCell, VoidLink, VoidPatch, VoidTarget} from "../backends/backend.ts"
import type {MapClock} from "./mapClock.ts"
import type {Peeked, Point} from "./tilePeek.ts"

type Head = Omit<VoidPatch, "cells" | "freed" | "routes">
export type AdvanceBlock = "paused" | "wait" | "limit" | "covered" | "detached"
export type VoidStatus = Pick<Head, "area" | "hearts" | "remainingBeats" | "paused" | "support"> & {
    hits?: number
    energyCapacity?: number
    level?: number
    levelProgress?: number
    nextLevelTiles?: number
    nextLevelBeats?: number
    levelHeld?: boolean
    supplied?: number
    aid?: {from: number, remote: boolean, point?: Point}
    seedMinimum?: number
    colonyTiles?: number
    movingHearts?: number
    journeyBeats?: number
    landed?: boolean
    seedWait?: number
    seedHeld?: boolean
    seedBlock?: VoidCell["seedBlock"]
    otherSeeding?: boolean
    arrivalBeats?: number
    sealedHeart?: boolean
    contracting?: boolean
    migrating?: boolean
    budding?: boolean
    seeding?: boolean
    pressedHeart?: Peeked
}

// Use the last paid transfer only. A pledge, a neighbour or an unloaded
// donor is not evidence of a current connection between two live hearts.
export function incomingAid(cells: ReadonlyMap<number, VoidCell>, tile: number): VoidStatus["aid"] {
    const heart = cells.get(tile)
    if (heart?.core !== tile || !heart.aidFrom || heart.aidFrom === tile) return
    const donor = cells.get(heart.aidFrom)
    if (donor?.core !== heart.aidFrom || !donor.hp) return
    return {from: donor.tileId, remote: !!heart.remoteAid}
}

// Pulse updates can change the plan or move a boundary without changing
// total area or energy. A closed tooltip only needs the global counters.
export function sameVoidStatus(a?: VoidStatus, b?: VoidStatus) {
    if (a === b) return true
    if (!a || !b || a.area !== b.area || a.hearts !== b.hearts || a.paused !== b.paused ||
        a.remainingBeats !== b.remainingBeats || a.pressedHeart !== b.pressedHeart ||
        a.support?.cost !== b.support?.cost || a.support?.left !== b.support?.left ||
        a.support?.opening.epoch !== b.support?.opening.epoch || a.support?.opening.seq !== b.support?.opening.seq) return false
    return !a.pressedHeart || (a.hits === b.hits && a.energyCapacity === b.energyCapacity &&
        a.level === b.level && a.levelProgress === b.levelProgress && a.nextLevelTiles === b.nextLevelTiles &&
        a.nextLevelBeats === b.nextLevelBeats && a.levelHeld === b.levelHeld &&
        a.aid?.from === b.aid?.from && a.aid?.remote === b.aid?.remote &&
        a.seedMinimum === b.seedMinimum && a.seedWait === b.seedWait && a.seedHeld === b.seedHeld &&
        a.colonyTiles === b.colonyTiles && a.movingHearts === b.movingHearts &&
        a.journeyBeats === b.journeyBeats && a.landed === b.landed &&
        a.seedBlock === b.seedBlock && a.otherSeeding === b.otherSeeding && a.arrivalBeats === b.arrivalBeats &&
        a.supplied === b.supplied && a.sealedHeart === b.sealedHeart && a.contracting === b.contracting &&
        a.migrating === b.migrating && a.budding === b.budding &&
        a.seeding === b.seeding)
}

type Section = Pick<Ownerships, "version" | "range" | "worldVoid">

// A wave fits within 18 land steps from the origin. Frame the whole
// footprint from the first beat so the growth stays visible on a phone.
// An orthographic globe projects a radian to half the height times zoom.
export function eruptionZoom(width: number, height: number, spacing: number): number {
    return Math.min(0.9 * width / height, 0.62) / (18 * spacing)
}

// The owner and the tissue above it have independent versions. In particular
// a streamed hit must not stop a slower map read from filling in the owner.
// Only touched cells need a version outside a completed range read.
export class WorldVoid {
    private readonly tissue = new Map<number, VoidCell>()
    private readonly hits = new Map<number, number>()
    private readonly reads = new Map<number, number>()
    private links: readonly VoidLink[] = []
    private linksAt = -1
    private latest = -1
    private state?: Head
    private nextFront = 0
    private flightsShown = 0

    constructor(private readonly clock: MapClock, private readonly batchSize: number) {}

    get head(): Head | undefined { return this.state }
    get cells(): ReadonlyMap<number, VoidCell> { return this.tissue }
    get routes(): readonly VoidLink[] { return this.links }

    target(tile: number): VoidTarget | undefined {
        const c = this.tissue.get(tile)
        if (!this.state || this.state.paused || this.state.remainingBeats || !c?.open) return
        return {opening: this.state.opening, born: c.born}
    }

    advanceBlock(tile: number, side: MapVersion, neighbours: Iterable<number>): AdvanceBlock | undefined {
        const head = this.state
        if (head?.paused) return "paused"
        if (!head?.support || head.remainingBeats || !head.hearts ||
            side.epoch !== head.opening.epoch || side.seq !== head.opening.seq) return "wait"
        if (this.tissue.has(tile)) return "covered"
        for (const id of neighbours) if (this.tissue.has(id)) return head.support.left ? undefined : "limit"
        return "detached"
    }

    // The origin may have been liberated long ago. Find a live front on
    // demand, including an isolated heart, without tracking a moving pin.
    focus(): number | undefined {
        if (!this.state) return
        if (!this.state.remainingBeats && !this.state.paused) {
            for (const cell of this.tissue.values()) if (cell.open) return cell.tileId
        }
        if (this.tissue.has(this.state.origin)) return this.state.origin
        return this.tissue.keys().next().value ?? this.state.origin
    }

    // The existing leaderboard button first frames the flight, then cycles
    // between real targets. A dead colony leaves no stale camera destination.
    visit(positions: Float32Array): {tile: number, across?: number} | undefined {
        const head = this.state
        if (!head) return
        const {origin, spore, remainingBeats, paused, migration, colonies} = head
        if (migration) return {tile: migration.fromTile, across: migration.toTile}
        const sites = colonies?.length ? colonies : spore ? [origin, spore, ...(head.extraSpores ?? [])] : []
        if (sites.length) {
            this.nextFront %= sites.length
            if (remainingBeats && spore && (head.sporeInBeats || (!this.flightsShown && this.tissue.has(spore)))) {
                return {tile: origin, across: sites[1 + this.flightsShown++ % (sites.length - 1)]}
            }
            // Group visible targets by the nearest living site on the sphere.
            // Keep the first available target in visit order, skipping dead sites.
            let best = sites.length, tile = 0
            for (const cell of this.tissue.values()) {
                if (!paused && !remainingBeats && !cell.open) continue
                const i = (cell.tileId - 1) * 3
                let nearest = 0, high = -Infinity
                for (let j = 0; j < sites.length; j++) {
                    const k = (sites[j] - 1) * 3
                    const dot = positions[i]*positions[k] + positions[i+1]*positions[k+1] + positions[i+2]*positions[k+2]
                    if (dot > high) {
                        nearest = j
                        high = dot
                    }
                }
                const rank = (nearest + sites.length - this.nextFront) % sites.length
                if (rank >= best) continue
                best = rank
                tile = cell.tileId
                if (!rank) break
            }
            if (tile) {
                this.nextFront = (this.nextFront + best + 1) % sites.length
                return {tile}
            }
        }
        const tile = this.focus()
        return tile === undefined ? undefined : {tile}
    }

    status(tile?: number): VoidStatus | undefined {
        if (!this.state) return
        const {area, hearts, remainingBeats, paused, migration} = this.state
        const cell = tile === undefined ? undefined : this.tissue.get(tile)
        const heart = !!cell && cell.core === tile
        // A transfer can start at any adult. Only that marker borrows
        // the journey timer, including the confirmation after flight.
        const shared = this.state.seedWindow
        const group = heart && !!shared?.movingHearts && (migration?.fromTile === tile || shared.landedFrom === tile)
        const seed = heart && (cell.level === 5 || group) ? shared : undefined
        const flight = heart && (seed || migration?.fromTile === tile) ? migration : undefined
        return {
            area, hearts, remainingBeats, paused, support: this.state.support,
            sealedHeart: heart && !cell.open,
            contracting: heart && cell.contracting,
            budding: heart && cell.budding,
            seeding: heart && cell.seeding,
            aid: heart && !paused && !remainingBeats ? incomingAid(this.tissue, tile) : undefined,
            migrating: !!flight && flight.fromTile === tile && flight.remainingBeats <= flight.flightBeats,
            arrivalBeats: flight?.remainingBeats,
            seedMinimum: group ? undefined : seed?.minimumTiles,
            colonyTiles: !seed?.movingHearts || group ? seed?.colonyTiles : undefined,
            movingHearts: group ? seed?.movingHearts : undefined,
            journeyBeats: seed?.journeyBeats,
            landed: !!seed?.landedFrom && seed.landedFrom === tile,
            seedWait: seed?.waitBeats,
            seedHeld: flight?.held ?? seed?.suspended,
            seedBlock: heart ? cell.seedBlock : undefined,
            otherSeeding: flight ? flight.fromTile !== tile : !!seed?.chargingTile && seed.chargingTile !== tile,
            hits: cell && (heart || cell.open) ? cell.hp : undefined,
            energyCapacity: heart ? cell.energyCapacity : undefined,
            level: heart ? cell.level : undefined,
            levelProgress: heart ? cell.levelProgress : undefined,
            nextLevelTiles: heart ? cell.nextLevelTiles : undefined,
            nextLevelBeats: heart ? cell.nextLevelBeats : undefined,
            levelHeld: heart && cell.levelHeld,
        }
    }

    // A lobe carries its heart's ID too. Only the centre can open a tip.
    inspect(press?: Peeked): VoidStatus | undefined {
        if (!press || this.tissue.get(press.spot)?.core !== press.spot) return this.status()
        const status = this.status(press.spot)
        return status && {...status, pressedHeart: press}
    }

    reset() {
        this.tissue.clear()
        this.hits.clear()
        this.reads.clear()
        this.linksAt = this.latest = -1
        this.links = []
        this.nextFront = this.flightsShown = 0
        this.state = undefined
    }

    private headOf({epoch, seq}: MapVersion, patch?: VoidPatch) {
        if (!this.clock.counts({epoch, seq})) return false
        if (!patch?.area) {
            if (seq < this.latest) return false
            const changed = this.state !== undefined
            if (changed) this.reset()
            this.latest = seq
            return changed
        }
        if (patch.opening.epoch !== epoch) return false
        if (this.state?.opening.seq !== patch.opening.seq) {
            if (seq < this.latest) return false
            this.reset()
        }
        if (seq >= this.latest) {
            this.latest = seq
            const {version, opening, area, hearts, origin, remainingBeats, paused} = patch
            const {spore, extraSpores, sporeInBeats, counterattackBeats} = patch
            const {migration, colonies, support, seedWindow} = patch
            const destination = this.state?.migration?.toTile
            if (destination && !migration && colonies?.includes(destination)) this.nextFront = colonies.indexOf(destination)
            this.state = {version, opening, area, hearts, origin, remainingBeats, paused, spore, extraSpores,
                sporeInBeats, counterattackBeats, migration, colonies, support, seedWindow}
        }
        // Only the first range includes the route list. The others can arrive later
        // or earlier, and a strike without route changes leaves the list alone.
        if (patch.routes !== undefined && seq >= this.linksAt) {
            this.linksAt = seq
            this.links = patch.routes
        }
        return true
    }

    read({range: {start, end}, version, worldVoid}: Section): boolean {
        if (!this.headOf(version, worldVoid)) return false
        if (!worldVoid?.area) return true
        const batch = this.batch(start)
        if ((this.reads.get(batch) ?? -1) >= version.seq) return false
        this.reads.set(batch, version.seq)
        // Missing cells in a fresh range are liberations, except for strikes
        // and new growth that already arrived after this particular read.
        if (this.tissue.size || this.hits.size) {
            for (let tile = start; tile <= end; tile++) {
                if ((this.hits.get(tile) ?? -1) > version.seq) continue
                this.tissue.delete(tile)
                this.hits.delete(tile)
            }
        }
        for (const cell of worldVoid.cells) {
            if (!this.hits.has(cell.tileId)) this.tissue.set(cell.tileId, cell)
        }
        return true
    }

    // A reply can beat the public stream. Its cells use the same per-tile
    // clock but it can never open, switch or end an invasion.
    acceptAdvance(change: VoidPatch): boolean {
        const opening = this.state?.opening
        return !!opening && change.area > 0 && opening.epoch === change.opening.epoch &&
            opening.seq === change.opening.seq && this.apply(change)
    }

    apply(change: VoidPatch): boolean {
        if (!this.headOf(change.version, change)) return false
        if (change.area === 0) return true
        const {seq} = change.version
        const newer = (tile: number) => {
            if ((this.reads.get(this.batch(tile)) ?? -1) >= seq || (this.hits.get(tile) ?? -1) >= seq) return false
            this.hits.set(tile, seq)
            return true
        }
        for (const tile of change.freed) if (newer(tile)) this.tissue.delete(tile)
        for (const cell of change.cells) if (newer(cell.tileId)) this.tissue.set(cell.tileId, cell)
        return true
    }

    private batch(tile: number) { return Math.floor((tile - 1) / this.batchSize) }
}
