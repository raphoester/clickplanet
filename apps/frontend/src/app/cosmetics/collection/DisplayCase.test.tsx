// @vitest-environment jsdom
import {cleanup, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {afterEach, describe, expect, it, vi} from "vitest"
import {emotePacks} from "../../chat/emotes.ts"
import {renderArt} from "../renderArt.tsx"
import {Collection} from "./Collection.tsx"
import {DisplayCase} from "./DisplayCase.tsx"

const player = {displayName: "MoonlitVoyager", flag: <span>Poland</span>, earnedTitle: <span>Settler</span>}
const props = {player, renderArt, label: "Preview", celebrate: false, children: null}

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
})

describe("the display case", () => {
    it("fits tall artwork without resizing the controls and restores the map tag to its actual size", async () => {
        let resize: () => void
        const observe = vi.fn()
        const disconnect = vi.fn()
        vi.stubGlobal("ResizeObserver", class {
            constructor(callback: () => void) { resize = callback }
            observe = observe
            disconnect = disconnect
        })
        const {unmount} = render(<DisplayCase {...props} itemId="nameplate.pl"/>)
        const art = screen.getByRole("img")
        const slot = art.parentElement!
        expect(observe).toHaveBeenCalledWith(slot)
        expect(observe).toHaveBeenCalledWith(art)
        Object.defineProperty(slot, "clientHeight", {value: 150})
        Object.defineProperty(art, "offsetHeight", {get: () => art.querySelector(".collection-tag") ? 24 : 200})
        resize!()
        expect(art.style.scale).toBe("0.75")
        const size = screen.getByRole("button", {name: "Actual map size"})
        expect(art.contains(size)).toBe(false)
        await userEvent.click(size)
        resize!()
        expect(art.style.scale).toBe("")
        expect(screen.getByRole("img")).toBe(art)
        unmount()
        expect(disconnect).toHaveBeenCalled()
    })

    it("shows a set together before purchase, then only pairs an owned frame with a plate actually worn", () => {
        const offer = {productId: "pack.pl", itemIds: ["nameplate.pl", "frame.pl"], liveMode: false, amount: 499, currency: "eur"}
        const view = (owned: string[], equipped: string[]) =>
            <Collection player={player} renderArt={renderArt} state="ready" catalog={[offer]} initialItemId="frame.pl"
                        ownedItemIds={owned} equippedItemIds={equipped}
                        onSignIn={vi.fn()} onSelect={vi.fn()} onBuy={vi.fn()} onEquip={vi.fn()} onUnequip={vi.fn()}
                        onRetry={vi.fn()}/>
        const {container, rerender} = render(view([], []))
        const companion = () => container.querySelector(".framed-plate")
        expect(companion()).toBeTruthy()
        rerender(view(offer.itemIds, ["frame.pl"]))
        expect(companion()).toBeNull()
        expect(screen.getByRole("button", {name: "Unequip Profile frame"})).toBeDefined()
        rerender(view(offer.itemIds, offer.itemIds))
        expect(companion()).toBeTruthy()
    })

    it("previews only the plate in the selected frame's offer and leaves solo frames and inventory alone", () => {
        const frame = {...props, itemId: "frame.pl"}
        const {container, rerender} = render(<DisplayCase {...frame} productId="pack.pl"
                                                        itemIds={["frame.pl", "nameplate.tidal"]}/>)
        expect(container.querySelector(".cosmetic-profile .cosmetic-illustration.cosmetic-tidal")).toBeTruthy()
        expect(screen.getAllByText(player.displayName)).toHaveLength(1)
        rerender(<DisplayCase {...frame} productId="pack.pl" itemIds={["frame.pl", "emotes.pl"]}/>)
        expect(container.querySelector(".cosmetic-showcase")).toBeNull()
        expect(container.querySelector(".cosmetic-profile bdi")?.textContent).toBe(player.displayName)
        rerender(<DisplayCase {...frame}/>)
        expect(container.querySelector(".cosmetic-showcase")).toBeNull()
    })

    it.each(emotePacks)("previews each $id reaction at both sizes without sending", async ({id: itemId}) => {
        const user = userEvent.setup()
        render(<DisplayCase {...props} itemId={itemId}/>)
        const preview = screen.getByRole("img")
        const group = screen.getByRole("group", {name: "Preview"})
        const buttons = within(group).getAllByRole("button")
        expect(buttons).toHaveLength(4)
        expect(within(preview).getByText(player.displayName)).toBeDefined()
        expect(preview.querySelector(".chat-message-text .cosmetic-emote")?.getAttribute("width")).toBe("3em")
        const poses = () => [...preview.querySelectorAll(".cosmetic-emote > g")].map(g => g.getAttribute("transform"))
        const initial = poses()
        buttons[1].focus()
        await user.keyboard("{Enter}")
        expect(buttons[0].getAttribute("aria-pressed")).toBe("false")
        expect(buttons[1].getAttribute("aria-pressed")).toBe("true")
        const selected = buttons[1].querySelector(".cosmetic-emote > g")?.getAttribute("transform")
        expect(poses()).toEqual([selected, selected])
        expect(poses()).not.toEqual(initial)
        expect(screen.getAllByRole("button")).toHaveLength(4)
    })
})
