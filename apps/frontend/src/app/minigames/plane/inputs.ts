import type {MinigamesBackend, PlaneCommand} from "../../../backends/minigames.ts"
import type {Link} from "./play.ts"

const BATCH = 16
const QUEUED_AT_MOST = 64
const IN_FLIGHT_AT_MOST = 8
const RTT_WEIGHT = 0.2
const CALLS_APART_MS = 66

export class InputSender implements Link {
    calls = 0
    commands = 0
    private queue: PlaneCommand[] = []
    private inFlight = 0
    private stopped = false
    private measured = 0
    private lastAt = -Infinity
    private waiting: ReturnType<typeof setTimeout> | undefined

    constructor(private readonly backend: MinigamesBackend, private readonly matchId: string) {
    }

    send(command: PlaneCommand) {
        if (this.stopped) return
        this.queue.push(command)
        if (this.queue.length > QUEUED_AT_MOST) this.queue.splice(0, this.queue.length - QUEUED_AT_MOST)
        this.flush()
    }

    rtt(): number {
        return this.measured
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
            if (!this.stopped) console.error("could not send the plane's inputs", e)
        }).finally(() => {
            this.inFlight--
            this.flush()
        })
    }
}
