import {InputsRefused, type MinigamesBackend, type PlaneCommand} from "../../../backends/minigames.ts"
import type {Link} from "./play.ts"

const BATCH = 16
const QUEUED_AT_MOST = 64
const IN_FLIGHT_AT_MOST = 8
const RTT_WEIGHT = 0.2
const CALLS_APART_MS = 66
// One tab sends at most 15 calls a second, under the server's 20: refusals this close together mean another sender.
const REFUSALS_ELSEWHERE = 3
const REFUSALS_WITHIN_MS = 3_000

export class InputSender implements Link {
    calls = 0
    commands = 0
    private queue: PlaneCommand[] = []
    private inFlight = 0
    private stopped = false
    private measured = 0
    private lastAt = -Infinity
    private waiting: ReturnType<typeof setTimeout> | undefined
    private held = false
    private refusedAt: number[] = []

    constructor(private readonly backend: MinigamesBackend, private readonly matchId: string, private readonly elsewhere: () => void = () => undefined) {
    }

    send(command: PlaneCommand) {
        if (this.stopped || this.held) return
        this.queue.push(command)
        if (this.queue.length > QUEUED_AT_MOST) this.queue.splice(0, this.queue.length - QUEUED_AT_MOST)
        this.flush()
    }

    rtt(): number {
        return this.measured
    }

    // Another tab flies the plane: this one sends nothing until it takes the plane back.
    hold(held: boolean) {
        this.held = held
        this.refusedAt = []
        if (held) this.queue = []
    }

    stop() {
        this.stopped = true
        this.queue = []
        clearTimeout(this.waiting)
    }

    private flush() {
        if (this.stopped || this.queue.length === 0 || this.waiting !== undefined || this.inFlight >= IN_FLIGHT_AT_MOST) return
        const at = performance.now()
        if (at - this.lastAt < CALLS_APART_MS) {
            this.waiting = setTimeout(() => {
                this.waiting = undefined
                this.flush()
            }, this.lastAt + CALLS_APART_MS - at)
            return
        }
        const batch = this.queue.splice(0, BATCH)
        this.lastAt = at
        this.inFlight++
        this.calls++
        this.commands += batch.length
        this.backend.sendInputs(this.matchId, batch).then(() => {
            const took = performance.now() - at
            this.measured = this.measured === 0 ? took : this.measured + (took - this.measured) * RTT_WEIGHT
        }, (e: unknown) => {
            if (this.stopped) return
            if (e instanceof InputsRefused) this.refused()
            else console.error("could not send the plane's inputs", e)
        }).finally(() => {
            this.inFlight--
            this.flush()
        })
    }

    private refused() {
        const now = performance.now()
        this.refusedAt = [...this.refusedAt.filter((at) => now - at < REFUSALS_WITHIN_MS), now]
        if (this.refusedAt.length < REFUSALS_ELSEWHERE) return
        this.refusedAt = []
        this.elsewhere()
    }
}
