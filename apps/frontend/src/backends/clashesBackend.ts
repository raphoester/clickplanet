import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {pause} from "@clickplanet/net/pause.ts"
import {type Config, NO_TIMEOUT, openStream} from "@clickplanet/net/transport.ts"
import {absent, clientTransport} from "./clientTransport.ts"
import {ClashService} from "../gen/grpc/clashes/v1/clashes_connect.ts"
import {ClickService} from "../gen/grpc/planet/v1/planet_connect.ts"
import {
    Bet as BetPb,
    CancelReason as CancelReasonPb,
    Clash as ClashPb,
    ClashRefusal as ClashRefusalPb,
    ClashRefusalReason as ClashRefusalReasonPb,
    ClashEvent as ClashEventPb,
    EndedClash as EndedClashPb,
    LeaveReason as LeaveReasonPb,
    Phase as PhasePb,
    StopReason as StopReasonPb,
} from "../gen/grpc/clashes/v1/clashes_pb.ts"
import type {Rules as RulesPb} from "../gen/grpc/clashes/v1/rules_pb.ts"
import {Game as GamePb} from "../gen/grpc/minigames/v1/minigames_pb.ts"
import {
    type Allowance,
    type Bet,
    type CancelReason,
    type EndedClash,
    type HeldTiles,
    type ClashesBackend,
    type Clash,
    type ClashBetMode,
    CLASH_GAMES,
    type LeaveReason,
    type ClashFact,
    type ClashPhase,
    ClashRefused,
    type ClashRefusal,
    type ClashRules,
    type ClashGame,
    type StopReason,
} from "./clashes.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

type Clients = {
    clashes: PromiseClient<typeof ClashService>
    clicks: PromiseClient<typeof ClickService>
}

export function clashesBackendOf(config: Config, session: SessionProvider): ClashesBackend {
    const transport = clientTransport(config)
    return new ConnectClashesBackend({
        clashes: createPromiseClient(ClashService, transport),
        clicks: createPromiseClient(ClickService, transport),
    }, session)
}

const PACED_READ_WAITS_MS = [1_000, 2_000, 4_000, 8_000, 8_000, 8_000]

export class ConnectClashesBackend implements ClashesBackend {
    constructor(private readonly clients: Clients, private readonly session: SessionProvider) {
    }

    public follow(onFact: (fact: ClashFact) => void): () => void {
        let fresh = true
        return openStream(
            (signal) => this.listen(signal),
            (message: ClashEventPb) => {
                if (fresh) {
                    fresh = false
                    onFact({kind: "live"})
                }
                const fact = factOf(message)
                if (fact) onFact(fact)
            },
            "clashes",
            {stopsOn: absent, onResumed: () => fresh = true},
        )
    }

    public async rules(): Promise<ClashRules> {
        const {rules} = await this.clients.clashes.getClashRules({}, {headers: await this.headers()})
        return rulesOf(rules)
    }

    public async list(): Promise<Clash[]> {
        const {clashes} = await this.clients.clashes.listCurrentClashes({}, {headers: await this.headers()})
        return clashes.map(clashOf)
    }

    public async mine(): Promise<Clash | undefined> {
        const {clash} = await this.clients.clashes.getMyClash({}, {headers: await this.headers()})
        return clash && clashOf(clash)
    }

    public async ended(): Promise<EndedClash[]> {
        const {clashes} = await this.clients.clashes.listMyEndedClashes({}, {headers: await this.headers()})
        return clashes.flatMap((ended) => {
            const read = endedOf(ended)
            return read ? [read] : []
        })
    }

    public async markSeen(clashId: string): Promise<void> {
        await this.paced(async () => {
            await this.clients.clashes.markResultSeen({clashId}, {headers: await this.headers()})
        })
    }

    public async allowance(signal?: AbortSignal): Promise<Allowance> {
        return this.paced(async () => {
            const {organised, joined, dayEndsAtUnixMs} = await this.clients.clashes.getMyAllowance({}, {headers: await this.headers(), signal})
            return {organised, joined, dayEndsAt: Number(dayEndsAtUnixMs)}
        }, signal)
    }

    public async create(province: number, game: ClashGame, teamSize: number, count: number, mode: ClashBetMode): Promise<string> {
        return this.refusing(async (headers) => {
            const {clashId} = await this.clients.clashes.createClash({
                provinceId: province, game: GAME_PB[game], teamSize, count, fixedBuyIn: mode === "simple",
            }, {headers})
            return clashId
        })
    }

    public async join(clashId: string, buyIn: number | undefined): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.joinClash({clashId, buyIn}, {headers}))
    }

    public async leave(clashId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.leaveClash({clashId}, {headers}))
    }

    public async setBet(clashId: string, bet: Bet): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.setBet({clashId, bet: {epicentreTileId: bet.epicentre, count: bet.count}}, {headers}))
    }

    public async markReady(clashId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.markReady({clashId}, {headers}))
    }

    public async kick(clashId: string, accountId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.kickPlayer({clashId, accountId}, {headers}))
    }

    public async lock(clashId: string): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.lockClash({clashId}, {headers}))
    }

    public async change(clashId: string, game: ClashGame, teamSize: number): Promise<void> {
        await this.refusing((headers) => this.clients.clashes.changeClash({clashId, game: GAME_PB[game], teamSize}, {headers}))
    }

    public async heldTiles(near: number, signal?: AbortSignal): Promise<HeldTiles> {
        return this.paced(async () => {
            const {board, tileIds} = await this.clients.clicks.getHeldTiles({nearTileId: near}, {headers: await this.headers(), signal})
            return {board, tiles: tileIds}
        }, signal)
    }

    private async *listen(signal: AbortSignal): AsyncIterable<ClashEventPb> {
        yield* this.clients.clashes.listenForEvents({}, {signal, timeoutMs: NO_TIMEOUT, headers: await this.headers()})
    }

    private async paced<T>(read: () => Promise<T>, signal?: AbortSignal): Promise<T> {
        for (let attempt = 0; ; attempt++) {
            try {
                return await read()
            } catch (e) {
                const wait = PACED_READ_WAITS_MS[attempt]
                if (!(e instanceof ConnectError) || e.code !== Code.ResourceExhausted || wait === undefined) throw e
                await pause(wait, signal)
            }
        }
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

const REFUSALS: Partial<Record<ClashRefusalReasonPb, ClashRefusal>> = {
    [ClashRefusalReasonPb.DAILY_LIMIT]: "dailyLimit",
    [ClashRefusalReasonPb.FULL]: "full",
    [ClashRefusalReasonPb.TOO_FAST]: "tooFast",
    [ClashRefusalReasonPb.KICKED]: "kicked",
    [ClashRefusalReasonPb.SIGNED_OUT]: "signedOut",
    [ClashRefusalReasonPb.NOT_OPEN]: "notOpen",
    [ClashRefusalReasonPb.MAY_NOT_ORGANISE]: "mayNotOrganise",
    [ClashRefusalReasonPb.NO_FLAG]: "noFlag",
    [ClashRefusalReasonPb.BUSY]: "busy",
    [ClashRefusalReasonPb.MAP_CHANGED]: "mapChanged",
    [ClashRefusalReasonPb.SHORT_BET]: "shortBet",
    [ClashRefusalReasonPb.NOT_READY]: "notReady",
    [ClashRefusalReasonPb.TEAMS_NOT_FULL]: "teamsNotFull",
    [ClashRefusalReasonPb.GAME_NOT_OFFERED]: "gameNotOffered",
    [ClashRefusalReasonPb.SEATS_TAKEN]: "seatsTaken",
    [ClashRefusalReasonPb.SAME_NETWORK]: "sameNetwork",
}

export function refusalOf(e: unknown): unknown {
    if (!(e instanceof ConnectError)) return e
    const refusal = e.findDetails(ClashRefusalPb)[0]
    const reason = refusal && REFUSALS[refusal.reason]
    if (reason) return new ClashRefused(reason)
    switch (e.code) {
        case Code.NotFound:
            return new ClashRefused("notOpen")
        case Code.Unauthenticated:
            return new ClashRefused("signedOut")
        default:
            return e
    }
}

export function factOf(message: ClashEventPb): ClashFact | undefined {
    const {event} = message
    switch (event.case) {
        case "opened":
            return event.value.clash ? {kind: "opened", clash: clashOf(event.value.clash)} : undefined
        case "joined": {
            const {clashId, version, accountId, countryId, level} = event.value
            return {kind: "joined", clashId, version: Number(version), accountId, country: countryId, level: level || undefined}
        }
        case "left": {
            const {clashId, version, accountId, reason} = event.value
            return {kind: "left", clashId, version: Number(version), accountId, reason: LEAVES[reason] ?? "unknown"}
        }
        case "kicked":
            return {kind: "kicked", clashId: event.value.clashId, version: Number(event.value.version), accountId: event.value.accountId}
        case "betChanged": {
            const {clashId, version, accountId, bet, stakeTileIds, short} = event.value
            return {kind: "betChanged", clashId, version: Number(version), accountId, bet: betOf(bet), stake: stakeTileIds, short}
        }
        case "changed": {
            const {clashId, version, game, teamSize, wasGame, wasTeamSize} = event.value
            return {kind: "changed", clashId, version: Number(version), game: gameOf(game), teamSize, wasGame: gameOf(wasGame), wasTeamSize}
        }
        case "readyMarked":
            return {kind: "readyMarked", clashId: event.value.clashId, version: Number(event.value.version), accountId: event.value.accountId}
        case "readyCleared":
            return {kind: "readyCleared", clashId: event.value.clashId, version: Number(event.value.version)}
        case "locking":
            return {kind: "locking", clashId: event.value.clashId, version: Number(event.value.version)}
        case "locked":
            return {
                kind: "locked", clashId: event.value.clashId, version: Number(event.value.version), startsAt: Number(event.value.startsAtUnixMs),
                stakes: event.value.stakes.map((s) => ({accountId: s.accountId, tiles: s.tileIds})),
            }
        case "shortBet": {
            const {clashId, version, accountId, count, held, stakeTileIds} = event.value
            return {kind: "short", clashId, version: Number(version), accountId, count, held, stake: stakeTileIds}
        }
        case "lockingStopped":
            return {kind: "stopped", clashId: event.value.clashId, version: Number(event.value.version), reason: STOPS[event.value.reason] ?? "unknown"}
        case "reopened":
            return {kind: "reopened", clashId: event.value.clashId, version: Number(event.value.version)}
        case "settling":
            return {kind: "settling", clashId: event.value.clashId, version: Number(event.value.version), ranking: event.value.ranking}
        case "cancelling":
            return {kind: "cancelling", clashId: event.value.clashId, version: Number(event.value.version), reason: reasonOf(event.value.reason)}
        case "matchStarted":
            return {kind: "started", clashId: event.value.clashId, version: Number(event.value.version), matchId: event.value.matchId}
        case "finished": {
            const {clashId, version, ranking, outcomes, gifts} = event.value
            return {
                kind: "finished", clashId, version: Number(version), ranking,
                outcomes: outcomes.map((o) => ({accountId: o.accountId, won: o.won, lost: o.lost})),
                gifts: gifts.map((g) => ({from: g.fromAccountId, to: g.toAccountId, tiles: g.tiles})),
            }
        }
        case "cancelled":
            return {kind: "cancelled", clashId: event.value.clashId, version: Number(event.value.version), reason: reasonOf(event.value.reason)}
        case "heartbeat":
        case undefined:
            return undefined
    }
}

export function clashOf(l: ClashPb): Clash {
    return {
        id: l.clashId,
        version: Number(l.version),
        organiser: l.organiserAccountId,
        board: l.board,
        province: l.provinceId,
        centre: l.centreTileId,
        buyIn: l.buyIn,
        teamSize: l.teamSize,
        game: gameOf(l.game),
        phase: phaseOf(l.phase),
        players: l.players.map((p) => ({
            accountId: p.accountId, country: p.countryId, bet: betOf(p.bet), ready: p.ready, short: p.short, stake: p.stakeTileIds,
            level: p.level || undefined,
        })),
        openedAt: Number(l.openedAtUnixMs),
        ...(l.startsAtUnixMs === undefined ? {} : {startsAt: Number(l.startsAtUnixMs)}),
        kicked: l.kickedAccountIds,
        ...(l.test ? {test: true} : {}),
    }
}

export function endedOf(ended: EndedClashPb): EndedClash | undefined {
    if (!ended.clash) return undefined
    const clash = clashOf(ended.clash)
    if (clash.phase === "cancelled") return {kind: "cancelled", clash, reason: reasonOf(ended.cancelReason)}
    if (clash.phase !== "finished") return undefined
    return {
        kind: "finished", clash, ranking: ended.ranking,
        outcomes: ended.outcomes.map((o) => ({accountId: o.accountId, won: o.won, lost: o.lost})),
        gifts: ended.gifts.map((g) => ({from: g.fromAccountId, to: g.toAccountId, tiles: g.tiles})),
        awards: ended.awards.map((a) => ({accountId: a.accountId, tiles: a.tileIds})),
    }
}

function betOf(bet: BetPb | undefined): Bet {
    return {epicentre: bet?.epicentreTileId ?? 0, count: bet?.count ?? 0}
}

const PHASES: Partial<Record<PhasePb, ClashPhase>> = {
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

function phaseOf(phase: PhasePb): ClashPhase {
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

function rulesOf(r: RulesPb | undefined): ClashRules {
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
        games: (r?.games ?? []).flatMap((game) => GAMES.get(game) ?? []),
    }
}

const GAME_PB: Record<ClashGame, GamePb> = {plane: GamePb.PLANE, loop: GamePb.LOOP, flag: GamePb.FLAG}

const GAMES = new Map(CLASH_GAMES.map((game) => [GAME_PB[game], game]))

// A clash of a game this page does not know plays as the plane's, the game every clash played before the pick.
function gameOf(game: GamePb): ClashGame {
    return GAMES.get(game) ?? "plane"
}
