import type {FlagCommand} from "../../../backends/minigames.ts"
import {FLAG_HZ} from "./types.ts"

export const MAX_PENDING = 60
export const MAX_HELD = 15
const MAX_FILL = 3

export type Plan = {inputs: FlagCommand[], steps: number, clockOffset: number}

export class Replay {
    private pending: FlagCommand[] = []
    private posted?: FlagCommand
    private empty = 0
    private missed = 0
    private lead = 0
    private clockOffset = 0
    changed = false

    get capped() {
        return this.pending.length === MAX_PENDING
    }

    push(command: FlagCommand) {
        if (this.capped) this.pending.shift()
        this.pending.push(command)
    }

    sent(batch: FlagCommand[]) {
        if (!batch.length) return
        const previous = this.posted
        this.posted = batch[batch.length - 1]
        if (!previous) return
        const first = batch[0].seq
        const gap = first - previous.seq - 1
        if (gap <= 0) return
        this.changed = true
        const missing = (c: FlagCommand) => c.seq > previous.seq && c.seq < first
        if (gap <= MAX_FILL) {
            this.pending = this.pending.map(c => missing(c) ? {seq: c.seq, want: previous.want} : c)
        } else {
            this.pending = this.pending.filter(c => !missing(c))
            this.missed = Math.max(0, this.missed - gap)
        }
    }

    receive(ack: number, remaining: number) {
        const queued = this.pending.length
        this.pending = this.pending.filter(c => c.seq > ack)
        this.lead = this.pending.length
        const played = queued - this.lead
        const expires = remaining > 1e-9 && remaining <= this.lead / FLAG_HZ + 1e-9
        this.clockOffset = expires ? Math.max(-1, Math.min(1, this.clockOffset + 1 - played)) : 0
        this.empty = played || !this.lead ? 0 : this.empty + 1
        if (this.empty > MAX_HELD) this.missed++
        this.missed = Math.min(this.missed, this.lead)
    }

    resume(dt: number) {
        this.changed = false
        if (!this.empty) this.missed = Math.max(0, this.missed - dt * FLAG_HZ * 0.5)
    }

    plan(phase: number, through?: number): Plan {
        let inputs = through === undefined ? this.pending : this.pending.filter(c => c.seq <= through)
        const steps = Math.max(0, inputs.length + phase - this.missed)
        const gap = inputs.length - 2 * this.lead - MAX_HELD
        const last = inputs.at(-1)
        if (this.lead && gap > 0 && last && this.posted && last.seq > this.posted.seq + 2) {
            const hold = {seq: 0, want: inputs[this.lead - 1].want}
            inputs = [...inputs.slice(0, this.lead), ...Array<FlagCommand>(gap).fill(hold), ...inputs.slice(this.lead)]
        }
        return {inputs, steps, clockOffset: this.clockOffset}
    }
}
