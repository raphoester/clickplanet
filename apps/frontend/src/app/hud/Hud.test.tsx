// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import Sheet from "./Sheet.tsx"
import TabBar from "./TabBar.tsx"
import StatusBar, {STATUS_BOTTOM} from "./StatusBar.tsx"
import MenuPanel from "../components/MenuPanel.tsx"
import {useScreen} from "./screenStore.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {useChat} from "../chat/chatStore.ts"
import {Countries} from "../../domain/countries.ts"
import {useCountry} from "../countryStore.ts"
import {useShop} from "../shop/shopStore.ts"
import LobbyChatHint from "../clashes/LobbyChatHint.tsx"
import {useLobbyChatHint} from "../clashes/useLobbyChatHint.ts"

afterEach(() => {
    cleanup()
    useCountry.setState(useCountry.getInitialState(), true)
    vi.restoreAllMocks()
    useScreen.setState(useScreen.getInitialState(), true)
    useChat.setState(useChat.getInitialState(), true)
    useShop.setState(useShop.getInitialState(), true)
    useShopPanel.setState(useShopPanel.getInitialState(), true)
})

describe("TabBar", () => {
    const names = () => screen.getAllByRole("button").map((b) => b.getAttribute("aria-label"))

    it("anchors the lobby tip to Chat for two lobbies or until dismissed", () => {
        function Dock({lobbyId}: {lobbyId?: string}) {
            const hint = useLobbyChatHint(lobbyId)
            return <TabBar lobbyChatHint={hint.show ? <LobbyChatHint onDismiss={hint.dismiss}/> : undefined}/>
        }

        const key = "clickplanet-lobby-chat-hint"
        window.localStorage.removeItem(key)
        try {
            const {rerender, unmount} = render(<Dock/>)
            expect(screen.queryByRole("status")).toBeNull()
            rerender(<Dock lobbyId="first"/>)
            const chat = screen.getByRole("button", {name: "Chat"})
            expect(chat.parentElement?.contains(screen.getByRole("status"))).toBe(true)
            fireEvent.click(chat)
            expect(screen.queryByRole("status")).toBeNull()
            fireEvent.click(chat)
            rerender(<Dock lobbyId="second"/>)
            expect(screen.getByRole("status")).toBeTruthy()
            rerender(<Dock lobbyId="third"/>)
            expect(screen.queryByRole("status")).toBeNull()
            rerender(<Dock lobbyId="second"/>)
            fireEvent.click(screen.getByRole("button", {name: "Close"}))
            unmount()
            render(<Dock lobbyId="first"/>)
            expect(screen.queryByRole("status")).toBeNull()
        } finally {
            window.localStorage.removeItem(key)
        }
    })

    it("shows each place's symbol alone, and names the tab by the place for a reader and a mouse", () => {
        useChat.setState({unread: 0})
        render(<TabBar you="player" missions={0}/>)
        for (const tab of screen.getAllByRole("button")) {
            expect(tab.textContent).toBe("")
            expect(tab.querySelector("img.art")).not.toBeNull()
        }
        expect(screen.getByRole("button", {name: "Board"}).getAttribute("title")).toBe("Board")
    })

    it("caps the chat's count, the only text a tab shows", () => {
        useChat.setState({unread: 150})
        render(<TabBar/>)
        expect(screen.getByRole("button", {name: "Chat, 150 new messages"}).textContent).toBe("99+")
    })

    it("offers the board, the chat, the account and the settings, in that order", () => {
        render(<TabBar you="player"/>)
        expect(names()).toEqual(["Board", "Chat", "You", "Settings"])
    })

    it("names the account Sign in for a guest", () => {
        render(<TabBar you="guest"/>)
        expect(screen.getByRole("button", {name: "Sign in"})).toBeDefined()
    })

    it("leaves out what is not wired", () => {
        render(<TabBar/>)
        expect(names()).toEqual(["Board", "Chat", "Settings"])
    })

    it("counts what the chat missed", () => {
        useChat.setState({unread: 3})
        render(<TabBar/>)
        expect(screen.getByRole("button", {name: "Chat, 3 new messages"}).querySelector(".tab-bar-badge")?.textContent).toBe("3")
    })

    it("counts the missions not seen yet", () => {
        render(<TabBar missions={3}/>)
        expect(screen.getByRole("button", {name: "Missions, 3 new"}).querySelector(".tab-bar-badge")?.textContent).toBe("3")
    })

    it("reserves the unread marker for chat when the rank and mission count are also visible", () => {
        useCountry.setState({country: Countries.get("fr")!})
        useChat.setState({unread: 3})
        const {container} = render(<><StatusBar rank={3}/><TabBar missions={3}/></>)

        const chat = screen.getByRole("button", {name: "Chat, 3 new messages"})
        expect(container.querySelectorAll(".chip-unread")).toHaveLength(1)
        expect(chat.querySelector(".chip-unread")?.textContent).toBe("3")
        expect(container.querySelector(".status-bar-rank")?.classList.contains("chip-alert")).toBe(false)
    })

    it("says which sheet is open, and opens the one pressed", () => {
        useScreen.setState({sheet: "board"})
        render(<TabBar/>)

        expect(screen.getByRole("button", {name: "Board"}).getAttribute("aria-expanded")).toBe("true")
        expect(screen.getByRole("button", {name: "Settings"}).getAttribute("aria-expanded")).toBe("false")

        fireEvent.click(screen.getByRole("button", {name: "Settings"}))
        expect(useScreen.getState().sheet).toBe("settings")
    })

    it("wears the share screen, opened from the settings, on the settings' tab", () => {
        useScreen.setState({sheet: "share"})
        render(<TabBar/>)
        expect(screen.getByRole("button", {name: "Settings"}).getAttribute("aria-expanded")).toBe("true")
    })
})

describe("Sheet", () => {
    it("slides the tab sheet in once and keeps it in place until closed", () => {
        const {openSheet, toggleSheet} = useScreen.getState()
        openSheet("board")
        render(<Sheet title="Place" onClose={vi.fn()}><p>rows</p></Sheet>)
        const transition = () => screen.getByRole("region").getAttribute("data-tab")
        expect(transition()).toBe("open")

        for (const tab of ["missions", "chat", "you", "share", "settings"] as const) {
            act(() => toggleSheet(tab))
            expect(transition()).toBe("switch")
        }

        act(() => toggleSheet("settings"))
        act(() => toggleSheet("chat"))
        expect(transition()).toBe("open")
        for (const sheet of ["season", "battle", "clicks"] as const) {
            act(() => openSheet(sheet))
            expect(transition()).toBeNull()
        }
        act(() => openSheet("you"))
        expect(transition()).toBe("open")
    })

    it("is a region named by its title, with focus on it", () => {
        render(<Sheet title="Leaderboard" onClose={vi.fn()}><p>rows</p></Sheet>)

        const heading = screen.getByRole("heading", {name: "Leaderboard"})
        expect(screen.getByRole("region", {name: "Leaderboard"})).toBeDefined()
        expect(document.activeElement).toBe(heading)
    })

    it("closes on its × and on Escape", () => {
        const onClose = vi.fn()
        render(<Sheet title="Share" onClose={onClose}><p>tiles</p></Sheet>)

        fireEvent.click(screen.getByRole("button", {name: "Close"}))
        fireEvent.keyDown(document, {key: "Escape"})
        expect(onClose).toHaveBeenCalledTimes(2)
    })

    it("steps back out of a panel inside it on Escape, rather than closing", () => {
        const onClose = vi.fn()
        const onBack = vi.fn()
        const {rerender} = render(<Sheet title="Leaderboard" onClose={onClose}><p>rows</p></Sheet>)
        rerender(<Sheet title="Leaderboard" onClose={onClose}>
            <MenuPanel title="Change country" onClose={onBack}><p>countries</p></MenuPanel>
        </Sheet>)

        fireEvent.keyDown(document, {key: "Escape"})
        expect(onBack).toHaveBeenCalledTimes(1)
        expect(onClose).not.toHaveBeenCalled()
    })
})

describe("StatusBar", () => {
    beforeEach(() => useCountry.setState({country: Countries.get("fr")!}))

    it("names the country and its rank, and opens the board", () => {
        render(<StatusBar rank={3}/>)

        fireEvent.click(screen.getByRole("button", {name: "France, rank 3. Leaderboard"}))
        expect(useScreen.getState().sheet).toBe("board")
    })

    it("says when the country has no rank yet, and shows no rank tag", () => {
        const {container} = render(<StatusBar rank={null}/>)
        expect(screen.getByRole("button", {name: "France, no rank yet. Leaderboard"})).toBeDefined()
        expect(container.querySelector(".status-bar-rank")).toBeNull()
    })

    it("opens the flag preview from the shop while it sells, and shows no door to it while it is off", () => {
        render(<StatusBar rank={3}/>)
        expect(screen.queryByRole("button", {name: "Shop"})).toBeNull()

        act(() => useShop.setState({plans: [{plan: "week", amount: 400, currency: "eur", renews: false}]}))
        fireEvent.click(screen.getByRole("button", {name: "Shop"}))
        expect(useShopPanel.getState()).toMatchObject({shown: true, tab: "flagTime", entry: "menu"})
    })

    it("tells the moments at the top where it ends", () => {
        vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(new DOMRect(0, 0, 390, 62))

        const {unmount} = render(<StatusBar rank={1}/>)
        expect(document.documentElement.style.getPropertyValue(STATUS_BOTTOM)).toBe("62px")

        unmount()
        expect(document.documentElement.style.getPropertyValue(STATUS_BOTTOM)).toBe("")
    })
})
