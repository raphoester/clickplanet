// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import MoveOfferModal from "./MoveOfferModal.tsx"
import {useMoveOffer} from "./moveOfferStore.ts"
import {useMoveOfferFeed} from "./useMoveOfferFeed.ts"
import type {MoveOffer, MoveOfferSource, MoveStatus} from "../../backends/backend.ts"

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.restoreAllMocks()
    useMoveOffer.getState().serve(undefined)
})

// A source as the planet's: it tells each offer, and none once one is answered.
function source(fields: Partial<MoveOfferSource> = {}) {
    let tell: (status: MoveStatus | undefined) => void = () => {}
    const answered = async () => tell(undefined)
    const served: MoveOfferSource = {
        getMoveStatus: vi.fn(),
        listenForMoveStatus: (callback) => {
            tell = callback
            return () => tell = () => {}
        },
        moveTiles: vi.fn(answered),
        keepTiles: vi.fn(answered),
        ...fields,
    }
    return {served, offer: (offer: MoveOffer | undefined) => act(() => tell(offer && {state: "available", tiles: offer.tiles, seasonId: "s1", offer}))}
}

function Page({served}: {served: MoveOfferSource}) {
    useMoveOfferFeed(served)
    return <MoveOfferModal/>
}

const question = () => screen.queryByText("Move your 1,240 tiles to Germany?")

describe("MoveOfferModal", () => {
    it("shows nothing while no offer waits", () => {
        render(<Page served={source().served}/>)

        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("asks to move the tiles held to the flag, by its name", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)

        offer({countryId: "de", tiles: 1240})

        expect(screen.getByRole("heading", {name: "Germany"})).not.toBeNull()
        expect(question()).not.toBeNull()
        expect(screen.getByRole("button", {name: "Move"})).not.toBeNull()
        expect(screen.getByRole("button", {name: "Keep them"})).not.toBeNull()
    })

    it("says one tile alone", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)

        offer({countryId: "de", tiles: 1})

        expect(screen.getByText("Move your 1 tile to Germany?")).not.toBeNull()
    })

    it("asks once more before it moves the tiles, then closes", async () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})

        fireEvent.click(screen.getByRole("button", {name: "Move"}))

        expect(served.moveTiles).not.toHaveBeenCalled()
        expect(screen.getByText("Sure? You can't change this later.")).not.toBeNull()

        await act(async () => fireEvent.click(screen.getByRole("button", {name: "Move"})))

        expect(served.moveTiles).toHaveBeenCalledOnce()
        expect(served.moveTiles).toHaveBeenCalledWith("de", "s1")
        expect(served.keepTiles).not.toHaveBeenCalled()
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("dismisses a prompt without spending the move", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})
        fireEvent.click(screen.getByRole("button", {name: "Keep them"}))
        expect(served.keepTiles).toHaveBeenCalledWith("de")
        expect(served.moveTiles).not.toHaveBeenCalled()
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("takes no second press while the answer is sent", async () => {
        let land = () => {}
        const {served, offer} = source({moveTiles: vi.fn(() => new Promise<void>((resolve) => land = resolve))})
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})
        fireEvent.click(screen.getByRole("button", {name: "Move"}))

        await act(async () => fireEvent.click(screen.getByRole("button", {name: "Move"})))

        const buttons = screen.getAllByRole("button") as HTMLButtonElement[]
        expect(buttons.every((button) => button.disabled)).toBe(true)
        fireEvent.click(screen.getByRole("button", {name: "Move"}))
        expect(served.moveTiles).toHaveBeenCalledTimes(1)
        await act(async () => land())
    })

    it("lets a player close the prompt with Escape", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})
        expect(screen.queryByRole("button", {name: "Close"})).not.toBeNull()
        fireEvent.keyDown(document, {key: "Escape"})
        expect(question()).toBeNull()
        expect(served.moveTiles).not.toHaveBeenCalled()
    })

    it("closes at once when the offer was answered on another page", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})
        fireEvent.click(screen.getByRole("button", {name: "Move"}))

        offer(undefined)

        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("counts the tiles again as the offer changes, still on the second ask", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 3})
        fireEvent.click(screen.getByRole("button", {name: "Move"}))

        offer({countryId: "de", tiles: 1240})

        expect(question()).not.toBeNull()
        expect(screen.getByText("Sure? You can't change this later.")).not.toBeNull()
    })

    it("stays open when the answer could not be sent, to be sent again", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const {served, offer} = source({moveTiles: vi.fn().mockRejectedValueOnce(new Error("down")).mockResolvedValue(undefined)})
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})
        fireEvent.click(screen.getByRole("button", {name: "Move"}))

        await act(async () => fireEvent.click(screen.getByRole("button", {name: "Move"})))

        expect(screen.getByRole("alert").textContent).toBe("Could not send your answer. Try again.")
        expect((screen.getByRole("button", {name: "Move"}) as HTMLButtonElement).disabled).toBe(false)
    })

    it("rereads at the server cutoff and closes only on its decision", () => {
        vi.useFakeTimers()
        const {served} = source()
        render(<Page served={served}/>)
        const offer = {countryId: "de", tiles: 1240}
        act(() => useMoveOffer.getState().receive({state: "available", seasonId: "s1", tiles: 1240, closesAt: Date.now() + 5000, offer}))
        act(() => { vi.advanceTimersByTime(4999) })
        expect(served.getMoveStatus).not.toHaveBeenCalled()
        act(() => { vi.advanceTimersByTime(101) })
        expect(served.getMoveStatus).toHaveBeenCalledTimes(1)
        expect(question()).not.toBeNull()
        act(() => useMoveOffer.getState().receive({state: "paused", seasonId: "s1", tiles: 1240}))
        expect(question()).toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
    })

    it("confirms a manual destination once and Back never declines an acquisition", async () => {
        const {served} = source()
        render(<Page served={served}/>)
        act(() => {
            useMoveOffer.getState().receive({state: "available", seasonId: "s1", tiles: 3})
            useMoveOffer.getState().choose("de")
        })
        fireEvent.click(screen.getByRole("button", {name: "Back"}))
        expect(served.keepTiles).not.toHaveBeenCalled()
        expect(served.moveTiles).not.toHaveBeenCalled()
        act(() => useMoveOffer.getState().choose("de"))
        await act(async () => fireEvent.click(screen.getByRole("button", {name: "Move"})))
        expect(served.moveTiles).toHaveBeenCalledWith("de", "s1")
        expect(served.moveTiles).toHaveBeenCalledTimes(1)
    })

    it("shows nothing once the page stops listening", () => {
        const {served, offer} = source()
        const {unmount} = render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})

        unmount()

        expect(useMoveOffer.getState().offer).toBeUndefined()
    })
})
