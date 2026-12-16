import type {FlagMatch, FlagTick, FlagCommand} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {netStats} from "../netStats.ts"
import {Playback} from "./playback.ts"
import {Corrections, MAX_PENDING, project, rivalTime} from "./projection.ts"
import type {FlagBonus, FlagObjective, Ribbon, FlagFrame, Point} from "./types.ts"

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
    private pending: FlagCommand[] = []
    private seq: number
    private ack: number
    private flying = true
    private corrections = new Corrections()
    private last?: {view: FlagFrame, own: Point, phase: number, rivalsAt: number, tick: number, seq: number, capped: boolean}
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
        this.pending = []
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
        this.pending = []
        this.corrections = new Corrections()
        this.last = undefined
    }

    fly() {
        if (this.match.watching || this.flying) return
        this.flying = true
        this.playback = undefined
        this.seq = Math.max(this.seq, this.ack + TAKEOVER_SEQ)
    }

    receive(tick: FlagTick, now = performance.now() / 1000): boolean {
        if (tick.time <= this.current.time) return false
        const before = this.current
        this.current = nextFrame(this.current, tick)
        this.ack = Math.max(this.ack, tick.ack)
        if (this.flies) {
            this.corrections.observe(before, this.current)
            if (tick.ack > this.seq) this.seq = tick.ack + TAKEOVER_SEQ
            this.pending = this.pending.filter((cmd) => cmd.seq > tick.ack)
        }
        this.playback?.receive(this.current, now)
        return true
    }

    step(want?: number, activate?: FlagBonus) {
        if (!this.flies || this.current.time < 0 || this.current.time >= this.match.rules.roundSeconds) return
        const command = {seq: ++this.seq, activate, want: want ?? this.current.pilots[this.match.pilot].want}
        this.send(command)
        if (this.pending.length === MAX_PENDING) this.pending.shift()
        this.pending.push(command)
    }

    frame(phase = 0, rivalsAt?: number): FlagFrame {
        return project(this.province, this.match.rules, this.current, this.match.pilot, this.pending, phase, rivalsAt)
    }

    draw(phase: number, dt: number, now = performance.now() / 1000): FlagFrame {
        if (this.playback) return this.playback.draw(now, dt)
        const {current, pending, last, match: {rules, pilot}} = this
        const capped = pending.length === MAX_PENDING
        const shifted = capped && last?.capped && last.seq !== this.seq
        if (last && (last.tick !== current.time || shifted)) {
            const previous = shifted ? pending : pending.filter(cmd => cmd.seq <= last.seq)
            const corrected = project(this.province, rules, current, pilot, previous, last.phase, last.rivalsAt)
            this.corrections.reconcile(last.view, corrected)
            if (netStats.measuring) {
                const p = corrected.pilots[pilot]
                const distance = Math.hypot(last.own.x - p.x, last.own.y - p.y)
                if (distance > 0.002) netStats.corrected(distance)
            }
        }
        const rivalsAt = rivalTime(current.time, pending.length + phase, last?.rivalsAt, dt)
        const raw = this.frame(phase, rivalsAt)
        const progress = rivalsAt - (last?.rivalsAt ?? rivalsAt)
        const view = this.corrections.apply(this.province, raw, this.match, dt, last?.view, progress)
        this.last = {view, own: raw.pilots[pilot], phase, rivalsAt, tick: current.time, seq: this.seq, capped}
        return view
    }
}
