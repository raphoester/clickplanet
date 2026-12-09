import {Code, ConnectError, createPromiseClient, type Interceptor, type PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import type {ChatMessage} from "../domain/chatLog.ts"
import type {Arrival} from "../domain/landing.ts"
import type {Blast, ChargeKind, Charges, Claim, EndReason, KnockOut, Loot, LootRules, Match, Phase, Placement, Refill, Result, Take} from "../domain/match.ts"
import {type ClickStock, now} from "@clickplanet/ui/clickBudget.ts"
import {isValidName, nameOf} from "../domain/names.ts"
import type {Difficulty, KnockOutLand, MapSize, Offer, Settings} from "../domain/roomSettings.ts"
import type {RoomListing} from "../domain/rooms.ts"
import {ChatService} from "../gen/grpc/chat/v1/chat_connect.ts"
import type {ChatMessage as WireChatMessage} from "../gen/grpc/chat/v1/chat_pb.ts"
import {FunnelService} from "../gen/grpc/funnel/v1/funnel_connect.ts"
import {GuestService} from "../gen/grpc/guests/v1/guests_connect.ts"
import {MatchService} from "../gen/grpc/matches/v1/matches_connect.ts"
import {
    ClickBudget,
    BotDifficulty as WireDifficulty,
    ChargeKind as WireChargeKind,
    type Charges as WireCharges,
    MapSize as WireMapSize,
    EndReason as WireEndReason,
    FullRefusal,
    HeldRefusal,
    KnockOut as WireKnockOut,
    type MatchEnded,
    type MatchEvent,
    type MatchState,
    Phase as WirePhase,
    RangeRefusal,
    ReachRefusal,
    type Room,
    RoomSettings,
    type SettingsOffer,
    type TileTaken,
    VirusRefusal,
} from "../gen/grpc/matches/v1/matches_pb.ts"
import {Restarts, restartInterceptor} from "@clickplanet/net/restarts.ts"
import {ConnectionHealth, connectionInterceptor, type ConnectionSource, followBrowser, outcomeOf} from "@clickplanet/net/connection.ts"
import {renewalInterceptor} from "@clickplanet/net/renewal.ts"
import {NO_TIMEOUT, openStream, retrying, retryingAtOnce, type Wakeups} from "@clickplanet/net/transport.ts"
import {localNameStore, type NameStore} from "./names.ts"
import {localTokenStore, sessionInterceptor, type TokenStore} from "./session.ts"
import {API_BASE_URL} from "./apiAddress.ts"

export type Guest = {id: string, name: string}

export type MatchUpdate =
    | {kind: "state", match: Match}
    | {kind: "take", take: Take}
    | {kind: "blast", blast: Blast}
    | {kind: "claim", claim: Claim}
    | {kind: "knockOut", knockOut: KnockOut}
    | {kind: "loot", loot: Loot}
    | {kind: "dropped", tiles: number[]}
    | {kind: "placement", placement: Placement}
    | {kind: "refill", refill: Refill}
    | {kind: "ended", result: Result}
    // The server's clock, on a heartbeat: how long the phase still runs.
    | {kind: "clock", leftMs: number}

// Why a click was refused, in the page's words: no click left, too many calls from this network, a tile out of reach,
// a tile already yours, an answer that never came (the click may have landed: the stream says), or else.
export type Refusal = "spent" | "limited" | "reach" | "held" | "lost" | "other"

// How a click went: refused or not, and the clicks the seat holds after it when the server told them.
export type Clicked = {refusal?: Refusal, budget?: ClickStock}

// How a bomb went: dropped, or refused: too far from your land, or else.
export type Bombing = {kind: "dropped"} | {kind: "refused", far: boolean}

// How a virus went: used, or refused: on your own land or a shield, or else.
export type Infecting = {kind: "used"} | {kind: "refused", refusal: "own" | "reach" | "other"}

// How a shield went: placed, or refused (a tile not yours, one at its cap, or no shield held), which the page says
// nothing of, as ClickPlanet's.
export type Shielding = {kind: "placed"} | {kind: "refused"}

// How a refill went: used, with the clicks the seat holds after it, or refused (clicks already full, or no refill
// held), which the page says nothing of, as ClickPlanet's: it checks the clicks itself before it asks.
export type Refilling = {kind: "refilled", budget?: ClickStock} | {kind: "refused"}

// The charge a click spends: none, a spread click or an enclosure.
export type ClickUse = "spread" | "enclose" | undefined

// How a join or a flag change went: a seat, no seat left for the flag, a match that plays already, no such room, or too
// many calls from this network.
export type Seating = {kind: "seated", id: string} | {kind: "full"} | {kind: "started"} | {kind: "gone"} | {kind: "limited"}

// How a leave went: out of the room, or refused because its match plays already.
export type Leaving = {kind: "left"} | {kind: "started"}

// How a chat message went: sent, or refused, in ClickPlanet's words: too fast, a bad text (a banned phrase among
// them, never saying which), no seat in the room (or kicked from it), or anything else.
export type ChatSending =
    | {kind: "sent", message: ChatMessage}
    | {kind: "refused", failure: ChatSendFailure}

export type ChatSendFailure = "rate-limited" | "rejected" | "not-seated" | "failed"

// How a new name went: taken, or refused by the rules.
export type Naming = {kind: "named", name: string} | {kind: "refused"}

export type Backends = {
    // Whether the server can be reached, as ClickPlanet's page tells it.
    connection: ConnectionSource
    // The guest, named as this browser last picked: made once per page, however many times it is asked.
    ensureGuest(): Promise<Guest>
    setName(name: string): Promise<Naming>
    // Told once per page, however many times it is called.
    arrive(arrival: Arrival): Promise<void>
    beat(): Promise<void>
    play(flag: string): Promise<string>
    joinRoom(matchId: string, flag: string): Promise<Seating>
    changeFlag(matchId: string, flag: string): Promise<Seating>
    leaveRoom(matchId: string): Promise<Leaving>
    rematch(matchId: string): Promise<Seating>
    listRooms(): Promise<RoomListing[]>
    currentMatch(): Promise<string | undefined>
    click(matchId: string, tile: number, use?: ClickUse): Promise<Clicked>
    dropBomb(matchId: string, tile: number): Promise<Bombing>
    useVirus(matchId: string, tile: number): Promise<Infecting>
    placeShield(matchId: string, tile: number): Promise<Shielding>
    useRefill(matchId: string): Promise<Refilling>
    // The room's match: its state whole first, and again each time the stream reopens (onResumed tells it, before
    // that state). onGone once the room is no more (closed, or the guest unknown): the stream has stopped for good.
    listen(matchId: string, onUpdate: (update: MatchUpdate) => void, on: MatchStreamEnds): () => void
    // The room's owner takes guest out of it for good.
    kick(matchId: string, guest: string): Promise<void>
    sendMessage(matchId: string, text: string): Promise<ChatSending>
    chatHistory(matchId: string): Promise<ChatMessage[]>
    // The room's new messages; onResumed after a reconnect, when the history is to be read again; onRemoved for a
    // message the operator removed.
    listenChat(
        matchId: string,
        onMessage: (message: ChatMessage) => void,
        onResumed: () => void,
        onRemoved?: (messageId: string) => void,
    ): () => void
    reportMessage(messageId: string): Promise<void>
    // The room's owner holds its countdown, or runs it again whole.
    stopCountdown(matchId: string): Promise<void>
    restartCountdown(matchId: string): Promise<void>
    // The room's owner starts its match with bots more.
    startNow(matchId: string, bots: number): Promise<Ordering>
    // The room's owner gives its next match these settings.
    changeSettings(matchId: string, settings: Settings): Promise<SettingsSaving>
}

// Three of the server's 5 s heartbeats (httpServer.streamHeartbeat) missed: the match's stream is dead.
export const MATCH_SILENCE_MS = 15_000

export type MatchStreamEnds = {onResumed: () => void, onGone: () => void}

// A match's events over ClickPlanet's stream. The server sends the match's state whole first each time it opens, so
// the stream reopens on every wake of the page: a match cannot wait ClickPlanet's minute of silence to learn its
// socket died while the page was put away. Every event carries the room's count: one past the last heard, or a
// heartbeat ahead of it, means the page missed an event, and the stream opens again for the whole state, as
// ClickPlanet reads its map again on a gap in its version.
export function listenToMatch(
    open: (signal: AbortSignal) => AsyncIterable<MatchEvent>,
    onUpdate: (update: MatchUpdate) => void,
    {onResumed, onGone}: MatchStreamEnds,
    wakeups?: Wakeups,
): () => void {
    let heard: number | undefined
    let stop = () => {}
    const reopened = () => {
        heard = undefined
        onResumed()
    }
    const start = () => openStream(
        open,
        (event) => {
            const seq = Number(event.seq)
            if (heard !== undefined && seq > heard + (event.event.case === "heartbeat" ? 0 : 1)) {
                console.warn(`[match] missed events: heard ${heard}, told ${seq}`)
                stop()
                reopened()
                stop = start()
                return
            }
            heard = Math.max(heard ?? 0, seq)
            const update = updateOf(event)
            if (update) onUpdate(update)
        },
        "match",
        {
            onResumed: reopened,
            stopsOn: (e) => [Code.NotFound, Code.Unauthenticated].includes(ConnectError.from(e).code),
            onStopped: onGone,
            reopenOnWake: true,
            silenceLimitMs: MATCH_SILENCE_MS,
            wakeups,
        },
    )
    stop = start()
    return () => stop()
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
    const connection = new ConnectionHealth()
    followBrowser(connection, window)
    const shared: Interceptor[] = [connectionInterceptor(connection), restartInterceptor(restarts)]
    const connect = (interceptors: Interceptor[]) =>
        createConnectTransport({baseUrl, interceptors, useBinaryFormat: true, defaultTimeoutMs: 5000})
    // The call that makes a guest goes around the renewal: it is the renewal.
    const newcomers: PromiseClient<typeof GuestService> = createPromiseClient(GuestService, connect(shared))
    const transport = connect([...shared, renewalInterceptor(() => renewGuest()), sessionInterceptor(tokens)])
    const guests: PromiseClient<typeof GuestService> = createPromiseClient(GuestService, transport)
    const funnel: PromiseClient<typeof FunnelService> = createPromiseClient(FunnelService, transport)
    const matches: PromiseClient<typeof MatchService> = createPromiseClient(MatchService, transport)
    const chat: PromiseClient<typeof ChatService> = createPromiseClient(ChatService, transport)

    const createGuest = async (): Promise<Guest> => {
        const {token, guest} = await newcomers.createGuest({})
        tokens.write(token)
        return {id: guest?.id ?? "", name: guest?.name ?? ""}
    }

    const readGuest = async (): Promise<Guest> => {
        if (tokens.read() === undefined) return createGuest()
        try {
            const {guest} = await retrying(() => guests.getGuest({}), "GetGuest")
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

    // A guest the server no longer knows in the middle of a page's life: a new one, named as the browser last picked.
    const renewGuest = async (): Promise<void> => {
        await createGuest()
        const kept = names.read()
        if (kept !== undefined) await setName(kept).catch(() => undefined)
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
        connection,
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
        async leaveRoom(matchId) {
            try {
                await matches.leaveRoom({matchId})
                return {kind: "left"}
            } catch (e) {
                return leavingOf(e)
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
            const {matchId} = await retrying(() => matches.getCurrentMatch({}), "GetCurrentMatch")
            return matchId
        },
        async click(matchId, tile, use) {
            try {
                const {budget} = await retryingAtOnce(
                    () => matches.click({matchId, tile, spread: use === "spread", enclose: use === "enclose"}),
                    `click ${tile}`,
                )
                return {budget: budgetOf(budget)}
            } catch (e) {
                return clickedOf(e)
            }
        },
        async dropBomb(matchId, tile) {
            try {
                await matches.dropBomb({matchId, tile})
                return {kind: "dropped"}
            } catch (e) {
                return bombingOf(e)
            }
        },
        async useVirus(matchId, tile) {
            try {
                await matches.useVirus({matchId, tile})
                return {kind: "used"}
            } catch (e) {
                return infectingOf(e)
            }
        },
        async placeShield(matchId, tile) {
            try {
                // Sent once, as ClickPlanet's: a second send after an answer lost could spend a second shield.
                await matches.placeShield({matchId, tile})
                return {kind: "placed"}
            } catch (e) {
                return shieldingOf(e)
            }
        },
        async useRefill(matchId) {
            try {
                // Sent once, as ClickPlanet's: a second send after an answer lost could spend a second refill.
                const {budget} = await matches.useRefill({matchId})
                return {kind: "refilled", budget: budgetOf(budget)}
            } catch (e) {
                return refillingOf(e)
            }
        },
        listen(matchId, onUpdate, on) {
            return listenToMatch((signal) => matches.listenForEvents({matchId}, {signal, timeoutMs: NO_TIMEOUT}), onUpdate, on)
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
            const {messages} = await retrying(() => chat.getHistory({matchId}), "GetHistory")
            return messages.map(chatMessageOf)
        },
        listenChat(matchId, onMessage, onResumed, onRemoved) {
            return openStream(
                (signal) => chat.listenForMessages({matchId}, {signal, timeoutMs: NO_TIMEOUT}),
                (event) => {
                    if (event.event.case === "message") onMessage(chatMessageOf(event.event.value))
                    if (event.event.case === "messageRemoved") onRemoved?.(event.event.value.messageId)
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
                return settingsSavingOf(e)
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

// The server says ResourceExhausted for two things: a seat with no click left, which carries the seat's ClickBudget,
// and a network over its rate limit, which carries nothing.
export function refusalOf(e: unknown): Refusal {
    if (outcomeOf(e) === "missed") return "lost"
    const refused = ConnectError.from(e)
    if (refused.code === Code.ResourceExhausted) return refused.findDetails(ClickBudget).length > 0 ? "spent" : "limited"
    if (refused.findDetails(HeldRefusal).length > 0) return "held"
    if (refused.findDetails(ReachRefusal).length > 0) return "reach"
    return "other"
}

// A refused click, with the clicks the seat holds when it was refused for having none.
export function clickedOf(e: unknown): Clicked {
    const [budget] = ConnectError.from(e).findDetails(ClickBudget)
    return {refusal: refusalOf(e), budget: budgetOf(budget)}
}

// The server's budget read on the page's clock, as ClickPlanet's.
export function budgetOf(budget: ClickBudget | undefined): ClickStock | undefined {
    if (budget === undefined) return undefined
    return {tokens: budget.tokens, capacity: budget.capacity, perSecond: budget.refillPerSecond, readAt: now()}
}

// A refused bomb: too far from the bomber's land, or else. Anything but a FailedPrecondition is an error.
export function bombingOf(e: unknown): Bombing {
    const refused = ConnectError.from(e)
    if (refused.code === Code.FailedPrecondition) return {kind: "refused", far: refused.findDetails(RangeRefusal).length > 0}
    throw e
}

export function infectingOf(e: unknown): Infecting {
    const refused = ConnectError.from(e)
    if (refused.findDetails(VirusRefusal).length > 0) return {kind: "refused", refusal: "own"}
    if (refused.findDetails(ReachRefusal).length > 0) return {kind: "refused", refusal: "reach"}
    if (refused.code === Code.FailedPrecondition) return {kind: "refused", refusal: "other"}
    throw e
}

export function shieldingOf(e: unknown): Shielding {
    const refused = ConnectError.from(e)
    if (refused.code === Code.FailedPrecondition || refused.code === Code.NotFound) return {kind: "refused"}
    throw e
}

export function refillingOf(e: unknown): Refilling {
    const refused = ConnectError.from(e)
    if (refused.code === Code.FailedPrecondition || refused.code === Code.NotFound) return {kind: "refused"}
    throw e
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

// A refused join or flag change, in the page's words. Anything but these is an error. The server says
// ResourceExhausted for two things: no seat, which carries a FullRefusal, and a network over its rate limit, which
// carries nothing.
export function seatingOf(e: unknown): Seating {
    const refused = ConnectError.from(e)
    switch (refused.code) {
        case Code.ResourceExhausted:
            return refused.findDetails(FullRefusal).length > 0 ? {kind: "full"} : {kind: "limited"}
        case Code.FailedPrecondition:
            return {kind: "started"}
        case Code.NotFound:
            return {kind: "gone"}
        default:
            throw e
    }
}

// A refused leave: a match that plays already. No seat or no room there leaves nothing behind. Anything else is an error.
export function leavingOf(e: unknown): Leaving {
    switch (ConnectError.from(e).code) {
        case Code.FailedPrecondition:
            return {kind: "started"}
        case Code.PermissionDenied:
        case Code.NotFound:
            return {kind: "left"}
        default:
            throw e
    }
}

// A refused save of the settings: the room's refusal, or the rooms' rate limit. Anything else is thrown.
export type SettingsSaving = {kind: "done"} | {kind: "refused"} | {kind: "limited"}

export function settingsSavingOf(e: unknown): SettingsSaving {
    switch (ConnectError.from(e).code) {
        case Code.FailedPrecondition:
            return {kind: "refused"}
        case Code.ResourceExhausted:
            return {kind: "limited"}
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

const KNOCK_OUTS: Partial<Record<WireKnockOut, KnockOutLand>> = {
    [WireKnockOut.BLANK]: "blank",
    [WireKnockOut.TAKER]: "taker",
}

const WIRE_KNOCK_OUTS: Record<KnockOutLand, WireKnockOut> = {
    blank: WireKnockOut.BLANK,
    taker: WireKnockOut.TAKER,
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
        knockOut: WIRE_KNOCK_OUTS[settings.knockOut],
    })
}

export function offerOf(offer: SettingsOffer): Offer {
    return {
        lengthsMs: offer.matchLengths.map(msOf),
        plans: offer.seatPlans.map(({seatCount, seatsPerNation}) => ({seatCount, seatsPerNation})),
        difficulties: offer.botDifficulties.flatMap((each) => DIFFICULTIES[each] ?? []),
        sizes: offer.mapSizes.flatMap((each) => SIZES[each] ?? []),
        knockOuts: offer.knockOuts.flatMap((each) => KNOCK_OUTS[each] ?? []),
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
        case "tileTaken":
            return {kind: "take", take: takeOf(event.event.value)}
        case "bombDropped": {
            const {tile, seat, version, cleared, struck, bombs, cut} = event.event.value
            return {
                kind: "blast",
                blast: {tile, seat, version: Number(version), cleared, struck: struck.map(({tile, shields}) => ({tile, shields})), bombs, cut},
            }
        }
        case "tilesClaimed": {
            const {kind, seat, tile, version, tiles, infected, ended, charges, cut} = event.event.value
            const claimed = KINDS[kind]
            if (claimed === undefined) return undefined
            return {
                kind: "claim",
                claim: {
                    kind: claimed, seat, tile, version: Number(version), takes: tiles.map(takeOf), infected, ended,
                    charges: chargesOf(charges), cut,
                },
            }
        }
        case "knockedOut": {
            const {nation, by, seat, tile, version, taken, cleared, cut} = event.event.value
            return {kind: "knockOut", knockOut: {nation, by, seat, tile, version: Number(version), taken, cleared, cut}}
        }
        case "boxLooted": {
            const {tile, seat, kind, gained, charges} = event.event.value
            const looted = KINDS[kind]
            if (looted === undefined) return undefined
            return {kind: "loot", loot: {tile, seat, kind: looted, gained, charges: chargesOf(charges)}}
        }
        case "boxesDropped":
            return {kind: "dropped", tiles: event.event.value.tiles}
        case "shieldPlaced": {
            const {tile, seat, version, shields, charges} = event.event.value
            return {kind: "placement", placement: {tile, seat, version: Number(version), shields, charges: chargesOf(charges)}}
        }
        case "refillUsed": {
            const {seat, charges} = event.event.value
            return {kind: "refill", refill: {seat, charges: chargesOf(charges)}}
        }
        case "ended":
            return {kind: "ended", result: resultOf(event.event.value)}
        case "heartbeat": {
            const {timeLeft} = event.event.value
            return timeLeft === undefined ? undefined : {kind: "clock", leftMs: msOf(timeLeft)}
        }
        default:
            return undefined
    }
}

function takeOf({tile, owner, seat, version, shields, cut}: TileTaken): Take {
    return {tile, owner, seat, version: Number(version), shields, cut}
}

const KINDS: Partial<Record<WireChargeKind, ChargeKind>> = {
    [WireChargeKind.SPREAD]: "spread",
    [WireChargeKind.ENCLOSE]: "enclose",
    [WireChargeKind.VIRUS]: "virus",
    [WireChargeKind.BOMB]: "bomb",
    [WireChargeKind.SHIELD]: "shield",
    [WireChargeKind.REFILL]: "refill",
}

export function chargesOf(charges: WireCharges | undefined): Charges {
    return {
        refill: charges?.refills ?? 0,
        spread: charges?.spreadClicks ?? 0,
        enclose: charges?.enclosures ?? 0,
        shield: charges?.shields ?? 0,
        virus: charges?.viruses ?? 0,
        bomb: charges?.bombs ?? 0,
    }
}

function lootRulesOf(state: MatchState): LootRules {
    return {
        bombRange: state.loot?.bombRange ?? 0,
        bombRings: state.loot?.bombRings ?? 0,
        held: chargesOf(state.loot?.held),
        shieldPerTile: state.loot?.shieldPerTile ?? 0,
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

// The phase's end on this device's clock, from the server's time left: a wrong clock on the device shows the right
// timer. A server that tells no time left leaves its own times.
export function matchOf(state: MatchState, now: number = Date.now()): Match {
    const phase = PHASES[state.phase] ?? "countdown"
    const end = state.timeLeft === undefined ? undefined : new Date(now + msOf(state.timeLeft))
    return {
        id: state.matchId,
        board: state.board,
        phase,
        countdownEndsAt: phase === "countdown" && end !== undefined ? end : state.countdownEndsAt?.toDate(),
        endsAt: phase === "playing" && end !== undefined ? end : state.endsAt?.toDate(),
        nations: state.nations.map(({index, flag, capital, tiles, out}) => ({index, flag, capital, tiles, out})),
        seats: state.seats.map(({index, name, nation, bot, charges, guest, owner}) =>
            ({index, name, nation, bot, charges: chargesOf(charges), guest, owner})),
        seatCount: state.seatCount,
        seatsPerNation: state.seatsPerNation,
        lengthMs: msOf(state.matchLength),
        bots: DIFFICULTIES[state.botDifficulty] ?? "normal",
        size: SIZES[state.mapSize] ?? "medium",
        knockOut: KNOCK_OUTS[state.knockOut] ?? "blank",
        stopped: state.stopped,
        offer: state.offer === undefined ? undefined : offerOf(state.offer),
        you: state.you,
        owners: state.owners,
        shields: new Map(state.shields.map(({tile, shields}) => [tile, shields])),
        bombRadius: state.bombRadius,
        loot: lootRulesOf(state),
        boxes: new Set(state.boxes),
        infected: new Set(state.infected),
        version: Number(state.version),
        owner: state.owner,
        kicked: state.kicked,
        budget: budgetOf(state.budget),
        enemyCost: state.enemyClickCost || 1,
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
