import {Code, ConnectError, createPromiseClient, type Interceptor, type PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import type {Arrival} from "../domain/landing.ts"
import type {Match, Phase, Result, Take} from "../domain/match.ts"
import {FunnelService} from "../gen/grpc/funnel/v1/funnel_connect.ts"
import {GuestService} from "../gen/grpc/guests/v1/guests_connect.ts"
import {MatchService} from "../gen/grpc/matches/v1/matches_connect.ts"
import {type MatchEvent, type MatchState, type MatchEnded, Phase as WirePhase} from "../gen/grpc/matches/v1/matches_pb.ts"
import {Restarts, restartInterceptor} from "./restarts.ts"
import {localTokenStore, sessionInterceptor, type TokenStore} from "./session.ts"
import {API_BASE_URL, NO_TIMEOUT, openStream} from "./transport.ts"

export type Guest = {id: string, name: string}

export type MatchUpdate =
    | {kind: "state", match: Match}
    | {kind: "take", take: Take}
    | {kind: "ended", result: Result}

// Why a click was refused, in the page's words: too fast, or a tile out of reach.
export type Refusal = "fast" | "reach" | "other"

export type Backends = {
    ensureGuest(): Promise<Guest>
    arrive(arrival: Arrival): Promise<void>
    beat(): Promise<void>
    play(flag: string): Promise<string>
    currentMatch(): Promise<string | undefined>
    click(matchId: string, tile: number): Promise<Refusal | undefined>
    listen(matchId: string, onUpdate: (update: MatchUpdate) => void): () => void
}

export function connectBackends(baseUrl: string = API_BASE_URL, tokens: TokenStore = localTokenStore()): Backends {
    const restarts = new Restarts(() => window.location.reload())
    const interceptors: Interceptor[] = [restartInterceptor(restarts), sessionInterceptor(tokens)]
    const transport = createConnectTransport({baseUrl, interceptors, useBinaryFormat: true, defaultTimeoutMs: 5000})
    const guests: PromiseClient<typeof GuestService> = createPromiseClient(GuestService, transport)
    const funnel: PromiseClient<typeof FunnelService> = createPromiseClient(FunnelService, transport)
    const matches: PromiseClient<typeof MatchService> = createPromiseClient(MatchService, transport)

    const createGuest = async (): Promise<Guest> => {
        const {token, guest} = await guests.createGuest({})
        tokens.write(token)
        return {id: guest?.id ?? "", name: guest?.name ?? ""}
    }

    return {
        async ensureGuest() {
            if (tokens.read() === undefined) return createGuest()
            try {
                const {guest} = await guests.getGuest({})
                return {id: guest?.id ?? "", name: guest?.name ?? ""}
            } catch (e) {
                // A token the server no longer knows makes a new guest.
                if (ConnectError.from(e).code === Code.Unauthenticated) return createGuest()
                throw e
            }
        },
        async arrive(arrival) {
            await funnel.arrive({arrival})
        },
        async beat() {
            await funnel.beat({})
        },
        async play(flag) {
            const {matchId} = await matches.play({flag})
            return matchId
        },
        async currentMatch() {
            const {matchId} = await matches.getCurrentMatch({})
            return matchId
        },
        async click(matchId, tile) {
            try {
                await matches.click({matchId, tile})
                return undefined
            } catch (e) {
                return refusalOf(e)
            }
        },
        listen(matchId, onUpdate) {
            return openStream(
                (signal) => matches.listenForEvents({matchId}, {signal, timeoutMs: NO_TIMEOUT}),
                (event) => {
                    const update = updateOf(event)
                    if (update) onUpdate(update)
                },
                "match",
                {stopsOn: (e) => [Code.NotFound, Code.Unauthenticated].includes(ConnectError.from(e).code)},
            )
        },
    }
}

export function refusalOf(e: unknown): Refusal {
    const code = ConnectError.from(e).code
    if (code === Code.ResourceExhausted) return "fast"
    if (code === Code.FailedPrecondition) return "reach"
    return "other"
}

export function updateOf(event: MatchEvent): MatchUpdate | undefined {
    switch (event.event.case) {
        case "state":
            return {kind: "state", match: matchOf(event.event.value)}
        case "tileTaken": {
            const {tile, owner, version} = event.event.value
            return {kind: "take", take: {tile, owner, version: Number(version)}}
        }
        case "ended":
            return {kind: "ended", result: resultOf(event.event.value)}
        default:
            return undefined
    }
}

const PHASES: Partial<Record<WirePhase, Phase>> = {
    [WirePhase.COUNTDOWN]: "countdown",
    [WirePhase.PLAYING]: "playing",
    [WirePhase.ENDED]: "ended",
}

export function matchOf(state: MatchState): Match {
    return {
        id: state.matchId,
        board: state.board,
        phase: PHASES[state.phase] ?? "countdown",
        countdownEndsAt: state.countdownEndsAt?.toDate(),
        endsAt: state.endsAt?.toDate(),
        nations: state.nations.map(({index, flag, capital, tiles}) => ({index, flag, capital, tiles})),
        seats: state.seats.map(({index, name, nation, bot}) => ({index, name, nation, bot})),
        seatCount: state.seatCount,
        you: state.you,
        owners: state.owners,
        version: Number(state.version),
    }
}

function resultOf(ended: MatchEnded): Result {
    return {
        winner: ended.winner,
        ranking: ended.ranking.map(({nation, tiles}) => ({nation, tiles})),
        yourTiles: ended.yourTiles,
    }
}
