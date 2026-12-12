// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import MoveOfferModal from "./MoveOfferModal.tsx"
import {useMoveOffer} from "./moveOfferStore.ts"
import {useMoveOfferFeed} from "./useMoveOfferFeed.ts"
import type {MoveOffer, MoveOfferSource, MoveStatus} from "../../backends/backend.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {useStanding} from "../knockout/standingStore.ts"

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.restoreAllMocks()
    useMoveOffer.getState().serve(undefined)
    useFlags.getState().serve(undefined)
    useStanding.getState().follow(undefined)
})

const available: MoveStatus = {state: "available", seasonId: "s1", tiles: 1240, allHeldFor: "fr"}
const germany = {countryId: "de", tiles: 1240}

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
    return {
        served,
        offer: (offer: MoveOffer | undefined) => act(() => tell(offer && {...available, tiles: offer.tiles, offer})),
        status: (status: MoveStatus) => act(() => tell(status)),
    }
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

    it("hides availability at the cutoff while a new decision is pending", () => {
        vi.useFakeTimers()
        const {served, status} = source()
        render(<Page served={served}/>)
        const decision = {...available, closesAt: Date.now() + 5000, offer: germany}
        status(decision)
        act(() => { vi.advanceTimersByTime(4999) })
        expect(served.getMoveStatus).not.toHaveBeenCalled()
        expect(question()).not.toBeNull()
        act(() => { vi.advanceTimersByTime(1) })
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(question()).toBeNull()
        expect(useMoveOffer.getState().status).toBeUndefined()
        status(decision)
        act(() => { vi.advanceTimersByTime(5000) })
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
    })

    it("checks a late reply once, then waits for the next server clock", () => {
        vi.useFakeTimers()
        const decision = {...available, closesAt: Date.now() - 1, roundEndsAt: Date.now() + 5000, offer: germany}
        const {served, status} = source({getMoveStatus: vi.fn(async () => {
            useMoveOffer.getState().receive({...decision})
            return decision
        })})
        render(<Page served={served}/>)
        status(decision)
        act(() => { vi.advanceTimersByTime(4999) })
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(useMoveOffer.getState().status).toBeUndefined()
        act(() => { vi.advanceTimersByTime(5001) })
        expect(served.getMoveStatus).toHaveBeenCalledTimes(2)
        expect(screen.queryByRole("dialog")).toBeNull()
        status({...available, offer: germany, closesAt: Date.now() + 1000})
        expect(question()).not.toBeNull()
    })

    it("checks the deadline again when a suspended tab confirms before its timer runs", () => {
        vi.useFakeTimers()
        const {served, status} = source()
        render(<Page served={served}/>)
        const roundEndsAt = Date.now() + 5000
        status({...available, roundEndsAt})
        act(() => useMoveOffer.getState().choose("de"))
        vi.setSystemTime(roundEndsAt)
        fireEvent.click(screen.getByRole("button", {name: "Move"}))
        act(() => useMoveOffer.getState().choose("de"))
        expect(served.moveTiles).not.toHaveBeenCalled()
        expect(useMoveOffer.getState().status).toBeUndefined()
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("never promises a move for a collapsed holding or a missing season", () => {
        const {served, status} = source()
        render(<Page served={served}/>)
        status(available)
        act(() => useMoveOffer.getState().choose("de"))
        status({...available, tiles: 0, offer: germany})
        expect(screen.queryByRole("dialog")).toBeNull()
        status({...available, seasonId: "", offer: germany})
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
    })

    it("replaces a count with other flags when holdings split, then closes if none would change", () => {
        const {served, status} = source()
        render(<Page served={served}/>)
        status({...available, offer: germany})
        fireEvent.click(screen.getByRole("button", {name: "Move"}))
        status({...available, offer: germany, allHeldFor: undefined})
        expect(screen.getByText("Move the tiles you hold for other flags to Germany?")).not.toBeNull()
        expect(screen.getByRole("dialog").textContent).not.toContain("1,240")
        status({...available, offer: germany, allHeldFor: "de"})
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
        expect(served.moveTiles).not.toHaveBeenCalled()
    })

    it("clears a manual confirmation if the destination closes even when eligibility stays available", () => {
        const {served, status} = source()
        render(<Page served={served}/>)
        status(available)
        act(() => useMoveOffer.getState().choose("de"))
        expect(question()).not.toBeNull()
        const catalog = useFlags.getState().catalog
        act(() => useFlags.setState({catalog: catalog.withFlags([{code: "de", name: "Germany", closed: true}])}))
        expect(screen.queryByRole("dialog")).toBeNull()
        status(available)
        act(() => useMoveOffer.getState().choose("de"))
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(screen.queryByRole("dialog")).toBeNull()
        act(() => useFlags.setState({catalog}))
        status(available)
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
        expect(served.moveTiles).not.toHaveBeenCalled()
    })

    it("drops knocked-out destinations and ignores an acquired flag while it is out", () => {
        const {served, status} = source()
        render(<Page served={served}/>)
        status(available)
        act(() => useMoveOffer.getState().choose("de"))
        const capitals = new Set(["fr", "de"])
        act(() => useStanding.getState().follow({capitals, out: new Set(["de"])}))
        expect(screen.queryByRole("dialog")).toBeNull()
        status({...available, offer: germany})
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(served.keepTiles).not.toHaveBeenCalled()
    })

    it("waits for a new flag in the catalog and asks once when it becomes playable", () => {
        const {served, status} = source()
        render(<Page served={served}/>)
        const code = "r-0a1b2c3d4e"
        const decision = {...available, offer: {countryId: code, tiles: 1240}}
        status(decision)
        expect(screen.queryByRole("dialog")).toBeNull()
        const catalog = useFlags.getState().catalog
        act(() => useFlags.setState({catalog: catalog.withFlags([{code, name: "Savoy", closed: false}])}))
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        status(decision)
        expect(screen.getByRole("heading", {name: "Savoy"})).not.toBeNull()
        act(() => useFlags.setState({catalog}))
        status(decision)
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(served.getMoveStatus).toHaveBeenCalledTimes(2)
    })

    it("waits for a fresh decision after a pause and starts a resumed prompt on its first question", () => {
        vi.useFakeTimers()
        const {served, status} = source()
        render(<Page served={served}/>)
        status({...available, offer: germany})
        fireEvent.click(screen.getByRole("button", {name: "Move"}))
        status({...available, state: "paused", offer: germany, changeableAt: Date.now() + 5000})
        expect(screen.queryByRole("dialog")).toBeNull()
        act(() => { vi.advanceTimersByTime(5000) })
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(screen.queryByRole("dialog")).toBeNull()
        status({...available, offer: germany})
        expect(question()).not.toBeNull()
        expect(screen.queryByText("Sure? You can't change this later.")).toBeNull()
        expect(served.keepTiles).not.toHaveBeenCalled()
    })

    it("checks a late wait once without inferring the move is now available", () => {
        vi.useFakeTimers()
        const {served, status} = source()
        render(<Page served={served}/>)
        const paused = {...available, state: "paused" as const, offer: germany, changeableAt: Date.now() - 10}
        status(paused)
        act(() => { vi.advanceTimersByTime(100) })
        status(paused)
        act(() => { vi.advanceTimersByTime(100) })
        expect(served.getMoveStatus).toHaveBeenCalledOnce()
        expect(useMoveOffer.getState().status?.state).toBe("paused")
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("ignores a late notification from a feed the page replaced", () => {
        let late!: (status: MoveStatus | undefined) => void
        const first = source({listenForMoveStatus: callback => {
            late = callback
            return () => {}
        }})
        const next = source()
        const {rerender} = render(<Page served={first.served}/>)
        rerender(<Page served={next.served}/>)
        next.status({...available, state: "used"})
        act(() => late({...available, offer: germany}))
        expect(useMoveOffer.getState().status?.state).toBe("used")
        expect(screen.queryByRole("dialog")).toBeNull()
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
