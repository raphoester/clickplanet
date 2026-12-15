// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import ChatLog, {ChatAuthor, ChatLogProps, ChatLogWords} from "@clickplanet/ui/chat/ChatLog.tsx"
import type {ChatLogMessage} from "@clickplanet/ui/chat/chatLog.ts"

afterEach(cleanup)

const WORDS: ChatLogWords = {
    loading: "Loading",
    empty: "Empty",
    unread: "Unread",
    newMessages: "New messages",
    removed: "Deleted",
    gif: "GIF",
    reply: "Reply",
    replyTo: (name) => `Reply to ${name}`,
    report: "Report",
    reported: "Reported",
    reportFrom: (name) => `Report ${name}`,
    clock: () => "12:00",
    quote: (_lead, {author, text}) => <>{author} {text}</>,
}

const AT = Date.UTC(2026, 11, 14, 12)

// Three authors, a minute apart: each line opens its own run, so each draws its badges.
const LINES: ChatLogMessage[] = [
    {id: "m1", sentAt: AT, authorAccountId: "ana", text: "one"},
    {id: "m2", sentAt: AT + 60_000, authorAccountId: "bo", text: "two"},
    {id: "m3", sentAt: AT + 120_000, authorAccountId: "cy", text: "three"},
]

type Props = ChatLogProps<ChatLogMessage, never>

function authorsOf(names: Record<string, string>): Props["author"] {
    const authors = new Map(Object.entries(names).map(([id, name]): [string, ChatAuthor] => [id, {name, links: false}]))
    return (id) => authors.get(id) ?? {name: "", links: false, gone: true}
}

const AUTHORS = authorsOf({ana: "Ana", bo: "Bo", cy: "Cy"})

// The lines a render prop drew, by message id.
function drawnBy(spy: ReturnType<typeof vi.fn>): string[] {
    return spy.mock.calls.map(([message]) => (message as ChatLogMessage).id)
}

function log(props: Partial<Props> = {}) {
    const badges = vi.fn(() => null)
    const base: Props = {messages: LINES, loading: false, words: WORDS, author: AUTHORS, badges, ...props}
    const view = render(<ChatLog {...base}/>)
    return {
        badges: (props.badges ?? badges) as ReturnType<typeof vi.fn>,
        again: (next: Partial<Props>) => view.rerender(<ChatLog {...base} {...next}/>),
    }
}

describe("ChatLog's lines", () => {
    it("are not drawn again when the log draws with the same props", () => {
        const {badges, again} = log()
        badges.mockClear()

        again({})

        expect(badges).not.toHaveBeenCalled()
    })

    it("draw again only the message that changed", () => {
        const {badges, again} = log()
        badges.mockClear()

        again({messages: [LINES[0], {...LINES[1], text: "two, edited"}, LINES[2]]})

        expect(drawnBy(badges)).toEqual(["m2"])
        expect(screen.getByText("two, edited")).toBeDefined()
    })

    it("draw again only the lines of an author whose object changed", () => {
        const {badges, again} = log()
        badges.mockClear()

        const renamed = authorsOf({bo: "Bob"})
        again({author: (id) => id === "bo" ? renamed(id) : AUTHORS(id)})

        expect(drawnBy(badges)).toEqual(["m2"])
        expect(screen.getByText("Bob")).toBeDefined()
    })

    it("draw again only the line that starts or stops flashing", () => {
        const {badges, again} = log()
        badges.mockClear()

        again({flashing: new Set(["m3"])})

        expect(drawnBy(badges)).toEqual(["m3"])
        expect(screen.getByText("three").closest("li")?.classList.contains("chat-message-new")).toBe(true)
    })

    it("all draw again with a new render prop, which may read something new", () => {
        const {again} = log()
        const badges = vi.fn(() => null)

        again({badges})

        expect(drawnBy(badges)).toEqual(["m1", "m2", "m3"])
    })

    it("open one picker at a time, drawing again only the lines whose picker changed", async () => {
        const user = userEvent.setup()
        const actions: Props["actions"] = (message, picking) =>
            <button type="button" onClick={() => picking.set(!picking.open)}>{`Pick ${message.id} ${picking.open ? "open" : "shut"}`}</button>
        const {badges} = log({actions})
        badges.mockClear()

        await user.click(screen.getByRole("button", {name: "Pick m1 shut"}))
        expect(drawnBy(badges)).toEqual(["m1"])

        badges.mockClear()
        await user.click(screen.getByRole("button", {name: "Pick m3 shut"}))
        expect(drawnBy(badges)).toEqual(["m1", "m3"])
        expect(screen.getByRole("button", {name: "Pick m1 shut"})).toBeDefined()
        expect(screen.getByRole("button", {name: "Pick m3 open"})).toBeDefined()
    })
})

// Ana's three lines in a row make one run; Bo's answer opens another.
const RUN: ChatLogMessage[] = [
    {id: "r1", sentAt: AT, authorAccountId: "ana", text: "first"},
    {id: "r2", sentAt: AT + 1_000, authorAccountId: "ana", text: "second"},
    {id: "r3", sentAt: AT + 2_000, authorAccountId: "ana", text: "third"},
    {id: "r4", sentAt: AT + 3_000, authorAccountId: "bo", text: "fourth"},
]

const RUN_TEXTS = RUN.map((message) => message.text)

// The next balloon goes on with the run: this one has no tail.
function runsOn(text: string): boolean {
    return screen.getByText(text).closest("li")?.classList.contains("chat-message-runs-on") ?? false
}

function lineOf(id: string): HTMLElement {
    const line = document.querySelector<HTMLElement>(`[data-message="${id}"]`)
    if (!line) throw new Error(`no line ${id}`)
    return line
}

function lit(id: string): boolean {
    return lineOf(id).querySelector(".chat-message-text .chat-message-glow") !== null
}

describe("ChatLog's runs", () => {
    it("give a tail only to the last balloon of a run", () => {
        log({messages: RUN})

        expect(RUN_TEXTS.map(runsOn)).toEqual([true, true, false, false])
    })

    it("stop at the Unread line: the balloon above it keeps its tail", () => {
        log({messages: RUN, seenUntil: RUN[1].sentAt})

        expect(screen.getByRole("separator").textContent).toBe("Unread")
        expect(RUN_TEXTS.map(runsOn)).toEqual([true, false, false, false])
    })

    it("draw again the line a new message goes on from, and the new line only", () => {
        const renderText = vi.fn(() => undefined)
        const {again} = log({messages: RUN.slice(0, 2), renderText})
        renderText.mockClear()

        again({messages: RUN.slice(0, 3)})

        expect(drawnBy(renderText)).toEqual(["r2", "r3"])
        expect(RUN_TEXTS.slice(0, 3).map(runsOn)).toEqual([true, true, false])
    })
})

describe("ChatLog's light", () => {
    it("shines on a new line only", () => {
        log({flashing: new Set(["m3"])})

        expect(LINES.map((message) => lit(message.id))).toEqual([false, false, true])
    })

    it("shines on the line a quote goes to", async () => {
        const user = userEvent.setup()
        const answer = {id: "m4", sentAt: AT + 180_000, authorAccountId: "ana", text: "four", replyTo: {messageId: "m2", authorAccountId: "bo", text: "two"}}
        log({messages: [...LINES, answer]})

        await user.click(screen.getByRole("button", {name: "Bo two"}))

        expect(lit("m2")).toBe(true)
        expect(lineOf("m2").classList.contains("chat-message-spotlit")).toBe(true)
        expect(lit("m4")).toBe(false)
    })
})
