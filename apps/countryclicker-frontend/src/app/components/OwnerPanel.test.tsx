// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {type Match, NO_CHARGES} from "../../domain/match.ts"
import {OwnerPanel} from "./OwnerPanel.tsx"

afterEach(cleanup)

const match: Match = {
    id: "m", board: "d100", phase: "countdown", nations: [{index: 0, flag: "fr", capital: 1, tiles: 0, out: false}],
    seats: [{index: 0, name: "Guest 1", nation: 0, bot: false, charges: NO_CHARGES, guest: "g1"}],
    seatCount: 12, seatsPerNation: 3, lengthMs: 600_000, bots: "normal", size: "medium", stopped: false,
    offer: {
        lengthsMs: [180_000, 600_000],
        plans: [{seatCount: 4, seatsPerNation: 1}, {seatCount: 4, seatsPerNation: 2}, {seatCount: 12, seatsPerNation: 3}],
        difficulties: ["easy", "normal", "hard"], sizes: ["tiny", "small", "medium", "big", "huge"],
    },
    owners: new Uint8Array(), shields: new Map(), bombRadius: 0,
    loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES}, boxes: new Set(), infected: new Set(), version: 0, owner: true, kicked: false,
}

function renderPanel(over: Partial<Match> = {}) {
    const handlers = {onStop: vi.fn(), onRestart: vi.fn(), onStartNow: vi.fn(), onChange: vi.fn()}
    render(<OwnerPanel match={{...match, ...over}} {...handlers}/>)
    return handlers
}

describe("OwnerPanel", () => {
    it("stops a running timer, and starts a stopped one", () => {
        const running = renderPanel()
        fireEvent.click(screen.getByText("Stop timer"))
        expect(running.onStop).toHaveBeenCalled()
        cleanup()

        const stopped = renderPanel({stopped: true})
        fireEvent.click(screen.getByText("Start timer"))
        expect(stopped.onRestart).toHaveBeenCalled()
    })

    it("starts now with the bots picked, every free seat at first", () => {
        const handlers = renderPanel()
        fireEvent.click(screen.getByLabelText("Fewer bots"))
        fireEvent.click(screen.getByText("Start now"))
        expect(handlers.onStartNow).toHaveBeenCalledWith(10)
    })

    it("sends a new seat count with a seats a nation it allows", () => {
        const handlers = renderPanel()
        fireEvent.change(screen.getByLabelText("Seats"), {target: {value: "4"}})
        expect(handlers.onChange).toHaveBeenCalledWith({
            lengthMs: 600_000, seatCount: 4, seatsPerNation: 2, bots: "normal", size: "medium",
        })
    })

    it("sends the map size picked", () => {
        const handlers = renderPanel()
        fireEvent.change(screen.getByLabelText("Map"), {target: {value: "tiny"}})
        expect(handlers.onChange).toHaveBeenCalledWith({lengthMs: 600_000, seatCount: 12, seatsPerNation: 3, bots: "normal", size: "tiny"})
    })
})
