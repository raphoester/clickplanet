import type {FlagMatch, FlagTick, FlagCommand} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {netStats} from "../netStats.ts"
import {commandPilot, flightRules, movePilot} from "./motion.ts"
import {carriedBy} from "./objectives.ts"
import {spend} from "./charges.ts"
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
    private pending: FlagCommand[] = []
    private seq: number
    private ack: number
    private flying = true
    private predicted?: FlagPilot

    constructor(private province: Province, private match: FlagMatch, private send: (command: FlagCommand) => void) {
        this.seq = this.ack = match.heard
        this.current = {...match.state, time: match.time, trail: match.trail}
    }

    resync(match: FlagMatch) {
        this.match = match
        this.seq = Math.max(this.seq, match.heard)
        this.ack = Math.max(this.ack, match.heard)
        this.pending = []
        this.predicted = undefined
        this.current = {...match.state, time: match.time, trail: match.trail}
    }

    get flies(): boolean {
        return !this.match.watching && this.flying
    }

    land() {
        this.flying = false
        this.pending = []
        this.predicted = undefined
    }

    fly() {
        if (this.match.watching || this.flying) return
        this.flying = true
        this.seq = Math.max(this.seq, this.ack + TAKEOVER_SEQ)
    }

    receive(tick: FlagTick): boolean {
        if (tick.time <= this.current.time) return false
        this.current = nextFrame(this.current, tick)
        this.ack = Math.max(this.ack, tick.ack)
        if (this.flies) {
            if (tick.ack > this.seq) this.seq = tick.ack + TAKEOVER_SEQ
            this.pending = this.pending.filter((cmd) => cmd.seq > tick.ack)
            const before = this.predicted
            this.predicted = {...tick.state.pilots[this.match.pilot]}
            this.pending.forEach((cmd, i) => this.predict(cmd, i))
            const d = before ? Math.hypot(before.x - this.predicted.x, before.y - this.predicted.y) : 0
            if (d > 0.002) netStats.corrected(d)
        }
        return true
    }

    step(want?: number, activate?: FlagBonus) {
        if (!this.flies || this.current.time < 0 || this.current.time >= this.match.rules.roundSeconds) return
        const command = {seq: ++this.seq, activate, want: want ?? this.current.pilots[this.match.pilot].want}
        this.send(command)
        // Do not fly away from the authoritative position on a stalled connection.
        if (this.pending.length === 9) this.pending.shift()
        else this.predict(command, this.pending.length)
        this.pending.push(command)
    }

    private predict({want, activate}: FlagCommand, offset: number) {
        if (!this.predicted || this.predicted.spinUntil > this.current.time + 1e-9) return
        if (activate) spend(this.predicted, activate, this.current.time + offset / FLAG_HZ)
        commandPilot(this.predicted, want, this.match.rules)
        const burst = (this.predicted.gustUntil ?? 0) > this.current.time + offset / FLAG_HZ + 1e-9
        const rules = flightRules(this.match.rules, !!carriedBy(this.current, this.match.pilot), burst)
        movePilot(this.province, this.predicted, rules, 1 / FLAG_HZ)
    }

    frame(): FlagFrame {
        if (!this.predicted) return this.current
        const pilots = this.current.pilots.slice()
        pilots[this.match.pilot] = {...this.predicted}
        return {...this.current, pilots}
    }
}

export function between(a: FlagFrame, b: FlagFrame, alpha: number): FlagFrame {
    if (a.carrier !== b.carrier || alpha >= 1) return b
    const blend = (from: Point, to: Point) => ({
        x: from.x + (to.x - from.x) * alpha,
        y: from.y + (to.y - from.y) * alpha,
    })
    return {
        ...b, time: a.time + (b.time - a.time) * alpha, hook: blend(a.hook, b.hook),
        additional: b.additional?.map((flag, i) => {
            const previous = a.additional?.[i]
            return previous?.carrier === flag.carrier ? {...flag, hook: blend(previous.hook, flag.hook)} : flag
        }),
        shots: b.shots?.map(shot => {
            const previous = a.shots?.find(s => s.owner === shot.owner && s.until === shot.until)
            return previous ? {...shot, ...blend(previous, shot)} : shot
        }),
        pilots: b.pilots.map((p, i) => {
            const previous = a.pilots[i]
            const turn = p.heading - previous.heading
            return {...p, ...blend(previous, p), heading: previous.heading + Math.atan2(Math.sin(turn), Math.cos(turn)) * alpha}
        }),
    }
}
