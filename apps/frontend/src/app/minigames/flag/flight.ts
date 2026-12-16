import type {FlagMatch, FlagTick, LoopCommand} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {commandPilot, flightRules, movePilot} from "./motion.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type Point} from "./types.ts"

// The stream is ordered. The full cloth is sent only on join. The new hook
// and the number of points to keep describe the entire change for a tick.
export function nextFrame(last: FlagFrame, tick: FlagTick): FlagFrame {
    const {state, time} = tick
    const trail = state.trailCount && last.carrier === state.carrier
        ? last.trail.slice(Math.max(0, last.trail.length + 1 - state.trailCount))
        : []
    if (state.trailCount) trail.push(state.hook)
    return {...state, time, trail}
}

export class Flight {
    current: FlagFrame
    private pending: LoopCommand[] = []
    private seq: number
    private predicted?: FlagPilot

    constructor(private province: Province, private match: FlagMatch, private send: (command: LoopCommand) => void) {
        this.seq = match.heard
        this.current = {...match.state, time: match.time, trail: match.trail}
    }

    resync(match: FlagMatch) {
        this.match = match
        this.seq = Math.max(this.seq, match.heard)
        this.pending = []
        this.predicted = undefined
        this.current = {...match.state, time: match.time, trail: match.trail}
    }

    receive(tick: FlagTick): boolean {
        if (tick.time <= this.current.time) return false
        this.current = nextFrame(this.current, tick)
        if (!this.match.watching) {
            this.seq = Math.max(this.seq, tick.ack)
            this.pending = this.pending.filter((cmd) => cmd.seq > tick.ack)
            this.predicted = {...tick.state.pilots[this.match.pilot]}
            this.pending.forEach((cmd, i) => this.predict(cmd, i))
        }
        return true
    }

    step(want?: number) {
        if (this.match.watching || this.current.time < 0 || this.current.time >= this.match.rules.roundSeconds) return
        const command = {seq: ++this.seq, want: want ?? this.current.pilots[this.match.pilot].want}
        this.send(command)
        // Do not fly away from the authoritative position on a stalled connection.
        if (this.pending.length === 9) this.pending.shift()
        else this.predict(command, this.pending.length)
        this.pending.push(command)
    }

    private predict({want}: LoopCommand, offset: number) {
        if (!this.predicted || this.predicted.spinUntil > this.current.time + 1e-9) return
        commandPilot(this.predicted, want, this.match.rules)
        const burst = (this.predicted.gustUntil ?? 0) > this.current.time + offset / FLAG_HZ + 1e-9
        const rules = flightRules(this.match.rules, this.current.carrier === this.match.pilot, burst)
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
