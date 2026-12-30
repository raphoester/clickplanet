import {Reaction} from "../gen/grpc/chat/v1/chat_pb.ts";
import {FlagMissionOrder} from "./missions.ts";
import {Game} from "./minigames.ts";

export {Reaction}

export const MAX_TEXT_LENGTH = 280

export const GUEST_PREFIX = "guest_"

export {countRunes} from "@clickplanet/ui/chat/chatLog.ts"

// At the address KLIPY gave: its terms forbid rewriting it.
export type Gif = {
    url: string
    width: number
    height: number
}

// Its author's name, color and crown are the nameplates', by authorAccountId: empty for a message kept before accounts.
export type ChatMessage = {
    id: string
    sentAt: number
    authorAccountId: string
    countryCode: string
    text: string
    emote?: boolean
    reactions: ReactionCount[]
    reactionsVersion: number
    replyTo?: ChatQuote
    removed?: boolean
    // A message shows a text or a GIF, never both.
    gif?: Gif
}

export type ChatQuote = {
    messageId: string
    authorAccountId: string
    text: string
    removed?: boolean
    gif?: Gif
}

export type ChatAnnouncement = BombAnnouncement | MuteAnnouncement | RoundAnnouncement | FortifyAnnouncement | ChampionAnnouncement
    | FlagMissionAnnouncement | KnockOutAnnouncement | RallyAnnouncement | WorldGrewAnnouncement | TsunamiAnnouncement
    | MoveAnnouncement | ClashOpenedAnnouncement | ClashEndedAnnouncement | ClashFactAnnouncement

export type BombAnnouncement = {
    kind: "bomb"
    id: string
    announcedAt: number
    country: string
    ground?: string
    landmass?: number
    tile?: number
    cleared: number
    // A wave's, on a line told before the tsunami had a line of its own: the grounds its water reached, most tiles first.
    grounds?: string[]
    // Who dropped it, and a bomb at sea's fish: none on a line told before the fish.
    name?: string
    fish?: number
}

export type FortifyAnnouncement = {
    kind: "fortify"
    id: string
    announcedAt: number
    country: string
    ground: string
    // The landmass the province is inside. A line kept from before fortify played on provinces (2026-11-18) names no
    // province: it fortified the landmass.
    landmass: number
    province: number | undefined
    tiles: number
}

export type MuteAnnouncement = {
    kind: "mute"
    id: string
    announcedAt: number
    name: string
    // What the mute takes away. A line kept before kinds is the whole chat's.
    muteKind: MuteKind
    seconds: number
}

export type PodiumPlace = {
    country: string
    rank: number
    points: number
}

export type RoundAnnouncement = {
    kind: "round"
    id: string
    announcedAt: number
    number: number
    finale: boolean
    own: boolean
    times: number
    podium: PodiumPlace[]
}

export type ChampionAnnouncement = {
    kind: "champion"
    id: string
    announcedAt: number
    season: number
    countries: string[]
}

// Told in the World and in the flag's own room.
export type FlagMissionAnnouncement = {
    kind: "flag_mission"
    id: string
    announcedAt: number
    country: string
    points: number
    // None for a kind of flag mission this build does not know: the line only says it was done.
    order?: FlagMissionOrder
}

// A knock-out: by took the capital of country.
export type KnockOutAnnouncement = {
    kind: "knock_out"
    id: string
    announcedAt: number
    country: string
    by: string
}

// A rally a player of country called on a landmass: told in the flag's room, which the World shows too.
export type RallyAnnouncement = {
    kind: "rally"
    id: string
    announcedAt: number
    name: string
    country: string
    // None for a tile the server names no landmass of.
    ground?: string
    landmass?: number
}

// A player moved every tile it held to the flag it paid for.
export type MoveAnnouncement = {
    kind: "move"
    id: string
    announcedAt: number
    name: string
    country: string
    tiles: number
}

export type ClashOpenedAnnouncement = {
    kind: "clash_opened"
    id: string
    announcedAt: number
    clashId: string
    name: string
    country: string
    board: string
    province: number
    count: number
}

export type ClashEndedAnnouncement = {
    kind: "clash_ended"
    id: string
    announcedAt: number
    winner: string
    board: string
    province: number
    tiles: number
}

// A fact of one clash, told in its room alone. A fact this build does not know is no line.
export type ClashFact =
    | {fact: "joined", name: string, country: string}
    | {fact: "left", name: string, reason: "chose" | "allegiance_changed"}
    | {fact: "kicked", name: string}
    | {fact: "bet", name: string, from: number, to: number}
    | {fact: "rules", fromGame: Game, toGame: Game, fromTeam: number, toTeam: number}
    | {fact: "locked"}
    | {fact: "won", country: string}
    | {fact: "cancelled", reason: string}

export type ClashFactAnnouncement = {
    kind: "clash_fact"
    id: string
    announcedAt: number
} & ClashFact

// The world's map moved onto a board of times as many tiles, its land carried over.
export type WorldGrewAnnouncement = {
    kind: "board_switched"
    id: string
    announcedAt: number
    times: number
}

// The wave a bomb at sea raised, told just after its bomb's line: the grounds its water reached, most tiles first.
export type TsunamiAnnouncement = {
    kind: "tsunami"
    id: string
    announcedAt: number
    country: string
    grounds: string[]
}

export type ChatHistory = {
    messages: ChatMessage[]
    announcements: ChatAnnouncement[]
    seenUntil?: number
    // Whether the caller may write in the room now. A server that knows no clash room says no.
    mayWrite?: boolean
    // A room closed for good: read, never written again.
    closed?: boolean
}

// What the caller may do in the room now, told by the stream as soon as it changes.
export type RoomAccess = {
    mayWrite: boolean
    closed: boolean
}

export type ReactionCount = {
    reaction: Reaction
    count: number
    mine: boolean
    // The first who gave it, oldest first.
    reactorAccountIds: string[]
}

export type ReactionsChange = {
    messageId: string
    reactions: ReactionCount[]
    version: number
}

export type OutgoingReaction = {
    messageId: string
    reaction: Reaction
    on: boolean
}

export type OutgoingMessage = {
    countryCode: string
    text: string
    emote?: true
    replyTo?: string
    gif?: Gif
}

export interface ChatSender {
    sendMessage(message: OutgoingMessage): Promise<ChatMessage>
}

export interface ChatHistoryGetter {
    getHistory(signal?: AbortSignal): Promise<ChatHistory>
}

export interface ChatListener {
    listenForMessages(
        callback: (message: ChatMessage) => void,
        onReactions?: (change: ReactionsChange) => void,
        onAnnouncement?: (announcement: ChatAnnouncement) => void,
        onResumed?: () => void,
        onRemoved?: (messageId: string) => void,
        onLeft?: () => void,
        onAccess?: (access: RoomAccess) => void,
    ): () => void
}

export interface ChatReactor {
    react(reaction: OutgoingReaction): Promise<ReactionsChange>
}

export interface ChatSeenMarker {
    markSeen(until: number): Promise<void>
}

export type ChatBackend = ChatSender & ChatHistoryGetter & ChatListener & ChatReactor & ChatSeenMarker

export interface ChatFlagRooms {
    flagRoom(flag: string): ChatBackend
}

export interface ChatClashRooms {
    clashRoom(clashId: string): ChatBackend
}

export type ChatRooms = ChatBackend & ChatFlagRooms & ChatClashRooms

export class ChatNotInRoomError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("this player does not play for the room's flag", options)
        this.name = "ChatNotInRoomError"
    }
}

export class ChatRateLimitedError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("too many messages", options)
        this.name = "ChatRateLimitedError"
    }
}

export class ChatBlockedError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("this address is not allowed to post", options)
        this.name = "ChatBlockedError"
    }
}

// What a mute takes away: the whole chat, or a post with a GIF alone.
export type MuteKind = 'chat' | 'gifs'

export class ChatMutedError extends Error {
    readonly until: number
    readonly kind: MuteKind

    constructor(until: number, kind: MuteKind = 'chat', options?: {cause?: unknown}) {
        super("muted in the chat", options)
        this.name = "ChatMutedError"
        this.until = until
        this.kind = kind
    }
}

export class ChatMessageGoneError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("the message is gone", options)
        this.name = "ChatMessageGoneError"
    }
}

export class ChatNoSessionError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("no session to chat with", options)
        this.name = "ChatNoSessionError"
    }
}

export class ChatRejectedError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("the message was refused", options)
        this.name = "ChatRejectedError"
    }
}
