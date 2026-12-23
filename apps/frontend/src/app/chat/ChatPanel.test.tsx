// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, waitFor, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {create} from "zustand"
import ChatPanel, {type LobbyRoom} from "./ChatPanel.tsx"
import {CHAT_IDENTITY_STORAGE_KEY} from "./chatIdentity.ts"
import {CHAT_SIZE_STORAGE_KEY} from "./chatSize.ts"
import {WANTED_HEIGHT, WANTED_WIDTH} from "./useChatSize.ts"
import {
    ChatAnnouncement,
    ChatBackend,
    ChatMessage,
    ChatMessageGoneError,
    ChatMutedError,
    ChatNoSessionError,
    ChatNotInRoomError,
    ChatRateLimitedError,
    ChatRejectedError,
    OutgoingReaction,
    Reaction,
    ReactionsChange,
} from "../../backends/chat.ts"
import {Countries} from "../../domain/countries.ts"
import {GifQuery} from "../../backends/gifs.ts"
import {NameColor, RosterEntry} from "../../backends/player.ts"
import {useRoster} from "../players/rosterStore.ts"
import {useChat} from "./chatStore.ts"
import {useScreen} from "../hud/screenStore.ts"
import TabBar from "../hud/TabBar.tsx"
import {SMALL_FRAME} from "../compact.ts"
import {AccountNameplate, Nameplate} from "../../backends/nameplates.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import * as emotePack from "./emotePack.ts"
import * as discovery from "../cosmetics/discover.ts"
import {FakeSupportBackend} from "../../backends/fakeSupportBackend.ts"
import {FakeChatBackend} from "../../backends/fakeChatBackend.ts"
import {FakeCosmetics} from "../../backends/fakeCosmetics.ts"
import {FAKE_YOU} from "../../backends/fakeAccounts.ts"
import {EMOTE_RECHECK_MS, useWorn, WORN_BATCH_MS, WORN_FRESH_MS, WORN_RETRY_MS} from "../cosmetics/wornStore.ts"
import {useCosmetics} from "../cosmetics/cosmeticsStore.ts"
import {translator} from "../../i18n/page.ts"
import {EARTH_1, englishLandmassNamesOf} from "../../testdata/boards.ts"

// The page names the landmasses of its board once it is known: earth-1's here.
translator().nameLandmasses({english: englishLandmassNamesOf(EARTH_1), own: {}})

const france = Countries.get("fr")!
const SUPPORT = new FakeSupportBackend()

const OWN_GUEST = "guest_c0ffee"

const OWN_ACCOUNT = "account-own"

const message = (id: string, text: string, sentAt = 1_700_000_000_000): ChatMessage => ({
    id,
    sentAt,
    authorAccountId: "account-ana",
    countryCode: "fr",
    text,
    reactions: [],
    reactionsVersion: 0,
})

const plate = (name: string, color = NameColor.UNSPECIFIED): Nameplate =>
    ({name, color, admin: false, guest: name.startsWith("guest_")})

// What GetNameplates answers for the accounts these tests post as.
const NAMEPLATES: Record<string, Nameplate> = {
    "account-ana": plate("Ana"),
    "account-bo": plate("Bo"),
    "account-other": plate("ana_1"),
    "account-guest": plate("guest_91aa3d"),
    [OWN_ACCOUNT]: plate(OWN_GUEST),
}

function stubBackend(history: ChatMessage[] = [], announcements: ChatAnnouncement[] = [], seenUntil?: number) {
    const listeners: ((message: ChatMessage) => void)[] = []
    const reactionListeners: ((change: ReactionsChange) => void)[] = []
    const announcementListeners: ((announcement: ChatAnnouncement) => void)[] = []
    const removalListeners: ((messageId: string) => void)[] = []
    const leftListeners: (() => void)[] = []

    const backend = {
        getHistory: vi.fn().mockResolvedValue({messages: history, announcements, seenUntil}),
        markSeen: vi.fn().mockResolvedValue(undefined),
        listenForMessages: vi.fn((
            callback: (message: ChatMessage) => void,
            onReactions?: (change: ReactionsChange) => void,
            onAnnouncement?: (announcement: ChatAnnouncement) => void,
            _onResumed?: () => void,
            onRemoved?: (messageId: string) => void,
            onLeft?: () => void,
        ) => {
            listeners.push(callback)
            if (onReactions) reactionListeners.push(onReactions)
            if (onAnnouncement) announcementListeners.push(onAnnouncement)
            if (onRemoved) removalListeners.push(onRemoved)
            if (onLeft) leftListeners.push(onLeft)
            return () => {
            }
        }),
        react: vi.fn(async (outgoing: OutgoingReaction): Promise<ReactionsChange> => ({
            messageId: outgoing.messageId,
            reactions: [{
                reaction: outgoing.reaction,
                count: outgoing.on ? 1 : 0,
                mine: outgoing.on,
                reactorAccountIds: outgoing.on ? [OWN_ACCOUNT] : [],
            }].filter(count => count.count > 0),
            version: 1,
        })),
        sendMessage: vi.fn(async (outgoing) => ({
            id: `sent-${outgoing.text}`,
            sentAt: 1_700_000_100_000,
            authorAccountId: OWN_ACCOUNT,
            countryCode: outgoing.countryCode,
            text: outgoing.text,
            reactions: [] as ChatMessage["reactions"],
            reactionsVersion: 0,
        })),
    }

    return {
        backend: backend as unknown as ChatBackend & typeof backend,
        broadcast: (m: ChatMessage) => listeners.forEach(listener => listener(m)),
        broadcastReactions: (change: ReactionsChange) => reactionListeners.forEach(listener => listener(change)),
        announce: (announcement: ChatAnnouncement) => announcementListeners.forEach(listener => listener(announcement)),
        remove: (messageId: string) => removalListeners.forEach(listener => listener(messageId)),
        leave: () => leftListeners.forEach(listener => listener()),
    }
}

const setup = (backend: ChatBackend, username?: string, accountId?: string) => ({
    ...render(<ChatPanel backend={backend} reporter={SUPPORT} country={france} username={username} accountId={accountId}/>),
    user: userEvent.setup(),
})

const panel = () => screen.queryByRole("region", {name: "Live chat"})
const item = (text: string) => screen.getByText(text).closest("li")!
const messageBox = () => screen.getByRole("textbox", {name: "Message"})
const send = async (user: ReturnType<typeof userEvent.setup>, text: string) => {
    await user.type(messageBox(), text)
    await user.click(screen.getByRole("button", {name: "Send"}))
}

beforeEach(() => {
    window.localStorage.clear()
    useNameplates.getState().serve({
        nameplates: async (ids) => ids.flatMap((accountId) => NAMEPLATES[accountId] ? [{accountId, ...NAMEPLATES[accountId]}] : []),
    })
    // As the roster does for who is online: their messages show with no read.
    useNameplates.getState().learn(Object.entries(NAMEPLATES).map(([accountId, nameplate]) => ({accountId, ...nameplate})))
})
afterEach(() => {
    cleanup()
    useRoster.setState({state: {kind: "unavailable"}})
    useChat.setState(useChat.getInitialState(), true)
    useScreen.setState(useScreen.getInitialState(), true)
    useNameplates.getState().serve(undefined)
})

const unreadCount = () => useChat.getState().unread

const online = (entries: RosterEntry[]) => useRoster.setState({state: {kind: "ready", entries}})

it("pauses both rooms under a match and catches up on return", async () => {
    const {backend} = stubBackend()
    const flag = stubBackend().backend
    const stop = vi.fn()
    vi.mocked(backend.listenForMessages).mockReturnValue(stop)
    vi.mocked(flag.listenForMessages).mockReturnValue(stop)
    const chat = (asleep: boolean) => <ChatPanel backend={backend} flagRoom={{backend: flag, country: france}}
                                                reporter={SUPPORT} country={france} asleep={asleep}/>
    const view = render(chat(false))
    await act(async () => view.rerender(chat(true)))
    expect(stop).toHaveBeenCalledTimes(2)
    await act(async () => view.rerender(chat(false)))
    expect(backend.getHistory).toHaveBeenCalledTimes(2)
    expect(flag.getHistory).toHaveBeenCalledTimes(2)
})

describe("Lobby chat", () => {
    it("selects each new lobby in an open chat and respects tab choices within the same lobby", async () => {
        const world = stubBackend([message("world", "world line")]).backend
        const first = {id: "abc", backend: stubBackend([message("one", "first lobby")]).backend, country: "fr"}
        const second = {id: "def", backend: stubBackend([message("two", "second lobby")]).backend, country: "fr"}
        const chat = (lobbyRoom?: LobbyRoom) => <ChatPanel backend={world} reporter={SUPPORT} country={france} lobbyRoom={lobbyRoom}/>
        const user = userEvent.setup()
        const {rerender} = render(chat())
        await user.click(await screen.findByRole("button", {name: "Reply to Ana"}))

        rerender(chat(first))
        expect(await screen.findByText("first lobby")).toBeDefined()
        await user.click(screen.getByRole("tab", {name: "World"}))
        rerender(chat({...first}))
        expect(screen.getByText("world line")).toBeDefined()
        expect(screen.queryByRole("button", {name: "Cancel the reply"})).toBeNull()

        rerender(chat(second))
        expect(await screen.findByText("second lobby")).toBeDefined()
    })

    it("opens from the regular Chat button, reads and writes in the lobby, and defaults there on reopen", async () => {
        const world = stubBackend([message("world", "world line")]).backend
        const lobby = stubBackend().backend
        lobby.getHistory.mockResolvedValue({messages: [message("lobby", "lobby line")], announcements: [], mayWrite: true})
        const onLobbyChatOpened = vi.fn()
        const user = userEvent.setup()
        render(<ChatPanel backend={world} reporter={SUPPORT} country={france} accountId={OWN_ACCOUNT}
                          lobbyRoom={{id: "abc", backend: lobby, country: "hu", name: "Carpathian Basin"}}
                          onLobbyChatOpened={onLobbyChatOpened}/>)

        expect(await screen.findByText("lobby line")).toBeDefined()
        expect(screen.getByRole("tab", {name: "Lobby"}).getAttribute("aria-selected")).toBe("true")
        expect(onLobbyChatOpened).toHaveBeenCalledTimes(1)
        await send(user, "ready now")
        expect(lobby.sendMessage).toHaveBeenCalledWith(expect.objectContaining({countryCode: "hu", text: "ready now"}))
        expect(world.sendMessage).not.toHaveBeenCalled()

        await user.click(screen.getByRole("tab", {name: "World"}))
        expect(await screen.findByText("world line")).toBeDefined()
        await user.type(messageBox(), "public draft")
        await user.click(screen.getByRole("tab", {name: "Lobby"}))
        expect((messageBox() as HTMLTextAreaElement).value).toBe("")
        await user.click(screen.getByRole("tab", {name: "World"}))
        await user.click(screen.getByRole("button", {name: "Fold the chat"}))
        await user.click(screen.getByRole("button", {name: "Chat"}))
        expect(screen.getByRole("tab", {name: "Lobby"}).getAttribute("aria-selected")).toBe("true")
    })

    it("puts Lobby first and returns to it after switching menus on mobile", async () => {
        const world = stubBackend([message("world", "world line")]).backend
        const flagRoom = {backend: stubBackend().backend, country: france}
        const lobbyRoom = {id: "abc", backend: stubBackend([message("lobby", "lobby line")]).backend, country: "fr"}
        function Phone() {
            const open = useScreen(state => state.sheet === "chat")
            return <>
                <ChatPanel backend={world} reporter={SUPPORT} country={france} compact open={open}
                           flagRoom={flagRoom} lobbyRoom={lobbyRoom}/>
                <TabBar clashes/>
            </>
        }
        const user = userEvent.setup()
        render(<Phone/>)
        await user.click(screen.getByRole("button", {name: "Chat"}))
        await screen.findByText("lobby line")
        await user.click(screen.getByRole("tab", {name: "World"}))
        expect(screen.getByText("world line")).toBeDefined()

        await user.click(screen.getByRole("button", {name: "Clash"}))
        expect(panel()).toBeNull()
        await user.click(screen.getByRole("button", {name: "Chat"}))
        expect(screen.getAllByRole("tab")[0]).toBe(screen.getByRole("tab", {name: "Lobby", selected: true}))
        expect(screen.getByText("lobby line")).toBeDefined()
    })

    it("counts lobby unread while compact Chat is closed and drops the tab when the player leaves", async () => {
        const world = stubBackend([message("world", "world line")]).backend
        const lobby = stubBackend([message("lobby", "lobby line")], [], 0).backend
        const chat = (open: boolean, joined: boolean) => <ChatPanel backend={world} reporter={SUPPORT} country={france}
                                                                   compact open={open}
                                                                   lobbyRoom={joined ? {id: "abc", backend: lobby, country: "fr"} : undefined}/>
        const view = render(chat(false, true))
        await waitFor(() => expect(unreadCount()).toBe(1))

        view.rerender(chat(true, true))
        expect(await screen.findByText("lobby line")).toBeDefined()
        expect(screen.getByRole("tab", {name: "Lobby"}).getAttribute("aria-selected")).toBe("true")
        expect(screen.queryByRole("textbox", {name: "Message"})).toBeNull()

        view.rerender(chat(true, false))
        expect(screen.queryByRole("tab", {name: "Lobby"})).toBeNull()
        expect(await screen.findByText("world line")).toBeDefined()
        expect(unreadCount()).toBe(0)
    })
})

describe("ChatPanel sound", () => {
    const withSound = (backend: ChatBackend, username?: string, accountId?: string) => {
        const playSound = vi.fn()
        return {
            playSound,
            user: userEvent.setup(),
            ...render(<ChatPanel backend={backend} reporter={SUPPORT}
                                 country={france}
                                 playSound={playSound}
                                 username={username}
                                 accountId={accountId}/>),
        }
    }

    it("pings for someone else's message, not for the history it opens on", async () => {
        const {backend, broadcast} = stubBackend([message("old", "from before")])
        const {playSound} = withSound(backend)

        await screen.findByText("from before")
        expect(playSound).not.toHaveBeenCalled()

        broadcast(message("live", "gm everyone", 1_700_000_050_000))
        await waitFor(() => expect(playSound).toHaveBeenCalledWith("chat"))
    })

    it("stays quiet for your own message, once its answer is in", async () => {
        const {backend, broadcast} = stubBackend()
        const {playSound, user} = withSound(backend)
        await screen.findByText("Nobody has said anything yet. Go on.")

        await send(user, "hello")
        await screen.findByText("hello")
        broadcast({...message("sent-hello", "hello"), authorAccountId: OWN_ACCOUNT})

        expect(playSound).not.toHaveBeenCalled()
    })

    it("stays quiet for a guest's own message whose broadcast comes first, once its account is known", async () => {
        const {backend, broadcast} = stubBackend()
        const {playSound, user} = withSound(backend)
        await screen.findByText("Nobody has said anything yet. Go on.")
        await send(user, "first")
        await screen.findByText("first")

        broadcast({...message("sent-hello", "hello", 1_700_000_200_000), authorAccountId: OWN_ACCOUNT})
        await screen.findByText("hello")
        await send(user, "hello")

        expect(playSound).not.toHaveBeenCalled()
    })

    it("stays quiet for your own message sent from another device", async () => {
        const {backend, broadcast} = stubBackend([message("old", "from before")])
        const {playSound} = withSound(backend, "ana_1", OWN_ACCOUNT)
        await screen.findByText("from before")

        broadcast({...message("live", "hello", 1_700_000_050_000), authorAccountId: OWN_ACCOUNT})
        await screen.findByText("hello")

        expect(playSound).not.toHaveBeenCalled()
    })

    it("pings for another account, even under the name this player holds", async () => {
        const {backend, broadcast} = stubBackend([message("old", "from before")])
        const {playSound} = withSound(backend, "ana_1", OWN_ACCOUNT)
        await screen.findByText("from before")

        broadcast({...message("live", "hello", 1_700_000_050_000), authorAccountId: "account-other"})

        await waitFor(() => expect(playSound).toHaveBeenCalledWith("chat"))
    })

    it("pings for a message with no account, even under the name this player holds", async () => {
        const {backend, broadcast} = stubBackend([message("old", "from before")])
        const {playSound} = withSound(backend, "ana_1")
        await screen.findByText("from before")

        broadcast({...message("live", "hello", 1_700_000_050_000), authorAccountId: ""})

        await waitFor(() => expect(playSound).toHaveBeenCalledWith("chat"))
    })

    it("pings for another guest", async () => {
        const {backend, broadcast} = stubBackend([message("old", "from before")])
        const {playSound, user} = withSound(backend)
        await screen.findByText("from before")
        await send(user, "mine")
        await screen.findByText("mine")

        broadcast({...message("live", "hello", 1_700_000_200_000), authorAccountId: "account-guest"})

        await waitFor(() => expect(playSound).toHaveBeenCalledWith("chat"))
    })
})

describe("ChatPanel", () => {
    it("shows what the server already holds", async () => {
        const {backend} = stubBackend([message("a", "who took Brittany")])
        setup(backend)

        expect(await screen.findByText("who took Brittany")).toBeDefined()
    })

    it("shows a message that arrives on the socket", async () => {
        const {backend, broadcast} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        broadcast(message("live", "gm everyone"))

        expect(await screen.findByText("gm everyone")).toBeDefined()
    })

    it("holds a message whose author is not named yet until it is, so no name shows blank", async () => {
        let answer: (nameplates: AccountNameplate[]) => void = () => {}
        useNameplates.getState().serve({nameplates: () => new Promise((resolve) => answer = resolve)})
        const {backend, broadcast} = stubBackend()
        setup(backend)
        await screen.findByText("Nobody has said anything yet. Go on.")

        broadcast({...message("late", "hello there"), authorAccountId: "account-late"})
        await act(async () => void await new Promise((resolve) => setTimeout(resolve, 50)))
        expect(screen.queryByText("hello there")).toBeNull()

        act(() => answer([{accountId: "account-late", ...plate("Late_one")}]))
        expect(await screen.findByText("hello there")).toBeDefined()
        expect(screen.getByText("Late_one")).toBeDefined()
    })

    it("shows a message once when the socket echoes what the send returned", async () => {
        const {backend, broadcast} = stubBackend()
        const {user} = setup(backend)
        await screen.findByRole("textbox", {name: "Message"})

        await send(user, "hello")
        await screen.findByText("hello")

        broadcast({...message("sent-hello", "hello"), authorAccountId: OWN_ACCOUNT})

        await waitFor(() => expect(screen.getAllByText("hello")).toHaveLength(1))
    })

    it("shows a bomb from the history as a line between the messages, not a bubble", async () => {
        const bomb: ChatAnnouncement = {
            kind: "bomb", id: "boom", announcedAt: 1_700_000_000_500, country: "fr", ground: "de", tile: 42, cleared: 3,
        }
        const {backend} = stubBackend([message("a", "before"), message("b", "after", 1_700_000_001_000)], [bomb])
        setup(backend)

        const line = (await screen.findByText("bombed Germany")).closest("li")!
        expect(line.className).toBe("chat-announcement")
        expect(line.textContent).toContain("France")
        expect(line.previousElementSibling?.textContent).toContain("before")
        expect(line.nextElementSibling?.textContent).toContain("after")
        expect(item("after").className).toContain("chat-message-opens")
    })

    it("names the landmass a bomb hit, not the country it belongs to", async () => {
        const bomb: ChatAnnouncement = {
            kind: "bomb", id: "boom", announcedAt: 1_700_000_000_500, country: "fr", ground: "au", landmass: 443, tile: 42, cleared: 3,
        }
        const {backend} = stubBackend([message("a", "before")], [bomb])
        setup(backend)

        expect(await screen.findByText("bombed Tasmania")).toBeTruthy()
    })

    it("says who was muted and for how long, as a line between the messages", async () => {
        const mute: ChatAnnouncement = {
            kind: "mute", id: "hush", announcedAt: 1_700_000_000_500, name: "guest_a1b2c3", muteKind: "chat", seconds: 3600,
        }
        const {backend} = stubBackend([message("a", "We target the players"), message("b", "thanks", 1_700_000_001_000)], [mute])
        setup(backend)

        const line = (await screen.findByText("has been muted for one hour", {exact: false})).closest("li")!
        expect(line.className).toBe("chat-announcement")
        expect(line.textContent).toContain("guest_a1b2c3 has been muted for one hour")
        expect(line.previousElementSibling?.textContent).toContain("We target the players")
    })

    it("shows a mute announced while the chat is open", async () => {
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "mute", id: "hush", announcedAt: Date.now(), name: "Ada_L", muteKind: "chat", seconds: 7200}))

        expect(await screen.findByText("has been muted for 2 hours", {exact: false})).toBeDefined()
    })

    it("says a mute of the GIFs takes the GIFs alone", async () => {
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "mute", id: "gifs", announcedAt: Date.now(), name: "Ada_L", muteKind: "gifs", seconds: 86400}))

        const line = (await screen.findByText("may not post GIFs for one day", {exact: false})).closest("li")!
        expect(line.textContent).toContain("Ada_L may not post GIFs for one day")
    })

    it("shows a bomb that lands while the chat is open", async () => {
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "bomb", id: "splash", announcedAt: Date.now(), country: "fr", cleared: 0}))

        expect(await screen.findByText("bombed the ocean")).toBeDefined()
    })

    it("says which flag fortified which territory, by the territory's own name", async () => {
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "fortify", id: "wall", announcedAt: Date.now(), country: "es", ground: "fr", landmass: 380, province: undefined, tiles: 137}))

        const line = (await screen.findByText("fortified French Guiana", {exact: false})).closest("li")!
        expect(line.className).toBe("chat-announcement")
        expect(line.textContent).toContain("Spain fortified French Guiana")
    })

    it("says which flag fortified which province, and the country it is in", async () => {
        translator().nameProvinces({english: {"31": "Bavaria"}, own: {}})
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "fortify", id: "wall", announcedAt: Date.now(), country: "fr", ground: "de", landmass: 2, province: 31, tiles: 4_675}))

        const line = (await screen.findByText("fortified Bavaria, Germany", {exact: false})).closest("li")!
        expect(line.textContent).toContain("France fortified Bavaria, Germany")
    })

    it("names a province that reads as its country once", async () => {
        translator().nameProvinces({english: {}, own: {}})
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "fortify", id: "wall", announcedAt: Date.now(), country: "fr", ground: "be", landmass: 9_999, province: 40, tiles: 300}))

        const line = (await screen.findByText("fortified Belgium", {exact: false})).closest("li")!
        expect(line.textContent).toContain("France fortified Belgium")
        expect(line.textContent).not.toContain("Belgium, Belgium")
    })

    it("says which country won the season, with its flag", async () => {
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        act(() => announce({kind: "champion", id: "crown", announcedAt: Date.now(), season: 0, countries: ["de"]}))

        const line = (await screen.findByText("Germany wins Season 0")).closest("li")!
        expect(line.className).toContain("chat-announcement-champion")
        expect(line.querySelector('.chat-announcement-icon img[src*="trophy"]')).not.toBeNull()
        expect(line.querySelectorAll(".country-flag")).toHaveLength(1)
    })

    it("tells a day's result by its number, and a battle's as the battle's, with its times", async () => {
        const {backend, announce} = stubBackend()
        setup(backend)

        await screen.findByText("Nobody has said anything yet. Go on.")
        const podium = [{country: "fr", rank: 1, points: 75}]
        act(() => announce({kind: "round", id: "day", announcedAt: Date.now(), number: 1, finale: false, own: false, times: 1, podium}))
        act(() => announce({kind: "round", id: "battle", announcedAt: Date.now(), number: 1, finale: false, own: true, times: 3, podium}))
        act(() => announce({kind: "round", id: "finale", announcedAt: Date.now(), number: 2, finale: true, own: true, times: 3, podium}))

        expect(await screen.findByText("Day 1 is over!")).toBeDefined()
        const battle = screen.getByText("The battle is over!").closest("li")!
        expect(within(battle).getByText("×3")).toBeDefined()
        expect(within(battle).queryByText(/Day/)).toBeNull()
        expect(screen.getByText("The Final Battle is over!")).toBeDefined()
    })

    it("says a message an operator removed was deleted, in its place and in the quote of a reply to it", async () => {
        const insult = message("a", "you all suck")
        const {backend, remove} = stubBackend([
            insult,
            {...message("b", "say that again", 1_700_000_100_000), authorAccountId: "account-bo", replyTo: {
                messageId: "a", authorAccountId: "account-ana", text: "you all suck",
            }},
        ])
        setup(backend)

        expect(await screen.findAllByText("you all suck")).toHaveLength(2)
        act(() => remove("a"))

        expect(screen.queryByText("you all suck")).toBeNull()
        expect(screen.getAllByText("This message has been deleted")).toHaveLength(2)
        expect(screen.getByText("say that again")).toBeDefined()
        expect(screen.queryByRole("button", {name: "Reply to Ana"})).toBeNull()
        expect(screen.queryByRole("button", {name: "Report this message from Ana"})).toBeNull()
    })

    it("renders message text as text, never as markup", async () => {
        const {backend} = stubBackend([message("a", "<img src=x onerror=alert(1)>")])
        const {container} = setup(backend)

        expect(await screen.findByText("<img src=x onerror=alert(1)>")).toBeDefined()
        expect(container.querySelector("img")).toBeNull()
    })

    it("marks a message with its author's flag, not with a country code", async () => {
        const {backend} = stubBackend([message("a", "Bonjour")])
        const {container} = setup(backend)

        await screen.findByText("Bonjour")
        const badge = container.querySelector(".chat-message-country")!
        expect(badge.querySelectorAll(".country-flag")).toHaveLength(1)
        expect(badge.textContent).toBe("")
        expect(badge.getAttribute("title")).toBe("France")
    })

    it("names the country its flag stands for, for anyone who cannot see it", async () => {
        const {backend} = stubBackend([message("a", "Bonjour")])
        setup(backend)

        await screen.findByText("Bonjour")
        expect(screen.getByRole("img", {name: "France"})).toBeDefined()
    })

    it("introduces an author once, not on every message of their run", async () => {
        const {backend} = stubBackend([
            message("a", "first"),
            message("b", "second", 1_700_000_060_000),
            {...message("c", "third", 1_700_000_120_000), authorAccountId: "account-bo"},
        ])
        const {container} = setup(backend)
        await screen.findByText("first")

        expect(container.querySelectorAll(".chat-message-head")).toHaveLength(2)
        expect(item("first").querySelector(".chat-message-head")).not.toBeNull()
        expect(item("second").querySelector(".chat-message-head")).toBeNull()
        expect(item("third").querySelector(".chat-message-head")).not.toBeNull()
    })

    describe("showing that a message just landed", () => {
        it("highlights one that arrives while the panel is open", async () => {
            const {backend, broadcast} = stubBackend([message("a", "old news")])
            setup(backend)
            await screen.findByText("old news")

            broadcast(message("live", "gm everyone", 1_700_000_200_000))

            await waitFor(() => expect(item("gm everyone").className).toContain("chat-message-new"))
            expect(item("old news").className).not.toContain("chat-message-new")
        })

        it("stops highlighting it once it has been seen", async () => {
            vi.useFakeTimers()
            try {
                const {backend, broadcast} = stubBackend([message("a", "old news")])
                render(<ChatPanel backend={backend} reporter={SUPPORT} country={france}/>)
                await vi.waitFor(() => item("old news"))

                broadcast(message("live", "gm everyone", 1_700_000_200_000))
                await vi.waitFor(() => item("gm everyone"))
                expect(item("gm everyone").className).toContain("chat-message-new")

                await act(async () => void vi.advanceTimersByTime(5_000))

                expect(item("gm everyone").className).not.toContain("chat-message-new")
            } finally {
                vi.useRealTimers()
            }
        })

        it("does not highlight the message you just sent yourself", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "mine{Enter}")
            await screen.findByText("mine")

            expect(item("mine").className).not.toContain("chat-message-new")
        })
    })

    describe("as a guest", () => {
        it("asks for no name: the composer is open at once", async () => {
            const {backend} = stubBackend()
            const {container} = setup(backend)

            expect(await screen.findByRole("textbox", {name: "Message"})).toBeDefined()
            expect(container.querySelector(".chat-identity")?.textContent).toBe("as a guest")
        })

        it("says the name the server gave it once a message went out", async () => {
            const {backend} = stubBackend()
            const {container, user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await send(user, "hello")

            await waitFor(() => expect(container.querySelector(".chat-identity")?.textContent)
                .toBe(`as ${OWN_GUEST}`))
        })

        it("keeps its author id for next time, and drops a name an older build stored", async () => {
            window.localStorage.setItem(
                CHAT_IDENTITY_STORAGE_KEY,
                JSON.stringify({authorId: "author-1", name: "Ana"}),
            )
            const {backend} = stubBackend()
            setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await waitFor(() => expect(JSON.parse(window.localStorage.getItem(CHAT_IDENTITY_STORAGE_KEY)!))
                .toEqual({authorId: "author-1"}))
        })
    })

    describe("with a username", () => {
        it("asks for no name, and says the username it posts as", async () => {
            const {backend} = stubBackend()
            const {container} = setup(backend, "ana_1")

            expect(await screen.findByRole("textbox", {name: "Message"})).toBeDefined()
            expect(container.querySelector(".chat-identity")?.textContent).toBe("as ana_1")
        })
    })

    describe("sending", () => {
        beforeEach(() => window.localStorage.setItem(
            CHAT_IDENTITY_STORAGE_KEY,
            JSON.stringify({authorId: "author-1"}),
        ))

        it("posts the message with the country being played", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Enter}")

            expect(backend.sendMessage).toHaveBeenCalledWith({
                countryCode: "fr",
                text: "hello",
            })
        })

        it("clears the box on success", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Enter}")

            await waitFor(() => expect(messageBox()).toHaveProperty("value", ""))
        })

        it("keeps what was typed while the message was in flight", async () => {
            const {backend} = stubBackend()
            let land = (message: ChatMessage) => void message
            backend.sendMessage.mockImplementation(() => new Promise(resolve => {
                land = resolve as typeof land
            }))
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "first{Enter}")
            await user.type(messageBox(), "second")
            land(message("first", "first"))

            await waitFor(() => expect(messageBox()).toHaveProperty("value", "second"))
        })

        it("keeps the text when the server refuses it, and says why", async () => {
            const {backend} = stubBackend()
            backend.sendMessage.mockRejectedValue(new ChatRateLimitedError())
            vi.spyOn(console, "error").mockImplementation(() => {})
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Enter}")

            expect(await screen.findByRole("alert")).toHaveProperty(
                "textContent",
                "You're sending messages too fast. Give it a few seconds.",
            )
            expect(messageBox()).toHaveProperty("value", "hello")
        })

        it("says until when a muted player is muted, and keeps the text", async () => {
            const until = Date.now() + 3600_000
            const {backend} = stubBackend()
            backend.sendMessage.mockRejectedValue(new ChatMutedError(until))
            vi.spyOn(console, "error").mockImplementation(() => {})
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Enter}")

            const clock = new Intl.DateTimeFormat(undefined, {hour: "2-digit", minute: "2-digit"})
            expect(await screen.findByRole("alert")).toHaveProperty("textContent", `You are muted until ${clock.format(until)}.`)
            expect(messageBox()).toHaveProperty("value", "hello")
        })

        it("says until when a player muted from GIFs may post one", async () => {
            const until = Date.now() + 3600_000
            const {backend} = stubBackend()
            backend.sendMessage.mockRejectedValue(new ChatMutedError(until, "gifs"))
            vi.spyOn(console, "error").mockImplementation(() => {})
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Enter}")

            const clock = new Intl.DateTimeFormat(undefined, {hour: "2-digit", minute: "2-digit"})
            expect(await screen.findByRole("alert")).toHaveProperty("textContent", `You may not post GIFs until ${clock.format(until)}.`)
        })

        it("says so when no session could be had to send it", async () => {
            const {backend} = stubBackend()
            backend.sendMessage.mockRejectedValue(new ChatNoSessionError())
            vi.spyOn(console, "error").mockImplementation(() => {})
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Enter}")

            expect(await screen.findByRole("alert")).toHaveProperty(
                "textContent",
                "Could not start a session to chat. Try again in a moment.",
            )
            expect(messageBox()).toHaveProperty("value", "hello")
        })

        it("refuses an empty message without asking the server", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "   {Enter}")

            expect(backend.sendMessage).not.toHaveBeenCalled()
        })

        it("refuses a message the server would reject as too long", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.click(messageBox())
            await user.paste("x".repeat(281))
            await user.click(screen.getByRole("button", {name: "Send"}))

            expect(backend.sendMessage).not.toHaveBeenCalled()
        })

        it("keeps a pasted message on one line", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.click(messageBox())
            await user.paste("first line\nsecond line")

            expect(messageBox()).toHaveProperty("value", "first line second line")
        })

        it("sends on Shift+Enter rather than breaking the line", async () => {
            const {backend} = stubBackend()
            const {user} = setup(backend)
            await screen.findByRole("textbox", {name: "Message"})

            await user.type(messageBox(), "hello{Shift>}{Enter}{/Shift}")

            await waitFor(() => expect(backend.sendMessage).toHaveBeenCalledTimes(1))
            expect(messageBox()).toHaveProperty("value", "")
        })
    })

    describe("when the chat cannot be loaded", () => {
        it("shows nothing at all rather than an empty box", async () => {
            const {backend} = stubBackend()
            backend.getHistory.mockRejectedValue(new Error("boom"))
            vi.spyOn(console, "error").mockImplementation(() => {})
            setup(backend)

            await waitFor(() => expect(panel()).toBeNull())
        })

    })

    describe("folded", () => {
        beforeEach(() => vi.stubGlobal("matchMedia", () => ({matches: true})))
        afterEach(() => vi.unstubAllGlobals())

        it("quotes the newest message under the header while it is closed", async () => {
            const {backend, broadcast} = stubBackend([message("a", "seen already")])
            setup(backend)
            await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

            broadcast(message("b", "who took Brittany", 1_700_000_200_000))

            const header = await screen.findByRole("button", {name: /Chat/})
            await waitFor(() => expect(header.textContent).toContain("who took Brittany"))
            expect(header.textContent).toContain("Ana")
        })

        it("highlights what was missed once it is opened", async () => {
            const {backend, broadcast} = stubBackend([message("a", "seen already")])
            const {user} = setup(backend)
            await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

            broadcast(message("b", "and one more", 1_700_000_200_000))
            await screen.findByLabelText("1 new message")

            await user.click(screen.getByRole("button", {name: /Chat/}))

            await waitFor(() => expect(item("and one more").className).toContain("chat-message-new"))
            expect(item("seen already").className).not.toContain("chat-message-new")
        })

        it("counts what arrived while it was closed, and only that", async () => {
            const {backend, broadcast} = stubBackend([message("a", "seen already")])
            setup(backend)
            await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

            expect(screen.queryByLabelText(/new messages/)).toBeNull()

            broadcast(message("b", "and one more", 1_700_000_200_000))

            expect(await screen.findByLabelText("1 new message")).toBeDefined()
        })
    })
})

describe("ChatPanel's seen mark", () => {
    const T = 1_700_000_000_000
    const bomb = (id: string, announcedAt: number): ChatAnnouncement =>
        ({kind: "bomb", id, announcedAt, country: "de", cleared: 3})

    afterEach(() => {
        vi.useRealTimers()
        vi.unstubAllGlobals()
    })

    describe("folded", () => {
        beforeEach(() => vi.stubGlobal("matchMedia", () => ({matches: true})))

        it("counts every line said since the last visit, bombs too", async () => {
            const {backend} = stubBackend(
                [message("a", "seen last time", T), message("b", "said while away", T + 2_000)],
                [bomb("x", T + 1_000)],
                T)
            setup(backend)

            expect(await screen.findByLabelText("2 new messages")).toBeDefined()
        })

        it("does not count what the player said itself on another visit", async () => {
            const {backend} = stubBackend([message("a", "mine, from my phone", T + 1_000)], [], T)
            setup(backend, "Ana", "account-ana")
            await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

            expect(screen.queryByLabelText(/new message/)).toBeNull()
        })

        it("counts what another account said under the name the player holds", async () => {
            const {backend} = stubBackend([message("a", "not mine", T + 1_000)], [], T)
            setup(backend, "Ana", OWN_ACCOUNT)

            expect(await screen.findByLabelText("1 new message")).toBeDefined()
        })

        it("counts nothing on a first visit, and keeps a mark for the next one", async () => {
            vi.useFakeTimers({shouldAdvanceTime: true})
            const {backend} = stubBackend([message("a", "before you came", T)])
            setup(backend)
            await act(async () => {
            })

            await act(async () => void vi.advanceTimersByTime(2_000))

            expect(screen.queryByLabelText(/new message/)).toBeNull()
            expect(backend.markSeen).toHaveBeenCalledWith(T)
        })

        it("marks nothing while it stays closed", async () => {
            vi.useFakeTimers({shouldAdvanceTime: true})
            const {backend, broadcast} = stubBackend([message("a", "seen last time", T)], [], T)
            setup(backend)
            await screen.findByLabelText("Live chat")

            broadcast(message("b", "while closed", T + 1_000))
            await screen.findByLabelText("1 new message")
            await act(async () => void vi.advanceTimersByTime(5_000))

            expect(backend.markSeen).not.toHaveBeenCalled()
        })

        it("puts what was missed since the last visit under an Unread line once it is opened", async () => {
            const {backend} = stubBackend([message("a", "seen last time", T), message("b", "said while away", T + 1_000)], [], T)
            const {user} = setup(backend)
            await screen.findByLabelText("1 new message")

            await user.click(screen.getByRole("button", {name: /Chat/}))

            const unread = await screen.findByRole("separator")
            expect(unread.textContent).toBe("Unread")
            expect(item("said while away").previousElementSibling).toBe(unread)
        })
    })

    it("marks what lands while it is open, a bomb too, once things settle", async () => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        const {backend, broadcast, announce} = stubBackend([message("a", "seen last time", T)], [], T)
        setup(backend)
        await vi.waitFor(() => item("seen last time"))

        broadcast(message("b", "one", T + 1_000))
        announce(bomb("x", T + 2_000))
        await vi.waitFor(() => item("one"))
        expect(backend.markSeen).not.toHaveBeenCalled()

        await act(async () => void vi.advanceTimersByTime(2_000))

        expect(backend.markSeen).toHaveBeenCalledTimes(1)
        expect(backend.markSeen).toHaveBeenCalledWith(T + 2_000)
    })

    it("keeps the mark at once when the page goes away", async () => {
        const {backend, broadcast} = stubBackend([message("a", "seen last time", T)], [], T)
        setup(backend)
        await screen.findByText("seen last time")

        broadcast(message("b", "just now", T + 1_000))
        await screen.findByText("just now")
        window.dispatchEvent(new Event("pagehide"))

        expect(backend.markSeen).toHaveBeenCalledWith(T + 1_000)
    })

    it("does not count a hidden page as seeing, even open", async () => {
        const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true)
        try {
            const {backend, broadcast} = stubBackend([message("a", "seen last time", T)], [], T)
            render(<ChatPanel backend={backend} reporter={SUPPORT} country={france}/>)
            await screen.findByText("seen last time")

            broadcast(message("b", "while you were away", T + 1_000))

            await waitFor(() => expect(unreadCount()).toBe(1))
            hidden.mockReturnValue(false)
            act(() => void document.dispatchEvent(new Event("visibilitychange")))
            await waitFor(() => expect(unreadCount()).toBe(0))
        } finally {
            hidden.mockRestore()
        }
    })

    it("tells a phone's tab what was missed since the last visit", async () => {
        const {backend} = stubBackend([message("a", "said while away", T + 1_000)], [bomb("x", T + 2_000)], T)
        render(<ChatPanel backend={backend} reporter={SUPPORT} country={france} compact open={false}/>)

        await waitFor(() => expect(unreadCount()).toBe(2))
    })

    it("takes the tab's count away with it", async () => {
        const {backend} = stubBackend([message("a", "said while away", T + 1_000)], [], T)
        const view = render(<ChatPanel backend={backend} reporter={SUPPORT} country={france} compact open={false}/>)
        await waitFor(() => expect(unreadCount()).toBe(1))

        view.unmount()

        expect(unreadCount()).toBe(0)
    })
})

describe("ChatPanel's Unread line", () => {
    const T = 1_700_000_000_000
    const LINE_PX = 50
    const VIEW_PX = 150

    const box = (top: number, bottom: number) =>
        ({top, bottom, left: 0, right: 0, width: 0, height: bottom - top, x: 0, y: top, toJSON: () => ({})}) as DOMRect

    // jsdom lays nothing out: every line of the log is LINE_PX tall, in a log VIEW_PX tall.
    function layOut() {
        const lines = (log: Element) => [...log.querySelectorAll(".chat-messages > li")]
        vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (this: Element) {
            if (this.classList.contains("chat-log")) return box(0, VIEW_PX)
            const log = this.closest(".chat-log")
            const index = log ? lines(log).indexOf(this) : -1
            if (!log || index < 0) return box(0, 0)
            const top = index * LINE_PX - log.scrollTop
            return box(top, top + LINE_PX)
        })
        vi.spyOn(Element.prototype, "scrollHeight", "get").mockImplementation(function (this: Element) {
            return lines(this).length * LINE_PX
        })
        vi.spyOn(Element.prototype, "clientHeight", "get").mockImplementation(function (this: Element) {
            return this.classList.contains("chat-log") ? VIEW_PX : 0
        })
    }

    const backlog = () => stubBackend(
        [0, 1, 2, 3, 4, 5].map(i => message(`m${i}`, `line ${i}`, T + i * 1_000)),
        [],
        T + 1_000)

    const open = (backend: ChatBackend) => ({
        user: userEvent.setup({advanceTimers: vi.advanceTimersByTime}),
        ...render(<ChatPanel backend={backend} reporter={SUPPORT} country={france}/>),
    })

    const log = () => document.querySelector(".chat-log")!

    beforeEach(() => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        layOut()
    })

    afterEach(() => {
        vi.useRealTimers()
        vi.restoreAllMocks()
    })

    it("opens on the first unread line, under an Unread line, and marks only what it shows", async () => {
        const {backend} = backlog()
        open(backend)

        const unread = await screen.findByRole("separator")
        expect(item("line 2").previousElementSibling).toBe(unread)
        expect(log().scrollTop).toBeGreaterThan(0)
        await waitFor(() => expect(unreadCount()).toBe(3))

        await act(async () => void vi.advanceTimersByTime(2_000))
        expect(backend.markSeen).toHaveBeenCalledTimes(1)
        expect(backend.markSeen).toHaveBeenCalledWith(T + 2_000)
    })

    it("marks more as the player scrolls down, in one call however fast", async () => {
        const {backend} = backlog()
        open(backend)
        await screen.findByRole("separator")

        for (const top of [100, 150, 176]) {
            log().scrollTop = top
            fireEvent.scroll(log())
        }

        await waitFor(() => expect(unreadCount()).toBe(1))
        await act(async () => void vi.advanceTimersByTime(2_000))
        expect(backend.markSeen).toHaveBeenCalledTimes(1)
        expect(backend.markSeen).toHaveBeenCalledWith(T + 4_000)
    })

    it("goes to the newest line from the button, and so marks everything", async () => {
        const {backend} = backlog()
        const {user} = open(backend)
        await screen.findByRole("separator")

        await user.click(screen.getByRole("button", {name: "New messages"}))

        await waitFor(() => expect(unreadCount()).toBe(0))
        expect(screen.queryByRole("button", {name: "New messages"})).toBeNull()
        await act(async () => void vi.advanceTimersByTime(2_000))
        expect(backend.markSeen).toHaveBeenLastCalledWith(T + 5_000)
    })

    it("draws no Unread line when nothing was missed, and opens on the newest", async () => {
        const {backend} = stubBackend([0, 1, 2, 3].map(i => message(`m${i}`, `line ${i}`, T + i * 1_000)), [], T + 3_000)
        open(backend)
        await screen.findByText("line 3")

        expect(screen.queryByRole("separator")).toBeNull()
        expect(log().scrollTop).toBe(4 * LINE_PX)
        expect(screen.queryByRole("button", {name: "New messages"})).toBeNull()
    })
})

describe("ChatPanel reactions", () => {
    const clown = (count: number, mine: boolean, reactorAccountIds: string[] = []) =>
        ({reaction: Reaction.CLOWN, count, mine, reactorAccountIds})

    it("puts a reaction on from the picker", async () => {
        const {backend} = stubBackend([message("m1", "gm")])
        const {user} = setup(backend, "Ana")
        await screen.findByText("gm")

        await user.click(screen.getByRole("button", {name: "Add a reaction"}))
        await user.click(screen.getByRole("button", {name: "Clown"}))

        expect(backend.react).toHaveBeenCalledWith({messageId: "m1", reaction: Reaction.CLOWN, on: true})
        expect(await screen.findByRole("button", {name: "Clown: 1", pressed: true})).toBeDefined()
        expect(screen.queryByRole("group", {name: "Reactions"})).toBeNull()
    })

    it("takes its own reaction off from the count", async () => {
        const {backend} = stubBackend([{...message("m1", "gm"), reactions: [clown(2, true)]}])
        const {user} = setup(backend)

        await user.click(await screen.findByRole("button", {name: "Clown: 2", pressed: true}))

        expect(backend.react).toHaveBeenCalledWith({messageId: "m1", reaction: Reaction.CLOWN, on: false})
    })

    it("keeps its own mark through a count from the stream, which knows nobody", async () => {
        const {backend, broadcastReactions} = stubBackend([{...message("m1", "gm"), reactions: [clown(1, true)]}])
        setup(backend)
        await screen.findByRole("button", {name: "Clown: 1", pressed: true})

        act(() => broadcastReactions({messageId: "m1", reactions: [clown(3, false)], version: 2}))

        expect(await screen.findByRole("button", {name: "Clown: 3", pressed: true})).toBeDefined()
    })

    it("undoes a reaction the server refused", async () => {
        const {backend} = stubBackend([message("m1", "gm")])
        backend.react.mockRejectedValueOnce(new ChatRejectedError())
        const {user} = setup(backend)
        await screen.findByText("gm")

        await user.click(screen.getByRole("button", {name: "Add a reaction"}))
        await user.click(screen.getByRole("button", {name: "Clown"}))

        await waitFor(() => expect(screen.queryByRole("button", {name: /^Clown: /})).toBeNull())
    })

    it("undoes a reaction refused to a muted player, and says it is muted", async () => {
        const {backend} = stubBackend([message("m1", "gm")])
        backend.react.mockRejectedValueOnce(new ChatMutedError(Date.now() + 3600_000))
        vi.spyOn(console, "error").mockImplementation(() => {})
        const {user} = setup(backend)
        await screen.findByText("gm")

        await user.click(screen.getByRole("button", {name: "Add a reaction"}))
        await user.click(screen.getByRole("button", {name: "Clown"}))

        await waitFor(() => expect(screen.queryByRole("button", {name: /^Clown: /})).toBeNull())
        expect((await screen.findByRole("alert")).textContent).toMatch(/^You are muted until /)
    })

    it("closes the picker on Escape", async () => {
        const {backend} = stubBackend([message("m1", "gm")])
        const {user} = setup(backend)
        await screen.findByText("gm")

        await user.click(screen.getByRole("button", {name: "Add a reaction"}))
        await user.keyboard("{Escape}")

        expect(screen.queryByRole("group", {name: "Reactions"})).toBeNull()
    })
})

describe("ChatPanel replies", () => {
    beforeEach(() => window.localStorage.setItem(
        CHAT_IDENTITY_STORAGE_KEY,
        JSON.stringify({authorId: "author-1"}),
    ))

    const replying = () => document.querySelector<HTMLElement>(".chat-replying")

    const open = async () => {
        const stub = stubBackend([message("m1", "who holds the north"), message("m2", "gm", 1_700_000_001_000)])
        const view = setup(stub.backend)
        await screen.findByText("who holds the north")
        return {...stub, ...view}
    }

    it("sends a reply to the message whose button was pressed, and shows it above the box meanwhile", async () => {
        const {backend, user} = await open()

        await user.click(within(item("who holds the north")).getByRole("button", {name: "Reply to Ana"}))

        expect(replying()?.textContent).toBe("Replying to Ana who holds the north")
        expect(document.activeElement).toBe(messageBox())

        await user.type(messageBox(), "we do{Enter}")

        expect(backend.sendMessage).toHaveBeenCalledWith({
            countryCode: "fr",
            text: "we do",
            replyTo: "m1",
        })
        await waitFor(() => expect(replying()).toBeNull())
    })

    it("takes the focus back to the box when the same message is picked again", async () => {
        const {user} = await open()
        const reply = within(item("gm")).getByRole("button", {name: "Reply to Ana"})

        await user.click(reply)
        messageBox().blur()
        await user.click(reply)

        expect(document.activeElement).toBe(messageBox())
        expect(replying()?.textContent).toBe("Replying to Ana gm")
    })

    it("sends a plain message again once the reply is sent", async () => {
        const {backend, user} = await open()
        await user.click(within(item("gm")).getByRole("button", {name: "Reply to Ana"}))
        await user.type(messageBox(), "gm gm{Enter}")
        await waitFor(() => expect(backend.sendMessage).toHaveBeenCalledTimes(1))

        await user.type(messageBox(), "anyone here{Enter}")

        await waitFor(() => expect(backend.sendMessage).toHaveBeenCalledTimes(2))
        expect(backend.sendMessage.mock.calls[1][0].replyTo).toBeUndefined()
    })

    it("answers the last message picked", async () => {
        const {backend, user} = await open()

        await user.click(within(item("who holds the north")).getByRole("button", {name: "Reply to Ana"}))
        await user.click(within(item("gm")).getByRole("button", {name: "Reply to Ana"}))
        await user.type(messageBox(), "gm{Enter}")

        expect(backend.sendMessage.mock.calls[0][0].replyTo).toBe("m2")
    })

    it("drops the reply from its cross, and from Escape", async () => {
        const {backend, user} = await open()

        await user.click(within(item("gm")).getByRole("button", {name: "Reply to Ana"}))
        await user.click(screen.getByRole("button", {name: "Cancel the reply"}))
        expect(replying()).toBeNull()

        await user.click(within(item("gm")).getByRole("button", {name: "Reply to Ana"}))
        await user.keyboard("{Escape}")
        expect(replying()).toBeNull()

        await user.type(messageBox(), "never mind{Enter}")
        expect(backend.sendMessage.mock.calls[0][0].replyTo).toBeUndefined()
    })

    it("keeps the reply and the text when the message is refused", async () => {
        const {backend, user} = await open()
        backend.sendMessage.mockRejectedValueOnce(new ChatRateLimitedError())

        await user.click(within(item("gm")).getByRole("button", {name: "Reply to Ana"}))
        await user.type(messageBox(), "gm gm{Enter}")

        await screen.findByRole("alert")
        expect(replying()?.textContent).toBe("Replying to Ana gm")
        expect(messageBox()).toHaveProperty("value", "gm gm")
    })

    it("drops a reply to a message that is gone, says so, and keeps the text", async () => {
        const {backend, user} = await open()
        backend.sendMessage.mockRejectedValueOnce(new ChatMessageGoneError())

        await user.click(within(item("gm")).getByRole("button", {name: "Reply to Ana"}))
        await user.type(messageBox(), "gm gm{Enter}")

        expect((await screen.findByRole("alert")).textContent).toBe("The message you replied to is gone.")
        expect(replying()).toBeNull()
        expect(messageBox()).toHaveProperty("value", "gm gm")
    })
})

describe("ChatPanel reports", () => {
    const theirs = message("m1", "you all suck")
    const mine = {...message("m2", "no u", 1_700_000_001_000), authorAccountId: OWN_ACCOUNT}

    it("reports a message from its flag, with the details, by its own id, and marks it reported", async () => {
        const {backend} = stubBackend([theirs, mine])
        const reportPlayer = vi.fn(async () => undefined)
        render(<ChatPanel backend={backend} country={france} username="ana_1" accountId={OWN_ACCOUNT} reporter={{reportPlayer}}/>)
        await screen.findByText("you all suck")
        const user = userEvent.setup()

        expect(within(item("no u")).queryByRole("button", {name: /^Report/})).toBeNull()
        await user.click(within(item("you all suck")).getByRole("button", {name: "Report this message from Ana"}))
        const dialog = screen.getByRole("dialog", {name: "Report a message"})
        expect(within(dialog).getByText("you all suck")).toBeDefined()

        await user.type(within(dialog).getByRole("textbox", {name: "Details"}), "every day")
        await user.click(within(dialog).getByRole("button", {name: "Send"}))

        expect(reportPlayer.mock.calls).toEqual([[{accountId: "account-ana", reason: "chat-abuse", text: "every day", messageId: "m1"}]])
        expect((await within(dialog).findByRole("status")).textContent).toBe("Sent. Thank you!")
        await user.click(within(dialog).getByText("Close"))
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(within(item("you all suck")).getByRole("img", {name: "Reported"})).toBeDefined()
    })

    it("closes the report on Escape, and keeps the phone's sheet open", async () => {
        const {backend} = stubBackend([theirs])
        const onOpenChange = vi.fn()
        render(<ChatPanel backend={backend} country={france} compact open onOpenChange={onOpenChange} reporter={{reportPlayer: vi.fn()}}/>)
        await screen.findByText("you all suck")
        const user = userEvent.setup()

        await user.click(within(item("you all suck")).getByRole("button", {name: "Report this message from Ana"}))
        await user.keyboard("{Escape}")

        expect(screen.queryByRole("dialog", {name: "Report a message"})).toBeNull()
        expect(onOpenChange).not.toHaveBeenCalled()
    })
})

describe("ChatPanel size", () => {
    const wanted = () => ({
        width: document.documentElement.style.getPropertyValue(WANTED_WIDTH),
        height: document.documentElement.style.getPropertyValue(WANTED_HEIGHT),
    })

    beforeEach(() => window.localStorage.setItem(CHAT_SIZE_STORAGE_KEY, JSON.stringify({width: 520, height: 640})))

    it("opens at the size the player left it", async () => {
        const {backend} = stubBackend()
        setup(backend)
        await screen.findByRole("textbox", {name: "Message"})

        expect(wanted()).toEqual({width: "520px", height: "640px"})
    })

    it("goes back to its first size on a double-click of an edge", async () => {
        const {backend} = stubBackend()
        const {container} = setup(backend)
        await screen.findByRole("textbox", {name: "Message"})

        fireEvent.doubleClick(container.querySelector(".chat-resize-corner")!)

        expect(wanted()).toEqual({width: "", height: ""})
        expect(window.localStorage.getItem(CHAT_SIZE_STORAGE_KEY)).toBeNull()
    })

    it("hands the page its size back once it is gone", async () => {
        const {backend} = stubBackend()
        const {unmount} = setup(backend)
        await screen.findByRole("textbox", {name: "Message"})

        unmount()

        expect(wanted()).toEqual({width: "", height: ""})
    })
})

describe("ChatPanel on a desktop", () => {
    it("folds from its header and unfolds again", async () => {
        const {backend} = stubBackend([message("a", "who took Brittany")])
        const {user} = setup(backend)
        expect(await screen.findByText("who took Brittany")).toBeDefined()

        await user.click(screen.getByRole("button", {name: "Fold the chat"}))
        expect(screen.queryByText("who took Brittany")).toBeNull()

        await user.click(screen.getByRole("button", {name: /Chat/}))
        expect(await screen.findByText("who took Brittany")).toBeDefined()
    })

    it("keeps the fold from one visit to the next", async () => {
        const {backend} = stubBackend([message("a", "who took Brittany")])
        const {user} = setup(backend)

        await user.click(screen.getByRole("button", {name: "Fold the chat"}))

        expect(window.localStorage.getItem("clickplanet-chat-open")).toBe("false")
    })

    describe("in a small frame", () => {
        beforeEach(() => vi.stubGlobal("matchMedia", (query: string) => ({matches: query === SMALL_FRAME})))
        afterEach(() => vi.unstubAllGlobals())

        it("starts folded until the player opens it", async () => {
            const {backend} = stubBackend([message("a", "who took Brittany")])
            const {user} = setup(backend)

            expect(screen.queryByRole("button", {name: "Fold the chat"})).toBeNull()

            await user.click(screen.getByRole("button", {name: /Chat/}))

            expect(await screen.findByText("who took Brittany")).toBeDefined()
            expect(window.localStorage.getItem("clickplanet-chat-open")).toBe("true")
        })

        it("starts open as the player left it open", async () => {
            useScreen.setState({chatOpen: true})
            const {backend} = stubBackend([message("a", "who took Brittany")])
            setup(backend)

            expect(await screen.findByText("who took Brittany")).toBeDefined()
        })
    })
})

describe("ChatPanel's players", () => {
    const players: RosterEntry[] = [
        {key: "k1", accountId: "account-ana", name: "ana", countryCode: "fr", guest: false, admin: false, color: NameColor.UNSPECIFIED},
        {key: "k2", accountId: "account-b0b", name: "guest_b0b0b0", countryCode: "de", guest: true, admin: false, color: NameColor.UNSPECIFIED},
    ]

    it("shows who is online beside the chat, and goes back to it", async () => {
        const {backend} = stubBackend([message("a", "who took Brittany")])
        const user = userEvent.setup()
        online(players)
        render(<ChatPanel backend={backend} reporter={SUPPORT} country={france}/>)
        await screen.findByText("who took Brittany")

        await user.click(screen.getByRole("tab", {name: "2 players online"}))
        expect(screen.getByText("ana")).toBeDefined()
        expect(screen.queryByText("who took Brittany")).toBeNull()

        await user.click(screen.getByRole("tab", {name: "Chat"}))
        expect(await screen.findByText("who took Brittany")).toBeDefined()
    })

    it("counts on the Chat tab what lands while the list is shown, until the chat is shown again", async () => {
        const T = 1_700_000_000_000
        const {backend, broadcast} = stubBackend([message("a", "who took Brittany", T)], [], T)
        const user = userEvent.setup()
        online(players)
        render(<ChatPanel backend={backend} reporter={SUPPORT} country={france}/>)
        await screen.findByText("who took Brittany")
        await user.click(screen.getByRole("tab", {name: "2 players online"}))

        act(() => broadcast(message("b", "we did", T + 1_000)))
        act(() => broadcast(message("c", "and Normandy", T + 2_000)))

        expect(await screen.findByRole("tab", {name: "Chat, 2 new messages"})).toBeDefined()
        await user.click(screen.getByRole("tab", {name: /Chat/}))
        expect(await screen.findByText("and Normandy")).toBeDefined()
        expect(screen.getByRole("tab", {name: "Chat"})).toBeDefined()
    })

    it("counts one player in the singular", () => {
        online(players.slice(0, 1))
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france}/>)
        expect(screen.getByRole("tab", {name: "1 player online"})).toBeDefined()
    })

    it("says so when nobody is playing", async () => {
        const user = userEvent.setup()
        online([])
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france}/>)

        await user.click(screen.getByRole("tab", {name: "0 players online"}))
        expect(screen.getByText("Nobody is playing right now.")).toBeDefined()
    })

    it("offers no list without a roster", () => {
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france}/>)
        expect(screen.queryByRole("tab")).toBeNull()
    })
})

describe("ChatPanel's Discord bar", () => {
    const IN_SERVER = {serverUrl: "https://discord.com/channels/1/2"}
    const discord = () => screen.queryByRole("link", {name: "Open Discord"})

    it("sits over the chat, and not over who is online", async () => {
        const user = userEvent.setup()
        online([])
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france} discord={IN_SERVER}/>)
        expect(discord()).not.toBeNull()

        await user.click(screen.getByRole("tab", {name: "0 players online"}))
        expect(discord()).toBeNull()
    })

    it("is in the phone's sheet too", () => {
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france} compact open discord={IN_SERVER}/>)
        expect(discord()).not.toBeNull()
    })

    it("stays gone once its cross is pressed, through a fold of the chat", async () => {
        const user = userEvent.setup()
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france} discord={IN_SERVER}/>)

        await user.click(screen.getByRole("button", {name: "Hide Discord"}))
        await user.click(screen.getByRole("button", {name: "Fold the chat"}))
        await user.click(screen.getByRole("button", {name: /Chat/}))

        expect(discord()).toBeNull()
    })
})

describe("ChatPanel on a phone", () => {
    const phone = (backend: ChatBackend, open: boolean, onOpenChange = vi.fn()) =>
        render(<ChatPanel backend={backend} reporter={SUPPORT} country={france} compact open={open} onOpenChange={onOpenChange}/>)

    it("is a sheet while it is open, and closes on its ×", async () => {
        const {backend} = stubBackend([message("a", "who took Brittany")])
        const onOpenChange = vi.fn()
        phone(backend, true, onOpenChange)

        expect(await screen.findByText("who took Brittany")).toBeDefined()
        fireEvent.click(screen.getByRole("button", {name: "Close"}))
        expect(onOpenChange).toHaveBeenCalledWith(false)
    })

    it("shows nothing while it is closed and nobody spoke", async () => {
        const {backend} = stubBackend([message("a", "seen already")])
        const {container} = phone(backend, false)
        await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

        expect(container.innerHTML).toBe("")
    })

    it("counts what arrived while it was closed, for the tab", async () => {
        const {backend, broadcast} = stubBackend([message("a", "seen already")])
        phone(backend, false)
        await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

        broadcast(message("b", "and one more", 1_700_000_200_000))

        await waitFor(() => expect(unreadCount()).toBe(1))
    })

    it("peeks at a new message for a moment, and opens on it", async () => {
        const {backend, broadcast} = stubBackend([message("a", "seen already")])
        const onOpenChange = vi.fn()
        phone(backend, false, onOpenChange)
        await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

        broadcast(message("b", "who took Brittany", 1_700_000_200_000))

        const peek = await screen.findByRole("button", {name: "Open the chat: Ana, who took Brittany"})
        fireEvent.click(peek)
        expect(onOpenChange).toHaveBeenCalledWith(true)
    })

    it("lets the peek go after a few seconds", async () => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        const {backend, broadcast} = stubBackend([message("a", "seen already")])
        phone(backend, false)
        await waitFor(() => expect(backend.getHistory).toHaveBeenCalled())

        broadcast(message("b", "who took Brittany", 1_700_000_200_000))
        await screen.findByRole("button", {name: /Open the chat/})

        act(() => vi.advanceTimersByTime(4_000))
        expect(screen.queryByRole("button", {name: /Open the chat/})).toBeNull()
        vi.useRealTimers()
    })
})

describe("ChatPanel's flag room", () => {
    const T = 1_700_000_000_000

    const rooms = () => ({
        world: stubBackend([message("w", "hello world", T)], [], T),
        flag: stubBackend([message("f", "push from the east", T)], [], T),
    })

    const show = (
        world: ReturnType<typeof stubBackend>,
        flag: ReturnType<typeof stubBackend>,
        more: Partial<Parameters<typeof ChatPanel>[0]> = {},
    ) => ({
        user: userEvent.setup(),
        ...render(<ChatPanel backend={world.backend} reporter={SUPPORT}
                             flagRoom={{country: france, backend: flag.backend}}
                             country={france}
                             {...more}/>),
    })

    it("puts the world and the flag's room side by side, each with its own log", async () => {
        const {world, flag} = rooms()
        const {user} = show(world, flag)
        expect(await screen.findByText("hello world")).toBeDefined()
        expect(screen.queryByText("push from the east")).toBeNull()

        await user.click(screen.getByRole("tab", {name: "France"}))

        expect(await screen.findByText("push from the east")).toBeDefined()
        expect(screen.queryByText("hello world")).toBeNull()
        await user.click(screen.getByRole("tab", {name: "World"}))
        expect(await screen.findByText("hello world")).toBeDefined()
    })

    it("posts to the room it shows", async () => {
        const {world, flag} = rooms()
        const {user} = show(world, flag)
        await screen.findByText("hello world")

        await user.click(screen.getByRole("tab", {name: "France"}))
        await screen.findByText("push from the east")
        await send(user, "bombs on Brest")

        expect(await screen.findByText("bombs on Brest")).toBeDefined()
        expect(flag.backend.sendMessage).toHaveBeenCalledOnce()
        expect(world.backend.sendMessage).not.toHaveBeenCalled()
    })

    it("counts on each tab what lands in its own room, and the whole for the page", async () => {
        const {world, flag} = rooms()
        show(world, flag)
        await screen.findByText("hello world")

        act(() => flag.broadcast(message("f2", "bomb ready", T + 1_000)))

        expect(await screen.findByRole("tab", {name: "France, 1 new message"})).toBeDefined()
        expect(screen.getByRole("tab", {name: "World"})).toBeDefined()
        await waitFor(() => expect(unreadCount()).toBe(1))
    })

    it("counts both rooms on the folded panel", async () => {
        const {world, flag} = rooms()
        const {user} = show(world, flag)
        await screen.findByText("hello world")
        await user.click(screen.getByRole("button", {name: "Fold the chat"}))

        act(() => world.broadcast(message("w2", "gm", T + 1_000)))
        act(() => flag.broadcast(message("f2", "bomb ready", T + 2_000)))

        expect(await screen.findByLabelText("2 new messages")).toBeDefined()
    })

    it("pings for a message in the room that is not shown", async () => {
        const {world, flag} = rooms()
        const playSound = vi.fn()
        show(world, flag, {playSound})
        await screen.findByText("hello world")
        await waitFor(() => expect(flag.backend.getHistory).toHaveBeenCalled())

        act(() => flag.broadcast(message("f2", "bomb ready", T + 1_000)))

        await waitFor(() => expect(playSound).toHaveBeenCalledWith("chat"))
    })

    it("restores the country tab and seen mark when history succeeds after a disconnect", async () => {
        const {world, flag} = rooms()
        const failed = vi.spyOn(console, "error").mockImplementation(() => {})
        flag.backend.getHistory.mockRejectedValueOnce(new ChatNoSessionError())
        try {
            const {user} = show(world, flag)
            await screen.findByText("hello world")
            expect(screen.queryByRole("tab", {name: /France/})).toBeNull()
            const resume = flag.backend.listenForMessages.mock.calls[0][3]!
            await act(async () => resume())
            act(() => flag.broadcast(message("new", "we are back", T + 1_000)))
            await user.click(await screen.findByRole("tab", {name: "France, 1 new message"}))
            expect(await screen.findByText("push from the east")).toBeDefined()
            expect(screen.getByText("we are back")).toBeDefined()
        } finally {
            failed.mockRestore()
        }
    })

    it("ignores an old room's delayed send refusal after switching flags", async () => {
        const {world, flag} = rooms()
        const germany = stubBackend([message("g", "wir halten", T)], [], T)
        let refuse!: (error: Error) => void
        flag.backend.sendMessage.mockImplementationOnce(() => new Promise<never>((_, reject) => refuse = reject))
        const {user, rerender} = show(world, flag)
        await user.click(await screen.findByRole("tab", {name: "France"}))
        await send(user, "Still here?")
        const country = Countries.get("de")!
        rerender(<ChatPanel backend={world.backend} reporter={SUPPORT} country={country}
                            flagRoom={{country, backend: germany.backend}}/>)
        await screen.findByText("wir halten")
        await act(async () => refuse(new ChatNotInRoomError()))
        expect(screen.getByRole("tab", {name: "Germany"}).getAttribute("aria-selected")).toBe("true")
    })

    it("has no flag tab, and tells the page once, when the room refuses the player", async () => {
        const {world, flag} = rooms()
        flag.backend.getHistory.mockRejectedValue(new ChatNotInRoomError())
        const onLeftRoom = vi.fn()
        show(world, flag, {onLeftRoom})
        await screen.findByText("hello world")

        await waitFor(() => expect(onLeftRoom).toHaveBeenCalledOnce())
        expect(screen.queryByRole("tab", {name: /France/})).toBeNull()
    })

    it("goes back to the world when the player leaves the flag while its room is shown", async () => {
        const {world, flag} = rooms()
        const onLeftRoom = vi.fn()
        const {user} = show(world, flag, {onLeftRoom})
        await screen.findByText("hello world")
        await user.click(screen.getByRole("tab", {name: "France"}))
        await screen.findByText("push from the east")

        act(() => flag.leave())

        expect(await screen.findByText("hello world")).toBeDefined()
        expect(screen.queryByRole("tab", {name: /France/})).toBeNull()
        expect(onLeftRoom).toHaveBeenCalledOnce()
    })

    it("switches the room, emblem, author and unsent draft when joining an event", async () => {
        const {world, flag} = rooms()
        const event = stubBackend([{...message("v", "hold this coast", T), countryCode: "void"}], [], T)
        const {user, rerender} = show(world, flag)
        await user.click(await screen.findByRole("tab", {name: "France"}))
        await screen.findByText("push from the east")
        await user.type(screen.getByRole("textbox"), "a message for France")
        const country = {code: "void"}
        rerender(<ChatPanel backend={world.backend} reporter={SUPPORT} country={country}
                            flagRoom={{country, backend: event.backend}}/>)
        expect(screen.queryByText("push from the east")).toBeNull()
        expect(screen.queryByRole("tab", {name: /France/})).toBeNull()
        expect(await screen.findByText("hold this coast")).toBeDefined()
        expect(screen.getByRole("tab", {name: "Void"}).querySelector(".country-flag--void")).not.toBeNull()
        expect((screen.getByRole("textbox") as HTMLTextAreaElement).value).toBe("")
        await send(user, "keep growing")
        expect(event.backend.sendMessage).toHaveBeenCalledWith(expect.objectContaining({countryCode: "void"}))
        await user.click(screen.getByRole("tab", {name: "World"}))
        await send(user, "hi world")
        expect(world.backend.sendMessage).toHaveBeenCalledWith(expect.objectContaining({countryCode: "void"}))
        expect(flag.backend.sendMessage).not.toHaveBeenCalled()
    })

    it("follows the flag to its new room", async () => {
        const {world, flag} = rooms()
        const germany = stubBackend([message("g", "wir halten", T)], [], T)
        const {user, rerender} = show(world, flag)
        await screen.findByText("hello world")
        await user.click(screen.getByRole("tab", {name: "France"}))
        await screen.findByText("push from the east")

        rerender(<ChatPanel backend={world.backend} reporter={SUPPORT}
                            flagRoom={{country: Countries.get("de")!, backend: germany.backend}}
                            country={Countries.get("de")!}/>)

        expect(await screen.findByText("wir halten")).toBeDefined()
        expect(screen.queryByText("push from the east")).toBeNull()
        expect(screen.getByRole("tab", {name: "Germany"})).toBeDefined()
    })

    it("shows a guest the flag's tab and none of its messages, and asks it to sign in", async () => {
        const {world, flag} = rooms()
        const onSignIn = vi.fn()
        const {user} = show(world, flag, {onSignIn})
        await screen.findByText("hello world")
        await waitFor(() => expect(flag.backend.getHistory).toHaveBeenCalled())

        await user.click(screen.getByRole("tab", {name: "France"}))
        await user.click(screen.getByRole("button", {name: "Sign in to join"}))

        expect(onSignIn).toHaveBeenCalledOnce()
        expect(screen.queryByText("push from the east")).toBeNull()
        expect(screen.queryByRole("textbox")).toBeNull()
    })

    it("gives a guest that holds no flag yet the locked tab of the flag it plays for", async () => {
        const {world} = rooms()
        const onSignIn = vi.fn()
        const user = userEvent.setup()
        render(<ChatPanel backend={world.backend} reporter={SUPPORT} country={france} onSignIn={onSignIn}/>)
        await screen.findByText("hello world")

        await user.click(screen.getByRole("tab", {name: "France"}))
        await user.click(screen.getByRole("button", {name: "Sign in to join"}))

        expect(onSignIn).toHaveBeenCalledOnce()
        expect(screen.queryByText("hello world")).toBeNull()
    })

    it("counts on a guest's flag tab what lands there, even while it is shown, and nowhere else", async () => {
        const {world, flag} = rooms()
        const playSound = vi.fn()
        const {user} = show(world, flag, {onSignIn: vi.fn(), playSound})
        await screen.findByText("hello world")
        await waitFor(() => expect(flag.backend.getHistory).toHaveBeenCalled())
        await user.click(screen.getByRole("tab", {name: "France"}))

        act(() => flag.broadcast(message("f2", "bomb ready", T + 1_000)))

        expect(await screen.findByRole("tab", {name: "France, 1 new message"})).toBeDefined()
        expect(screen.getByText("1 new message")).toBeDefined()
        expect(screen.queryByText("bomb ready")).toBeNull()
        expect(unreadCount()).toBe(0)
        expect(playSound).not.toHaveBeenCalled()
    })
})

it("draws the linked player's real worn pack only after equip and falls back on a refund", async () => {
    const linkedAccount = () => FAKE_YOU
    const chat = new FakeChatBackend({linkedAccount})
    const fake = new FakeCosmetics(linkedAccount, "https://game.test", {
        bookId: "s7", number: 7, startsAt: 10_000, endsAt: 100_000,
    })
    const fallback = "[Globe offers a truce]"
    const previous = useCosmetics.getState()
    try {
        useNameplates.getState().learn([{accountId: FAKE_YOU, ...plate("Nova")}])
        useWorn.getState().serve(fake)
        useCosmetics.setState({offers: await fake.listCosmetics()})
        await chat.sendMessage({text: fallback, countryCode: "fr"})
        const {user} = setup(chat, "Nova", FAKE_YOU)
        await screen.findByText(fallback)
        await waitFor(() => expect(useWorn.getState().byAccount.has(FAKE_YOU)).toBe(true))
        expect(screen.queryByRole("button", {name: /Truce.*Preview Rivals/})).toBeNull()
        await fake.createCosmeticCheckout({productId: "emotes.rivals", startsNow: true, liveMode: false, amount: 199, currency: "eur"})
        fake.settle("paid")
        expect((await fake.getMyCosmetics()).worn.emotes).toBeUndefined()
        expect(screen.getByText(fallback)).toBeDefined()
        await fake.equipCosmetic("emotes", "emotes.rivals")
        useWorn.getState().expire(FAKE_YOU)
        await screen.findByRole("button", {name: /Truce.*Preview Rivals/})
        await user.click(screen.getByRole("button", {name: "Emotes"}))
        await user.click(screen.getByRole("button", {name: "Send “Victory!”"}))
        await screen.findByRole("button", {name: /Victory.*Preview Rivals/})
        const sent = (await chat.getHistory()).messages.find(message => message.text === "[Globe celebrates!]")
        expect(sent?.authorAccountId).toBe(FAKE_YOU)
        fake.settle("reversed")
        useWorn.getState().expire(FAKE_YOU)
        await screen.findByText("[Globe celebrates!]")
        expect(screen.getByText(fallback)).toBeDefined()
    } finally {
        cleanup()
        chat.close()
        useWorn.getState().serve()
        useCosmetics.setState(previous, true)
    }
})

describe("another player's emotes", () => {
    const author = "account-ana"
    const truce = "[Globe offers a truce]"
    const victory = "[Polish eagle celebrates!]"
    const tick = (ms = WORN_BATCH_MS) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })

    beforeEach(() => {
        vi.useFakeTimers()
        useWorn.getState().serve()
    })

    afterEach(() => {
        cleanup()
        useWorn.getState().serve()
        vi.restoreAllMocks()
        vi.useRealTimers()
    })

    it("rechecks an empty appearance on arrival, keeps the words on failure and follows a switch and refund", async () => {
        const fake = new FakeCosmetics(() => author, "https://game.test", {
            bookId: "s7", number: 7, startsAt: 10_000, endsAt: 100_000,
        })
        const reads = vi.spyOn(fake, "getWornCosmetics")
        useWorn.getState().serve(fake)
        useWorn.getState().learn("account-bo", {emotes: "emotes.pl"})
        const {backend, broadcast} = stubBackend([message("old", truce)])
        const {container} = setup(backend, "Bo", "account-bo")
        await tick(0)
        await tick()
        expect(useWorn.getState().byAccount.get(author)).toEqual({})
        expect(screen.getByText(truce)).toBeDefined()
        expect(reads.mock.calls).toEqual([[[author]]])

        await fake.createCosmeticCheckout({productId: "emotes.rivals", startsNow: true, liveMode: false, amount: 199, currency: "eur"})
        fake.settle("paid")
        await fake.equipCosmetic("emotes", "emotes.rivals")
        await act(async () => broadcast(message("new", truce)))
        expect(screen.getAllByText(truce)).toHaveLength(2)
        await tick()
        expect(container.querySelectorAll(".chat-log .cosmetic-rivals")).toHaveLength(2)
        expect(reads).toHaveBeenCalledTimes(2)

        await tick(EMOTE_RECHECK_MS)
        await fake.createCosmeticCheckout({productId: "pack.pl", startsNow: true, liveMode: false, amount: 500, currency: "eur"})
        fake.settle("paid")
        await fake.equipCosmetic("emotes", "emotes.pl")
        reads.mockRejectedValueOnce(new Error("offline"))
        await act(async () => broadcast(message("switch", victory)))
        await tick()
        expect(screen.getByText(victory)).toBeDefined()
        expect(container.querySelectorAll(".chat-log .cosmetic-rivals")).toHaveLength(2)
        await tick(EMOTE_RECHECK_MS)
        await act(async () => broadcast(message("again", victory)))
        await tick()
        expect(reads).toHaveBeenCalledTimes(3)

        await tick(WORN_RETRY_MS - EMOTE_RECHECK_MS)
        await act(async () => broadcast(message("retry", victory)))
        await tick()
        expect(container.querySelectorAll(".chat-log .cosmetic-pl")).toHaveLength(3)
        expect(screen.getAllByText(truce)).toHaveLength(2)
        fake.settle("reversed")
        await tick(WORN_FRESH_MS)
        await act(async () => broadcast(message("later", "hello")))
        await tick()
        expect(screen.getAllByText(victory)).toHaveLength(3)
        expect(container.querySelector(".chat-log .cosmetic-emote")).toBeNull()
        expect(reads).toHaveBeenCalledTimes(5)
    })

    it("batches authors, limits even alternating packs and never rechecks a line on a reaction or redraw", async () => {
        const getWornCosmetics = vi.fn(async () => new Map())
        useWorn.getState().serve({getWornCosmetics})
        const other = "account-bo"
        const pair = (id: string) => [message(id + "a", truce), {...message(id + "b", victory), authorAccountId: other}]
        const {backend, broadcast, broadcastReactions} = stubBackend([...pair("old"), ...pair("older")])
        const {container, rerender} = setup(backend)
        await tick(0)
        await tick()
        expect(getWornCosmetics.mock.calls).toEqual([[[author, other]]])
        const panel = (open: boolean) => <ChatPanel backend={backend} reporter={SUPPORT} country={france} open={open}/>
        rerender(panel(false))
        rerender(panel(true))
        await tick()
        expect(getWornCosmetics).toHaveBeenCalledOnce()
        rerender(panel(false))
        await act(async () => pair("new").forEach(broadcast))
        await tick()
        expect(getWornCosmetics).toHaveBeenCalledOnce()
        rerender(panel(true))
        await tick()
        expect(getWornCosmetics.mock.calls).toEqual([[[author, other]], [[author, other]]])
        for (let i = 0; i < 6; i++) {
            await act(async () => broadcast(message("spam" + i, i % 2 ? truce : victory)))
            await tick()
        }
        await tick(EMOTE_RECHECK_MS)
        act(() => broadcastReactions({messageId: "newa", version: 1, reactions: []}))
        await act(async () => broadcast(message("ordinary", "hello")))
        await tick()
        expect(getWornCosmetics).toHaveBeenCalledTimes(2)
        expect(container.querySelector(".chat-log .cosmetic-emote")).toBeNull()
        await act(async () => broadcast(message("later", truce)))
        await tick()
        expect(getWornCosmetics).toHaveBeenCalledTimes(3)
        expect(getWornCosmetics).toHaveBeenLastCalledWith([author])
    })

    it("skips matching wear, drafts, rejected sends and text outside eligible balloons", async () => {
        const getWornCosmetics = vi.fn(async () => new Map())
        useWorn.getState().serve({getWornCosmetics})
        useWorn.getState().learn(author, {emotes: "emotes.rivals"})
        const {backend, broadcast} = stubBackend()
        const {container} = setup(backend)
        await tick(0)
        await act(async () => {
            broadcast(message("matching", truce))
            broadcast(message("twice", victory + victory))
            broadcast(message("unsupported", "[Globe waves]"))
            broadcast({...message("guest", victory), authorAccountId: "account-guest"})
            broadcast({...message("gone", victory), removed: true})
            broadcast({...message("gif", victory), gif: {url: "gif.webp", width: 20, height: 20}})
            broadcast({...message("reply", "ok"), replyTo: {messageId: "1", authorAccountId: author, text: victory}})
        })
        fireEvent.change(messageBox(), {target: {value: victory}})
        await tick()
        expect(getWornCosmetics).not.toHaveBeenCalled()
        vi.spyOn(console, "error").mockImplementation(() => {})
        backend.sendMessage.mockRejectedValueOnce(new ChatMutedError(Date.now() + 60_000))
        await act(async () => { fireEvent.click(screen.getByRole("button", {name: "Send"})) })
        await tick()
        expect(messageBox()).toHaveProperty("value", victory)
        expect(backend.sendMessage).toHaveBeenCalledOnce()
        expect(getWornCosmetics).not.toHaveBeenCalled()
        expect(container.querySelectorAll(".chat-log .cosmetic-emote")).toHaveLength(1)
    })
})

describe("ChatPanel emotes", () => {
    const worn = new Map<string, string>()
    const available = new Set<string>()
    // As the stores they stand for: a change draws again what reads them, and nothing else of the log.
    const changes = create(() => ({count: 0}))
    const changed = () => act(() => changes.setState(({count}) => ({count: count + 1})))
    const button = () => screen.getByRole("button", {name: "Emotes"})
    const picker = () => screen.getByRole("group", {name: "Emotes"})
    const truce = "[Globe offers a truce]"

    beforeEach(() => {
        vi.spyOn(emotePack, "useEmotePack").mockImplementation(id => {
            changes((state) => state.count)
            return id ? worn.get(id) : undefined
        })
        vi.spyOn(discovery, "useDiscoverable").mockImplementation(id => {
            changes((state) => state.count)
            return !!id && available.has(id)
        })
        vi.spyOn(discovery, "useDiscoverableItems").mockImplementation(ids => {
            changes((state) => state.count)
            return ids.filter(id => available.has(id))
        })
        vi.spyOn(discovery, "discover").mockReturnValue(true)
    })

    afterEach(() => {
        cleanup()
        worn.clear()
        available.clear()
        vi.restoreAllMocks()
    })

    it("sends a single text reply by keyboard, keeping the draft and restoring focus", async () => {
        worn.set(OWN_ACCOUNT, "emotes.rivals")
        useNameplates.getState().own(OWN_ACCOUNT, "Me", NameColor.UNSPECIFIED)
        available.add("emotes.pl")
        const {backend} = stubBackend([{...message("question", "Peace?"), authorAccountId: "account-bo"}])
        const {user} = setup(backend, "Me", OWN_ACCOUNT)
        await user.click(await screen.findByRole("button", {name: "Reply to Bo"}))
        await user.type(messageBox(), "my draft")
        await user.tab()
        expect(document.activeElement).toBe(button())
        await user.keyboard("{Enter}")
        expect(picker().querySelectorAll(".cosmetic-emote")).toHaveLength(8)
        expect(document.activeElement).toBe(within(picker()).getByRole("button", {name: "Send “Victory!”"}))
        await user.keyboard("{Escape}")
        expect(document.activeElement).toBe(button())
        expect(screen.getByRole("button", {name: "Cancel the reply"})).toBeDefined()

        await user.keyboard("{Enter}{Tab}{Tab}{Enter}")
        expect(backend.sendMessage.mock.calls).toEqual([[{text: truce, countryCode: "fr", replyTo: "question", gif: undefined}]])
        expect(backend.react).not.toHaveBeenCalled()
        expect(await screen.findByRole("img", {name: "Truce?"})).toBeDefined()
        expect(discovery.discover).not.toHaveBeenCalled()
        expect(messageBox()).toHaveProperty("value", "my draft")
        expect(document.activeElement).toBe(button())
        expect(button().getAttribute("aria-expanded")).toBe("false")
    })

    it.each([
        [new ChatMutedError(Date.now() + 3600_000), /You are muted until/],
        [new ChatRejectedError(), /That message was refused/],
    ] as const)("shows a refusal and restores the fallback with no retry (%s)", async (error, notice) => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        worn.set("account-ana", "emotes.pl")
        const {backend} = stubBackend()
        backend.sendMessage.mockRejectedValue(error)
        const {user} = setup(backend, "Ana", "account-ana")
        await user.click(button())
        await user.click(within(picker()).getByRole("button", {name: "Send “Defeat”"}))
        expect((await screen.findByRole("alert")).textContent).toMatch(notice)
        expect(messageBox()).toHaveProperty("value", "[Polish eagle cries in defeat]")
        expect(backend.sendMessage).toHaveBeenCalledOnce()
        expect(screen.queryByRole("list")).toBeNull()
    })

    it("focuses the worn country pack ahead of the Rivals preview", async () => {
        worn.set(OWN_ACCOUNT, "emotes.pl")
        available.add("emotes.rivals")
        const {backend} = stubBackend()
        const {user} = setup(backend, "Me", OWN_ACCOUNT)
        await user.click(button())
        expect(within(picker()).getByRole("button", {name: "Preview Rivals in the collection"})).toBeDefined()
        expect(document.activeElement).toBe(within(picker()).getByRole("button", {name: "Send “Victory!”"}))
    })

    it("lets a guest preview only discoverable packs and keeps the GIF picker separate", async () => {
        worn.set(OWN_ACCOUNT, "emotes.rivals")
        available.add("emotes.pl")
        const {backend} = stubBackend()
        render(<ChatPanel backend={backend} reporter={SUPPORT} country={france} onSignIn={vi.fn()}
                          gifs={{find: vi.fn(), markShared: vi.fn()}}/>)
        const user = userEvent.setup()
        await send(user, "hello")
        await screen.findByText("hello")
        await user.click(screen.getByRole("button", {name: "GIFs"}))
        await user.click(button())
        expect(screen.queryByRole("group", {name: "GIFs"})).toBeNull()
        expect(picker().querySelectorAll(".cosmetic-pl")).toHaveLength(4)
        expect(within(picker()).getAllByRole("button")).toHaveLength(1)
        await user.click(within(picker()).getByRole("button", {name: "Preview Poland emotes in the collection"}))
        expect(discovery.discover).toHaveBeenCalledWith("emotes.pl", "chat")
        expect(backend.sendMessage).toHaveBeenCalledOnce()
        expect(document.activeElement).toBe(button())
    })

    it("leaves a typed match plain without entitlement, even when another account wears the pack", async () => {
        worn.set("account-ana", "emotes.rivals")
        useNameplates.getState().own(OWN_ACCOUNT, "Me", NameColor.UNSPECIFIED)
        const {backend} = stubBackend([message("id", truce)])
        const {user} = setup(backend, "Me", OWN_ACCOUNT)
        expect(await screen.findByRole("img", {name: "Truce?"})).toBeDefined()
        expect(screen.queryByRole("button", {name: "Emotes"})).toBeNull()
        fireEvent.change(messageBox(), {target: {value: truce}})
        await user.click(screen.getByRole("button", {name: "Send"}))
        expect(await screen.findByText(truce)).toBeDefined()
        expect(screen.getAllByRole("img", {name: "Truce?"})).toHaveLength(1)
    })

    it("reads each pack's four distinct fallback lines from history without a shop offer", async () => {
        worn.set("account-ana", "emotes.rivals")
        worn.set("account-bo", "emotes.pl")
        const lines = ["celebrates!", "cries in defeat", "offers a truce", "feels betrayed!"]
        const {backend} = stubBackend([
            ...lines.map((line, i) => message("a" + i, "[Globe " + line + "]")),
            ...lines.map((line, i) => ({...message("b" + i, "[Polish eagle " + line + "]"), authorAccountId: "account-bo"})),
        ])
        const {container} = setup(backend)
        const log = await screen.findByRole("list")
        for (const name of ["Victory!", "Defeat", "Truce?", "Betrayal!"]) {
            expect(within(log).getAllByRole("img", {name})).toHaveLength(2)
        }
        expect(container.querySelectorAll(".cosmetic-rivals")).toHaveLength(4)
        expect(container.querySelectorAll(".cosmetic-pl")).toHaveLength(4)
        expect(container.querySelector("button .cosmetic-emote")).toBeNull()
    })

    it("accepts only exact whole lines by known non-guest authors wearing the matching pack", async () => {
        worn.set("account-ana", "emotes.rivals")
        worn.set("account-bo", "emotes.pl")
        worn.set("account-guest", "emotes.rivals")
        const plain = [truce + "!", " " + truce, truce + "\n", truce.toLowerCase(), truce + truce, "[Globe waves]"]
        const {backend} = stubBackend([
            ...plain.map((text, i) => message(String(i), text)),
            ...["account-bo", "account-guest", ""].map(id => ({...message("id-" + id, truce), authorAccountId: id})),
            {...message("removed", truce), removed: true},
            {...message("gif", truce), gif: {url: "https://static.klipy.com/test.webp", width: 20, height: 20}},
            message("link", truce + " https://clickplanet.lol"),
        ])
        const {container} = setup(backend)
        expect(await screen.findByRole("link", {name: "https://clickplanet.lol"})).toBeDefined()
        expect(container.querySelector(".chat-log .cosmetic-emote")).toBeNull()
        expect(screen.getByRole("img", {name: "GIF"})).toBeDefined()
        expect(screen.getByText("This message has been deleted")).toBeDefined()
        expect(emotePack.useEmotePack).not.toHaveBeenCalledWith("account-ana")
    })

    it("keeps history readable as wear changes, and reports and removes the original message", async () => {
        const {backend, remove} = stubBackend([message("m1", truce)])
        const {user} = setup(backend)
        expect(await screen.findByText(truce)).toBeDefined()
        worn.set("account-ana", "emotes.rivals")
        available.add("emotes.rivals")
        changed()
        const art = screen.getByRole("button", {name: "Truce? · Preview Rivals in the collection"})
        expect(art.querySelector(".cosmetic-rivals")).not.toBeNull()
        await user.click(art)
        expect(discovery.discover).toHaveBeenCalledWith("emotes.rivals", "chat")
        await user.click(screen.getByRole("button", {name: "Report this message from Ana"}))
        expect(within(screen.getByRole("dialog")).getByText(truce)).toBeDefined()
        await user.keyboard("{Escape}")
        worn.delete("account-ana")
        changed()
        expect(screen.getByText(truce)).toBeDefined()
        worn.set("account-ana", "emotes.rivals")
        changed()
        expect(screen.getByRole("button", {name: /^Truce/})).toBeDefined()
        act(() => remove("m1"))
        expect(screen.getByText("This message has been deleted")).toBeDefined()
        expect(screen.queryByRole("button", {name: /^Truce/})).toBeNull()
    })
})

describe("ChatPanel GIFs", () => {
    const choice = (slug: string) =>
        ({slug, title: slug, gif: {url: `https://static.klipy.com/ii/a/${slug}.webp`, width: 220, height: 124}})

    const stubGifs = () => ({
        find: vi.fn(async (query: GifQuery) => ({choices: [choice(`${query.words || "trending"}-1`)], more: false})),
        markShared: vi.fn(),
    })

    const gifButton = () => screen.findByRole("button", {name: "GIFs"})

    it("offers no GIF with no search to find them", async () => {
        setup(stubBackend().backend)
        await screen.findByRole("textbox", {name: "Message"})

        expect(screen.queryByRole("button", {name: "GIFs"})).toBeNull()
    })

    it("sends the GIF picked from what is trending, alone, and tells the search", async () => {
        const {backend} = stubBackend()
        const gifs = stubGifs()
        render(<ChatPanel backend={backend} reporter={SUPPORT} country={france} gifs={gifs}/>)
        const user = userEvent.setup()

        await user.click(await gifButton())
        await user.click(await screen.findByRole("button", {name: "trending-1"}))

        await waitFor(() => expect(gifs.markShared).toHaveBeenCalled())
        expect(backend.sendMessage).toHaveBeenCalledWith(expect.objectContaining({text: "", gif: choice("trending-1").gif}))
        expect(gifs.markShared).toHaveBeenCalledWith(choice("trending-1"),
            {words: "", page: 1, locale: "fr", customer: expect.any(String)})
        expect(screen.queryByRole("group", {name: "GIFs"})).toBeNull()
    })

    it("searches the words once the typing pauses", async () => {
        const gifs = stubGifs()
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france} gifs={gifs}/>)
        const user = userEvent.setup()

        await user.click(await gifButton())
        await user.type(screen.getByRole("searchbox", {name: "Search KLIPY"}), "cat")

        expect(await screen.findByRole("button", {name: "cat-1"})).toBeDefined()
        expect(gifs.find.mock.calls.map(([query]) => query.words)).toEqual(["", "cat"])
    })

    it("asks a guest to sign in, and searches nothing", async () => {
        const gifs = stubGifs()
        const onSignIn = vi.fn()
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france} gifs={gifs} onSignIn={onSignIn}/>)
        const user = userEvent.setup()

        await user.click(await gifButton())
        await user.click(screen.getByRole("button", {name: "Sign in to send GIFs"}))

        expect(onSignIn).toHaveBeenCalled()
        expect(gifs.find).not.toHaveBeenCalled()
    })

    it("closes on Escape and keeps what was typed in the message", async () => {
        render(<ChatPanel backend={stubBackend().backend} reporter={SUPPORT} country={france} gifs={stubGifs()}/>)
        const user = userEvent.setup()

        await user.type(await screen.findByRole("textbox", {name: "Message"}), "look")
        await user.click(await gifButton())
        await user.keyboard("{Escape}")

        expect(screen.queryByRole("group", {name: "GIFs"})).toBeNull()
        expect((messageBox() as HTMLTextAreaElement).value).toBe("look")
    })
})
