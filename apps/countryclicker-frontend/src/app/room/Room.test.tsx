// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {type Match, NO_CHARGES} from "../../domain/match.ts"
import {Room, type RoomProps} from "./Room.tsx"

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
    seatCount: 6, seatsPerNation: 2, lengthMs: 600_000, bots: "normal", size: "medium", stopped: true,
    owners: new Uint8Array(), shields: new Map(), bombRadius: 0,
    loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES, shieldPerTile: 5}, boxes: new Set(), infected: new Set(), version: 0,
    owner: false, kicked: false, you: 2,
}

const offer = {
    lengthsMs: [600_000], plans: [{seatCount: 6, seatsPerNation: 2}],
    difficulties: ["normal" as const], sizes: ["medium" as const],
}

function renderRoom(over: Partial<Match> = {}, wide = false) {
    vi.stubGlobal("matchMedia", () => ({matches: wide, addEventListener: vi.fn(), removeEventListener: vi.fn()}))
    const props: RoomProps = {
        match: {...match, ...over}, now: 0, flags: [], hosting: false,
        onPick: vi.fn(), onCopyLink: vi.fn(), onRename: vi.fn(async () => true), onLeave: vi.fn(), onKick: vi.fn(),
        onStop: vi.fn(), onRestart: vi.fn(), onStartNow: vi.fn(), onChangeSettings: vi.fn(), onHost: vi.fn(),
    }
    render(<Room {...props}/>)
    return props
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
        expect(screen.queryByRole("combobox")).toBeNull()
        expect(screen.queryByText("Start now")).toBeNull()
        expect(screen.queryByText("Room")).toBeNull()
    })

    it("gives the owner the settings and Start now on a wide screen", () => {
        renderRoom({owner: true, offer}, true)

        expect(screen.getByLabelText("Map")).toBeDefined()
        expect(screen.getByText("Start now")).toBeDefined()
        expect(screen.queryByText("Room")).toBeNull()
    })

    it("keeps the settings behind Room on a phone, for the owner alone", () => {
        renderRoom()
        expect(screen.queryByText("Map")).toBeNull()
        expect(screen.queryByText("Room")).toBeNull()
        cleanup()

        const props = renderRoom({owner: true, offer})
        expect(screen.queryByText("Map")).toBeNull()
        fireEvent.click(screen.getByText("Room"))
        expect(props.onHost).toHaveBeenCalledWith(true)
    })
})
