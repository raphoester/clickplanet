import type {FlagMatch, FlagTick, FlagCommand} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {netStats} from "../netStats.ts"
import {Playback} from "./playback.ts"
import {Replay} from "./replay.ts"
import {commandPilot, fly, PATH_LENGTH} from "./motion.ts"
import {carriedBy} from "./objectives.ts"
import {Corrections, project, rivalTime} from "./projection.ts"
import {FLAG_HZ, type FlagBonus, type FlagObjective, type Ribbon, type FlagFrame, type FlagPilot, type Point} from "./types.ts"

// The stream is ordered. The full cloth is sent only on join. The new hook
// and the number of points to keep describe the entire change for a tick.
export function nextFrame(last: FlagFrame, tick: FlagTick): FlagFrame {
    const {state, time} = tick
    function advance(previous: Ribbon | undefined, flag: FlagObjective) {
        const trail = flag.trailCount && previous?.carrier === flag.carrier
            ? previous.trail.slice(Math.max(0, previous.trail.length + 1 - flag.trailCount))
            : []
        if (flag.trailCount) trail.push(flag.hook)
        return trail
    }
    const additional = state.additional?.map((flag, i) => ({...flag, trail: advance(last.additional?.[i], flag)}))
    return {...state, time, additional, trail: advance(last, state)}
}

export class Flight {
    current: FlagFrame
    private replay = new Replay()
    private paths: Point[][] = []
    private seq: number
    private ack: number
    private flying = true
    private corrections = new Corrections()
    private last?: {view: FlagFrame, own: FlagPilot, phase: number, rivalsAt: number, tick: number, seq: number, capped: boolean}
    private playback?: Playback

    constructor(private province: Province, private match: FlagMatch, private send: (command: FlagCommand) => void) {
        this.seq = this.ack = match.heard
        this.current = {...match.state, time: match.time, trail: match.trail}
        this.playback = this.flies ? undefined : new Playback(this.province, this.current)
    }

    resync(match: FlagMatch) {
        this.match = match
        this.seq = Math.max(this.seq, match.heard)
        this.ack = Math.max(this.ack, match.heard)
        this.replay = new Replay()
        this.paths = []
        this.corrections = new Corrections()
        this.last = undefined
        this.current = {...match.state, time: match.time, trail: match.trail}
        this.playback = this.flies ? undefined : new Playback(this.province, this.current)
    }

    get flies(): boolean {
        return !this.match.watching && this.flying
    }

    get rivalsAt() {
        return this.last?.rivalsAt
    }

    land() {
        this.flying = false
        this.playback = new Playback(this.province, this.current)
        this.replay = new Replay()
        this.paths = []
        this.corrections = new Corrections()
        this.last = undefined
    }

    fly() {
        if (this.match.watching || this.flying) return
        this.flying = true
        this.playback = undefined
        this.seq = Math.max(this.seq, this.ack + TAKEOVER_SEQ)
    }

    private track(before: FlagFrame) {
        this.paths = before.pilots.map((p, i) => {
            const next = this.current.pilots[i]
            const path = this.paths[i] ?? []
            if (p.x === next.x && p.y === next.y) return path
            if (carriedBy(before, i)) {
                const moved = {...p}
                commandPilot(moved, next.want, this.match.rules)
                const points: Point[] = []
                fly(this.province, this.match.rules, moved, true, before.time, 1 / FLAG_HZ, points)
                if (Math.hypot(moved.x - next.x, moved.y - next.y) < 1e-8) return [...points, ...path].slice(0, PATH_LENGTH)
            }
            path.unshift(p)
            if (path.length > PATH_LENGTH) path.pop()
            return path
        })
    }

    receive(tick: FlagTick, now = performance.now() / 1000): boolean {
        if (tick.time <= this.current.time) return false
        const before = this.current
        this.current = nextFrame(this.current, tick)
        this.ack = Math.max(this.ack, tick.ack)
        if (this.flies) {
            this.corrections.observe(before, this.current)
            this.track(before)
            const {pilot} = this.match
            const prior = before.pilots[pilot]
            if (this.current.pilots[pilot].spinUntil > prior.spinUntil) netStats.knocked()
            if (tick.ack > this.seq) this.seq = tick.ack + TAKEOVER_SEQ
            const deadline = prior.spinUntil > tick.time + 1e-9 ? prior.spinUntil : prior.gustUntil ?? 0
            if (tick.time > 0) this.replay.receive(tick.ack, deadline - tick.time)
        }
        this.playback?.receive(this.current, now)
        return true
    }

    step(want?: number, activate?: FlagBonus) {
        if (!this.flies || this.current.time < 0 || this.current.time >= this.match.rules.roundSeconds) return
        const command = {seq: ++this.seq, activate, want: want ?? this.current.pilots[this.match.pilot].want}
        this.replay.push(command)
        this.send(command)
    }

    posted(batch: FlagCommand[]) {
        this.replay.sent(batch)
    }

    frame(phase = 0, rivalsAt?: number): FlagFrame {
        return project(this.province, this.match, this.current, this.paths, this.replay.plan(phase), rivalsAt)
    }

    draw(phase: number, dt: number, now = performance.now() / 1000): FlagFrame {
        if (this.playback) return this.playback.draw(now, dt)
        const {current, replay, last, match: {pilot}} = this
        const capped = replay.capped
        const shifted = capped && last?.capped && last.seq !== this.seq
        if (last && (last.tick !== current.time || shifted || replay.changed)) {
            const previous = replay.plan(last.phase, shifted ? undefined : last.seq)
            const corrected = project(this.province, this.match, current, this.paths, previous, last.rivalsAt)
            this.corrections.reconcile(last.view, corrected)
            if (netStats.measuring && current.pilots[pilot].spinUntil <= last.own.spinUntil) {
                const p = corrected.pilots[pilot]
                const distance = Math.hypot(last.own.x - p.x, last.own.y - p.y)
                if (distance > 0.002) netStats.corrected(distance)
            }
        }
        replay.resume(dt)
        const plan = replay.plan(phase)
        const rivalsAt = rivalTime(current.time, plan.steps, last?.rivalsAt, dt)
        const raw = project(this.province, this.match, current, this.paths, plan, rivalsAt)
        const progress = rivalsAt - (last?.rivalsAt ?? rivalsAt)
        const view = this.corrections.apply(this.province, raw, this.match, dt, last?.view, progress)
        this.last = {view, own: raw.pilots[pilot], phase, rivalsAt, tick: current.time, seq: this.seq, capped}
        return view
    }
}
