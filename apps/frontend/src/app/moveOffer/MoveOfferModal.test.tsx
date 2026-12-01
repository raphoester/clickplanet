// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import MoveOfferModal from "./MoveOfferModal.tsx"
import {useMoveOffer} from "./moveOfferStore.ts"
import {useMoveOfferFeed} from "./useMoveOfferFeed.ts"
import type {MoveOffer, MoveOfferSource} from "../../backends/backend.ts"

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
    useMoveOffer.getState().serve(undefined)
})

// A source as the planet's: it tells each offer, and none once one is answered.
function source(fields: Partial<MoveOfferSource> = {}) {
    let tell: (offer: MoveOffer | undefined) => void = () => {}
    const answered = async () => tell(undefined)
    const served: MoveOfferSource = {
        listenForMoveOffer: (callback) => {
            tell = callback
            return () => tell = () => {}
        },
        moveTiles: vi.fn(answered),
        keepTiles: vi.fn(answered),
        ...fields,
    }
    return {served, offer: (offer: MoveOffer | undefined) => act(() => tell(offer))}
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
        expect(served.moveTiles).toHaveBeenCalledWith("de")
        expect(served.keepTiles).not.toHaveBeenCalled()
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("goes back from the second ask with nothing sent", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})

        fireEvent.click(screen.getByRole("button", {name: "Keep them"}))
        fireEvent.click(screen.getByRole("button", {name: "Back"}))

        expect(screen.queryByText("Sure? You can't change this later.")).toBeNull()
        expect(screen.getByRole("button", {name: "Move"})).not.toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
    })

    it("keeps the tiles once confirmed", async () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})

        fireEvent.click(screen.getByRole("button", {name: "Keep them"}))
        await act(async () => fireEvent.click(screen.getByRole("button", {name: "Keep them"})))

        expect(served.keepTiles).toHaveBeenCalledOnce()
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

    it("cannot be closed any other way than an answer", () => {
        const {served, offer} = source()
        render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})

        expect(screen.queryByRole("button", {name: "Close"})).toBeNull()
        fireEvent.keyDown(document, {key: "Escape"})
        fireEvent.click(document.querySelector(".modal") as Element)

        expect(question()).not.toBeNull()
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

    it("shows nothing once the page stops listening", () => {
        const {served, offer} = source()
        const {unmount} = render(<Page served={served}/>)
        offer({countryId: "de", tiles: 1240})

        unmount()

        expect(useMoveOffer.getState().offer).toBeUndefined()
    })
})
