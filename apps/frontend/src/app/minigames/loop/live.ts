import type {LoopCommand, LoopEvent, LoopMatch, LoopTick} from "../../../backends/minigames.ts"
import type {Province} from "./province.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {netStats} from "../netStats.ts"
import {type BattleEvent, DANGER_SECONDS, fillTimes, flood, lossTimes, type Player, type Round, wrap} from "./sim.ts"
import {move, TICK, Track} from "./motion.ts"

export {TICK}
const CORRECTION_TILES = 0.3
const SNAP_AFTER = 0.5
const JITTER_SAMPLES = 60
const DELAY_LEAST = 0.05
const DELAY_MOST = 0.3
const PATH_GAP = 0.25
const LEAD_MARGIN = 2 * TICK
const LEAD_SAMPLES = 3
const LEAD_MOST = 0.5
const SERVER_QUEUE = 60
const STALE = DELAY_MOST + TICK
const REBUILD_MOST = 1

export type Pilot = {
    x: number
    y: number
    heading: number
    want: number
    alive: boolean
    respawnAt: number
    tile: number
    trail: number[]
    kills: number
    deaths: number
    side: number
}

export type World = {owner: Uint8Array, trailOf: Uint8Array, pilots: Pilot[], teams: number[], time: number}

export type Rules = {speed: number, turnPerSpeed: number, respawnSeconds: number, selfGrace: number}

export type Setup = Pick<LoopMatch, "teams" | "pilots" | "homes" | "rules">

type Happened = {captured: number[] | undefined, left: boolean}
type Capture = Extract<LoopEvent, {kind: "capture"}>

export class Mirror {
    private readonly seen: Uint8Array
    private readonly queue: Int32Array
    private readonly centre: {x: number, y: number}

    constructor(readonly province: Province, readonly setup: Setup) {
        this.seen = new Uint8Array(province.count)
        this.queue = new Int32Array(province.count)
        this.centre = centroidOfLargest(province)
    }

    step(world: World, pilot: number, dt: number): Happened {
        const happened: Happened = {captured: undefined, left: false}
        const p = world.pilots[pilot]
        world.time += dt
        if (!p.alive) {
            if (world.time >= p.respawnAt) this.respawn(world, pilot)
            return happened
        }
        move(this.province, this.setup.rules, p, dt, (tile) => this.visit(world, pilot, tile, happened))
        return happened
    }

    private visit(world: World, pilot: number, tile: number, happened: Happened) {
        const p = world.pilots[pilot]
        const team = this.setup.pilots[pilot].team
        const trail = world.trailOf[tile]
        if (trail !== 0) {
            const holder = trail - 1
            if (holder === pilot) {
                if (p.trail.lastIndexOf(tile) < p.trail.length - this.setup.rules.selfGrace) {
                    this.cut(world, pilot)
                    return
                }
            } else if (this.setup.pilots[holder].team !== team) {
                this.cut(world, holder)
            }
        }
        p.tile = tile
        if (world.owner[tile] === team + 1) {
            if (p.trail.length > 0) happened.captured = this.capture(world, pilot)
            return
        }
        if (world.trailOf[tile] !== 0) return
        if (p.trail.length === 0) happened.left = true
        world.trailOf[tile] = pilot + 1
        p.trail.push(tile)
    }

    private capture(world: World, pilot: number): number[] {
        const p = world.pilots[pilot]
        const team = this.setup.pilots[pilot].team
        const {owner, trailOf} = world
        const teamOf = (c: number) => this.setup.pilots[trailOf[c] - 1].team
        flood(this.province, (c) => owner[c] === team + 1 || (trailOf[c] !== 0 && teamOf(c) === team), this.seen, this.queue)
        const taken: number[] = []
        for (let c = 0; c < this.province.count; c++) {
            if (this.seen[c] || owner[c] === team + 1) continue
            if (trailOf[c] !== 0 && trailOf[c] !== pilot + 1 && teamOf(c) === team) continue
            taken.push(c)
        }
        for (const c of p.trail) trailOf[c] = 0
        p.trail = []
        for (const c of taken) owner[c] = team + 1
        const enclosed = new Set(taken)
        world.pilots.forEach((q, k) => {
            if (this.setup.pilots[k].team === team || !q.alive) return
            if (enclosed.has(q.tile) || q.trail.some((c) => enclosed.has(c))) this.cut(world, k)
        })
        return taken
    }

    private cut(world: World, pilot: number) {
        const p = world.pilots[pilot]
        if (!p.alive) return
        for (const c of p.trail) world.trailOf[c] = 0
        p.trail = []
        p.alive = false
        p.respawnAt = world.time + this.setup.rules.respawnSeconds
    }

    private respawn(world: World, pilot: number) {
        const p = world.pilots[pilot]
        const team = this.setup.pilots[pilot].team
        const home = this.setup.homes[team]
        for (let c = 0; c < this.province.count; c++) {
            if (world.trailOf[c] !== 0 || world.owner[c] === team + 1 || this.province.distance(c, home.x, home.y) > home.radius) continue
            world.owner[c] = team + 1
        }
        p.x = this.province.xs[home.tile]
        p.y = this.province.ys[home.tile]
        p.tile = home.tile
        p.heading = Math.atan2(this.centre.y - p.y, this.centre.x - p.x)
        p.want = p.heading
        p.alive = true
    }
}

export function worldOf(province: Province, match: LoopMatch): World {
    const owner = Uint8Array.from(match.owners)
    const trailOf = new Uint8Array(province.count)
    const pilots = match.pilots.map((seat, k): Pilot => {
        const home = match.homes[seat.team]
        const trail = match.trails[k] ?? []
        for (const c of trail) trailOf[c] = k + 1
        return {
            x: province.xs[home.tile], y: province.ys[home.tile], heading: 0, want: 0, alive: true, respawnAt: 0,
            tile: home.tile, trail: [...trail], kills: 0, deaths: 0, side: 0,
        }
    })
    return {owner, trailOf, pilots, teams: match.pilots.map((p) => p.team), time: match.time}
}

export function applyTick(world: World, tick: LoopTick) {
    for (const event of tick.events) applyEvent(world, event)
    tick.pilots.forEach((state, k) => {
        const p = world.pilots[k]
        if (!p) return
        for (const c of state.trail) {
            if (world.trailOf[c] === k + 1) continue
            world.trailOf[c] = k + 1
            p.trail.push(c)
        }
        p.x = state.x
        p.y = state.y
        p.heading = state.heading
        p.want = state.want
        p.alive = state.alive
        p.respawnAt = state.respawnAt
        p.tile = state.tile
        p.kills = state.kills
        p.deaths = state.deaths
        p.side = state.side
    })
    world.time = tick.time
}

function applyEvent(world: World, event: LoopEvent) {
    switch (event.kind) {
        case "capture": {
            const p = world.pilots[event.pilot]
            if (p) {
                for (const c of p.trail) world.trailOf[c] = 0
                p.trail = []
            }
            for (const c of event.tiles) world.owner[c] = event.team + 1
            return
        }
        case "cut": {
            const p = world.pilots[event.pilot]
            if (p) {
                for (const c of p.trail) world.trailOf[c] = 0
                p.trail = []
                p.alive = false
                p.respawnAt = event.respawnAt
            }
            for (const c of event.lost) world.owner[c] = 0
            return
        }
        case "respawn": {
            const p = world.pilots[event.pilot]
            if (!p) return
            for (const c of event.tiles) world.owner[c] = world.teams[event.pilot] + 1
            return
        }
    }
}

export function cloneWorld(world: World): World {
    return {
        owner: world.owner.slice(),
        trailOf: world.trailOf.slice(),
        pilots: world.pilots.map((p) => ({...p, trail: p.trail.slice()})),
        teams: world.teams,
        time: world.time,
    }
}

function centroidOfLargest(province: Province): {x: number, y: number} {
    const label = new Int32Array(province.count).fill(-1)
    let best = -1, bestSize = 0
    const queue: number[] = []
    for (let start = 0; start < province.count; start++) {
        if (label[start] >= 0) continue
        label[start] = start
        queue.length = 0
        queue.push(start)
        for (let head = 0; head < queue.length; head++) {
            const c = queue[head]
            for (let k = province.first[c]; k < province.first[c + 1]; k++) {
                const n = province.neighbours[k]
                if (label[n] >= 0) continue
                label[n] = start
                queue.push(n)
            }
        }
        if (queue.length > bestSize) {
            bestSize = queue.length
            best = start
        }
    }
    let x = 0, y = 0
    for (let c = 0; c < province.count; c++) {
        if (label[c] !== best) continue
        x += province.xs[c]
        y += province.ys[c]
    }
    return {x: x / Math.max(1, bestSize), y: y / Math.max(1, bestSize)}
}

export type LiveStats = {corrections: number, steps: number, commands: number, captures: number, turnsSeen: number, turnsOnNextFrame: number}

export class LiveBattle implements Round {
    readonly players: Player[]
    readonly owner: Uint8Array
    readonly trailOf: Uint8Array
    readonly events: BattleEvent[] = []
    readonly codes: string[]
    readonly order: number[]
    readonly stats: LiveStats = {corrections: 0, steps: 0, commands: 0, captures: 0, turnsSeen: 0, turnsOnNextFrame: 0}
    encounters = 0
    ended: boolean | undefined = false
    won?: boolean
    watchers = 0
    delay = DELAY_LEAST
    followed: number
    private readonly mirror: Mirror
    private readonly server: World
    private predicted: World
    private readonly viewOf: number[]
    private readonly teamView: number[]
    private readonly tracks: Track[]
    private readonly lateness: number[] = []
    private pending: LoopCommand[] = []
    private staleSince = Infinity
    private seq: number
    private ack = 0
    private heard = false
    private accumulator = 0
    private offset = -Infinity
    private drawOffset = -Infinity
    private renderAt = -Infinity
    private targetDelay = DELAY_LEAST
    private predictedCaptures: {time: number, tiles: number[]}[] = []
    private readonly captures: {time: number, event: Capture, before: number[]}[] = []
    private asked = false
    private askedHeading = 0
    private lastWant = NaN
    private roundTrip = Infinity
    private roundTrips = 0
    private leading = false
    private flying = true

    constructor(readonly province: Province, readonly match: LoopMatch, private readonly send: (command: LoopCommand) => void) {
        this.mirror = new Mirror(province, match)
        this.server = worldOf(province, match)
        this.predicted = cloneWorld(this.server)
        this.seq = match.heard
        this.followed = match.watching ? 0 : match.pilot
        const me = this.followed
        this.order = [me, ...match.pilots.map((_, k) => k).filter((k) => k !== me)]
        this.viewOf = new Array(match.pilots.length)
        this.order.forEach((pilot, i) => this.viewOf[pilot] = i + 1)
        this.teamView = new Array(match.teams.length + 1).fill(0)
        for (const pilot of this.order) {
            const team = match.pilots[pilot].team
            if (this.teamView[team + 1] === 0) this.teamView[team + 1] = this.viewOf[pilot]
        }
        this.codes = this.order.map((pilot) => match.teams[match.pilots[pilot].team])
        this.owner = new Uint8Array(province.count)
        this.trailOf = new Uint8Array(province.count)
        this.tracks = match.pilots.map(() => new Track(province, match.rules))
        this.players = this.order.map((pilot, i) => {
            const p = this.server.pilots[pilot]
            const home = match.homes[match.pilots[pilot].team]
            return {
                index: i + 1, code: this.codes[i], human: i === 0, x: p.x, y: p.y, heading: p.heading, want: p.want,
                alive: p.alive, respawnAt: p.respawnAt, tile: p.tile, trail: [], path: [], home: {x: home.x, y: home.y},
                tiles: 0, kills: 0, deaths: 0, brain: null,
            }
        })
        this.show()
    }

    get t(): number {
        return this.predicted.time
    }

    get human(): Player {
        return this.watching ? this.players[this.viewOf[this.followed] - 1] : this.players[0]
    }

    get watching(): boolean {
        return this.match.watching
    }

    get flies(): boolean {
        return !this.watching && this.flying
    }

    land() {
        this.flying = false
        this.pending = []
        this.tracks[this.match.pilot].reset()
        this.predicted = cloneWorld(this.server)
        this.show()
    }

    fly() {
        if (this.watching || this.flying) return
        this.flying = true
        this.tracks[this.match.pilot].reset()
        this.seq = Math.max(this.seq, this.ack + TAKEOVER_SEQ)
        this.accumulator = 0
        this.predicted = cloneWorld(this.server)
        this.show()
    }

    get dangerReach(): number {
        return DANGER_SECONDS * this.match.rules.speed
    }

    get started(): boolean {
        return this.server.time >= 0 || this.leading
    }

    heardBack(seconds: number) {
        this.roundTrip = Math.min(this.roundTrip, seconds, LEAD_MOST)
        this.roundTrips++
    }

    speedOf(): number {
        return this.match.rules.speed
    }

    serverTime(): number {
        return this.server.time
    }

    predictedPilot(): Pilot | undefined {
        return this.watching ? undefined : this.predicted.pilots[this.match.pilot]
    }

    receive(tick: LoopTick, now = performance.now() / 1000) {
        this.watchers = tick.watchers
        if (tick.time <= this.server.time) return
        const oldMe = this.watching ? undefined : {...this.predicted.pilots[this.match.pilot]}
        this.eventsOf(tick)
        applyTick(this.server, tick)
        const late = this.offset - (tick.time - now) > STALE
        this.staleSince = late ? Math.min(this.staleSince, now) : Infinity
        const stale = late && now - this.staleSince < REBUILD_MOST
        this.offset = Math.max(this.offset - 0.002, tick.time - now)
        this.lateness.push(this.offset - (tick.time - now))
        if (this.lateness.length > JITTER_SAMPLES) this.lateness.shift()
        const sorted = this.lateness.slice().sort((a, b) => a - b)
        this.targetDelay = Math.min(DELAY_MOST, Math.max(DELAY_LEAST, sorted[Math.floor(sorted.length * 0.9)] + TICK))
        if (this.drawOffset === -Infinity) {
            this.drawOffset = this.offset
            this.renderAt = tick.time - this.delay
        }
        tick.pilots.forEach((p, k) => this.tracks[k].push(this.server.pilots[k], tick.time, p.cmd))
        if (!this.watching) {
            if (this.flies && tick.ack > this.seq) this.seq = tick.ack + TAKEOVER_SEQ
            if (!this.heard || tick.ack >= this.ack) {
                this.ack = tick.ack
                this.heard = true
            }
        }
        if (this.flies) {
            const predicting = this.pending.length > 0
            this.pending = this.pending.filter((c) => c.seq > this.ack)
            if (stale) return
            this.rebuild()
            const mine = this.predicted.pilots[this.match.pilot]
            const track = this.tracks[this.match.pilot]
            if (predicting && oldMe?.alive && mine.alive) {
                const distance = Math.hypot(oldMe.x - mine.x, oldMe.y - mine.y)
                if (distance > 0.002) netStats.corrected(distance)
                if (distance > CORRECTION_TILES) this.stats.corrections++
                if (distance >= this.match.rules.speed * SNAP_AFTER) track.reset()
            } else if (!this.started || !oldMe?.alive || !mine.alive) {
                track.reset()
            }
        } else {
            this.predictedCaptures = this.predictedCaptures.filter((capture) => capture.time > this.server.time - 1)
            this.predicted = cloneWorld(this.server)
        }
        this.show()
    }

    step(dt: number) {
        if (dt <= 0) return
        const now = performance.now() / 1000
        if (this.offset !== -Infinity) {
            this.delay += Math.max(-0.05 * dt, Math.min(0.5 * dt, this.targetDelay - this.delay))
            this.drawOffset += Math.max(-0.05 * dt, Math.min(0.05 * dt, this.offset - this.drawOffset))
            this.renderAt = now + this.drawOffset - this.delay
            if (this.ended) this.renderAt = Math.min(this.renderAt, this.server.time)
        }
        if (!this.watching && !this.started && this.roundTrips >= LEAD_SAMPLES && now + this.offset >= -(this.roundTrip + LEAD_MARGIN)) {
            this.leading = true
            this.accumulator = 0
        }
        if (this.flies && this.started && !this.ended) {
            this.accumulator += dt
            while (this.accumulator >= TICK) {
                this.accumulator -= TICK
                this.forward()
            }
        }
        this.show(dt)
        this.measureTurn()
        this.measureOthers()
    }

    private measureOthers() {
        if (!netStats.measuring || this.offset === -Infinity) return
        let frozen = false, extrapolated = false
        for (let k = 0; k < this.tracks.length; k++) {
            if (!this.watching && k === this.match.pilot) continue
            const mode = this.tracks[k].mode
            if (mode === "frozen") frozen = true
            if (mode === "extrapolated") extrapolated = true
        }
        netStats.rivals(this.delay * 1000, extrapolated, frozen)
    }

    private measureTurn() {
        if (this.watching) return
        const human = this.players[0]
        if (this.asked) {
            this.asked = false
            this.stats.turnsSeen++
            if (Math.abs(wrap(human.heading - this.askedHeading)) > 1e-4 || Math.abs(wrap(human.want - human.heading)) < 1e-3) this.stats.turnsOnNextFrame++
        }
        if (human.want !== this.lastWant && human.alive && this.started) {
            this.asked = !Number.isNaN(this.lastWant)
            this.askedHeading = human.heading
        }
        this.lastWant = human.want
    }

    resync(match: LoopMatch) {
        this.captures.length = 0
        const fresh = worldOf(this.province, match)
        this.server.owner.set(fresh.owner)
        this.server.trailOf.set(fresh.trailOf)
        fresh.pilots.forEach((p, k) => {
            const kept = this.server.pilots[k]
            if (kept) kept.trail = p.trail
            if (!this.flies || k !== this.match.pilot) this.tracks[k].resync()
        })
        this.server.time = match.time
        this.seq = Math.max(this.seq, match.heard)
        this.heard = false
        this.predictedCaptures = this.predictedCaptures.filter((capture) => capture.time > match.time)
        const kept = this.predicted
        this.predicted = cloneWorld(this.server)
        if (this.flies) {
            const me = this.match.pilot
            const mine = kept.pilots[me]
            for (const c of this.predicted.pilots[me].trail) this.predicted.trailOf[c] = 0
            for (const capture of this.predictedCaptures) for (const c of capture.tiles) this.predicted.owner[c] = this.match.pilots[me].team + 1
            this.predicted.pilots[me] = {...mine, trail: mine.trail.slice()}
            for (const c of mine.trail) this.predicted.trailOf[c] = me + 1
            this.predicted.time = kept.time
        }
        this.show()
    }

    follow(pilot: number) {
        if (pilot < 0 || pilot >= this.match.pilots.length) return
        this.followed = pilot
    }

    finish(won?: boolean) {
        this.won = won
        this.ended = true
    }

    shares(): number[] {
        const held = new Array(this.players.length).fill(0)
        for (let c = 0; c < this.owner.length; c++) if (this.owner[c] !== 0) held[this.owner[c] - 1]++
        return held.map((n) => n / this.province.count)
    }

    threatTo(p: Player): number {
        if (p.path.length === 0) return Infinity
        let nearest = Infinity
        for (const q of this.players) {
            if (q === p || !q.alive || this.sameTeam(q, p)) continue
            nearest = Math.min(nearest, Math.hypot(q.x - p.x, q.y - p.y))
            for (let k = 0; k < p.path.length; k += 2) nearest = Math.min(nearest, Math.hypot(q.x - p.path[k], q.y - p.path[k + 1]))
        }
        return nearest
    }

    private sameTeam(a: Player, b: Player): boolean {
        return this.match.pilots[this.order[a.index - 1]].team === this.match.pilots[this.order[b.index - 1]].team
    }

    private forward() {
        const me = this.match.pilot
        const want = this.players[0].want
        const command = {seq: ++this.seq, want: wrap(want)}
        this.pending.push(command)
        this.stats.commands++
        this.send(command)
        this.predicted.time = Math.max(0, this.predicted.time)
        this.predicted.pilots[me].want = command.want
        const trailBefore = this.predicted.pilots[me].trail.length
        const happened = this.mirror.step(this.predicted, me, TICK)
        this.stats.steps++
        if (happened.left && trailBefore === 0) this.events.push({kind: "leave", player: 1})
        if (happened.captured) {
            const p = this.predicted.pilots[me]
            this.predictedCaptures.push({time: this.predicted.time, tiles: happened.captured})
            this.stats.captures++
            this.events.push({
                kind: "capture", player: this.teamView[this.match.pilots[me].team + 1], tiles: happened.captured,
                at: fillTimes(this.province, happened.captured, p.x, p.y), stolen: 0, x: p.x, y: p.y,
            })
        }
    }

    private rebuild() {
        const me = this.match.pilot
        this.predicted = cloneWorld(this.server)
        if (this.pending.length > 0) this.predicted.time = Math.max(0, this.predicted.time)
        const inFlight = Math.ceil(Math.min(this.roundTrip, LEAD_MOST) / 2 / TICK) + 1
        const merged = Math.max(0, this.pending.length - SERVER_QUEUE - inFlight)
        this.pending.forEach((command, k) => {
            this.predicted.pilots[me].want = command.want
            if (k >= merged) this.mirror.step(this.predicted, me, TICK)
        })
    }

    private eventsOf(tick: LoopTick) {
        for (const event of tick.events) {
            const view = this.viewOf[event.pilot]
            if (view === undefined) continue
            switch (event.kind) {
                case "capture": {
                    if (!this.watching && event.pilot === this.match.pilot && this.predictedCaptures.length > 0) {
                        this.predictedCaptures.shift()
                        continue
                    }
                    if (this.flies && event.pilot === this.match.pilot) this.capture(event, event)
                    else this.captures.push({time: tick.time, event, before: event.tiles.map((c) => this.teamView[this.server.owner[c]])})
                    break
                }
                case "cut": {
                    const by = this.viewOf[event.by] ?? view
                    const path = pathOf(this.province, this.server.pilots[event.pilot]?.trail ?? [], event.x, event.y)
                    if (by !== view) this.events.push({kind: "cut", killer: by, victim: view, x: event.x, y: event.y, path})
                    const pilot = this.server.pilots[event.pilot]
                    this.events.push({
                        kind: "death", victim: view, killer: by, x: event.x, y: event.y, heading: pilot?.heading ?? 0, path,
                        lost: event.lost, at: lossTimes(this.province, event.lost, event.x, event.y),
                        share: event.lost.length / this.province.count,
                    })
                    break
                }
                case "respawn":
                    this.events.push({kind: "respawn", player: view})
                    break
            }
        }
    }

    private capture(event: Capture, {x, y}: {x: number, y: number}) {
        this.events.push({
            kind: "capture", player: this.teamView[event.team + 1], tiles: event.tiles,
            at: fillTimes(this.province, event.tiles, x, y), stolen: event.stolen, x, y,
        })
    }

    private show(dt = 0) {
        const world = this.predicted
        this.trailOf.fill(0)
        for (let c = 0; c < this.owner.length; c++) this.owner[c] = this.teamView[world.owner[c]] ?? 0
        for (let k = this.captures.length - 1; k >= 0; k--) {
            const {time, event, before} = this.captures[k]
            if (time <= this.renderAt || this.ended) break
            event.tiles.forEach((c, i) => {
                if (this.owner[c] === this.teamView[event.team + 1]) this.owner[c] = before[i]
            })
        }
        this.order.forEach((pilot, i) => {
            const player = this.players[i]
            const own = this.flies && pilot === this.match.pilot
            const state = (own ? world : this.server).pilots[pilot]
            const ahead = state.alive && this.started && !this.ended ? this.accumulator : 0
            const at = this.tracks[pilot].draw(this.renderAt, state, own, player, ahead, dt)
            player.x = at.x
            player.y = at.y
            player.heading = at.heading
            player.alive = at.alive
            player.respawnAt = state.respawnAt
            player.tile = at.tile
            player.trail = own ? state.trail : at.trail.slice(0, at.trailLength)
            if (!own && player.alive && at.time !== -Infinity) this.extend(player, at.from, this.teamView[this.match.pilots[pilot].team + 1])
            for (const tile of player.trail) if (!this.trailOf[tile]) this.trailOf[tile] = player.index
            player.kills = state.kills
            player.deaths = state.deaths
            player.path = pathOf(this.province, player.trail, player.x, player.y)
        })
        while (this.captures.length && (this.captures[0].time <= this.renderAt || this.ended)) {
            const {event} = this.captures.shift()!
            this.capture(event, this.players[this.viewOf[event.pilot] - 1])
        }
        if (this.watching) {
            const followed = this.players[this.viewOf[this.followed] - 1]
            this.players.forEach((p) => p.human = p === followed)
        }
        const held = new Array(this.players.length + 1).fill(0)
        for (let c = 0; c < this.owner.length; c++) held[this.owner[c]]++
        this.players.forEach((p, i) => p.tiles = held[i + 1])
    }

    private extend(p: Player, from: number, team: number) {
        const trail = p.trail
        if (!trail.length && p.tile === from) return
        const end = trail.lastIndexOf(p.tile)
        if (end >= 0) {
            if (trail.length - end <= this.match.rules.selfGrace) trail.length = end + 1
            return
        }
        const last = trail.at(-1) ?? from
        const x = this.province.xs[last], y = this.province.ys[last]
        const steps = Math.ceil(Math.hypot(p.x - x, p.y - y) / 0.1)
        for (let k = 1; k <= steps; k++) {
            const c = this.province.tileAt(x + (p.x - x) * k / steps, y + (p.y - y) * k / steps)
            if (c >= 0 && this.owner[c] !== team && trail.at(-1) !== c && !trail.includes(c)) trail.push(c)
        }
    }
}

function pathOf(province: Province, trail: number[], x: number, y: number): number[] {
    const path: number[] = []
    for (const c of trail) {
        const n = path.length
        if (n >= 2 && Math.hypot(path[n - 2] - province.xs[c], path[n - 1] - province.ys[c]) < PATH_GAP) continue
        path.push(province.xs[c], province.ys[c])
    }
    if (trail.length > 0) path.push(x, y)
    return path
}
