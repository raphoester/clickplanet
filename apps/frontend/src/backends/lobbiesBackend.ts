import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {type Config, NO_TIMEOUT, openStream} from "@clickplanet/net/transport.ts"
import {absent, clientTransport} from "./clientTransport.ts"
import {ClashService} from "../gen/grpc/clashes/v1/clashes_connect.ts"
import {ClickService} from "../gen/grpc/planet/v1/planet_connect.ts"
import {
    Bet as BetPb,
    CancelReason as CancelReasonPb,
    LeaveReason as LeaveReasonPb,
    Clash as ClashPb,
    ClashEvent as ClashEventPb,
    Phase as PhasePb,
    StopReason as StopReasonPb,
} from "../gen/grpc/clashes/v1/clashes_pb.ts"
import type {Rules as RulesPb} from "../gen/grpc/clashes/v1/rules_pb.ts"
import {
    type Bet,
    type CancelReason,
    type HeldTiles,
    type LobbiesBackend,
    type Lobby,
    type LeaveReason,
    type LobbyFact,
    type LobbyPhase,
    LobbyRefused,
    type LobbyRules,
    type StopReason,
} from "./lobbies.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

type Clients = {
    clashes: PromiseClient<typeof ClashService>
    clicks: PromiseClient<typeof ClickService>
}

export function lobbiesBackendOf(config: Config, session: SessionProvider): LobbiesBackend {
    const transport = clientTransport(config)
    return new ConnectLobbiesBackend({
        clashes: createPromiseClient(ClashService, transport),
        clicks: createPromiseClient(ClickService, transport),
    }, session)
}

export class ConnectLobbiesBackend implements LobbiesBackend {
    constructor(private readonly clients: Clients, private readonly session: SessionProvider) {
    }

    public follow(onFact: (fact: LobbyFact) => void): () => void {
        const {clashes} = this.clients
        let fresh = true
        return openStream(
            (signal) => clashes.listenForEvents({}, {signal, timeoutMs: NO_TIMEOUT}),
            (message: ClashEventPb) => {
                if (fresh) {
                    fresh = false
                    onFact({kind: "live"})
                }
                const fact = factOf(message)
                if (fact) onFact(fact)
            },
            "lobbies",
            {stopsOn: absent, onResumed: () => fresh = true},
        )
    }

    public async rules(): Promise<LobbyRules> {
        const {rules} = await this.clients.clashes.getClashRules({})
        return rulesOf(rules)
    }

    public async list(): Promise<Lobby[]> {
        const {clashes} = await this.clients.clashes.listCurrentClashes({})
        return clashes.map(lobbyOf)
    }

    public async mine(): Promise<Lobby | undefined> {
        const {clash} = await this.clients.clashes.getMyClash({}, {headers: await this.headers()})
        return clash && lobbyOf(clash)
    }

    public async create(province: number, teamSize: number, count: number): Promise<string> {
        return this.refusing(async (headers) => {
            const {clashId} = await this.clients.clashes.createClash({provinceId: province, teamSize, count}, {headers})
            return clashId
        })
    }

    public async join(lobbyId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.joinClash({clashId: lobbyId}, {headers}))
    }

    public async leave(lobbyId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.leaveClash({clashId: lobbyId}, {headers}))
    }

    public async setBet(lobbyId: string, bet: Bet): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.setBet({clashId: lobbyId, bet: {epicentreTileId: bet.epicentre, count: bet.count}}, {headers}))
    }

    public async markReady(lobbyId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.markReady({clashId: lobbyId}, {headers}))
    }

    public async kick(lobbyId: string, accountId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.kickPlayer({clashId: lobbyId, accountId}, {headers}))
    }

    public async lock(lobbyId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.lockClash({clashId: lobbyId}, {headers}))
    }

    public async heldTiles(near: number): Promise<HeldTiles> {
        const {board, tileIds} = await this.clients.clicks.getHeldTiles({nearTileId: near}, {headers: await this.headers()})
        return {board, tiles: tileIds}
    }

    private async refusing<T>(call: (headers: Headers) => Promise<T>): Promise<T> {
        try {
            return await call(await this.headers())
        } catch (e) {
            throw refusalOf(e)
        }
    }

    private async headers(): Promise<Headers> {
        const token = await this.session.token()
        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)
        return headers
    }
}

// The server's refusals share their codes: a full country and the day's limit are both ResourceExhausted, so the
// sentence of its domain error tells them apart.
export function refusalOf(e: unknown): unknown {
    if (!(e instanceof ConnectError)) return e
    const said = e.rawMessage
    switch (e.code) {
        case Code.ResourceExhausted:
            if (said.includes("free clashes")) return new LobbyRefused("dailyLimit")
            if (said.includes("seats") || said.includes("countries")) return new LobbyRefused("full")
            return new LobbyRefused("tooFast")
        case Code.PermissionDenied:
            if (said.includes("kicked")) return new LobbyRefused("kicked")
            if (said.includes("sign in")) return new LobbyRefused("signedOut")
            return e
        case Code.NotFound:
            return new LobbyRefused("notOpen")
        case Code.FailedPrecondition:
            if (said.includes("level") || said.includes("region")) return new LobbyRefused("mayNotOrganise")
            if (said.includes("no flag")) return new LobbyRefused("noFlag")
            if (said.includes("locked or plays")) return new LobbyRefused("busy")
            if (said.includes("not open") || said.includes("over")) return new LobbyRefused("notOpen")
            return e
        case Code.InvalidArgument:
            if (said.includes("board")) return new LobbyRefused("mapChanged")
            return e
        case Code.Unauthenticated:
            return new LobbyRefused("signedOut")
        default:
            return e
    }
}

export function factOf(message: ClashEventPb): LobbyFact | undefined {
    const {event} = message
    switch (event.case) {
        case "opened":
            return event.value.clash ? {kind: "opened", lobby: lobbyOf(event.value.clash)} : undefined
        case "joined": {
            const {clashId: lobbyId, version, accountId, countryId} = event.value
            return {kind: "joined", lobbyId, version: Number(version), accountId, country: countryId}
        }
        case "left": {
            const {clashId: lobbyId, version, accountId, reason} = event.value
            return {kind: "left", lobbyId, version: Number(version), accountId, reason: LEAVES[reason] ?? "unknown"}
        }
        case "kicked":
            return {kind: "kicked", lobbyId: event.value.clashId, version: Number(event.value.version), accountId: event.value.accountId}
        case "betChanged": {
            const {clashId: lobbyId, version, accountId, bet, stakeTileIds, short} = event.value
            return {kind: "betChanged", lobbyId, version: Number(version), accountId, bet: betOf(bet), stake: stakeTileIds, short}
        }
        case "readyMarked":
            return {kind: "readyMarked", lobbyId: event.value.clashId, version: Number(event.value.version), accountId: event.value.accountId}
        case "readyCleared":
            return {kind: "readyCleared", lobbyId: event.value.clashId, version: Number(event.value.version)}
        case "locking":
            return {kind: "locking", lobbyId: event.value.clashId, version: Number(event.value.version)}
        case "locked":
            return {
                kind: "locked", lobbyId: event.value.clashId, version: Number(event.value.version), startsAt: Number(event.value.startsAtUnixMs),
                stakes: event.value.stakes.map((s) => ({accountId: s.accountId, tiles: s.tileIds})),
            }
        case "shortBet": {
            const {clashId: lobbyId, version, accountId, count, held, stakeTileIds} = event.value
            return {kind: "short", lobbyId, version: Number(version), accountId, count, held, stake: stakeTileIds}
        }
        case "lockingStopped":
            return {kind: "stopped", lobbyId: event.value.clashId, version: Number(event.value.version), reason: STOPS[event.value.reason] ?? "unknown"}
        case "reopened":
            return {kind: "reopened", lobbyId: event.value.clashId, version: Number(event.value.version)}
        case "settling":
            return {kind: "settling", lobbyId: event.value.clashId, version: Number(event.value.version), ranking: event.value.ranking}
        case "cancelling":
            return {kind: "cancelling", lobbyId: event.value.clashId, version: Number(event.value.version), reason: reasonOf(event.value.reason)}
        case "matchStarted":
            return {kind: "started", lobbyId: event.value.clashId, version: Number(event.value.version), matchId: event.value.matchId}
        case "finished": {
            const {clashId: lobbyId, version, ranking, outcomes, gifts} = event.value
            return {
                kind: "finished", lobbyId, version: Number(version), ranking,
                outcomes: outcomes.map((o) => ({accountId: o.accountId, won: o.won, lost: o.lost})),
                gifts: gifts.map((g) => ({from: g.fromAccountId, to: g.toAccountId, tiles: g.tiles})),
            }
        }
        case "cancelled":
            return {kind: "cancelled", lobbyId: event.value.clashId, version: Number(event.value.version), reason: reasonOf(event.value.reason)}
        case "heartbeat":
        case undefined:
            return undefined
    }
}

export function lobbyOf(l: ClashPb): Lobby {
    return {
        id: l.clashId,
        version: Number(l.version),
        organiser: l.organiserAccountId,
        board: l.board,
        province: l.provinceId,
        centre: l.centreTileId,
        teamSize: l.teamSize,
        phase: phaseOf(l.phase),
        players: l.players.map((p) => ({accountId: p.accountId, country: p.countryId, bet: betOf(p.bet), ready: p.ready, short: p.short, stake: p.stakeTileIds})),
        openedAt: Number(l.openedAtUnixMs),
        ...(l.startsAtUnixMs === undefined ? {} : {startsAt: Number(l.startsAtUnixMs)}),
    }
}

function betOf(bet: BetPb | undefined): Bet {
    return {epicentre: bet?.epicentreTileId ?? 0, count: bet?.count ?? 0}
}

const PHASES: Partial<Record<PhasePb, LobbyPhase>> = {
    [PhasePb.OPEN]: "open",
    [PhasePb.LOCKING]: "locking",
    [PhasePb.REOPENING]: "reopening",
    [PhasePb.LOCKED]: "locked",
    [PhasePb.PLAYING]: "playing",
    [PhasePb.SETTLING]: "settling",
    [PhasePb.FINISHED]: "finished",
    [PhasePb.CANCELLING]: "cancelling",
    [PhasePb.CANCELLED]: "cancelled",
}

function phaseOf(phase: PhasePb): LobbyPhase {
    return PHASES[phase] ?? "unknown"
}

const REASONS: Partial<Record<CancelReasonPb, CancelReason>> = {
    [CancelReasonPb.ORGANISER_LEFT]: "organiserLeft",
    [CancelReasonPb.MATCH_LOST]: "matchLost",
    [CancelReasonPb.PLANET_REFUSED]: "planetRefused",
    [CancelReasonPb.OPERATOR]: "operator",
    [CancelReasonPb.SWITCHED_OFF]: "switchedOff",
}

const LEAVES: Partial<Record<LeaveReasonPb, LeaveReason>> = {
    [LeaveReasonPb.CHOSE]: "chose",
    [LeaveReasonPb.ALLEGIANCE_CHANGED]: "flagChanged",
}

const STOPS: Partial<Record<StopReasonPb, StopReason>> = {
    [StopReasonPb.ALLEGIANCE_CHANGED]: "flagChanged",
    [StopReasonPb.MAP_BUSY]: "mapBusy",
}

function reasonOf(reason: CancelReasonPb): CancelReason {
    return REASONS[reason] ?? "unknown"
}

function rulesOf(r: RulesPb | undefined): LobbyRules {
    return {
        organiserLevel: r?.organiserLevel ?? 0,
        regionSharePercent: r?.regionSharePercent ?? 0,
        leastRegionTiles: r?.leastRegionTiles ?? 0,
        mostBet: r?.mostBet ?? 0,
        mostTeamSize: r?.mostTeamSize ?? 0,
        mostCountries: r?.mostCountries ?? 0,
        freeOrganised: r?.freeOrganised ?? 0,
        freeJoined: r?.freeJoined ?? 0,
        startDelayMs: r?.startDelayMs ?? 0,
    }
}
