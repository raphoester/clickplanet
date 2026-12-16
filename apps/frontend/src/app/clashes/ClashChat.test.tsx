// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import type {ChatMessage} from "../../backends/chat.ts"
import type {ChatRoomState} from "../chat/useChatRoom.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import ClashChat from "./ClashChat.tsx"
import type {ClashChatRooms} from "./useClashChat.ts"

afterEach(cleanup)

const message: ChatMessage = {
    id: "m-1", sentAt: 1_700_000_000_000, authorAccountId: "a-9", countryCode: "de", text: "gg",
    reactions: [], reactionsVersion: 0,
}

const roomOf = (mayWrite: boolean, closed = false) => ({
    status: "ready", messages: [message], announcements: [], seenUntil: 0, onSeen: vi.fn(), flashing: undefined,
    own: () => false, mayWrite, closed, react: vi.fn(), send: vi.fn(), unread: 0,
}) as unknown as ChatRoomState

const chat = {reporter: {}} as unknown as ClashChatRooms

describe("a clash's chat", () => {
    beforeEach(() => useNameplates.setState({nameplates: {"a-9": {name: "Bob", color: "default", admin: false, guest: false}, "a-1": {name: "Ada", color: "default", admin: false, guest: false}}} as never))

    it("gives a reader no reaction or reply, and keeps the report", () => {
        render(<ClashChat room={roomOf(false)} chat={chat} seated={false} over={false} country="fr" accountId="a-1" onBack={vi.fn()}/>)

        expect(screen.queryByRole("button", {name: "Add a reaction"})).toBeNull()
        expect(screen.queryByRole("button", {name: /^Reply to/})).toBeNull()
        expect(screen.getAllByRole("button", {name: /^Report this message/}).length).toBe(1)
    })

    it("gives a seated player reactions and replies", () => {
        render(<ClashChat room={roomOf(true)} chat={chat} seated over={false} country="fr" accountId="a-1" onBack={vi.fn()}/>)

        expect(screen.getByRole("button", {name: "Add a reaction"})).toBeTruthy()
        expect(screen.getByRole("button", {name: /^Reply to/})).toBeTruthy()
    })

    it("writes under the player's own name, not as a guest", () => {
        render(<ClashChat room={roomOf(true)} chat={chat} seated over={false} country="fr" accountId="a-1" onBack={vi.fn()}/>)

        expect(screen.getByText("as Ada")).toBeTruthy()
        expect(screen.queryByText("as a guest")).toBeNull()
    })

    it("closes the room from the chat's word, while the clash still reads as running", () => {
        render(<ClashChat room={roomOf(false, true)} chat={chat} seated over={false} country="fr" accountId="a-1" onBack={vi.fn()}/>)

        expect(screen.getByRole("status").textContent).toBe("The clash is over. The chat is closed.")
        expect(screen.queryByRole("button", {name: "Add a reaction"})).toBeNull()
    })
})
