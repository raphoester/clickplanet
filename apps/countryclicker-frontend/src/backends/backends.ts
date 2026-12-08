import {Code, ConnectError, createPromiseClient, type Interceptor, type PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import type {ChatMessage} from "../domain/chatLog.ts"
import type {Arrival} from "../domain/landing.ts"
import type {Blast, EndReason, Grant, Match, Phase, Result, Take} from "../domain/match.ts"
import {isValidName, nameOf} from "../domain/names.ts"
import type {Difficulty, MapSize, Offer, Settings} from "../domain/roomSettings.ts"
import type {RoomListing} from "../domain/rooms.ts"
import {ChatService} from "../gen/grpc/chat/v1/chat_connect.ts"
import type {ChatMessage as WireChatMessage} from "../gen/grpc/chat/v1/chat_pb.ts"
import {FunnelService} from "../gen/grpc/funnel/v1/funnel_connect.ts"
import {GuestService} from "../gen/grpc/guests/v1/guests_connect.ts"
import {MatchService} from "../gen/grpc/matches/v1/matches_connect.ts"
import {
    BotDifficulty as WireDifficulty,
    MapSize as WireMapSize,
    EndReason as WireEndReason,
    HeldRefusal,
    type MatchEnded,
    type MatchEvent,
    type MatchState,
    Phase as WirePhase,
    ReachRefusal,
    type Room,
    RoomSettings,
    type SettingsOffer,
} from "../gen/grpc/matches/v1/matches_pb.ts"
import {Restarts, restartInterceptor} from "./restarts.ts"
import {localNameStore, type NameStore} from "./names.ts"
import {localTokenStore, sessionInterceptor, type TokenStore} from "./session.ts"
import {API_BASE_URL, NO_TIMEOUT, openStream} from "./transport.ts"

export type Guest = {id: string, name: string}

export type MatchUpdate =
    | {kind: "state", match: Match}
    | {kind: "take", take: Take}
    | {kind: "blast", blast: Blast}
    | {kind: "grant", grant: Grant}
    | {kind: "ended", result: Result}

// Why a click was refused, in the page's words: too fast, a tile out of reach, a tile already yours, or else.
export type Refusal = "fast" | "reach" | "held" | "other"

// How a bomb went: dropped, with the bombs left, or refused.
export type Bombing = {kind: "dropped", bombs: number} | {kind: "refused"}

// How a join or a flag change went: a seat, no seat left for the flag, a match that plays already, or no such room.
export type Seating = {kind: "seated", id: string} | {kind: "full"} | {kind: "started"} | {kind: "gone"}

// How a chat message went: sent, or refused, in ClickPlanet's words: too fast, a bad text (a banned phrase among
// them, never saying which), no seat in the room (or kicked from it), or anything else.
export type ChatSending =
    | {kind: "sent", message: ChatMessage}
    | {kind: "refused", failure: ChatSendFailure}

export type ChatSendFailure = "rate-limited" | "rejected" | "not-seated" | "failed"

// How a new name went: taken, or refused by the rules.
export type Naming = {kind: "named", name: string} | {kind: "refused"}

export type Backends = {
    // The guest, named as this browser last picked: made once per page, however many times it is asked.
    ensureGuest(): Promise<Guest>
    setName(name: string): Promise<Naming>
    // Told once per page, however many times it is called.
    arrive(arrival: Arrival): Promise<void>
    beat(): Promise<void>
    play(flag: string): Promise<string>
    joinRoom(matchId: string, flag: string): Promise<Seating>
    changeFlag(matchId: string, flag: string): Promise<Seating>
    rematch(matchId: string): Promise<Seating>
    listRooms(): Promise<RoomListing[]>
    currentMatch(): Promise<string | undefined>
    click(matchId: string, tile: number): Promise<Refusal | undefined>
    dropBomb(matchId: string, tile: number): Promise<Bombing>
    listen(matchId: string, onUpdate: (update: MatchUpdate) => void): () => void
    // The room's owner takes guest out of it for good.
    kick(matchId: string, guest: string): Promise<void>
    sendMessage(matchId: string, text: string): Promise<ChatSending>
    chatHistory(matchId: string): Promise<ChatMessage[]>
    // The room's new messages; onResumed after a reconnect, when the history is to be read again.
    listenChat(matchId: string, onMessage: (message: ChatMessage) => void, onResumed: () => void): () => void
    reportMessage(messageId: string): Promise<void>
    // The room's owner holds its countdown, or runs it again whole.
    stopCountdown(matchId: string): Promise<void>
    restartCountdown(matchId: string): Promise<void>
    // The room's owner starts its match with bots more.
    startNow(matchId: string, bots: number): Promise<Ordering>
    // The room's owner gives its next match these settings.
    changeSettings(matchId: string, settings: Settings): Promise<Ordering>
}

// How an owner's order went: done, or refused because it would leave a guest without a seat, or the match with one
// nation.
export type Ordering = {kind: "done"} | {kind: "refused"}

export function connectBackends(
    baseUrl: string = API_BASE_URL,
    tokens: TokenStore = localTokenStore(),
    names: NameStore = localNameStore(),
): Backends {
    const restarts = new Restarts(() => window.location.reload())
    const interceptors: Interceptor[] = [restartInterceptor(restarts), sessionInterceptor(tokens)]
    const transport = createConnectTransport({baseUrl, interceptors, useBinaryFormat: true, defaultTimeoutMs: 5000})
    const guests: PromiseClient<typeof GuestService> = createPromiseClient(GuestService, transport)
    const funnel: PromiseClient<typeof FunnelService> = createPromiseClient(FunnelService, transport)
    const matches: PromiseClient<typeof MatchService> = createPromiseClient(MatchService, transport)
    const chat: PromiseClient<typeof ChatService> = createPromiseClient(ChatService, transport)

    const createGuest = async (): Promise<Guest> => {
        const {token, guest} = await guests.createGuest({})
        tokens.write(token)
        return {id: guest?.id ?? "", name: guest?.name ?? ""}
    }

    const readGuest = async (): Promise<Guest> => {
        if (tokens.read() === undefined) return createGuest()
        try {
            const {guest} = await guests.getGuest({})
            return {id: guest?.id ?? "", name: guest?.name ?? ""}
        } catch (e) {
            // A token the server no longer knows makes a new guest.
            if (ConnectError.from(e).code === Code.Unauthenticated) return createGuest()
            throw e
        }
    }

    const setName = async (typed: string): Promise<Naming> => {
        const name = nameOf(typed)
        if (!isValidName(name)) return {kind: "refused"}
        try {
            const {guest} = await guests.setName({name})
            const named = guest?.name ?? name
            names.write(named)
            return {kind: "named", name: named}
        } catch (e) {
            if (ConnectError.from(e).code === Code.InvalidArgument) return {kind: "refused"}
            throw e
        }
    }

    const ensureGuest = once(async (): Promise<Guest> => {
        const guest = await readGuest()
        const kept = names.read()
        if (kept === undefined || kept === guest.name) return guest
        const naming = await setName(kept).catch(() => ({kind: "refused"} as const))
        return naming.kind === "named" ? {...guest, name: naming.name} : guest
    })
    let arrived: Promise<void> | undefined

    return {
        ensureGuest,
        setName,
        arrive(arrival) {
            arrived ??= funnel.arrive({arrival}).then(() => undefined)
            return arrived
        },
        async beat() {
            await funnel.beat({})
        },
        async play(flag) {
            const {matchId} = await matches.play({flag})
            return matchId
        },
        async joinRoom(matchId, flag) {
            try {
                const {matchId: id} = await matches.joinRoom({matchId, flag})
                return {kind: "seated", id}
            } catch (e) {
                return seatingOf(e)
            }
        },
        async changeFlag(matchId, flag) {
            try {
                await matches.changeFlag({matchId, flag})
                return {kind: "seated", id: matchId}
            } catch (e) {
                return seatingOf(e)
            }
        },
        async rematch(matchId) {
            try {
                const {matchId: id} = await matches.rematch({matchId})
                return {kind: "seated", id}
            } catch (e) {
                return seatingOf(e)
            }
        },
        async listRooms() {
            const {rooms} = await matches.listRooms({})
            return rooms.map(listingOf)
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
        async dropBomb(matchId, tile) {
            try {
                const {bombs} = await matches.dropBomb({matchId, tile})
                return {kind: "dropped", bombs}
            } catch (e) {
                if (ConnectError.from(e).code === Code.FailedPrecondition) return {kind: "refused"}
                throw e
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
        async kick(matchId, guest) {
            await matches.kickPlayer({matchId, guest})
        },
        async sendMessage(matchId, text) {
            try {
                const {message} = await chat.sendMessage({matchId, text})
                return message === undefined ? {kind: "refused", failure: "failed"} : {kind: "sent", message: chatMessageOf(message)}
            } catch (e) {
                return {kind: "refused", failure: chatFailureOf(e)}
            }
        },
        async chatHistory(matchId) {
            const {messages} = await chat.getHistory({matchId})
            return messages.map(chatMessageOf)
        },
        listenChat(matchId, onMessage, onResumed) {
            return openStream(
                (signal) => chat.listenForMessages({matchId}, {signal, timeoutMs: NO_TIMEOUT}),
                (event) => {
                    if (event.event.case === "message") onMessage(chatMessageOf(event.event.value))
                },
                "chat",
                {onResumed, stopsOn: (e) => ConnectError.from(e).code === Code.Unauthenticated},
            )
        },
        async reportMessage(messageId) {
            await chat.reportMessage({messageId})
        },
        async stopCountdown(matchId) {
            await matches.stopCountdown({matchId})
        },
        async restartCountdown(matchId) {
            await matches.restartCountdown({matchId})
        },
        async startNow(matchId, bots) {
            try {
                await matches.startNow({matchId, bots})
                return {kind: "done"}
            } catch (e) {
                return orderingOf(e)
            }
        },
        async changeSettings(matchId, settings) {
            try {
                await matches.changeSettings({matchId, settings: wireSettingsOf(settings)})
                return {kind: "done"}
            } catch (e) {
                return orderingOf(e)
            }
        },
    }
}

export function chatMessageOf(message: WireChatMessage): ChatMessage {
    return {
        id: message.id,
        sentAt: message.sentAt?.toDate().getTime() ?? 0,
        guest: message.guest,
        name: message.name,
        text: message.text,
        mine: message.mine,
    }
}

export function chatFailureOf(e: unknown): ChatSendFailure {
    switch (ConnectError.from(e).code) {
        case Code.ResourceExhausted:
            return "rate-limited"
        case Code.InvalidArgument:
            return "rejected"
        case Code.PermissionDenied:
        case Code.NotFound:
            return "not-seated"
        default:
            return "failed"
    }
}

export function refusalOf(e: unknown): Refusal {
    const refused = ConnectError.from(e)
    if (refused.code === Code.ResourceExhausted) return "fast"
    if (refused.findDetails(HeldRefusal).length > 0) return "held"
    if (refused.findDetails(ReachRefusal).length > 0) return "reach"
    return "other"
}

// The call made at most once: a second ask while it runs, or after it answered, gets the same answer. A call that
// failed is made again on the next ask. ClickPlanet's session mint, kept pending the same way.
export function once<T>(call: () => Promise<T>): () => Promise<T> {
    let pending: Promise<T> | undefined
    return () => {
        pending ??= call().catch((e: unknown) => {
            pending = undefined
            throw e
        })
        return pending
    }
}

// A refused join or flag change, in the page's words. Anything but these three is an error.
export function seatingOf(e: unknown): Seating {
    switch (ConnectError.from(e).code) {
        case Code.ResourceExhausted:
            return {kind: "full"}
        case Code.FailedPrecondition:
            return {kind: "started"}
        case Code.NotFound:
            return {kind: "gone"}
        default:
            throw e
    }
}

export function orderingOf(e: unknown): Ordering {
    if (ConnectError.from(e).code === Code.FailedPrecondition) return {kind: "refused"}
    throw e
}

const DIFFICULTIES: Partial<Record<WireDifficulty, Difficulty>> = {
    [WireDifficulty.EASY]: "easy",
    [WireDifficulty.NORMAL]: "normal",
    [WireDifficulty.HARD]: "hard",
}

const WIRE_DIFFICULTIES: Record<Difficulty, WireDifficulty> = {
    easy: WireDifficulty.EASY,
    normal: WireDifficulty.NORMAL,
    hard: WireDifficulty.HARD,
}

const SIZES: Partial<Record<WireMapSize, MapSize>> = {
    [WireMapSize.TINY]: "tiny",
    [WireMapSize.SMALL]: "small",
    [WireMapSize.MEDIUM]: "medium",
    [WireMapSize.BIG]: "big",
    [WireMapSize.HUGE]: "huge",
}

const WIRE_SIZES: Record<MapSize, WireMapSize> = {
    tiny: WireMapSize.TINY,
    small: WireMapSize.SMALL,
    medium: WireMapSize.MEDIUM,
    big: WireMapSize.BIG,
    huge: WireMapSize.HUGE,
}

function msOf(duration: {seconds: bigint, nanos: number} | undefined): number {
    return duration === undefined ? 0 : Number(duration.seconds) * 1000 + Math.round(duration.nanos / 1e6)
}

export function wireSettingsOf(settings: Settings): RoomSettings {
    return new RoomSettings({
        matchLength: {seconds: BigInt(Math.round(settings.lengthMs / 1000))},
        seatCount: settings.seatCount,
        seatsPerNation: settings.seatsPerNation,
        botDifficulty: WIRE_DIFFICULTIES[settings.bots],
        mapSize: WIRE_SIZES[settings.size],
    })
}

export function offerOf(offer: SettingsOffer): Offer {
    return {
        lengthsMs: offer.matchLengths.map(msOf),
        plans: offer.seatPlans.map(({seatCount, seatsPerNation}) => ({seatCount, seatsPerNation})),
        difficulties: offer.botDifficulties.flatMap((each) => DIFFICULTIES[each] ?? []),
        sizes: offer.mapSizes.flatMap((each) => SIZES[each] ?? []),
    }
}

export function listingOf(room: Room): RoomListing {
    return {
        id: room.matchId,
        phase: PHASES[room.phase] ?? "countdown",
        countdownEndsAt: room.countdownEndsAt?.toDate(),
        seatCount: room.seatCount,
        seatsPerNation: room.seatsPerNation,
        lengthMs: msOf(room.matchLength),
        size: SIZES[room.mapSize] ?? "medium",
        stopped: room.stopped,
        nations: room.nations.map(({flag, humans}) => ({flag, humans})),
        humans: room.humans,
    }
}

export function updateOf(event: MatchEvent): MatchUpdate | undefined {
    switch (event.event.case) {
        case "state":
            return {kind: "state", match: matchOf(event.event.value)}
        case "tileTaken": {
            const {tile, owner, version, shields} = event.event.value
            return {kind: "take", take: {tile, owner, version: Number(version), shields}}
        }
        case "bombDropped": {
            const {tile, seat, version, cleared, struck, bombs} = event.event.value
            return {
                kind: "blast",
                blast: {tile, seat, version: Number(version), cleared, struck: struck.map(({tile, shields}) => ({tile, shields})), bombs},
            }
        }
        case "bombsGranted": {
            const {bombs, nextBombAt} = event.event.value
            return {kind: "grant", grant: {bombs, nextBombAt: nextBombAt?.toDate()}}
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

const REASONS: Partial<Record<WireEndReason, EndReason>> = {
    [WireEndReason.TIME_UP]: "time",
    [WireEndReason.LAST_STANDING]: "lastStanding",
}

export function matchOf(state: MatchState): Match {
    return {
        id: state.matchId,
        board: state.board,
        phase: PHASES[state.phase] ?? "countdown",
        countdownEndsAt: state.countdownEndsAt?.toDate(),
        endsAt: state.endsAt?.toDate(),
        nations: state.nations.map(({index, flag, capital, tiles, out}) => ({index, flag, capital, tiles, out})),
        seats: state.seats.map(({index, name, nation, bot, bombs, guest}) => ({index, name, nation, bot, bombs, guest})),
        seatCount: state.seatCount,
        seatsPerNation: state.seatsPerNation,
        lengthMs: msOf(state.matchLength),
        bots: DIFFICULTIES[state.botDifficulty] ?? "normal",
        size: SIZES[state.mapSize] ?? "medium",
        stopped: state.stopped,
        offer: state.offer === undefined ? undefined : offerOf(state.offer),
        you: state.you,
        owners: state.owners,
        shields: new Map(state.shields.map(({tile, shields}) => [tile, shields])),
        nextBombAt: state.nextBombAt?.toDate(),
        bombRadius: state.bombRadius,
        version: Number(state.version),
        owner: state.owner,
        kicked: state.kicked,
    }
}

export function resultOf(ended: MatchEnded): Result {
    return {
        reason: REASONS[ended.reason] ?? "time",
        winner: ended.winner,
        ranking: ended.ranking.map(({nation, tiles, flag}) => ({nation, tiles, flag})),
        seats: ended.seats.map(({seat, name, nation, bot, taken, nationRank, matchRank}) =>
            ({seat, name, nation, bot, taken, nationRank, matchRank})),
        you: ended.you,
    }
}
