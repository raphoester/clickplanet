// @vitest-environment jsdom
import {cleanup, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {afterEach, describe, expect, it, vi} from "vitest"
import {emotePacks} from "../../chat/emotes.ts"
import {reportShopTo} from "../../shop/journey.ts"
import {renderArt} from "../renderArt.tsx"
import {DisplayCase} from "./DisplayCase.tsx"

const player = {displayName: "MoonlitVoyager", flag: <span>Poland</span>, earnedTitle: <span>Settler</span>}
const props = {player, renderArt, label: "Preview", celebrate: false, children: null}

afterEach(() => {
    cleanup()
    reportShopTo(undefined)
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
        const {unmount} = render(<DisplayCase {...props} itemId="nameplate.solar"/>)
        const art = screen.getByRole("img")
        const slot = art.parentElement!
        expect(observe).toHaveBeenCalledWith(slot)
        expect(observe).toHaveBeenCalledWith(art)
        Object.defineProperty(slot, "clientHeight", {value: 150})
        Object.defineProperty(art, "offsetHeight", {get: () => art.querySelector(".collection-tag") ? 24 : 200})
        resize!()
        expect(art.style.scale).toBe("0.75")
        const size = screen.getByRole("button", {name: "Map"})
        expect(art.contains(size)).toBe(false)
        await userEvent.click(size)
        resize!()
        expect(art.style.scale).toBe("")
        expect(screen.getByRole("img")).toBe(art)
        unmount()
        expect(disconnect).toHaveBeenCalled()
    })

    it("replays only the effect while keeping focus and a single visible preview report", async () => {
        const events: string[] = []
        reportShopTo(async report => { events.push(report.event) })
        vi.stubGlobal("IntersectionObserver", class {
            constructor(private notify: (entries: object[]) => void) {}
            observe() { this.notify([{isIntersecting: true, intersectionRatio: 1}]) }
            disconnect() {}
        })
        const user = userEvent.setup()
        render(<DisplayCase {...props} productId="pack.pl" itemId="effect.pl" label="Polish eagle"/>)
        const preview = screen.getByRole("img", {name: "Polish eagle"})
        const replay = screen.getByRole("button", {name: "Replay"})
        replay.focus()
        for (const key of ["{Enter}", " "]) {
            const artwork = preview.firstElementChild
            expect(artwork).toBeTruthy()
            await user.keyboard(key)
            expect(screen.getByRole("img")).toBe(preview)
            expect(preview.firstElementChild).not.toBe(artwork)
            expect(document.activeElement).toBe(replay)
        }
        expect(events.sort()).toEqual(["impression", "preview"])
    })

    it.each(["nameplate.solar", "nameplate.aurora", "nameplate.tidal", "frame.orbit", "frame.pl", "frame.pw", "frame.void", "frame.demo"])(
        "renders the same %s design on the profile and map", async itemId => {
            const draw = vi.fn(renderArt)
            render(<DisplayCase {...props} itemId={itemId} renderArt={draw} mapBackdrop={<span>Globe</span>}/>)
            expect(draw).toHaveBeenLastCalledWith({player, itemId, size: "showcase"})
            expect(screen.queryByText("Globe")).toBeNull()
            const group = within(screen.getByRole("group", {name: "Map and profile"}))
            const map = group.getByRole("button", {name: "Map"})
            await userEvent.click(map)
            expect(draw).toHaveBeenLastCalledWith({player, itemId, size: "tag"})
            expect(screen.getByText("Globe").parentElement?.getAttribute("aria-hidden")).toBe("true")
            await userEvent.click(map)
            expect(map.getAttribute("aria-pressed")).toBe("true")
            await userEvent.click(group.getByRole("button", {name: "Profile"}))
            expect(draw).toHaveBeenLastCalledWith({player, itemId, size: "showcase"})
            expect(screen.queryByText("Globe")).toBeNull()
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
