// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen, within} from "@testing-library/react"
import {Profiler} from "react"
import userEvent from "@testing-library/user-event"
import {BombAnnouncement, ChatMessage, FlagMissionAnnouncement, KnockOutAnnouncement, ClashOpenedAnnouncement, ClashEndedAnnouncement, MoveAnnouncement, WorldGrewAnnouncement} from "../../backends/chat.ts"
import {useClashDoor} from "../clashes/clashDoor.ts"
import {useScreen} from "../hud/screenStore.ts"
import {addAnnouncements, quoteOf} from "../../domain/chatLog.ts"
import ChatLog from "./ChatLog.tsx"
import {QUOTE_MAX_LENGTH} from "@clickplanet/ui/chat/QuoteLine.tsx"
import {NameColor} from "../../backends/player.ts"
import {usePlayerCard} from "../players/playerCardStore.ts"
import {useBadges} from "../badges/badgesStore.ts"
import {useChat} from "./chatStore.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import {useWorn} from "../cosmetics/wornStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import {translator} from "../../i18n/page.ts"
import {named as boardNamed} from "../../i18n/named.ts"
import {NO_LANDMASS_NAMES} from "../../i18n/translator.ts"
import * as streak from "../badges/Streak.tsx"

// What the nameplates say of an author: a guest by its prefix, no color and no crown unless told.
function named(name: string, plate: {color?: NameColor, admin?: boolean} = {}) {
    useNameplates.getState().learn([{
        accountId: `account-${name}`, name, color: plate.color ?? NameColor.UNSPECIFIED, admin: plate.admin ?? false,
        guest: name.startsWith("guest_"),
    }])
}

beforeEach(() => ["Ana", "Bo", "Cy", "kiran_07", "guest_Bo", "guest_a1b2c3"].forEach((name) => named(name)))

afterEach(() => {
    cleanup()
    usePlayerCard.setState({player: undefined})
    useChat.setState(useChat.getInitialState(), true)
    useBadges.getState().serve(undefined)
    useNameplates.getState().serve(undefined)
})

const message = (id: string, authorName: string, countryCode: string): ChatMessage =>
    ({id, sentAt: Date.UTC(2026, 8, 17, 12), authorAccountId: `account-${authorName}`, countryCode, text: "hello", reactions: [], reactionsVersion: 0})

describe("ChatLog's flag mission line", () => {
    const done: FlagMissionAnnouncement = {
        kind: "flag_mission", id: "a1", announcedAt: Date.UTC(2026, 10, 5, 12), country: "fr", points: 6,
        order: {kind: "takeIn", country: "br", goal: 3000, taken: 3000},
    }

    it("says which flag finished which mission and the points it won", () => {
        render(<ChatLog loading={false} messages={[]} announcements={[done]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.textContent).toMatch(/^France completed its flag mission: Take 3,000 tiles in\s+Brazil \(\+6 season points\)$/)
    })

    it("says only that it was done for a kind this build does not know", () => {
        render(<ChatLog loading={false} messages={[]} announcements={[{...done, order: undefined, points: 1}]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.textContent).toBe("France completed its flag mission (+1 season point)")
    })
})

describe("ChatLog's knock-out line", () => {
    it("says which flag knocked out which", () => {
        const knockOut: KnockOutAnnouncement = {kind: "knock_out", id: "a1", announcedAt: Date.UTC(2026, 10, 11, 20), country: "fr", by: "de"}
        render(<ChatLog loading={false} messages={[]} announcements={[knockOut]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.textContent).toBe("Germany knocked out France")
    })
})

describe("ChatLog's move line", () => {
    it("says who moved how many tiles to which flag", () => {
        const moved: MoveAnnouncement = {kind: "move", id: "a1", announcedAt: Date.UTC(2026, 11, 1, 12), name: "Raph", country: "de", tiles: 1240}
        render(<ChatLog loading={false} messages={[]} announcements={[moved]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.textContent).toBe("Raph moved 1,240 tiles to Germany")
    })

    it("names a flag opened since the build as the list names it now, renamed after the line drew too", () => {
        const code = "r-a1b2c3d4e5"
        const listed = (name: string) => FlagCatalog.BUILT_IN.withFlags([{code, name, closed: false}])
        useFlags.setState({catalog: listed("Testland")})
        try {
            const moved: MoveAnnouncement = {kind: "move", id: "a1", announcedAt: Date.UTC(2026, 11, 1, 12), name: "Raph", country: code, tiles: 777}
            render(<ChatLog loading={false} messages={[{...message("1", "Ana", "fr"), countryCode: code}]} announcements={[moved]}/>)
            const line = () => screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false).textContent
            expect(line()).toBe("Raph moved 777 tiles to Testland")

            act(() => useFlags.setState({catalog: listed("Renamedland")}))

            expect(line()).toBe("Raph moved 777 tiles to Renamedland")
            expect(screen.getByRole("img", {name: "Renamedland"})).toBeDefined()
        } finally {
            useFlags.setState({catalog: FlagCatalog.BUILT_IN})
        }
    })
})

describe("ChatLog's clash lines", () => {
    const opened: ClashOpenedAnnouncement = {
        kind: "clash_opened", id: "a1", announcedAt: Date.UTC(2026, 11, 13, 12), clashId: "l-1", name: "Raph", country: "fr", board: "earth-2",
        province: 173, count: 40,
    }

    afterEach(() => {
        useClashDoor.setState(useClashDoor.getInitialState(), true)
        useScreen.setState(useScreen.getInitialState(), true)
    })

    it("says who opened a battle with how many tiles, as text while the clashes do not play, with no region before its names are read", () => {
        render(<ChatLog loading={false} messages={[]} announcements={[opened]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.tagName).toBe("SPAN")
        expect(line.textContent).toBe("Raph opened a clash with 40 tiles")
    })

    it("opens the clash when its line is tapped, where the clashes play", async () => {
        useClashDoor.getState().serve(true, () => undefined)
        render(<ChatLog loading={false} messages={[]} announcements={[opened]}/>)

        await userEvent.click(screen.getByRole("button", {name: /Raph opened a clash/}))

        expect(useClashDoor.getState().shown).toBe("l-1")
        expect(useScreen.getState().menuTab).toBe("clashes")
    })

    it("says which flag won a battle and the tiles it took", () => {
        const ended: ClashEndedAnnouncement = {kind: "clash_ended", id: "a2", announcedAt: Date.UTC(2026, 11, 13, 12), winner: "de", board: "earth-2", province: 173, tiles: 1}
        render(<ChatLog loading={false} messages={[]} announcements={[ended]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.textContent).toBe("Germany won a clash and took 1 tile")
    })
})

describe("ChatLog's line of the world's switch", () => {
    it("says how many times the ground the world has", () => {
        const grew: WorldGrewAnnouncement = {kind: "board_switched", id: "a1", announcedAt: Date.UTC(2026, 10, 22, 4), times: 4}
        render(<ChatLog loading={false} messages={[]} announcements={[grew]}/>)

        const line = screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(line.textContent).toBe("The world grew: 4× more ground. Every country kept its land.")
    })
})

describe("ChatLog's bomb line", () => {
    const bomb: BombAnnouncement = {kind: "bomb", id: "a1", announcedAt: Date.UTC(2026, 10, 11, 20), country: "fr", tile: 42, cleared: 3}
    const lineOf = (announcement: BombAnnouncement) => {
        render(<ChatLog loading={false} messages={[]} announcements={[announcement]}/>)
        return screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false).textContent
    }

    it("counts the tiles a bomb cleared where no land is named", () => {
        expect(lineOf(bomb)).toBe("France bombed 3 tiles")
    })

    it("says one tile alone", () => {
        expect(lineOf({...bomb, cleared: 1})).toBe("France bombed 1 tile")
    })

    it("says a bomb that cleared nothing fell on empty land", () => {
        expect(lineOf({...bomb, cleared: 0})).toBe("France bombed empty land")
    })

    it("names the grounds a wave reached, the three with the most tiles", () => {
        expect(lineOf({...bomb, tile: undefined, cleared: 40, grounds: ["es", "ma", "pt", "dz"]}))
            .toBe("France's bomb raised a tsunami on Spain, Morocco, and Portugal")
    })

    it("names who dropped a bomb in the ocean and the fish it fried, in words", () => {
        expect(lineOf({...bomb, tile: undefined, cleared: 0, name: "le professeur", fish: 24_300_000_000}))
            .toBe("le professeur bombed the ocean and fried 24 billion fish")
    })

    it("tells the wave on a line of its own after the blast's, with no fish", () => {
        const at = Date.UTC(2026, 11, 1, 12)
        render(<ChatLog loading={false} messages={[]} announcements={addAnnouncements([], [
            {kind: "tsunami", id: "a0", announcedAt: at + 1, country: "fr", grounds: ["es", "ma"]},
            {...bomb, id: "a1", announcedAt: at, tile: undefined, cleared: 40, name: "le professeur", fish: 24_300_000_000},
        ])}/>)

        const lines = screen.getAllByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false)
        expect(lines.map((line) => line.textContent)).toEqual([
            "le professeur bombed the ocean and fried 24 billion fish",
            "France's bomb raised a tsunami on Spain and Morocco",
        ])
    })

    it("keeps its words from before for a bomb at sea told with no fish", () => {
        expect(lineOf({...bomb, tile: undefined, cleared: 0, name: "le professeur"})).toBe("France bombed the ocean")
    })

    it("names the land once the board's names come, after the line drew", () => {
        try {
            expect(lineOf({...bomb, country: "jp", ground: "jp", landmass: 7})).toBe("Japan bombed Japan")

            act(() => {
                translator().nameLandmasses({english: {"7": "Hokkaido"}, own: {}})
                boardNamed()
            })

            expect(screen.getByText((_, element) => element?.classList.contains("chat-announcement-text") ?? false).textContent)
                .toBe("Japan bombed Hokkaido")
        } finally {
            translator().nameLandmasses(NO_LANDMASS_NAMES)
        }
    })
})

describe("ChatLog", () => {
    const dancing = {url: "https://static.klipy.com/ii/a/sm.webp", width: 220, height: 124}

    it("draws a GIF at its size, no wider than the line, and a reply to it says GIF", () => {
        const gif = {...message("1", "Ana", "fr"), text: "", gif: dancing}
        const reply = {...message("2", "Bo", "de"), text: "nice", replyTo: quoteOf(gif)}
        render(<ChatLog loading={false} messages={[gif, reply]}/>)

        const image = screen.getByRole("img", {name: "GIF"})
        expect(image.getAttribute("src")).toBe(dancing.url)
        expect([image.getAttribute("width"), image.getAttribute("height")]).toEqual(["200", "113"])
        expect(screen.getByText("GIF", {selector: ".chat-quote-text"})).toBeDefined()
    })

    it("opens the author of a message from its name, and tells a guest by its nameplate", async () => {
        render(<ChatLog loading={false}
                        messages={[message("1", "Ana", "fr"), message("2", "guest_Bo", "de")]}/>)

        await userEvent.click(screen.getByRole("button", {name: "Ana"}))
        expect(usePlayerCard.getState().player).toEqual(
            {accountId: "account-Ana", name: "Ana", countryCode: "fr", guest: false, admin: false, color: NameColor.UNSPECIFIED})
        await userEvent.click(screen.getByRole("button", {name: "guest_Bo"}))
        expect(usePlayerCard.getState().player).toEqual(
            {accountId: "account-guest_Bo", name: "guest_Bo", countryCode: "de", guest: true, admin: false, color: NameColor.UNSPECIFIED})
    })

    it("draws nothing again for a name read for another account, and shows its own author's new name", () => {
        const drawn = vi.fn()
        render(<Profiler id="log" onRender={drawn}>
            <ChatLog loading={false} messages={[message("1", "Ana", "fr"), message("2", "Bo", "de")]}/>
        </Profiler>)
        drawn.mockClear()

        act(() => named("Zed"))
        expect(drawn).not.toHaveBeenCalled()

        act(() => named("Ana", {admin: true}))
        expect(screen.getAllByRole("img", {name: "Admin"})).toHaveLength(1)
        act(() => useNameplates.getState().learn([
            {accountId: "account-Bo", name: "Bob", color: NameColor.UNSPECIFIED, admin: false, guest: false},
        ]))
        expect(screen.getByRole("button", {name: "Bob"})).toBeDefined()
    })

    it("draws only the new line when a message lands", () => {
        const drawn = vi.spyOn(streak, "default")
        const first = [message("1", "Ana", "fr"), message("2", "Bo", "de"), message("3", "Cy", "it")]
        const {rerender} = render(<ChatLog loading={false} messages={first}/>)
        drawn.mockClear()

        rerender(<ChatLog loading={false} messages={[...first, message("4", "kiran_07", "in")]}/>)

        expect(new Set(drawn.mock.calls.map(([props]) => props.accountId))).toEqual(new Set(["account-kiran_07"]))
        drawn.mockRestore()
    })

    it("asks for its authors' names, badges and looks as it opens and as a message lands, so a stale one is read again", () => {
        const kept = {plates: useNameplates.getState().ask, badges: useBadges.getState().ask, worn: useWorn.getState().ask}
        const asks = {plates: vi.fn(), badges: vi.fn(), worn: vi.fn()}
        useNameplates.setState({ask: asks.plates})
        useBadges.setState({ask: asks.badges})
        useWorn.setState({ask: asks.worn})
        const asked = () => Object.values(asks).map((ask) => new Set(ask.mock.calls.map(([accountId]) => accountId)))
        try {
            const question = message("0", "Cy", "it")
            const first = [message("1", "Ana", "fr"), {...message("2", "Bo", "de"), replyTo: quoteOf(question)}, message("3", "guest_a1b2c3", "pl")]
            const {rerender} = render(<ChatLog loading={false} messages={first}/>)
            // The quoted account shows only its name, and a guest wears nothing.
            const authors = ["account-Ana", "account-Bo", "account-guest_a1b2c3"]
            const wearers = ["account-Ana", "account-Bo"]
            expect(asked()).toEqual([new Set([...authors, "account-Cy"]), new Set(authors), new Set(wearers)])

            Object.values(asks).forEach((ask) => ask.mockClear())
            rerender(<ChatLog loading={false} messages={[...first, message("4", "kiran_07", "in")]}/>)
            const kiran = "account-kiran_07"
            expect(asked()).toEqual([new Set([...authors, kiran, "account-Cy"]), new Set([...authors, kiran]), new Set([...wearers, kiran])])
        } finally {
            useNameplates.setState({ask: kept.plates})
            useBadges.setState({ask: kept.badges})
            useWorn.setState({ask: kept.worn})
        }
    })

    it("crowns an admin's message, and keeps it on the player it opens", async () => {
        named("Ana", {admin: true})
        render(<ChatLog loading={false} messages={[message("1", "Ana", "fr"), message("2", "kiran_07", "in")]}/>)

        expect(screen.getAllByRole("img", {name: "Admin"})).toHaveLength(1)
        await userEvent.click(screen.getByRole("button", {name: "Ana"}))
        expect(usePlayerCard.getState().player).toEqual({
            accountId: "account-Ana", name: "Ana", countryCode: "fr", guest: false, admin: true, color: NameColor.UNSPECIFIED,
        })
    })

    it("lights a flame beside a streak of three days or more, from the badge kept for the author's account", () => {
        useBadges.setState({badges: {"account-Ana": {streak: 12}, "account-kiran_07": {streak: 2}}})
        render(<ChatLog loading={false} messages={[message("1", "Ana", "fr"), message("2", "kiran_07", "in")]}/>)

        expect(screen.getAllByRole("img", {name: /streak/})).toHaveLength(1)
        expect(screen.getByRole("img", {name: "12-day streak"}).textContent).toBe("12")
    })

    it("shows each author's worn artwork even when two tracks share the same rank", () => {
        const warlord = {id: "warlord", name: "Warlord", rank: {trackId: "conquest", trackName: "Conquest", number: 3, count: 5}}
        const professor = {id: "professor", name: "Professor", rank: {trackId: "quiz", trackName: "Quiz", number: 3, count: 4}}
        useBadges.setState({badges: {
            "account-Ana": {streak: 0, wornTitle: warlord},
            "account-kiran_07": {streak: 0, wornTitle: professor},
        }})
        render(<ChatLog loading={false} messages={[message("1", "Ana", "fr"), message("2", "kiran_07", "in")]}/>)

        for (const title of [warlord, professor]) {
            const badge = screen.getByRole("img", {name: title.name})
            expect(badge.querySelector("img")?.getAttribute("src")).toContain(`/${title.id}.svg`)
        }
    })

    it("shows no badge beside a message with no account: kept before accounts", () => {
        useBadges.setState({badges: {"": {streak: 12, wornTitle: {id: "og", name: "OG"}}}})
        render(<ChatLog loading={false} messages={[{...message("1", "Ana", "fr"), authorAccountId: ""}]}/>)

        expect(screen.queryByRole("img", {name: /streak/})).toBeNull()
        expect(screen.queryByRole("img", {name: "OG"})).toBeNull()
        expect(screen.getByText("[deleted]")).toBeDefined()
    })

    it("names an account nobody can name [deleted], in grey, with nothing to open or report", () => {
        useNameplates.setState({nameplates: {...useNameplates.getState().nameplates, "account-gone": null}})
        const {container} = render(<ChatLog loading={false} onReport={vi.fn()} messages={[message("1", "gone", "fr")]}/>)

        expect(screen.getByText("[deleted]")).toBeDefined()
        expect(screen.queryByRole("button", {name: "[deleted]"})).toBeNull()
        expect(screen.queryAllByRole("button", {name: /^Report this message/})).toHaveLength(0)
        expect(container.querySelector<HTMLElement>(".chat-message")!.style.getPropertyValue("--author-chroma")).toBe("0")
        expect(screen.getByText("hello")).toBeDefined()
    })

    it("paints a name in the color its player chose, and grey with none or as a guest", () => {
        named("Ana", {color: NameColor.TEAL})
        named("guest_Bo", {color: NameColor.TEAL})
        const chosen = message("1", "Ana", "fr")
        const guest = message("2", "guest_Bo", "de")
        const none = message("3", "Cy", "it")
        const {container} = render(<ChatLog loading={false} messages={[chosen, guest, none]}/>)

        const [ana, bo, cy] = [...container.querySelectorAll<HTMLElement>(".chat-message")]
        expect(ana.style.getPropertyValue("--author-hue")).toBe("165")
        expect(ana.style.getPropertyValue("--author-chroma")).toBe("")
        expect(bo.style.getPropertyValue("--author-chroma")).toBe("0")
        expect(cy.style.getPropertyValue("--author-chroma")).toBe("0")
    })

    it("links an address a player wrote, in a new tab, and leaves a guest's as text", () => {
        const linked = {...message("1", "Ana", "fr"), text: "see https://clickplanet.lol/play now"}
        const plain = {...message("2", "guest_a1b2c3", "de"), text: "see https://other.example"}
        render(<ChatLog loading={false} messages={[linked, plain]}/>)

        const links = screen.getAllByRole("link")
        expect(links).toHaveLength(1)
        expect(links[0].textContent).toBe("https://clickplanet.lol/play")
        expect(links[0].getAttribute("href")).toBe("https://clickplanet.lol/play")
        expect(links[0].getAttribute("target")).toBe("_blank")
        expect(links[0].getAttribute("rel")).toBe("noopener noreferrer nofollow ugc")
        expect(links[0].closest(".chat-message-text")!.textContent).toBe("see https://clickplanet.lol/play now")
        expect(screen.getByText("see https://other.example")).toBeDefined()
    })

    describe("a report", () => {
        const first = {...message("1", "Ana", "fr"), text: "hi"}
        const second = {...message("2", "Ana", "fr"), text: "you all suck"}

        it("hands up the message it was pressed on, the second of its author's run too", async () => {
            const onReport = vi.fn()
            const {container} = render(<ChatLog loading={false} onReport={onReport} messages={[first, second]}/>)
            const [, last] = [...container.querySelectorAll<HTMLElement>(".chat-message")]
            expect(last.querySelector(".chat-message-head")).toBeNull()

            await userEvent.click(within(last).getByRole("button", {name: "Report this message from Ana"}))

            expect(onReport.mock.calls).toEqual([[second]])
        })

        it("shows a message already reported as reported, with nothing to press", () => {
            useChat.setState({reported: new Set(["2"])})
            render(<ChatLog loading={false} onReport={vi.fn()} messages={[first, second]}/>)

            expect(screen.getAllByRole("button", {name: "Report this message from Ana"})).toHaveLength(1)
            expect(screen.getByRole("img", {name: "Reported"}).closest("[data-message]")?.getAttribute("data-message")).toBe("2")
        })

        it("is not offered on the player's own message, nor on one with no account", () => {
            const gone = {...message("3", "Cy", "it"), authorAccountId: ""}
            const theirs = message("4", "Bo", "de")
            render(<ChatLog loading={false}
                            onReport={vi.fn()}
                            own={(shown) => shown.authorAccountId === "account-Ana"}
                            messages={[first, gone, theirs]}/>)

            expect(screen.getAllByRole("button", {name: /^Report this message/}).map(button => button.getAttribute("aria-label")))
                .toEqual(["Report this message from Bo"])
        })

        it("is not offered with nobody to send it to", () => {
            render(<ChatLog loading={false} messages={[first, second]}/>)

            expect(screen.queryAllByRole("button", {name: /^Report this message/})).toHaveLength(0)
        })
    })

    describe("a reply", () => {
        const question = {...message("1", "Ana", "fr"), text: "who holds the north"}
        const answer = {...message("2", "Bo", "de"), text: "we do", replyTo: quoteOf(question)}

        beforeEach(() => named("Ana", {color: NameColor.TEAL}))

        it("shows who it answers and what they said, in a bubble above it", () => {
            const {container} = render(<ChatLog loading={false} messages={[question, answer]}/>)

            const [, reply] = [...container.querySelectorAll<HTMLElement>(".chat-message")]
            const quote = reply.querySelector<HTMLElement>(".chat-quote")!
            expect(quote.textContent).toBe("In reply to Ana who holds the north")
            expect(quote.style.getPropertyValue("--author-hue")).toBe("165")
            expect(quote.compareDocumentPosition(reply.querySelector(".chat-message-text")!)
                & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
            expect(container.querySelectorAll(".chat-quote")).toHaveLength(1)
        })

        it("paints the quoted name in its own author's color, whatever the color of who answers", () => {
            const guest = {...message("3", "guest_Bo", "de"), text: "nobody"}
            const {container} = render(<ChatLog loading={false} messages={[
                question,
                {...guest, replyTo: quoteOf(question)},
                {...question, id: "4", text: "sure", replyTo: quoteOf(guest)},
            ]}/>)

            const [ofColored, ofGuest] = [...container.querySelectorAll<HTMLElement>(".chat-quote")]
            expect(ofColored.closest<HTMLElement>(".chat-message")!.style.getPropertyValue("--author-chroma")).toBe("0")
            expect(ofColored.style.getPropertyValue("--author-hue")).toBe("165")
            expect(ofColored.style.getPropertyValue("--author-chroma")).toBe("1")
            expect(ofGuest.style.getPropertyValue("--author-chroma")).toBe("0")
        })

        it("quotes only the beginning of a long message", () => {
            const long = {...question, text: "north ".repeat(40).trim()}
            const {container} = render(<ChatLog loading={false} messages={[long, {...answer, replyTo: quoteOf(long)}]}/>)

            const quoted = container.querySelector(".chat-quote-text")!.textContent!
            expect([...quoted]).toHaveLength(QUOTE_MAX_LENGTH + 1)
            expect(quoted.endsWith("…")).toBe(true)
            expect(long.text.startsWith(quoted.slice(0, -1))).toBe(true)
        })

        it("quotes only the message it answers, not what that one answered", () => {
            const followUp = {...message("3", "Cy", "it"), text: "since when", replyTo: quoteOf(answer)}
            const {container} = render(<ChatLog loading={false} messages={[question, answer, followUp]}/>)

            const last = [...container.querySelectorAll<HTMLElement>(".chat-message")].at(-1)!
            expect(last.querySelectorAll(".chat-quote")).toHaveLength(1)
            expect(last.querySelector(".chat-quote")!.textContent).toBe("In reply to Bo we do")
        })

        it("goes to the message it answers from the quote, and lights it up", async () => {
            const {container} = render(<ChatLog loading={false} messages={[question, answer]}/>)
            const [asked, reply] = [...container.querySelectorAll<HTMLElement>(".chat-message")]
            asked.scrollIntoView = vi.fn()

            await userEvent.click(within(reply).getByRole("button", {name: /^In reply to Ana/}))

            expect(asked.scrollIntoView).toHaveBeenCalledWith({block: "center"})
            expect(asked.classList.contains("chat-message-spotlit")).toBe(true)
            expect(reply.classList.contains("chat-message-spotlit")).toBe(false)
        })

        it("still quotes a message the log no longer holds, with nowhere to go", () => {
            const {container} = render(<ChatLog loading={false} messages={[answer]}/>)

            expect(container.querySelector(".chat-quote")!.textContent).toBe("In reply to Ana who holds the north")
            expect(screen.queryByRole("button", {name: /^In reply to/})).toBeNull()
        })

        it("is started from the button beside a message", async () => {
            const onReply = vi.fn()
            render(<ChatLog loading={false} onReply={onReply} messages={[question, answer]}/>)

            await userEvent.click(screen.getByRole("button", {name: "Reply to Bo"}))

            expect(onReply).toHaveBeenCalledWith(answer)
        })

        it("offers no reply where nothing takes one", () => {
            render(<ChatLog loading={false} messages={[question]}/>)

            expect(screen.queryByRole("button", {name: /^Reply to/})).toBeNull()
        })
    })
})
