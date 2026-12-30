import {
    ChatAnnouncement,
    ChatBlockedError,
    ChatClashRooms,
    ChatFlagRooms,
    ClashFact,
    ChatHistory,
    ChatHistoryGetter,
    ChatListener,
    ChatMessage,
    ChatMessageGoneError,
    ChatMutedError,
    ChatNoSessionError,
    ChatNotInRoomError,
    ChatQuote,
    ChatRateLimitedError,
    ChatReactor,
    ChatRejectedError,
    ChatSeenMarker,
    ChatSender,
    Gif,
    OutgoingMessage,
    OutgoingReaction,
    PodiumPlace,
    ReactionCount,
    ReactionsChange,
    RoomAccess,
} from "./chat.ts";
import {
    Announcement as AnnouncementPb,
    ChatEvent,
    ChatMessage as ChatMessagePb,
    Gif as GifPb,
    MuteKind as MuteKindPb,
    MuteRefusal,
    Quote as QuotePb,
    ReactionCount as ReactionCountPb,
} from "../gen/grpc/chat/v1/chat_pb.ts";
import {ChatService} from "../gen/grpc/chat/v1/chat_connect.ts";
import {CosmeticService} from "../gen/grpc/shop/v1/cosmetics_connect.ts";
import {Code, ConnectError, PromiseClient} from "@connectrpc/connect";
import {NO_TIMEOUT, openStream, retrying} from "@clickplanet/net/transport.ts";
import {SESSION_HEADER, SessionProvider, withClickSession} from "./session.ts";
import {FlagMissionOrder} from "./missions.ts";
import {Game} from "./minigames.ts";
import {CLASH_GAMES} from "./clashes.ts";
import {emoteByText} from "../app/chat/emotes.ts";

// The room a call names: none for the World.
type Room = {flagRoom?: string, clashRoom?: string}

const WORLD: Room = {flagRoom: ""}

export class ChatServiceBackend implements ChatSender, ChatHistoryGetter, ChatListener, ChatReactor, ChatSeenMarker, ChatFlagRooms, ChatClashRooms {
    constructor(
        private client: PromiseClient<typeof ChatService>,
        private readonly session: SessionProvider,
        private readonly keepalive: PromiseClient<typeof ChatService>,
        private readonly cosmetics?: Pick<PromiseClient<typeof CosmeticService>, "sendEmote">,
        private readonly room: Room = WORLD,
    ) {
    }

    public flagRoom(flag: string): ChatServiceBackend {
        return new ChatServiceBackend(this.client, this.session, this.keepalive, this.cosmetics, {flagRoom: flag})
    }

    public clashRoom(clashId: string): ChatServiceBackend {
        return new ChatServiceBackend(this.client, this.session, this.keepalive, this.cosmetics, {clashRoom: clashId})
    }

    public async sendMessage(message: OutgoingMessage): Promise<ChatMessage> {
        try {
            const request = {
                countryId: message.countryCode,
                body: message.gif ? {case: "gif", value: message.gif} as const : {case: "text", value: message.text} as const,
                replyToMessageId: message.replyTo,
                ...this.room,
            }
            const cosmetics = this.cosmetics
            const packId = message.emote && emoteByText.get(message.text)?.design
            if (message.emote && (!cosmetics || !packId)) throw new ChatRejectedError()
            const res = await this.authenticated<{message?: ChatMessagePb}>(headers => packId && cosmetics
                ? cosmetics.sendEmote({packId, message: request}, {headers})
                : this.client.sendMessage(request, {headers}))

            if (!res.message) throw new ChatRejectedError()

            return decodedMessage(res.message)
        } catch (e) {
            throw translate(e)
        }
    }

    public async react(reaction: OutgoingReaction): Promise<ReactionsChange> {
        try {
            const res = await this.authenticated((headers) => this.client.react({
                messageId: reaction.messageId,
                reaction: reaction.reaction,
                on: reaction.on,
            }, {headers}))

            return {
                messageId: reaction.messageId,
                reactions: res.reactions.map(decodedCount),
                version: Number(res.version),
            }
        } catch (e) {
            throw translate(e)
        }
    }

    private authenticated<T>(call: (headers: Headers) => Promise<T>): Promise<T> {
        return withClickSession(this.session, call, cause => new ChatNoSessionError({cause}))
    }

    public async getHistory(signal?: AbortSignal): Promise<ChatHistory> {
        const identity = await this.session.identity()
        const read = (token?: string) => {
            const headers = new Headers()
            if (token) headers.set(SESSION_HEADER, token)
            return retrying(() => this.client.getHistory({...this.room}, {signal, headers}), "chat history", signal)
        }

        try {
            const res = await read(identity).catch(async e => {
                if (signal?.aborted || !identity || !unauthenticated(e)) throw e
                const replacement = await this.session.recoverIdentity?.(identity)
                if (!replacement || replacement === identity) throw e
                return read(replacement)
            })

            const seenUntil = Number(res.seenUntilUnixMs)
            return {
                messages: res.messages.map(decodedMessage),
                announcements: res.announcements.flatMap(announcement => decodedAnnouncement(announcement) ?? []),
                seenUntil: seenUntil > 0 ? seenUntil : undefined,
                mayWrite: res.mayWrite,
                closed: res.closed,
            }
        } catch (e) {
            throw translate(e)
        }
    }

    // The token in hand and no resume: it also goes out as the page closes, with no time for a call first.
    public async markSeen(until: number): Promise<void> {
        const headers = new Headers()
        const identity = this.session.heldIdentity()
        if (identity) headers.set(SESSION_HEADER, identity)

        try {
            await this.keepalive.markSeen({seenUntilUnixMs: BigInt(Math.floor(until)), ...this.room}, {headers})
        } catch (e) {
            throw translate(e)
        }
    }

    public listenForMessages(
        callback: (message: ChatMessage) => void,
        onReactions?: (change: ReactionsChange) => void,
        onAnnouncement?: (announcement: ChatAnnouncement) => void,
        onResumed?: () => void,
        onRemoved?: (messageId: string) => void,
        onLeft?: () => void,
        onAccess?: (access: RoomAccess) => void,
    ): () => void {
        // A stream can be the first call on a new network. Only try one silent resume until it speaks again.
        let triedResume = false
        let heard = false
        const recover = async (rejected: string) => {
            if (triedResume) return
            triedResume = true
            await this.session.recoverIdentity?.(rejected)
        }
        return openStream(
            (signal) => this.room === WORLD
                ? this.client.listenForEvents({}, {signal, timeoutMs: NO_TIMEOUT})
                : this.roomEvents(signal, recover),
            (event) => {
                // openStream reports gaps only after it has delivered at least one event.
                if (!heard && triedResume) onResumed?.()
                heard = true
                triedResume = false
                const message = messageOf(event)
                if (message) callback(message)
                const change = reactionsOf(event)
                if (change) onReactions?.(change)
                const announcement = announcementOf(event)
                if (announcement) onAnnouncement?.(announcement)
                const removed = removedOf(event)
                if (removed !== undefined) onRemoved?.(removed)
                const access = accessOf(event)
                if (access) onAccess?.(access)
            },
            "chat",
            {onResumed, stopsOn: notInRoom, onStopped: onLeft},
        )
    }

    private async* roomEvents(signal: AbortSignal, recover: (rejected: string) => Promise<void>): AsyncIterable<ChatEvent> {
        const headers = new Headers()
        const identity = await this.session.identity()
        if (identity) headers.set(SESSION_HEADER, identity)

        try {
            yield* this.client.listenForEvents({...this.room}, {signal, headers, timeoutMs: NO_TIMEOUT})
        } catch (e) {
            if (!signal.aborted && identity && unauthenticated(e)) await recover(identity)
            throw e
        }
    }
}

function unauthenticated(e: unknown): boolean {
    return e instanceof ConnectError && e.code === Code.Unauthenticated
}

function notInRoom(e: unknown): boolean {
    return e instanceof ConnectError && e.code === Code.FailedPrecondition
}

function translate(e: unknown): unknown {
    if (!(e instanceof ConnectError)) return e

    switch (e.code) {
        case Code.FailedPrecondition:
            return new ChatNotInRoomError({cause: e})
        case Code.ResourceExhausted:
            return new ChatRateLimitedError({cause: e})
        case Code.PermissionDenied: {
            const muted = e.findDetails(MuteRefusal)[0]
            if (muted) {
                const kind = muted.kind === MuteKindPb.GIFS ? 'gifs' : 'chat'
                return new ChatMutedError(Number(muted.mutedUntilUnixMs), kind, {cause: e})
            }
            return new ChatBlockedError({cause: e})
        }
        case Code.InvalidArgument:
            return new ChatRejectedError({cause: e})
        case Code.NotFound:
            return new ChatMessageGoneError({cause: e})
        case Code.Unauthenticated:
            return new ChatNoSessionError({cause: e})
        default:
            return e
    }
}

export function messageOf(event: ChatEvent): ChatMessage | undefined {
    if (event.event.case !== "message") return undefined

    return decodedMessage(event.event.value)
}

export function decodedMessage(message: ChatMessagePb): ChatMessage {
    return {
        id: message.id,
        sentAt: Number(message.sentAtUnixMs),
        authorAccountId: message.authorAccountId,
        countryCode: message.countryId,
        ...saidIn(message.body),
        emote: message.emote,
        reactions: message.reactions.map(decodedCount),
        reactionsVersion: Number(message.reactionsVersion),
        replyTo: decodedQuote(message.replyTo),
        removed: message.removed,
    }
}

// Neither for a removed message.
function saidIn(body: ChatMessagePb["body"] | QuotePb["body"]): {text: string, gif?: Gif} {
    switch (body.case) {
        case "text":
            return {text: body.value}
        case "gif":
            return {text: "", gif: decodedGif(body.value)}
        case undefined:
            return {text: ""}
    }
}

function decodedGif(gif: GifPb): Gif | undefined {
    if (gif.url === "") return undefined

    return {url: gif.url, width: gif.width, height: gif.height}
}

function decodedQuote(quote: QuotePb | undefined): ChatQuote | undefined {
    if (!quote || quote.messageId === "") return undefined

    return {
        messageId: quote.messageId,
        authorAccountId: quote.authorAccountId,
        ...saidIn(quote.body),
        removed: quote.removed,
    }
}

export function reactionsOf(event: ChatEvent): ReactionsChange | undefined {
    if (event.event.case !== "reactions") return undefined

    return {
        messageId: event.event.value.messageId,
        reactions: event.event.value.reactions.map(decodedCount),
        version: Number(event.event.value.version),
    }
}

export function accessOf(event: ChatEvent): RoomAccess | undefined {
    if (event.event.case !== "access") return undefined
    return {mayWrite: event.event.value.mayWrite, closed: event.event.value.closed}
}

export function removedOf(event: ChatEvent): string | undefined {
    if (event.event.case !== "messageRemoved") return undefined

    return event.event.value.messageId
}

export function announcementOf(event: ChatEvent): ChatAnnouncement | undefined {
    if (event.event.case !== "announcement") return undefined

    return decodedAnnouncement(event.event.value)
}

export function decodedAnnouncement(announcement: AnnouncementPb): ChatAnnouncement | undefined {
    let payload: unknown
    try {
        payload = JSON.parse(announcement.payload)
    } catch {
        return undefined
    }
    if (typeof payload !== "object" || payload === null) return undefined
    const values = payload as Record<string, unknown>

    switch (announcement.kind) {
        case "bomb":
            if (typeof values.country !== "string" || values.country === "") return undefined
            return {
                kind: "bomb",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                country: values.country,
                ground: typeof values.ground === "string" && values.ground !== "" ? values.ground : undefined,
                landmass: typeof values.landmass === "number" && values.landmass > 0 ? values.landmass : undefined,
                tile: typeof values.tile === "number" && values.tile > 0 ? values.tile : undefined,
                cleared: typeof values.cleared === "number" ? values.cleared : 0,
                ...groundsOf(values.grounds),
                ...(typeof values.name === "string" && values.name !== "" ? {name: values.name} : {}),
                ...(typeof values.fish === "number" && values.fish > 0 ? {fish: values.fish} : {}),
            }
        case "mute":
            if (typeof values.name !== "string" || values.name === "") return undefined
            if (typeof values.seconds !== "number" || !(values.seconds > 0)) return undefined
            return {
                kind: "mute",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                name: values.name,
                muteKind: values.kind === "gifs" ? "gifs" : "chat",
                seconds: values.seconds,
            }
        case "fortify":
            if (typeof values.country !== "string" || values.country === "") return undefined
            if (typeof values.landmass !== "number" || typeof values.tiles !== "number") return undefined
            return {
                kind: "fortify",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                country: values.country,
                ground: typeof values.ground === "string" ? values.ground : "",
                landmass: values.landmass,
                province: typeof values.province === "number" && values.province > 0 ? values.province : undefined,
                tiles: values.tiles,
            }
        case "round":
            if (typeof values.number !== "number" || !(values.number > 0)) return undefined
            if (!Array.isArray(values.podium)) return undefined
            return {
                kind: "round",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                number: values.number,
                finale: values.finale === true,
                own: values.own === true,
                times: typeof values.times === "number" && values.times > 0 ? values.times : 1,
                podium: values.podium.filter(isPodiumPlace),
            }
        case "champion": {
            if (typeof values.season !== "number" || !(values.season >= 0)) return undefined
            if (!Array.isArray(values.countries)) return undefined
            const countries = values.countries.filter((country): country is string => typeof country === "string" && country !== "")
            if (countries.length === 0) return undefined
            return {
                kind: "champion",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                season: values.season,
                countries,
            }
        }
        case "flag_mission":
            if (typeof values.country !== "string" || values.country === "") return undefined
            if (typeof values.points !== "number" || !(values.points > 0)) return undefined
            return {
                kind: "flag_mission",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                country: values.country,
                points: values.points,
                order: flagMissionOrderOf(values),
            }
        case "knock_out":
            if (typeof values.country !== "string" || values.country === "") return undefined
            if (typeof values.by !== "string" || values.by === "") return undefined
            return {
                kind: "knock_out",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                country: values.country,
                by: values.by,
            }
        case "rally":
            if (typeof values.name !== "string" || values.name === "") return undefined
            if (typeof values.country !== "string" || values.country === "") return undefined
            return {
                kind: "rally",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                name: values.name,
                country: values.country,
                ground: typeof values.ground === "string" && values.ground !== "" ? values.ground : undefined,
                landmass: typeof values.landmass === "number" && values.landmass > 0 ? values.landmass : undefined,
            }
        case "move":
            if (typeof values.name !== "string" || values.name === "") return undefined
            if (typeof values.country !== "string" || values.country === "") return undefined
            if (typeof values.tiles !== "number" || !(values.tiles >= 0)) return undefined
            return {
                kind: "move",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                name: values.name,
                country: values.country,
                tiles: values.tiles,
            }
        case "clash_opened":
            if (typeof values.clash !== "string" || values.clash === "") return undefined
            if (typeof values.name !== "string" || values.name === "") return undefined
            if (typeof values.country !== "string" || values.country === "") return undefined
            if (typeof values.board !== "string" || typeof values.province !== "number" || !(values.province > 0)) return undefined
            if (typeof values.count !== "number" || !(values.count >= 0)) return undefined
            return {
                kind: "clash_opened",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                clashId: values.clash,
                name: values.name,
                country: values.country,
                board: values.board,
                province: values.province,
                count: values.count,
            }
        case "clash_ended":
            if (typeof values.winner !== "string" || values.winner === "") return undefined
            if (typeof values.board !== "string" || typeof values.province !== "number" || !(values.province > 0)) return undefined
            if (typeof values.tiles !== "number" || !(values.tiles >= 0)) return undefined
            return {
                kind: "clash_ended",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                winner: values.winner,
                board: values.board,
                province: values.province,
                tiles: values.tiles,
            }
        case "clash_fact": {
            const fact = clashFactOf(values)
            return fact && {kind: "clash_fact", id: announcement.id, announcedAt: Number(announcement.announcedAtUnixMs), ...fact}
        }
        case "board_switched": {
            if (typeof values.fromTiles !== "number" || !(values.fromTiles > 0)) return undefined
            if (typeof values.toTiles !== "number" || !(values.toTiles > 0)) return undefined
            return {
                kind: "board_switched",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                times: Math.round(values.toTiles / values.fromTiles),
            }
        }
        case "tsunami": {
            if (typeof values.country !== "string" || values.country === "") return undefined
            const {grounds} = groundsOf(values.grounds)
            if (grounds === undefined) return undefined
            return {
                kind: "tsunami",
                id: announcement.id,
                announcedAt: Number(announcement.announcedAtUnixMs),
                country: values.country,
                grounds,
            }
        }
        default:
            return undefined
    }
}

function gameOf(value: unknown): Game | undefined {
    return CLASH_GAMES.find((game) => game === value)
}

function clashFactOf(values: Record<string, unknown>): ClashFact | undefined {
    const name = typeof values.name === "string" && values.name !== "" ? values.name : undefined
    const country = typeof values.country === "string" && values.country !== "" ? values.country : undefined
    switch (values.fact) {
        case "joined":
            return name && country ? {fact: "joined", name, country} : undefined
        case "left":
            if (!name) return undefined
            return {fact: "left", name, reason: values.reason === "allegiance_changed" ? "allegiance_changed" : "chose"}
        case "kicked":
            return name ? {fact: "kicked", name} : undefined
        case "bet": {
            const bet = values.bet as {from?: unknown, to?: unknown} | undefined
            if (!name || typeof bet?.from !== "number" || typeof bet.to !== "number") return undefined
            return {fact: "bet", name, from: bet.from, to: bet.to}
        }
        case "rules": {
            const rules = values.rules as {fromGame?: unknown, toGame?: unknown, fromTeam?: unknown, toTeam?: unknown} | undefined
            const fromGame = gameOf(rules?.fromGame)
            const toGame = gameOf(rules?.toGame)
            if (!fromGame || !toGame || typeof rules?.fromTeam !== "number" || typeof rules.toTeam !== "number") return undefined
            return {fact: "rules", fromGame, toGame, fromTeam: rules.fromTeam, toTeam: rules.toTeam}
        }
        case "locked":
            return {fact: "locked"}
        case "won":
            return country ? {fact: "won", country} : undefined
        case "cancelled":
            return {fact: "cancelled", reason: typeof values.reason === "string" ? values.reason : ""}
    }
    return undefined
}

// The mission done, so its progress is its goal.
function flagMissionOrderOf(values: Record<string, unknown>): FlagMissionOrder | undefined {
    if (typeof values.goal !== "number" || !(values.goal > 0)) return undefined
    switch (values.mission) {
        case "take_in":
            if (typeof values.ground !== "string" || values.ground === "") return undefined
            return {kind: "takeIn", country: values.ground, goal: values.goal, taken: values.goal}
        case "break_shields":
            if (typeof values.rival !== "string" || values.rival === "") return undefined
            return {kind: "breakShields", country: values.rival, goal: values.goal, reached: values.goal}
        default:
            return undefined
    }
}

function isPodiumPlace(value: unknown): value is PodiumPlace {
    if (typeof value !== "object" || value === null) return false
    const place = value as Record<string, unknown>
    return typeof place.country === "string" && place.country !== ""
        && typeof place.rank === "number" && place.rank > 0
        && typeof place.points === "number" && place.points > 0
}

function decodedCount(count: ReactionCountPb): ReactionCount {
    return {reaction: count.reaction, count: count.count, mine: count.mine, reactorAccountIds: count.reactorAccountIds}
}

function groundsOf(value: unknown): {grounds?: string[]} {
    const grounds = Array.isArray(value) ? value.filter((ground): ground is string => typeof ground === "string" && ground !== "") : []
    return grounds.length > 0 ? {grounds} : {}
}
