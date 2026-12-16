import {InputsRefused, type MinigamesBackend, type PlaneCommand} from "../../../backends/minigames.ts"
import {type Answer, IDLE_MS, PingMeter} from "../ping.ts"
import {netStats} from "../netStats.ts"

const BATCH = 16
const IN_FLIGHT_AT_MOST = 8
const RTT_WEIGHT = 0.2
const CALLS_APART_MS = 66
// One tab sends at most 15 calls a second, under the server's 20: refusals this close mean another sender.
const REFUSALS_ELSEWHERE = 3
const REFUSALS_WITHIN_MS = 3_000
const CLAIM_MS = 3_000
const CLAIM_CALLS_APART_MS = 45

type Post<C> = (matchId: string, commands: C[]) => Promise<void>

export class InputSender<C extends {seq: number} = PlaneCommand> {
    calls = 0
    commands = 0
    readonly meter = new PingMeter()
    private unconfirmed: C[] = []
    private inFlight = 0
    private stopped = false
    private measured = 0
    private lastAt = -Infinity
    private waiting: ReturnType<typeof setTimeout> | undefined
    private held = false
    private claimedUntil = -Infinity
    private refusedAt: number[] = []

    private readonly post: Post<C>

    constructor(backend: MinigamesBackend, private readonly matchId: string, private readonly elsewhere: () => void = () => undefined, post?: Post<C>) {
        this.post = post ?? ((matchId, commands) => backend.sendInputs(matchId, commands as unknown as PlaneCommand[]))
    }

    send(command: C) {
        if (this.stopped || this.held) return
        this.unconfirmed.push(command)
        if (this.unconfirmed.length > BATCH) this.unconfirmed.shift()
        this.flush()
    }

    rtt(): number {
        return this.measured
    }

    keepAlive(now = performance.now()) {
        if (this.stopped || this.held || this.inFlight > 0 || this.unconfirmed.length > 0 || this.waiting !== undefined || now - this.lastAt < IDLE_MS) return
        this.lastAt = now
        this.inFlight++
        const id = this.meter.begin(now)
        this.post(this.matchId, []).then(() => this.meter.end(id, "heard"), (e: unknown) => this.meter.end(id, answerOf(e))).finally(() => {
            this.inFlight--
            this.flush()
        })
    }

    standDown() {
        netStats.control(this.matchId, false)
        this.held = true
        this.unconfirmed = []
        this.refusedAt = []
    }

    claim() {
        netStats.control(this.matchId, true)
        this.held = false
        this.refusedAt = []
        this.claimedUntil = performance.now() + CLAIM_MS
    }

    stop() {
        this.stopped = true
        this.unconfirmed = []
        clearTimeout(this.waiting)
    }

    private flush() {
        if (this.stopped || this.unconfirmed.length === 0 || this.waiting !== undefined || this.inFlight >= IN_FLIGHT_AT_MOST) return
        const at = performance.now()
        const apart = at < this.claimedUntil ? CLAIM_CALLS_APART_MS : CALLS_APART_MS
        if (at - this.lastAt < apart) {
            this.waiting = setTimeout(() => {
                this.waiting = undefined
                this.flush()
            }, this.lastAt + apart - at)
            return
        }
        const batch = this.unconfirmed.slice()
        this.lastAt = at
        this.inFlight++
        this.calls++
        this.commands += batch.length
        const id = this.meter.begin(at)
        netStats.sent(at)
        this.post(this.matchId, batch).then(() => {
            const confirmed = this.unconfirmed.indexOf(batch[batch.length - 1])
            if (confirmed >= 0) this.unconfirmed.splice(0, confirmed + 1)
            this.meter.end(id, "heard")
            const now = performance.now()
            const took = now - at
            netStats.roundTrip(took, now)
            this.measured = this.measured === 0 ? took : this.measured + (took - this.measured) * RTT_WEIGHT
        }, (e: unknown) => {
            this.meter.end(id, answerOf(e))
            if (this.stopped) return
            if (e instanceof InputsRefused) this.refused(at)
            else console.error("could not send the match's inputs", e)
        }).finally(() => {
            this.inFlight--
            this.flush()
        })
    }

    private refused(sentAt: number) {
        if (this.held || sentAt < this.claimedUntil) return
        const now = performance.now()
        this.refusedAt = [...this.refusedAt.filter((at) => now - at < REFUSALS_WITHIN_MS), now]
        if (this.refusedAt.length < REFUSALS_ELSEWHERE) return
        this.standDown()
        this.elsewhere()
    }
}

function answerOf(e: unknown): Answer {
    return e instanceof InputsRefused ? "refused" : "lost"
}
