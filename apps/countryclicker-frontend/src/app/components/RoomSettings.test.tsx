// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {type Match, NO_CHARGES} from "../../domain/match.ts"
import {settingsOf} from "../../domain/roomSettings.ts"
import type {RoomSettingsView} from "../room/useRoomSettings.ts"
import {RoomSettings, StartNow} from "./RoomSettings.tsx"

afterEach(cleanup)

const match: Match = {
    id: "m", board: "d100", phase: "countdown", nations: [{index: 0, flag: "fr", capital: 1, tiles: 0, out: false}],
    seats: [{index: 0, name: "Guest 1", nation: 0, bot: false, charges: NO_CHARGES, guest: "g1", owner: true}],
    seatCount: 12, seatsPerNation: 3, lengthMs: 600_000, bots: "normal", size: "medium", knockOut: "blank", stopped: false,
    offer: {
        lengthsMs: [180_000, 600_000],
        plans: [{seatCount: 4, seatsPerNation: 1}, {seatCount: 4, seatsPerNation: 2}, {seatCount: 12, seatsPerNation: 3}],
        difficulties: ["easy", "normal", "hard"], sizes: ["tiny", "small", "medium", "big", "huge"], knockOuts: ["blank", "taker"],
    },
    owners: new Uint8Array(), shields: new Map(), bombRadius: 0,
    loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES, shieldPerTile: 5}, boxes: new Set(), infected: new Set(), version: 0, owner: true, kicked: false, enemyCost: 2,
}

// A setting's choices are ClickPlanet's: a group of radio buttons named by the setting.
function choices(setting: string): HTMLElement[] {
    return within(screen.getByRole("radiogroup", {name: setting})).getAllByRole("radio")
}

function pick(setting: string, value: string) {
    fireEvent.click(within(screen.getByRole("radiogroup", {name: setting})).getByRole("radio", {name: value}))
}

function renderSettings(over: Partial<Match> = {}, view: Partial<RoomSettingsView> = {}) {
    const shown = {...match, ...over}
    const handlers = {onStop: vi.fn(), onRestart: vi.fn(), pick: vi.fn()}
    const owned: RoomSettingsView = {settings: settingsOf(shown), asked: shown.seatsPerNation, pick: handlers.pick, ...view}
    render(<RoomSettings match={shown} view={shown.offer === undefined ? undefined : owned} onStop={handlers.onStop} onRestart={handlers.onRestart}/>)
    return handlers
}

describe("RoomSettings", () => {
    it("stops a running timer, and starts a stopped one", () => {
        const running = renderSettings()
        fireEvent.click(screen.getByText("Stop timer"))
        expect(running.onStop).toHaveBeenCalled()
        cleanup()

        const stopped = renderSettings({stopped: true})
        fireEvent.click(screen.getByText("Start timer"))
        expect(stopped.onRestart).toHaveBeenCalled()
    })

    it("sends a new seat count with a seats a nation it allows", () => {
        const handlers = renderSettings()
        pick("Seats", "4")
        expect(handlers.pick).toHaveBeenCalledWith({
            lengthMs: 600_000, seatCount: 4, seatsPerNation: 2, bots: "normal", size: "medium", knockOut: "blank",
        }, 3)
    })

    it("sends the map size picked", () => {
        const handlers = renderSettings()
        pick("Map", "Tiny")
        expect(handlers.pick).toHaveBeenCalledWith({
            lengthMs: 600_000, seatCount: 12, seatsPerNation: 3, bots: "normal", size: "tiny", knockOut: "blank",
        }, 3)
    })

    it("sends the knock-out picked, beside the other settings", () => {
        const handlers = renderSettings()
        expect(choices("Knock-out").map((choice) => choice.textContent)).toEqual(["Blank", "To taker"])
        expect(choices("Knock-out").map((choice) => choice.getAttribute("aria-checked"))).toEqual(["true", "false"])

        pick("Knock-out", "To taker")

        expect(handlers.pick).toHaveBeenCalledWith({
            lengthMs: 600_000, seatCount: 12, seatsPerNation: 3, bots: "normal", size: "medium", knockOut: "taker",
        }, 3)
    })

    it("keeps a row of choices for a seat count with one seats a nation, so no row moves", () => {
        renderSettings()

        expect(choices("Per nation").map((choice) => [choice.textContent, choice.getAttribute("aria-checked")])).toEqual([["3", "true"]])
    })

    it("shows the owner's pick before the room's state names it", () => {
        renderSettings({}, {settings: {...settingsOf(match), seatCount: 4, seatsPerNation: 2}})

        expect(choices("Seats").map((choice) => choice.getAttribute("aria-checked"))).toEqual(["true", "false"])
        expect(choices("Per nation").map((choice) => [choice.textContent, choice.getAttribute("aria-checked")])).toEqual([["1", "false"], ["2", "true"]])
    })

    it("goes back to the seats a nation the owner asked for when the seat count holds them again", () => {
        const handlers = renderSettings({seatCount: 4, seatsPerNation: 2}, {asked: 3})
        pick("Seats", "12")
        expect(handlers.pick).toHaveBeenCalledWith(expect.objectContaining({seatCount: 12, seatsPerNation: 3}), 3)
    })

    it("asks for the seats a nation the owner taps", () => {
        const handlers = renderSettings({seatCount: 4, seatsPerNation: 2})
        pick("Per nation", "1")
        expect(handlers.pick).toHaveBeenCalledWith(expect.objectContaining({seatCount: 4, seatsPerNation: 1}), 1)
    })

    it("says a refusal in the refused setting's own row", () => {
        renderSettings({}, {refusal: {setting: "seatsPerNation", text: "A nation has 3 players seated"}})

        const said = screen.getByRole("alert")
        expect(said.textContent).toBe("A nation has 3 players seated")
        expect(said.parentElement?.textContent).toContain("Per nation")
    })

    it("shows the settings with no control to a guest who does not own the room", () => {
        renderSettings({owner: false, offer: undefined, knockOut: "taker"})

        expect(screen.getByText("Medium")).toBeDefined()
        expect(screen.getByText("To taker")).toBeDefined()
        expect(screen.getByText("10 min")).toBeDefined()
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByText("Stop timer")).toBeNull()
    })
})

describe("StartNow", () => {
    it("starts with the bots picked, every free seat at first", () => {
        const onStartNow = vi.fn()
        render(<StartNow match={match} onStartNow={onStartNow}/>)
        fireEvent.click(screen.getByLabelText("Fewer bots"))
        fireEvent.click(screen.getByText("Start now"))
        expect(onStartNow).toHaveBeenCalledWith(10)
    })
})
