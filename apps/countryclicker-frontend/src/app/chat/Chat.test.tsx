// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import type {Backends, ChatSending} from "../../backends/backends.ts"
import type {ChatMessage} from "../../domain/chatLog.ts"
import {Chat} from "./Chat.tsx"

afterEach(cleanup)

const FROM_BO: ChatMessage = {id: "m1", sentAt: Date.UTC(2026, 11, 8, 12), guest: "bo", name: "Bo", text: "hello", mine: false}

// The room's stream, by hand: what the test says, the open chat hears.
let said: (message: ChatMessage) => void = () => {}
let removed: (messageId: string) => void = () => {}

function backendsWith(sending: ChatSending, history: ChatMessage[] = [FROM_BO]) {
    return {
        chatHistory: vi.fn(async () => history),
        listenChat: vi.fn((_room: string, onMessage: (message: ChatMessage) => void, _onResumed: () => void, onRemoved: (id: string) => void) => {
            said = onMessage
            removed = onRemoved
            return () => {}
        }),
        sendMessage: vi.fn(async () => sending),
        reportMessage: vi.fn(async () => {}),
    } as unknown as Backends & {sendMessage: ReturnType<typeof vi.fn>, reportMessage: ReturnType<typeof vi.fn>}
}

async function open(backends: Backends, props: {canPost?: boolean, owner?: boolean, onKick?: (guest: string) => void, shows?: string} = {}) {
    render(<Chat backends={backends} matchId="room" canPost={props.canPost ?? true} name="Ada" owner={props.owner ?? false}
                 onKick={props.onKick ?? vi.fn()}/>)
    fireEvent.click(screen.getByRole("button", {name: "Chat"}))
    await screen.findByText(props.shows ?? "hello")
}

describe("Chat", () => {
    it("puts a refused text back in the field and says it was refused", async () => {
        const backends = backendsWith({kind: "refused", failure: "rejected"})
        await open(backends)

        fireEvent.change(screen.getByLabelText("Message"), {target: {value: "s1eg h3il"}})
        await act(async () => fireEvent.submit(screen.getByLabelText("Message").closest("form")!))

        expect(backends.sendMessage).toHaveBeenCalledWith("room", "s1eg h3il")
        expect(screen.getByRole("alert").textContent).toBe("That message was refused.")
        expect((screen.getByLabelText("Message") as HTMLTextAreaElement).value).toBe("s1eg h3il")
    })

    it("reports another guest's message once", async () => {
        const backends = backendsWith({kind: "refused", failure: "failed"})
        await open(backends)

        fireEvent.click(screen.getByRole("button", {name: "Report this message from Bo"}))

        expect(backends.reportMessage).toHaveBeenCalledWith("m1")
        expect(screen.getByRole("img", {name: "Reported"})).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Report this message from Bo"})).toBeNull()
    })

    it("lets the owner kick a sender, asked twice", async () => {
        const onKick = vi.fn()
        await open(backendsWith({kind: "refused", failure: "failed"}), {owner: true, onKick})

        fireEvent.click(screen.getByRole("button", {name: "Kick Bo from the room"}))
        fireEvent.click(screen.getByRole("button", {name: "Kick"}))

        expect(onKick).toHaveBeenCalledWith("bo")
    })

    it("has no field for a guest with no seat", async () => {
        await open(backendsWith({kind: "refused", failure: "failed"}), {canPost: false})

        expect(screen.queryByLabelText("Message")).toBeNull()
        expect(screen.getByText("Take a seat in this room to chat.")).toBeTruthy()
    })

    it("folds on a phone when the owner's Room panel opens, and closes the panel when it unfolds", async () => {
        const backends = backendsWith({kind: "refused", failure: "failed"})
        const onUnfold = vi.fn()
        const chat = (folded: boolean) => (
            <Chat backends={backends} matchId="room" canPost name="Ada" owner onKick={vi.fn()} folded={folded} onUnfold={onUnfold}/>
        )
        const {rerender} = render(chat(false))
        const head = screen.getByRole("button", {name: "Chat"})

        fireEvent.click(head)
        expect(onUnfold).toHaveBeenCalledOnce()
        expect(head.getAttribute("aria-expanded")).toBe("true")

        rerender(chat(true))
        expect(head.getAttribute("aria-expanded")).toBe("false")
    })

    it("has no Report and no Kick on your own message", async () => {
        const mine: ChatMessage = {...FROM_BO, id: "m2", guest: "ada", name: "Ada", mine: true}
        await open(backendsWith({kind: "refused", failure: "failed"}, [mine]), {owner: true})

        expect(screen.queryByRole("button", {name: /Report/})).toBeNull()
        expect(screen.queryByRole("button", {name: /Kick/})).toBeNull()
    })

    it("leaves a guest's address as text, as ClickPlanet does", async () => {
        const link: ChatMessage = {...FROM_BO, text: "hello https://example.com"}
        await open(backendsWith({kind: "refused", failure: "failed"}, [link]), {shows: "hello https://example.com"})

        expect(screen.getByText("hello https://example.com")).toBeTruthy()
        expect(screen.queryByRole("link")).toBeNull()
    })

    it("counts what was said while it was folded, and peeks at the newest line", async () => {
        const backends = backendsWith({kind: "refused", failure: "failed"})
        render(<Chat backends={backends} matchId="room" canPost name="Ada" owner={false} onKick={vi.fn()}/>)
        await vi.waitFor(() => expect(backends.chatHistory).toHaveBeenCalled())
        await act(async () => {})

        act(() => said({...FROM_BO, id: "m2", sentAt: FROM_BO.sentAt + 1000, text: "anyone there"}))

        expect(screen.getByLabelText("1 new messages")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Open the chat: Bo, anyone there"}))
        expect(screen.getByRole("button", {name: "Chat"}).getAttribute("aria-expanded")).toBe("true")
        expect(screen.getByRole("separator").textContent).toBe("Unread")
    })

    it("puts no Unread line over the first line said in an open, empty chat", async () => {
        const backends = backendsWith({kind: "refused", failure: "failed"}, [])
        render(<Chat backends={backends} matchId="room" canPost name="Ada" owner={false} onKick={vi.fn()}/>)
        fireEvent.click(screen.getByRole("button", {name: "Chat"}))
        await screen.findByText("Nobody has said anything yet. Go on.")

        act(() => said({...FROM_BO, sentAt: Date.now() + 1000}))

        expect(screen.getByText("hello")).toBeTruthy()
        expect(screen.queryByRole("separator")).toBeNull()
    })

    it("stops the badge at 99+, so the folded bar keeps its width", async () => {
        const backends = backendsWith({kind: "refused", failure: "failed"})
        render(<Chat backends={backends} matchId="room" canPost name="Ada" owner={false} onKick={vi.fn()}/>)
        await vi.waitFor(() => expect(backends.chatHistory).toHaveBeenCalled())
        await act(async () => {})

        act(() => {
            for (let i = 1; i <= 100; i++) said({...FROM_BO, id: `n${i}`, sentAt: FROM_BO.sentAt + i, text: `line ${i}`})
        })

        expect(screen.getByLabelText("100 new messages").textContent).toBe("99+")
    })

    it("does not count or peek at your own message", async () => {
        const backends = backendsWith({kind: "refused", failure: "failed"})
        render(<Chat backends={backends} matchId="room" canPost name="Ada" owner={false} onKick={vi.fn()}/>)
        await vi.waitFor(() => expect(backends.chatHistory).toHaveBeenCalled())
        await act(async () => {})

        act(() => said({id: "m2", sentAt: FROM_BO.sentAt + 1000, guest: "ada", name: "Ada", text: "me", mine: true}))

        expect(screen.queryByLabelText(/new messages/)).toBeNull()
        expect(screen.queryByRole("button", {name: /Open the chat/})).toBeNull()
    })

    it("empties a message the operator removed, in its place, with nothing left to report", async () => {
        await open(backendsWith({kind: "refused", failure: "failed"}), {owner: true})

        act(() => removed("m1"))

        expect(screen.queryByText("hello")).toBeNull()
        expect(screen.getByText("This message has been deleted")).toBeTruthy()
        expect(screen.getByText("Bo")).toBeTruthy()
        expect(screen.queryByRole("button", {name: /Report/})).toBeNull()
    })

    it("lights up a line that lands while the chat is open", async () => {
        await open(backendsWith({kind: "refused", failure: "failed"}))

        act(() => said({...FROM_BO, id: "m2", sentAt: FROM_BO.sentAt + 5 * 60_000, text: "new here"}))

        expect(screen.getByText("new here").closest("li")!.className).toContain("chat-message-new")
        expect(screen.getByText("hello").closest("li")!.className).not.toContain("chat-message-new")
    })
})

describe("Chat, scrolled up", () => {
    const LINE_PX = 50
    const VIEW_PX = 150

    const box = (top: number, bottom: number) =>
        ({top, bottom, left: 0, right: 0, width: 0, height: bottom - top, x: 0, y: top, toJSON: () => ({})}) as DOMRect

    // jsdom lays nothing out: every line of the log is LINE_PX tall, in a log VIEW_PX tall. ClickPlanet's stub.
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

    afterEach(() => vi.restoreAllMocks())

    it("is not pulled down by a new line: it offers New messages, which goes to the newest", async () => {
        layOut()
        const history = [0, 1, 2, 3, 4, 5].map((i): ChatMessage =>
            ({...FROM_BO, id: `m${i}`, sentAt: FROM_BO.sentAt + i * 1000, text: `line ${i}`}))
        await open(backendsWith({kind: "refused", failure: "failed"}, history), {shows: "line 5"})
        const log = document.querySelector(".chat-log")!

        log.scrollTop = 0
        fireEvent.scroll(log)
        act(() => said({...FROM_BO, id: "m6", sentAt: FROM_BO.sentAt + 6000, text: "line 6"}))

        expect(log.scrollTop).toBe(0)
        fireEvent.click(screen.getByRole("button", {name: "New messages"}))
        expect(log.scrollTop).toBe(7 * LINE_PX)
        expect(screen.queryByRole("button", {name: "New messages"})).toBeNull()
    })
})
