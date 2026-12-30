import {afterEach, describe, expect, it, vi} from "vitest"
import {
    announcementOf,
    ChatServiceBackend,
    decodedAnnouncement,
    decodedMessage,
    messageOf,
    reactionsOf,
    removedOf,
} from "./chatBackend.ts"
import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import {
    Announcement,
    ChatEvent,
    ChatMessage as ChatMessagePb,
    Gif as GifPb,
    Heartbeat,
    MessageRemoved,
    MuteKind,
    MuteRefusal,
    Quote,
    Reaction,
    ReactionCount,
    ReactionsChanged,
} from "../gen/grpc/chat/v1/chat_pb.ts"
import {ChatService} from "../gen/grpc/chat/v1/chat_connect.ts"
import {
    ChatBlockedError,
    ChatMessageGoneError,
    ChatMutedError,
    ChatNoSessionError,
    ChatNotInRoomError,
    ChatRateLimitedError,
    ChatRejectedError,
} from "./chat.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

const outgoing = {countryCode: "fr", text: "hello"}

const session = (): SessionProvider => ({token: vi.fn(async () => "token-1"), held: vi.fn(() => "token-1"), identity: vi.fn(async () => "token-1"), heldIdentity: vi.fn(() => "token-1"), invalidate: vi.fn()})

const unheld = (): SessionProvider => ({token: vi.fn(async () => "minted"), held: vi.fn(() => undefined), identity: vi.fn(async () => undefined), heldIdentity: vi.fn(() => undefined), invalidate: vi.fn()})

const noMint = (): SessionProvider => ({
    token: vi.fn(async () => {
        throw new Error("no mint")
    }),
    held: vi.fn(() => undefined), identity: vi.fn(async () => undefined), heldIdentity: vi.fn(() => undefined),
    invalidate: vi.fn(),
})

const refusedOnce = () => vi.fn()
    .mockRejectedValueOnce(new ConnectError("no token", Code.Unauthenticated))

const headersOf = (call: unknown) =>
    ((call as ReturnType<typeof vi.fn>).mock.calls[0][1] as {headers: Headers}).headers

const proto = () => new ChatMessagePb({
    id: "message-1",
    sentAtUnixMs: BigInt(1_700_000_000_000),
    authorAccountId: "account-ana",
    countryId: "fr",
    body: {case: "text", value: "hello"},
    reactions: [new ReactionCount({reaction: Reaction.CLOWN, count: 2, mine: true, reactorAccountIds: ["account-ana", "account-bo"]})],
    reactionsVersion: BigInt(3),
})

function clientThatFails(error: unknown): PromiseClient<typeof ChatService> {
    return {
        sendMessage: () => Promise.reject(error),
        getHistory: () => Promise.reject(error),
    } as unknown as PromiseClient<typeof ChatService>
}

const unusedKeepalive = {} as PromiseClient<typeof ChatService>

afterEach(() => vi.restoreAllMocks())

describe("decodedMessage", () => {
    it("maps a broadcast message onto the shape the chat consumes", () => {
        expect(decodedMessage(proto())).toEqual({
            id: "message-1",
            sentAt: 1_700_000_000_000,
            authorAccountId: "account-ana",
            countryCode: "fr",
            text: "hello",
            reactions: [{reaction: Reaction.CLOWN, count: 2, mine: true, reactorAccountIds: ["account-ana", "account-bo"]}],
            reactionsVersion: 3,
            removed: false,
        })
    })

    it("says when an operator removed it, and when a quote is of a removed message", () => {
        const removed = proto()
        removed.removed = true
        removed.replyTo = new Quote({messageId: "message-0", authorAccountId: "account-bo", removed: true})

        expect(decodedMessage(removed).removed).toBe(true)
        expect(decodedMessage(removed).replyTo?.removed).toBe(true)
    })

    it("carries a GIF, and the GIF of a quoted message", () => {
        const gif = new GifPb({url: "https://static.klipy.com/ii/a/sm.webp", width: 220, height: 124})
        const message = proto()
        message.body = {case: "gif", value: gif}
        message.replyTo = new Quote({messageId: "message-0", authorAccountId: "account-bo", body: {case: "gif", value: gif}})

        const decoded = decodedMessage(message)

        expect(decoded.gif).toEqual({url: "https://static.klipy.com/ii/a/sm.webp", width: 220, height: 124})
        expect(decoded.text).toBe("")
        expect(decoded.replyTo?.gif).toEqual(decoded.gif)
        expect(decodedMessage(proto()).gif).toBeUndefined()
    })

    it("reads a removed message, which has neither, as no text and no GIF", () => {
        const removed = proto()
        removed.removed = true
        removed.body = {case: undefined}

        expect(decodedMessage(removed)).toMatchObject({text: "", removed: true})
        expect(decodedMessage(removed).gif).toBeUndefined()
    })

    it("carries the message a reply quotes, and none for a plain message", () => {
        const reply = proto()
        reply.replyTo = new Quote({
            messageId: "message-0", authorAccountId: "account-bo",
            body: {case: "text", value: "who holds the north"},
        })

        expect(decodedMessage(reply).replyTo).toEqual({
            messageId: "message-0",
            authorAccountId: "account-bo",
            text: "who holds the north",
            removed: false,
        })
        expect(decodedMessage(proto()).replyTo).toBeUndefined()
    })
})

describe("reactionsOf", () => {
    it("unwraps a reactions event, and nothing else", () => {
        const event = new ChatEvent({
            event: {
                case: "reactions",
                value: new ReactionsChanged({
                    messageId: "message-1",
                    reactions: [new ReactionCount({reaction: Reaction.SKULL, count: 3, reactorAccountIds: ["account-bo"]})],
                    version: BigInt(8),
                }),
            },
        })

        expect(reactionsOf(event)).toEqual({
            messageId: "message-1",
            reactions: [{reaction: Reaction.SKULL, count: 3, mine: false, reactorAccountIds: ["account-bo"]}],
            version: 8,
        })
        expect(reactionsOf(new ChatEvent({event: {case: "message", value: proto()}}))).toBeUndefined()
    })
})

describe("removedOf", () => {
    it("unwraps a removal, and nothing else", () => {
        const event = new ChatEvent({event: {case: "messageRemoved", value: new MessageRemoved({messageId: "message-1"})}})

        expect(removedOf(event)).toBe("message-1")
        expect(removedOf(new ChatEvent({event: {case: "message", value: proto()}}))).toBeUndefined()
    })
})

describe("ChatServiceBackend.react", () => {
    const reaction = {messageId: "message-1", reaction: Reaction.CLOWN, on: true}
    const answer = {
        reactions: [new ReactionCount({reaction: Reaction.CLOWN, count: 1, mine: true, reactorAccountIds: ["account-ana"]})],
        version: BigInt(2),
    }

    it("sends the click token and answers the counts", async () => {
        const react = vi.fn().mockResolvedValue(answer)
        const client = {react} as unknown as PromiseClient<typeof ChatService>

        const counts = await new ChatServiceBackend(client, session(), unusedKeepalive).react(reaction)

        expect(counts).toEqual({
            messageId: "message-1",
            reactions: [{reaction: Reaction.CLOWN, count: 1, mine: true, reactorAccountIds: ["account-ana"]}],
            version: 2,
        })
        expect(react.mock.calls[0][0]).toEqual({messageId: "message-1", reaction: Reaction.CLOWN, on: true})
        expect(headersOf(react).get(SESSION_HEADER)).toBe("token-1")
    })

    it("reads a muted reactor as muted", async () => {
        const react = vi.fn().mockRejectedValue(new ConnectError("muted in the chat", Code.PermissionDenied, undefined,
            [new MuteRefusal({mutedUntilUnixMs: BigInt(1_700_003_600_000)})]))

        await expect(new ChatServiceBackend({react} as unknown as PromiseClient<typeof ChatService>, session(), unusedKeepalive)
            .react(reaction)).rejects.toBeInstanceOf(ChatMutedError)
    })

    it("mints a token when none is held", async () => {
        const react = vi.fn().mockResolvedValue(answer)
        const guest = unheld()

        await new ChatServiceBackend({react} as unknown as PromiseClient<typeof ChatService>, guest, unusedKeepalive).react(reaction)

        expect(guest.token).toHaveBeenCalled()
        expect(headersOf(react).get(SESSION_HEADER)).toBe("minted")
    })

    it("fails when no token can be had, and sends nothing", async () => {
        const react = vi.fn().mockResolvedValue(answer)

        await expect(new ChatServiceBackend({react} as unknown as PromiseClient<typeof ChatService>, noMint(), unusedKeepalive).react(reaction))
            .rejects.toBeInstanceOf(ChatNoSessionError)
        expect(react).not.toHaveBeenCalled()
    })

    it("reads a message the server no longer shows as gone", async () => {
        const client = {
            react: () => Promise.reject(new ConnectError("gone", Code.NotFound)),
        } as unknown as PromiseClient<typeof ChatService>

        await expect(new ChatServiceBackend(client, session(), unusedKeepalive).react(reaction)).rejects.toBeInstanceOf(ChatMessageGoneError)
    })
})

describe("messageOf", () => {
    it("unwraps a message event", () => {
        const event = new ChatEvent({event: {case: "message", value: proto()}})
        expect(messageOf(event)?.text).toBe("hello")
    })

    it("drops a heartbeat", () => {
        const heartbeat = new ChatEvent({event: {case: "heartbeat", value: new Heartbeat()}})
        expect(messageOf(heartbeat)).toBeUndefined()
    })

    it("drops an event case this build does not know", () => {
        expect(messageOf(new ChatEvent())).toBeUndefined()
    })
})

describe("decodedAnnouncement", () => {
    const bomb = (payload: string, kind = "bomb") => new Announcement({
        id: "announcement-1",
        announcedAtUnixMs: BigInt(1_700_000_000_000),
        kind,
        payload,
    })

    it("reads a wave with the grounds its water reached", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","cleared":40,"grounds":["es","ma",""]}`))).toEqual({
            kind: "bomb",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "fr",
            cleared: 40,
            grounds: ["es", "ma"],
        })
    })

    it("reads the dropper and the fish a bomb at sea fried", () => {
        expect(decodedAnnouncement(bomb(`{"name":"le professeur","country":"fr","cleared":0,"fish":24000000000}`))).toEqual({
            kind: "bomb",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "fr",
            cleared: 0,
            name: "le professeur",
            fish: 24_000_000_000,
        })
    })

    it("reads the wave a bomb raised, and drops one with no grounds", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","grounds":["es","ma"]}`, "tsunami"))).toEqual({
            kind: "tsunami",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "fr",
            grounds: ["es", "ma"],
        })
        expect(decodedAnnouncement(bomb(`{"country":"fr","grounds":[]}`, "tsunami"))).toBeUndefined()
    })

    it("reads a bomb on land, with the landmass it hit", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","ground":"au","landmass":420,"tile":42,"cleared":3}`))).toEqual({
            kind: "bomb",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "fr",
            ground: "au",
            landmass: 420,
            tile: 42,
            cleared: 3,
        })
    })

    it("reads a fortify, with its province, the landmass it is inside and their ground for naming it", () => {
        expect(decodedAnnouncement(bomb(`{"country":"es","ground":"fr","province":1031,"landmass":359,"tiles":137}`, "fortify"))).toStrictEqual({
            kind: "fortify",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "es",
            ground: "fr",
            landmass: 359,
            province: 1031,
            tiles: 137,
        })
    })

    it("reads a fortify made before provinces, with its landmass alone", () => {
        expect(decodedAnnouncement(bomb(`{"country":"es","ground":"fr","landmass":359,"tiles":137}`, "fortify"))).toStrictEqual({
            kind: "fortify",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "es",
            ground: "fr",
            landmass: 359,
            province: undefined,
            tiles: 137,
        })
    })

    it("reads a flag mission done, its goal reached", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","points":6,"mission":"take_in","ground":"br","goal":3000}`, "flag_mission")))
            .toEqual({
                kind: "flag_mission",
                id: "announcement-1",
                announcedAt: 1_700_000_000_000,
                country: "fr",
                points: 6,
                order: {kind: "takeIn", country: "br", goal: 3000, taken: 3000},
            })
        expect(decodedAnnouncement(bomb(`{"country":"fr","points":9,"mission":"break_shields","rival":"de","goal":300}`, "flag_mission")))
            .toMatchObject({order: {kind: "breakShields", country: "de", goal: 300, reached: 300}})
    })

    it("reads a flag mission of a kind this build does not know with no order", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","points":6,"mission":"raze","goal":10}`, "flag_mission")))
            .toMatchObject({kind: "flag_mission", country: "fr", points: 6, order: undefined})
        expect(decodedAnnouncement(bomb(`{"country":"fr","points":6}`, "flag_mission"))).toMatchObject({order: undefined})
    })

    it("drops a flag mission with no flag or no points", () => {
        expect(decodedAnnouncement(bomb(`{"points":6}`, "flag_mission"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"country":"fr"}`, "flag_mission"))).toBeUndefined()
    })

    it("drops a fortify with no flag or no territory", () => {
        expect(decodedAnnouncement(bomb(`{"landmass":359,"tiles":137}`, "fortify"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"country":"es","tiles":137}`, "fortify"))).toBeUndefined()
    })

    it("reads a bomb in the sea, with no ground and no tile", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","cleared":0}`))).toEqual({
            kind: "bomb",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "fr",
            ground: undefined,
            landmass: undefined,
            tile: undefined,
            cleared: 0,
        })
    })

    it("reads a mute, with the name and how long it lasts", () => {
        expect(decodedAnnouncement(bomb(`{"name":"guest_a1b2c3","seconds":3600}`, "mute"))).toEqual({
            kind: "mute",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            name: "guest_a1b2c3",
            muteKind: "chat",
            seconds: 3600,
        })
    })

    it("reads the kind of a mute, the GIFs alone or the whole chat", () => {
        const gifs = decodedAnnouncement(bomb(`{"name":"guest_a1b2c3","kind":"gifs","seconds":3600}`, "mute"))
        const chat = decodedAnnouncement(bomb(`{"name":"guest_a1b2c3","kind":"chat","seconds":3600}`, "mute"))

        expect(gifs).toMatchObject({kind: "mute", muteKind: "gifs"})
        expect(chat).toMatchObject({kind: "mute", muteKind: "chat"})
    })

    it("drops a mute with no name or no length", () => {
        expect(decodedAnnouncement(bomb(`{"seconds":3600}`, "mute"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"name":"guest_a1b2c3"}`, "mute"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"name":"guest_a1b2c3","seconds":0}`, "mute"))).toBeUndefined()
    })

    it("reads a round, with its number and its podium", () => {
        const payload = `{"number":5,"podium":[{"country":"fr","rank":1,"points":25},{"country":"de","rank":2,"points":18}]}`

        expect(decodedAnnouncement(bomb(payload, "round"))).toEqual({
            kind: "round",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            number: 5,
            finale: false,
            own: false,
            times: 1,
            podium: [{country: "fr", rank: 1, points: 25}, {country: "de", rank: 2, points: 18}],
        })
    })

    it("reads the Final Battle, a round of its own and its times, and skips a place it cannot read", () => {
        const payload = `{"number":1,"finale":true,"own":true,"times":3,"podium":[{"country":"fr","rank":1,"points":75},{"rank":2}]}`

        expect(decodedAnnouncement(bomb(payload, "round"))).toMatchObject({
            number: 1,
            finale: true,
            own: true,
            times: 3,
            podium: [{country: "fr", rank: 1, points: 75}],
        })
    })

    it("drops a round with no number or no podium", () => {
        expect(decodedAnnouncement(bomb(`{"podium":[]}`, "round"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"number":5}`, "round"))).toBeUndefined()
    })

    it("reads a season's champion", () => {
        expect(decodedAnnouncement(bomb(`{"season":0,"countries":["de"]}`, "champion"))).toEqual({
            kind: "champion",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            season: 0,
            countries: ["de"],
        })
    })

    it("drops a champion with no season or no country", () => {
        expect(decodedAnnouncement(bomb(`{"countries":["de"]}`, "champion"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"season":0,"countries":[]}`, "champion"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"season":0,"countries":[""]}`, "champion"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"season":0}`, "champion"))).toBeUndefined()
    })

    it("reads a knock-out: the flag out and the flag that took its capital", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr","by":"de"}`, "knock_out"))).toEqual({
            kind: "knock_out",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            country: "fr",
            by: "de",
        })
        expect(decodedAnnouncement(bomb(`{"country":"fr"}`, "knock_out"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"by":"de"}`, "knock_out"))).toBeUndefined()
    })

    it("reads the world's switch of board as how many times the ground it has", () => {
        expect(decodedAnnouncement(bomb(`{"from":"earth-1","to":"earth-2","fromTiles":260503,"toTiles":1004682}`, "board_switched"))).toEqual({
            kind: "board_switched",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            times: 4,
        })
        expect(decodedAnnouncement(bomb(`{"from":"earth-1","to":"earth-2","toTiles":1004682}`, "board_switched"))).toBeUndefined()
    })

    it("reads a rally: who called it, its flag, and the landmass when the server names one", () => {
        expect(decodedAnnouncement(bomb(`{"name":"le professeur","country":"fr","ground":"au","landmass":420}`, "rally"))).toEqual({
            kind: "rally",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            name: "le professeur",
            country: "fr",
            ground: "au",
            landmass: 420,
        })
        expect(decodedAnnouncement(bomb(`{"name":"le professeur","country":"fr"}`, "rally"))).toMatchObject({
            ground: undefined, landmass: undefined,
        })
        expect(decodedAnnouncement(bomb(`{"country":"fr"}`, "rally"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"name":"le professeur"}`, "rally"))).toBeUndefined()
    })

    it("reads a move: who moved, the flag, and how many tiles", () => {
        expect(decodedAnnouncement(bomb(`{"name":"Raph","country":"r-bavaria0001","tiles":1240}`, "move"))).toEqual({
            kind: "move",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            name: "Raph",
            country: "r-bavaria0001",
            tiles: 1240,
        })
        expect(decodedAnnouncement(bomb(`{"country":"r-bavaria0001","tiles":3}`, "move"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"name":"Raph","tiles":3}`, "move"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"name":"Raph","country":"r-bavaria0001"}`, "move"))).toBeUndefined()
    })

    it("reads an opened clash: its id, who opened it, the region and the tiles bet", () => {
        expect(decodedAnnouncement(bomb(`{"clash":"l-1","name":"Raph","country":"fr","board":"earth-2","province":173,"count":40}`, "clash_opened"))).toEqual({
            kind: "clash_opened",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            clashId: "l-1",
            name: "Raph",
            country: "fr",
            board: "earth-2",
            province: 173,
            count: 40,
        })
        expect(decodedAnnouncement(bomb(`{"name":"Raph","country":"fr","board":"earth-2","province":173,"count":40}`, "clash_opened"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"clash":"l-1","name":"Raph","country":"fr","board":"earth-2","province":0,"count":40}`, "clash_opened"))).toBeUndefined()
    })

    it("reads a clash's battle: the winner, the region and the tiles moved", () => {
        expect(decodedAnnouncement(bomb(`{"winner":"de","board":"earth-2","province":173,"tiles":0}`, "clash_ended"))).toEqual({
            kind: "clash_ended",
            id: "announcement-1",
            announcedAt: 1_700_000_000_000,
            winner: "de",
            board: "earth-2",
            province: 173,
            tiles: 0,
        })
        expect(decodedAnnouncement(bomb(`{"board":"earth-2","province":173,"tiles":3}`, "clash_ended"))).toBeUndefined()
    })

    it("reads what happened in a clash's room, and drops a fact it does not know", () => {
        const at = {id: "announcement-1", announcedAt: 1_700_000_000_000, kind: "clash_fact"}
        expect(decodedAnnouncement(bomb(`{"fact":"joined","name":"Raph","country":"fr"}`, "clash_fact"))).toEqual({...at, fact: "joined", name: "Raph", country: "fr"})
        expect(decodedAnnouncement(bomb(`{"fact":"left","name":"Raph","reason":"allegiance_changed"}`, "clash_fact"))).toEqual({...at, fact: "left", name: "Raph", reason: "allegiance_changed"})
        expect(decodedAnnouncement(bomb(`{"fact":"bet","name":"Raph","bet":{"from":0,"to":4}}`, "clash_fact"))).toEqual({...at, fact: "bet", name: "Raph", from: 0, to: 4})
        expect(decodedAnnouncement(bomb(`{"fact":"won","country":"de"}`, "clash_fact"))).toEqual({...at, fact: "won", country: "de"})
        expect(decodedAnnouncement(bomb(`{"fact":"rules","rules":{"fromGame":"plane","toGame":"loop","fromTeam":3,"toTeam":2}}`, "clash_fact"))).toEqual({...at, fact: "rules", fromGame: "plane", toGame: "loop", fromTeam: 3, toTeam: 2})
        expect(decodedAnnouncement(bomb(`{"fact":"rules","rules":{"fromGame":"plane","toGame":"flag","fromTeam":3,"toTeam":3}}`, "clash_fact"))).toEqual({...at, fact: "rules", fromGame: "plane", toGame: "flag", fromTeam: 3, toTeam: 3})
        expect(decodedAnnouncement(bomb(`{"fact":"rules","rules":{"fromGame":"chess","toGame":"loop","fromTeam":3,"toTeam":2}}`, "clash_fact"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"fact":"cancelled","reason":"operator"}`, "clash_fact"))).toEqual({...at, fact: "cancelled", reason: "operator"})
        expect(decodedAnnouncement(bomb(`{"fact":"joined","name":"Raph"}`, "clash_fact"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"fact":"surrendered"}`, "clash_fact"))).toBeUndefined()
    })

    it("drops a kind it does not know, and a payload that is not the kind's", () => {
        expect(decodedAnnouncement(bomb(`{"country":"fr"}`, "meteor"))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`not json`))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`{"cleared":3}`))).toBeUndefined()
        expect(decodedAnnouncement(bomb(`null`))).toBeUndefined()
    })

    it("comes off the stream as the announcement case only", () => {
        const event = new ChatEvent({event: {case: "announcement", value: bomb(`{"country":"fr","cleared":0}`)}})

        expect(announcementOf(event)).toMatchObject({kind: "bomb", country: "fr"})
        expect(announcementOf(new ChatEvent({event: {case: "message", value: proto()}}))).toBeUndefined()
    })
})

describe("ChatServiceBackend.sendMessage", () => {
    it("sends a sticker reply through the shop with its room, then reads the server's artwork marker", async () => {
        const text = "[Polish eagle celebrates!]"
        const sendMessage = vi.fn()
        const sendEmote = vi.fn().mockResolvedValue({message: new ChatMessagePb({
            body: {case: "text", value: text}, emote: true,
        })})
        const chat = new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>,
            session(), unusedKeepalive, {sendEmote}).flagRoom("fr")

        const sent = await chat.sendMessage({...outgoing, text, emote: true, replyTo: "message-0"})

        expect(sendMessage).not.toHaveBeenCalled()
        expect(sendEmote).toHaveBeenCalledWith({packId: "emotes.pl", message: {
            countryId: "fr", flagRoom: "fr", replyToMessageId: "message-0", body: {case: "text", value: text},
        }}, expect.anything())
        expect(sent).toMatchObject({text, emote: true})
    })

    it("returns the message the server stamped", async () => {
        const client = {
            sendMessage: vi.fn().mockResolvedValue({message: proto()}),
        } as unknown as PromiseClient<typeof ChatService>

        const sent = await new ChatServiceBackend(client, session(), unusedKeepalive).sendMessage(outgoing)

        expect(sent.id).toBe("message-1")
        expect(sent.authorAccountId).toBe("account-ana")
        expect(client.sendMessage).toHaveBeenCalledWith({
            countryId: "fr",
            body: {case: "text", value: "hello"},
            flagRoom: "",
        }, expect.anything())
    })

    it("sends a GIF as it was found", async () => {
        const sendMessage = vi.fn().mockResolvedValue({message: proto()})
        const gif = {url: "https://static.klipy.com/ii/a/sm.webp", width: 220, height: 124}

        await new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, session(), unusedKeepalive)
            .sendMessage({...outgoing, text: "", gif})

        expect(sendMessage).toHaveBeenCalledWith(expect.objectContaining({body: {case: "gif", value: gif}}), expect.anything())
    })

    it("says which message it replies to", async () => {
        const sendMessage = vi.fn().mockResolvedValue({message: proto()})

        await new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, session(), unusedKeepalive)
            .sendMessage({...outgoing, replyTo: "message-0"})

        expect(sendMessage).toHaveBeenCalledWith({
            countryId: "fr",
            body: {case: "text", value: "hello"},
            replyToMessageId: "message-0",
            flagRoom: "",
        }, expect.anything())
    })

    it("reads a reply to a message the server no longer shows as gone", async () => {
        const client = clientThatFails(new ConnectError("not shown", Code.NotFound))

        await expect(new ChatServiceBackend(client, session(), unusedKeepalive)
            .sendMessage({...outgoing, replyTo: "message-0"})).rejects.toBeInstanceOf(ChatMessageGoneError)
    })

    it("sends the click token it holds", async () => {
        const sendMessage = vi.fn().mockResolvedValue({message: proto()})

        await new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, session(), unusedKeepalive)
            .sendMessage(outgoing)

        expect(headersOf(sendMessage).get(SESSION_HEADER)).toBe("token-1")
    })

    it("mints a token when none is held, as a click does", async () => {
        const sendMessage = vi.fn().mockResolvedValue({message: proto()})
        const guest = unheld()

        await new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, guest, unusedKeepalive)
            .sendMessage(outgoing)

        expect(guest.token).toHaveBeenCalled()
        expect(headersOf(sendMessage).get(SESSION_HEADER)).toBe("minted")
    })

    it("fails when no token can be had, and sends nothing", async () => {
        const sendMessage = vi.fn().mockResolvedValue({message: proto()})

        await expect(new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, noMint(), unusedKeepalive)
            .sendMessage(outgoing)).rejects.toBeInstanceOf(ChatNoSessionError)
        expect(sendMessage).not.toHaveBeenCalled()
    })

    it("tries once more with a fresh token when the server refuses the one it sent", async () => {
        const sendMessage = refusedOnce().mockResolvedValue({message: proto()})
        const provider = session()

        const sent = await new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, provider, unusedKeepalive)
            .sendMessage(outgoing)

        expect(sent.id).toBe("message-1")
        expect(provider.invalidate).toHaveBeenCalledOnce()
        expect(provider.invalidate).toHaveBeenCalledWith("token-1")
        expect(sendMessage).toHaveBeenCalledTimes(2)
    })

    it("reads a second refusal of the token as no session", async () => {
        const sendMessage = vi.fn().mockRejectedValue(new ConnectError("no token", Code.Unauthenticated))

        await expect(new ChatServiceBackend({sendMessage} as unknown as PromiseClient<typeof ChatService>, session(), unusedKeepalive)
            .sendMessage(outgoing)).rejects.toBeInstanceOf(ChatNoSessionError)
        expect(sendMessage).toHaveBeenCalledTimes(2)
    })

    it("does not retry: a resent message would post twice", async () => {
        const sendMessage = vi.fn().mockRejectedValue(new ConnectError("down", Code.Unavailable))
        const client = {sendMessage} as unknown as PromiseClient<typeof ChatService>

        await expect(new ChatServiceBackend(client, session(), unusedKeepalive).sendMessage(outgoing)).rejects.toThrow()
        expect(sendMessage).toHaveBeenCalledTimes(1)
    })

    const refusals = [
        {code: Code.ResourceExhausted, error: ChatRateLimitedError},
        {code: Code.PermissionDenied, error: ChatBlockedError},
        {code: Code.InvalidArgument, error: ChatRejectedError},
    ]

    it.each(refusals)("translates $code into its own error", async ({code, error}) => {
        const backend = new ChatServiceBackend(clientThatFails(new ConnectError("no", code)), session(), unusedKeepalive)

        await expect(backend.sendMessage(outgoing)).rejects.toBeInstanceOf(error)
    })

    it("reads a denial that carries a mute as muted, with its end", async () => {
        const muted = new ConnectError("muted in the chat", Code.PermissionDenied, undefined,
            [new MuteRefusal({mutedUntilUnixMs: BigInt(1_700_003_600_000)})])
        const backend = new ChatServiceBackend(clientThatFails(muted), session(), unusedKeepalive)

        const refusal = await backend.sendMessage(outgoing).catch((e: unknown) => e)

        expect(refusal).toBeInstanceOf(ChatMutedError)
        expect((refusal as ChatMutedError).until).toBe(1_700_003_600_000)
        expect((refusal as ChatMutedError).kind).toBe("chat")
    })

    it("reads a denial that carries a mute of the GIFs as such", async () => {
        const muted = new ConnectError("muted in the chat", Code.PermissionDenied, undefined,
            [new MuteRefusal({mutedUntilUnixMs: BigInt(1_700_003_600_000), kind: MuteKind.GIFS})])
        const backend = new ChatServiceBackend(clientThatFails(muted), session(), unusedKeepalive)

        const refusal = await backend.sendMessage(outgoing).catch((e: unknown) => e)

        expect(refusal).toBeInstanceOf(ChatMutedError)
        expect((refusal as ChatMutedError).kind).toBe("gifs")
        expect((refusal as ChatMutedError).until).toBe(1_700_003_600_000)
    })

    it("leaves any other fault alone", async () => {
        const fault = new ConnectError("boom", Code.Internal)
        const backend = new ChatServiceBackend(clientThatFails(fault), session(), unusedKeepalive)

        await expect(backend.sendMessage(outgoing)).rejects.toBe(fault)
    })
})

describe("ChatServiceBackend.getHistory", () => {
    it("retries a country history once with a renewed identity and never mints a click token", async () => {
        const getHistory = refusedOnce().mockResolvedValue({messages: [proto()], announcements: []})
        const client = {getHistory} as unknown as PromiseClient<typeof ChatService>
        const provider = {...session(), recoverIdentity: vi.fn(async () => "fresh")}
        const france = new ChatServiceBackend(client, provider, unusedKeepalive).flagRoom("fr")

        expect((await france.getHistory()).messages).toHaveLength(1)
        expect(provider.recoverIdentity.mock.calls).toEqual([["token-1"]])
        expect(getHistory.mock.calls.map(([room, {headers}]) => [room.flagRoom, headers.get(SESSION_HEADER)]))
            .toEqual([["fr", "token-1"], ["fr", "fresh"]])
        expect(provider.token).not.toHaveBeenCalled()
    })

    it("stops after the replacement is refused", async () => {
        const getHistory = vi.fn().mockRejectedValue(new ConnectError("refused", Code.Unauthenticated))
        const provider = {...session(), recoverIdentity: vi.fn(async () => "fresh")}
        const france = new ChatServiceBackend({getHistory} as never, provider, unusedKeepalive).flagRoom("fr")
        await expect(france.getHistory()).rejects.toBeInstanceOf(ChatNoSessionError)
        expect(getHistory).toHaveBeenCalledTimes(2)
        expect(provider.recoverIdentity).toHaveBeenCalledOnce()
    })

    it("reads as the identity the cookie resumes when no click token is held, and never mints", async () => {
        const getHistory = vi.fn().mockResolvedValue({messages: [], announcements: []})
        const client = {getHistory} as unknown as PromiseClient<typeof ChatService>
        const provider: SessionProvider = {
            token: vi.fn(async () => "minted"),
            held: vi.fn(() => undefined),
            identity: vi.fn(async () => "identity-1"),
            heldIdentity: vi.fn(() => undefined),
            invalidate: vi.fn(),
        }

        await new ChatServiceBackend(client, provider, unusedKeepalive).getHistory()

        expect((getHistory.mock.calls[0][1] as {headers: Headers}).headers.get(SESSION_HEADER)).toBe("identity-1")
        expect(provider.token).not.toHaveBeenCalled()
    })

    it("sends the token it holds, and never mints one", async () => {
        const getHistory = vi.fn().mockResolvedValue({messages: [], announcements: []})
        const client = {getHistory} as unknown as PromiseClient<typeof ChatService>
        const provider = session()

        await new ChatServiceBackend(client, provider, unusedKeepalive).getHistory()

        expect((getHistory.mock.calls[0][1] as {headers: Headers}).headers.get(SESSION_HEADER)).toBe("token-1")
        expect(provider.token).not.toHaveBeenCalled()
    })

    it("decodes every message the server holds", async () => {
        const client = {
            getHistory: vi.fn().mockResolvedValue({messages: [proto(), proto()], announcements: []}),
        } as unknown as PromiseClient<typeof ChatService>

        expect((await new ChatServiceBackend(client, session(), unusedKeepalive).getHistory()).messages).toHaveLength(2)
    })

    it("retries while the server cannot be reached", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const getHistory = vi.fn()
            .mockRejectedValueOnce(new ConnectError("down", Code.Unavailable))
            .mockResolvedValue({messages: [proto()], announcements: []})
        const client = {getHistory} as unknown as PromiseClient<typeof ChatService>

        expect((await new ChatServiceBackend(client, session(), unusedKeepalive).getHistory()).messages).toHaveLength(1)
        expect(getHistory).toHaveBeenCalledTimes(2)
    })
})

describe("ChatServiceBackend's seen mark", () => {
    it("reads when the player last saw the chat off the history", async () => {
        const client = {
            getHistory: vi.fn().mockResolvedValue({messages: [], announcements: [], seenUntilUnixMs: BigInt(1_700_000_000_123)}),
        } as unknown as PromiseClient<typeof ChatService>

        expect((await new ChatServiceBackend(client, session(), unusedKeepalive).getHistory()).seenUntil).toBe(1_700_000_000_123)
    })

    it("reads no mark as never seen", async () => {
        const client = {
            getHistory: vi.fn().mockResolvedValue({messages: [], announcements: [], seenUntilUnixMs: BigInt(0)}),
        } as unknown as PromiseClient<typeof ChatService>

        expect((await new ChatServiceBackend(client, session(), unusedKeepalive).getHistory()).seenUntil).toBeUndefined()
    })

    it("marks over the client that outlives the page, with the token it holds and never a mint", async () => {
        const markSeen = vi.fn().mockResolvedValue({})
        const keepalive = {markSeen} as unknown as PromiseClient<typeof ChatService>
        const provider = session()

        await new ChatServiceBackend({} as PromiseClient<typeof ChatService>, provider, keepalive).markSeen(1_700_000_000_123)

        expect(markSeen.mock.calls[0][0]).toEqual({seenUntilUnixMs: BigInt(1_700_000_000_123), flagRoom: ""})
        expect(headersOf(markSeen).get(SESSION_HEADER)).toBe("token-1")
        expect(provider.token).not.toHaveBeenCalled()
    })

    it("marks with the identity it holds when no click token is, and resumes none for it", async () => {
        const markSeen = vi.fn().mockResolvedValue({})
        const keepalive = {markSeen} as unknown as PromiseClient<typeof ChatService>
        const provider: SessionProvider = {
            token: vi.fn(async () => "minted"),
            held: vi.fn(() => undefined),
            identity: vi.fn(async () => "resumed"),
            heldIdentity: vi.fn(() => "identity-1"),
            invalidate: vi.fn(),
        }

        await new ChatServiceBackend({} as PromiseClient<typeof ChatService>, provider, keepalive).markSeen(1)

        expect(headersOf(markSeen).get(SESSION_HEADER)).toBe("identity-1")
        expect(provider.identity).not.toHaveBeenCalled()
        expect(provider.token).not.toHaveBeenCalled()
    })

    it("reads a refusal for want of an account as no session", async () => {
        const keepalive = {
            markSeen: vi.fn().mockRejectedValue(new ConnectError("nobody", Code.Unauthenticated)),
        } as unknown as PromiseClient<typeof ChatService>

        await expect(new ChatServiceBackend({} as PromiseClient<typeof ChatService>, unheld(), keepalive).markSeen(1))
            .rejects.toBeInstanceOf(ChatNoSessionError)
    })
})

describe("ChatServiceBackend's flag room", () => {
    const refused = () => new ConnectError("not this flag", Code.FailedPrecondition)

    function streamThat(fails: unknown) {
        const listenForEvents = vi.fn((): AsyncIterable<ChatEvent> => ({
            [Symbol.asyncIterator]: () => ({next: () => Promise.reject(fails)}),
        }))
        return {listenForEvents, client: {listenForEvents} as unknown as PromiseClient<typeof ChatService>}
    }

    it("names the flag on every call, and the world names none", async () => {
        const sendMessage = vi.fn().mockResolvedValue({message: proto()})
        const getHistory = vi.fn().mockResolvedValue({messages: [], announcements: []})
        const markSeen = vi.fn().mockResolvedValue({})
        const client = {sendMessage, getHistory} as unknown as PromiseClient<typeof ChatService>
        const world = new ChatServiceBackend(client, session(), {markSeen} as unknown as PromiseClient<typeof ChatService>)
        const france = world.flagRoom("fr")

        await france.sendMessage(outgoing)
        await france.getHistory()
        await france.markSeen(1)
        await world.getHistory()

        expect(sendMessage.mock.calls[0][0]).toMatchObject({flagRoom: "fr"})
        expect(getHistory.mock.calls[0][0]).toEqual({flagRoom: "fr"})
        expect(markSeen.mock.calls[0][0]).toMatchObject({flagRoom: "fr"})
        expect(getHistory.mock.calls[1][0]).toEqual({flagRoom: ""})
    })

    it("reads a refusal for a flag the player does not play for as not in the room", async () => {
        const client = clientThatFails(refused())
        const france = new ChatServiceBackend(client, session(), unusedKeepalive).flagRoom("fr")

        await expect(france.sendMessage(outgoing)).rejects.toBeInstanceOf(ChatNotInRoomError)
        await expect(france.getHistory()).rejects.toBeInstanceOf(ChatNotInRoomError)
    })

    it("listens as the identity the cookie resumes, never a mint", async () => {
        const {listenForEvents, client} = streamThat(refused())
        const provider: SessionProvider = {
            token: vi.fn(async () => "minted"),
            held: vi.fn(() => undefined),
            identity: vi.fn(async () => "identity-1"),
            heldIdentity: vi.fn(() => undefined),
            invalidate: vi.fn(),
        }

        const stop = new ChatServiceBackend(client, provider, unusedKeepalive).flagRoom("fr")
            .listenForMessages(() => {})
        await vi.waitFor(() => expect(listenForEvents).toHaveBeenCalled())
        stop()

        const [request, options] = listenForEvents.mock.calls[0] as unknown as [unknown, {headers: Headers}]
        expect(request).toEqual({flagRoom: "fr"})
        expect(options.headers.get(SESSION_HEADER)).toBe("identity-1")
        expect(provider.token).not.toHaveBeenCalled()
    })

    it("only tries one identity recovery during repeated stream refusals", async () => {
        vi.useFakeTimers()
        vi.spyOn(console, "error").mockImplementation(() => {})
        const {listenForEvents, client} = streamThat(new ConnectError("expired", Code.Unauthenticated))
        const provider = {...session(), recoverIdentity: vi.fn(async () => "fresh")}
        const stop = new ChatServiceBackend(client, provider, unusedKeepalive).flagRoom("fr").listenForMessages(() => {})
        try {
            await vi.advanceTimersByTimeAsync(10_000)
            expect(listenForEvents.mock.calls.length).toBeGreaterThan(1)
            expect(provider.recoverIdentity).toHaveBeenCalledOnce()
            expect(provider.token).not.toHaveBeenCalled()
        } finally {
            stop()
            vi.useRealTimers()
        }
    })

    it("catches up once when the first successful room stream follows a refused opening", async () => {
        vi.useFakeTimers()
        vi.spyOn(console, "error").mockImplementation(() => {})
        let opened = false
        const listenForEvents = async function* () {
            if (!opened) {
                opened = true
                throw new ConnectError("expired", Code.Unauthenticated)
            }
            yield new ChatEvent({event: {case: "heartbeat", value: new Heartbeat()}})
            yield new ChatEvent({event: {case: "heartbeat", value: new Heartbeat()}})
        }
        const client = {listenForEvents} as unknown as PromiseClient<typeof ChatService>
        const provider = {...session(), identity: vi.fn().mockResolvedValueOnce("old").mockResolvedValue("fresh"),
            recoverIdentity: vi.fn(async () => undefined)}
        const onResumed = vi.fn()
        const stop = new ChatServiceBackend(client, provider, unusedKeepalive).flagRoom("fr")
            .listenForMessages(() => {}, undefined, undefined, onResumed)
        try {
            await vi.advanceTimersByTimeAsync(500)
            expect(provider.recoverIdentity).toHaveBeenCalledWith("old")
            expect(onResumed).toHaveBeenCalledOnce()
            await vi.advanceTimersByTimeAsync(500)
            expect(onResumed).toHaveBeenCalledTimes(2)
            expect(provider.token).not.toHaveBeenCalled()
        } finally {
            stop()
            vi.useRealTimers()
        }
    })

    it("stops listening for good once the player left the flag, and says so", async () => {
        vi.useFakeTimers()
        try {
            const {listenForEvents, client} = streamThat(refused())
            const onLeft = vi.fn()

            new ChatServiceBackend(client, session(), unusedKeepalive).flagRoom("fr")
                .listenForMessages(() => {}, undefined, undefined, undefined, undefined, onLeft)
            await vi.advanceTimersByTimeAsync(120_000)

            expect(listenForEvents).toHaveBeenCalledOnce()
            expect(onLeft).toHaveBeenCalledOnce()
        } finally {
            vi.useRealTimers()
        }
    })
})
