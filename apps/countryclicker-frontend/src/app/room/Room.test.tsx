// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {type Match, NO_CHARGES} from "../../domain/match.ts"
import {Room, type RoomProps} from "./Room.tsx"
import {settingsOf} from "../../domain/roomSettings.ts"

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
})

const seat = {charges: NO_CHARGES, bot: false, owner: false}

const match: Match = {
    id: "m", board: "d100", phase: "countdown",
    nations: [
        {index: 0, flag: "fr", capital: 1, tiles: 0, out: false},
        {index: 1, flag: "jp", capital: 2, tiles: 0, out: false},
        {index: 2, flag: "de", capital: 3, tiles: 0, out: false},
    ],
    seats: [
        {...seat, index: 0, name: "Ada", nation: 0, guest: "g1", owner: true},
        {...seat, index: 1, name: "Bot 2", nation: 0, guest: "", bot: true},
        {...seat, index: 2, name: "Bo", nation: 1, guest: "g2"},
        {...seat, index: 3, name: "Cy", nation: 2, guest: "g3"},
    ],
    seatCount: 6, seatsPerNation: 2, lengthMs: 600_000, bots: "normal", size: "medium", knockOut: "blank", stopped: true,
    owners: new Uint8Array(), shields: new Map(), bombRadius: 0,
    loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES, shieldPerTile: 5}, boxes: new Set(), infected: new Set(), version: 0,
    owner: false, kicked: false, enemyCost: 2, you: 2,
}

const offer = {
    lengthsMs: [600_000], plans: [{seatCount: 6, seatsPerNation: 2}],
    difficulties: ["normal" as const], sizes: ["medium" as const], knockOuts: ["blank" as const, "taker" as const],
}

function renderRoom(over: Partial<Match> = {}, wide = false, hosting = false) {
    vi.stubGlobal("matchMedia", () => ({matches: wide, addEventListener: vi.fn(), removeEventListener: vi.fn()}))
    const shown = {...match, ...over}
    const props: RoomProps = {
        match: shown, now: 0, flags: [], hosting,
        settings: shown.offer === undefined ? undefined : {settings: settingsOf(shown), asked: shown.seatsPerNation, pick: vi.fn()},
        onPick: vi.fn(), onCopyLink: vi.fn(), onRename: vi.fn(async () => true), onLeave: vi.fn(), onKick: vi.fn(),
        onStop: vi.fn(), onRestart: vi.fn(), onStartNow: vi.fn(), onHost: vi.fn(),
    }
    render(<Room {...props}/>)
    return props
}

function bottomRow(): string[] {
    const leave = screen.getByRole("button", {name: "Leave"})
    return within(leave.parentElement!).getAllByRole("button").map((button) => button.textContent ?? "")
}

describe("Room", () => {
    it("lists every seat, the owner crowned, the bots tagged, then a bot row for each free seat", () => {
        renderRoom()

        const rows = within(screen.getByRole("list", {name: "Players"})).getAllByRole("listitem")
        expect(rows.map((row) => row.textContent)).toEqual(["Ada", "Bot 2bot", "Bo", "Cy", "bot", "bot"])
        expect(within(rows[0]).getByRole("img", {name: "Owner"})).toBeDefined()
        expect(screen.getAllByRole("img", {name: "Owner"})).toHaveLength(1)
    })

    it("greys a full nation and moves to an open one on a tap", () => {
        const props = renderRoom()

        expect((screen.getByRole("button", {name: "France"}) as HTMLButtonElement).disabled).toBe(true)
        fireEvent.click(screen.getByRole("button", {name: "Japan"}))
        expect(props.onPick).not.toHaveBeenCalled()
        fireEvent.click(screen.getByRole("button", {name: "Germany"}))
        expect(props.onPick).toHaveBeenCalledWith("de")
    })

    it("shows the settings to everyone on a wide screen, with no control to a guest who does not own the room", () => {
        renderRoom({}, true)

        expect(screen.getByText("Medium")).toBeDefined()
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByText("Start now")).toBeNull()
        expect(screen.queryByRole("tablist")).toBeNull()
    })

    it("gives the owner the settings, Start now and Leave on a wide screen, with no tabs", () => {
        const props = renderRoom({owner: true, offer}, true)

        expect(screen.getByRole("radiogroup", {name: "Knock-out"})).toBeDefined()
        expect(screen.getByText("Start now")).toBeDefined()
        expect(screen.queryByRole("tablist")).toBeNull()
        expect(bottomRow().at(-1)).toBe("Leave")
        fireEvent.click(screen.getByRole("button", {name: "Leave"}))
        expect(props.onLeave).toHaveBeenCalledOnce()
    })

    it("gives a guest who does not own the room no tabs on a phone, and ends its row with Leave", () => {
        const props = renderRoom()

        expect(screen.queryByRole("tablist")).toBeNull()
        expect(screen.queryByText("Map")).toBeNull()
        expect(bottomRow()).toEqual(["Change flag", "Copy link", "Leave"])
        fireEvent.click(screen.getByRole("button", {name: "Leave"}))
        expect(props.onLeave).toHaveBeenCalledOnce()
    })

    it("opens the owner's phone panel on Players, with Settings in the next tab", () => {
        const props = renderRoom({owner: true, offer})

        const tabs = within(screen.getByRole("tablist")).getAllByRole("tab")
        expect(tabs.map((tab) => [tab.textContent, tab.getAttribute("aria-selected")])).toEqual([
            ["Players", "true"], ["Settings", "false"],
        ])
        expect(screen.getByRole("list", {name: "Players"})).toBeDefined()
        expect(screen.queryByRole("radiogroup")).toBeNull()
        expect(bottomRow()).toEqual(["Change flag", "Copy link", "Leave"])
        fireEvent.click(screen.getByRole("tab", {name: "Settings"}))
        expect(props.onHost).toHaveBeenCalledWith(true)
    })

    it("shows the owner's settings in the Settings tab, with the same row but Change flag", () => {
        const props = renderRoom({owner: true, offer}, false, true)

        expect(screen.getByRole("tab", {name: "Settings"}).getAttribute("aria-selected")).toBe("true")
        expect(screen.getByRole("radiogroup", {name: "Knock-out"})).toBeDefined()
        expect(screen.getByText("Start now")).toBeDefined()
        expect(screen.queryByRole("list", {name: "Players"})).toBeNull()
        expect(bottomRow()).toEqual(["Copy link", "Leave"])
        fireEvent.click(screen.getByRole("tab", {name: "Players"}))
        expect(props.onHost).toHaveBeenCalledWith(false)
    })

    it("gives a guest with no seat Leave in place of Change flag", () => {
        const props = renderRoom({you: undefined}, false, false)

        expect(screen.queryByText("Change flag")).toBeNull()
        expect(screen.queryByText("Back")).toBeNull()
        expect(bottomRow()).toEqual(["Copy link", "Leave"])
        fireEvent.click(screen.getByRole("button", {name: "Leave"}))
        expect(props.onLeave).toHaveBeenCalledOnce()
    })
})
