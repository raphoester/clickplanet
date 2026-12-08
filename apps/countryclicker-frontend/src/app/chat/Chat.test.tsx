// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import type {Backends, ChatSending} from "../../backends/backends.ts"
import type {ChatMessage} from "../../domain/chatLog.ts"
import {Chat} from "./Chat.tsx"

afterEach(cleanup)

const FROM_BO: ChatMessage = {id: "m1", sentAt: Date.UTC(2026, 11, 8, 12), guest: "bo", name: "Bo", text: "hello", mine: false}

function backendsWith(sending: ChatSending, history: ChatMessage[] = [FROM_BO]) {
    return {
        chatHistory: vi.fn(async () => history),
        listenChat: vi.fn(() => () => {}),
        sendMessage: vi.fn(async () => sending),
        reportMessage: vi.fn(async () => {}),
    } as unknown as Backends & {sendMessage: ReturnType<typeof vi.fn>, reportMessage: ReturnType<typeof vi.fn>}
}

async function open(backends: Backends, props: {canPost?: boolean, owner?: boolean, onKick?: (guest: string) => void} = {}) {
    render(<Chat backends={backends} matchId="room" canPost={props.canPost ?? true} name="Ada" owner={props.owner ?? false}
                 onKick={props.onKick ?? vi.fn()}/>)
    fireEvent.click(screen.getByRole("button", {name: "Chat"}))
    await screen.findByText("hello")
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
        expect(screen.getByText("Reported")).toBeTruthy()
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
})
