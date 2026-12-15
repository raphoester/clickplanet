import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {type Config, NO_TIMEOUT, openStream} from "@clickplanet/net/transport.ts"
import {absent, clientTransport} from "./clientTransport.ts"
import {MinigameService} from "../gen/grpc/minigames/v1/minigames_connect.ts"
import {
    MatchOver as MatchOverPb,
    MinigameEvent as MinigameEventPb,
    PlaneEvent as PlaneEventPb,
    PlaneMatch as PlaneMatchPb,
    PlaneState as PlaneStatePb,
    PlaneTick as PlaneTickPb,
    Practice as PracticePb,
} from "../gen/grpc/minigames/v1/minigames_pb.ts"
import {
    InputsRefused,
    MatchOver,
    MinigameEvent,
    MinigamesBackend,
    PlaneCommand,
    PlaneEvent,
    PlaneMatch,
    PlaneState,
    PlaneTick,
    Practice,
    PracticeRefused,
    WatchRefused,
} from "./minigames.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

export function minigamesBackendOf(config: Config, session: SessionProvider): MinigamesBackend {
    return new ConnectMinigamesBackend(createPromiseClient(MinigameService, clientTransport(config)), session)
}

export class ConnectMinigamesBackend implements MinigamesBackend {
    constructor(
        private readonly client: PromiseClient<typeof MinigameService>,
        private readonly session: SessionProvider,
    ) {
    }

    public follow(onEvent: (event: MinigameEvent) => void): () => void {
        const {client, session} = this
        return openStream(
            async function* (signal) {
                const token = await session.token()
                if (!token || signal.aborted) return
                try {
                    yield* client.listenForEvents({}, {signal, timeoutMs: NO_TIMEOUT, headers: {[SESSION_HEADER]: token}})
                } catch (e) {
                    if (!signal.aborted && e instanceof ConnectError && e.code === Code.Unauthenticated) session.invalidate()
                    throw e
                }
            },
            (message: MinigameEventPb) => {
                const event = eventOf(message)
                if (event) onEvent(event)
            },
            "minigames",
            {stopsOn: absent},
        )
    }

    public async joinPractice(country: string): Promise<void> {
        try {
            await this.client.joinPractice({countryId: country}, {headers: await this.headers()})
        } catch (e) {
            throw refusalOf(e)
        }
    }

    public async leavePractice(): Promise<void> {
        await this.client.leavePractice({}, {headers: await this.headers()})
    }

    public async sendInputs(matchId: string, commands: PlaneCommand[]): Promise<void> {
        try {
            await this.client.sendInputs({matchId, commands}, {headers: await this.headers()})
        } catch (e) {
            throw e instanceof ConnectError && e.code === Code.ResourceExhausted ? new InputsRefused() : e
        }
    }

    public watch(matchId: string, onEvent: (event: MinigameEvent) => void, onRefused: (refusal: WatchRefused) => void): () => void {
        const {client, session} = this
        let refusal: WatchRefused | undefined
        // A clash plays a moment before its match is seated: a match not found before any word of it is asked again.
        let heard = false
        let misses = 0
        return openStream(
            async function* (signal) {
                // Watching only reads: the identity token, which the page resumes at load with no Turnstile check.
                const token = await session.identity()
                if (signal.aborted) return
                const headers = token ? {[SESSION_HEADER]: token} : undefined
                try {
                    yield* client.watchMatch({matchId}, {signal, timeoutMs: NO_TIMEOUT, headers})
                } catch (e) {
                    if (!signal.aborted && e instanceof ConnectError && e.code === Code.Unauthenticated) session.invalidate()
                    const refused = watchRefusalOf(e)
                    if (refused?.reason !== "over" || heard || ++misses >= UNSEATED_MISSES) refusal = refused
                    throw e
                }
            },
            (message: MinigameEventPb) => {
                heard = true
                const event = eventOf(message)
                if (event) onEvent(event)
            },
            "watch",
            {stopsOn: () => refusal !== undefined, onStopped: () => refusal && onRefused(refusal)},
        )
    }

    private async headers(): Promise<Headers> {
        const token = await this.session.token()
        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)
        return headers
    }
}

// The stream reopens after 0.5 s, then 1 s: a match is seated within milliseconds of its clash playing.
const UNSEATED_MISSES = 3

function watchRefusalOf(e: unknown): WatchRefused | undefined {
    if (!(e instanceof ConnectError)) return undefined
    switch (e.code) {
        case Code.NotFound:
            return new WatchRefused("over")
        case Code.FailedPrecondition:
            return new WatchRefused("pilot")
        case Code.ResourceExhausted:
            return new WatchRefused(e.rawMessage.includes("this match") ? "full" : e.rawMessage.includes("this address") ? "network" : "busy")
        case Code.Aborted:
            return new WatchRefused("elsewhere")
        default:
            return undefined
    }
}

function refusalOf(e: unknown): unknown {
    if (!(e instanceof ConnectError)) return e
    switch (e.code) {
        case Code.FailedPrecondition:
            return new PracticeRefused("closed")
        case Code.Aborted:
            return new PracticeRefused("inMatch")
        case Code.ResourceExhausted:
            return new PracticeRefused("full")
        case Code.AlreadyExists:
            return new PracticeRefused("countryTaken")
        case Code.PermissionDenied:
        case Code.Unauthenticated:
            return new PracticeRefused("signedOut")
        default:
            return e
    }
}

function eventOf(message: MinigameEventPb): MinigameEvent | undefined {
    const {event} = message
    switch (event.case) {
        case "practice":
            return {kind: "practice", practice: practiceOf(event.value)}
        case "planeMatch":
            return {kind: "match", match: matchOf(event.value)}
        case "planeTick":
            return {kind: "tick", tick: tickOf(event.value)}
        case "matchOver":
            return {kind: "over", over: overOf(event.value)}
        case "matchCalledOff":
            return {kind: "calledOff", matchId: event.value.matchId}
        case "heartbeat":
        case undefined:
            return undefined
    }
}

function practiceOf(p: PracticePb): Practice {
    return {
        open: p.open,
        seated: p.seated,
        seats: p.seats.map((s) => ({accountId: s.accountId, country: s.countryId})),
        ...(p.startsAtUnixMs === undefined ? {} : {startsAt: Number(p.startsAtUnixMs)}),
    }
}

function matchOf(m: PlaneMatchPb): PlaneMatch {
    const g = m.ground
    const r = m.rules
    return {
        matchId: m.matchId,
        board: m.board,
        provinceId: m.provinceId,
        grid: {
            centre: {x: g?.centreX ?? 0, y: g?.centreY ?? 0, z: g?.centreZ ?? 1},
            unit: g?.unit ?? 0, cols: g?.cols ?? 0, rows: g?.rows ?? 0, x0: g?.x0 ?? 0, y0: g?.y0 ?? 0, cells: g?.cells ?? [],
        },
        teams: m.teams.map((t) => t.countryId),
        pilots: m.pilots.map((p) => ({accountId: p.accountId, team: p.team})),
        plane: m.plane,
        rules: {
            speed: r?.speed ?? 0, turnRate: r?.turnRate ?? 0, bombRadius: r?.bombRadius ?? 0, bombs: r?.bombs ?? 0,
            reload: r?.reload ?? 0, roundSeconds: r?.roundSeconds ?? 0, loopAngle: r?.loopAngle ?? 0,
            loopRecharge: r?.loopRecharge ?? 0, knockout: r?.knockout ?? 0,
        },
        owners: m.owners,
        forts: m.forts.map((f) => ({tile: f.tile, capital: f.capital, home: f.home})),
        pads: m.pads.map((p) => ({x: p.x, y: p.y})),
        time: m.time,
        heard: m.heard,
        watching: m.watching,
    }
}

function tickOf(t: PlaneTickPb): PlaneTick {
    return {time: t.time, ack: t.ack, planes: t.planes.map(planeOf), events: t.events.flatMap((e) => planeEventOf(e) ?? []), watchers: t.watchers}
}

function planeOf(p: PlaneStatePb): PlaneState {
    return {
        x: p.x, y: p.y, heading: p.heading, want: p.want, turn: p.turn, clock: p.clock, alive: p.alive, hp: p.hp,
        bombs: p.bombs, reload: p.reload, loopAt: p.loopAt, loopFrom: p.loopFrom, loopTo: p.loopTo,
        loopReadyAt: p.loopReadyAt, boostUntil: p.boostUntil, shieldUntil: p.shieldUntil, respawnAt: p.respawnAt,
        downAt: p.downAt, comebackX: p.comebackX, comebackY: p.comebackY, kills: p.kills, deaths: p.deaths,
        repairing: p.repairing, cmd: p.cmd, gunAt: p.gunAt, padReady: p.padReady,
    }
}

function planeEventOf(e: PlaneEventPb): PlaneEvent | undefined {
    const {event} = e
    switch (event.case) {
        case "shot":
            return {kind: "shot", ...pick(event.value, "plane", "cmd", "x", "y", "vx", "vy", "target", "at")}
        case "hit":
            return {kind: "hit", plane: event.value.plane, by: event.value.by ?? -1, bullet: event.value.bullet ?? -1, hp: event.value.hp, at: event.value.at}
        case "kill": {
            const {plane, by, at, comebackX, comebackY, respawnAt} = event.value
            return {kind: "kill", plane, by: by ?? -1, at, comebackX, comebackY, respawnAt}
        }
        case "drop":
            return {kind: "drop", ...pick(event.value, "plane", "cmd", "x0", "y0", "x", "y", "at", "lands")}
        case "landing":
            return {kind: "landing", ...pick(event.value, "plane", "cmd", "x", "y", "team", "at", "tiles")}
        case "shell":
            return {kind: "shell", ...pick(event.value, "x0", "y0", "x", "y", "at", "bursts", "team", "target")}
        case undefined:
            return undefined
    }
}

function pick<T, K extends keyof T>(value: T, ...keys: K[]): Pick<T, K> {
    const out = {} as Pick<T, K>
    for (const key of keys) out[key] = value[key]
    return out
}

function overOf(o: MatchOverPb): MatchOver {
    return {
        matchId: o.matchId,
        standings: o.standings.map((s) => ({country: s.countryId, tiles: s.tiles, kills: s.kills, deaths: s.deaths})),
    }
}
