// @vitest-environment jsdom
import {afterEach, beforeAll, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import type {Clash, ClashesBackend, ClashRules} from "../../backends/clashes.ts"
import {marked, NO_MARKS} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import ClashPins, {HOVER_GRACE_MS} from "./ClashPins.tsx"
import {useClashes} from "./clashesStore.ts"
import {useClashDoor} from "./clashDoor.ts"
import type {BoardGround} from "../viewer/globe.ts"

const rules: ClashRules = {
    organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 20, mostBet: 1000, mostTeamSize: 3, mostCountries: 2,
    freeOrganised: 1, freeJoined: 3, startDelayMs: 5000, games: ["plane", "loop"],
}

const open: Clash = {
    id: "l-4", version: 4, organiser: "a-4", board: "earth-2", province: 173, centre: 5, teamSize: 2, game: "plane", phase: "open",
    players: [{accountId: "a-4", country: "de", bet: {epicentre: 5, count: 10}, ready: true, short: false, stake: []}],
    openedAt: 1, kicked: [],
}

const ground = {board: "earth-2", provinceLandmass: [], landmassCodes: []} as unknown as BoardGround

const backendWith = (join: () => Promise<void>) => ({
    join, mine: () => Promise.resolve(undefined), allowance: () => Promise.resolve({organised: 0, joined: 0, dayEndsAt: 0}),
}) as unknown as ClashesBackend

beforeAll(() => import("./ClashModeCard.tsx"))

afterEach(() => {
    cleanup()
    useClashes.setState(useClashes.getInitialState(), true)
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    useClashDoor.setState({modeCard: undefined, shown: undefined, pins: []})
    document.querySelectorAll(".clash-pin-spot").forEach((spot) => spot.remove())
})

const fresh = (known = true) => {
    useClashes.setState({rules, clashes: {[open.id]: open}, allowance: {organised: 0, joined: 0, dayEndsAt: 0}})
    useGuides.setState({known, marks: NO_MARKS, unsent: []})
}

const showPins = (join: () => Promise<void>) => {
    render(<ClashPins backend={backendWith(join)} accountId="a-1" country="fr" ground={() => ground}/>)
    act(() => {
        for (const pin of useClashDoor.getState().pins) document.body.appendChild(pin.element)
    })
}

const tapJoin = () => {
    fireEvent.click(screen.getByRole("button", {name: /waiting/i}))
    fireEvent.click(screen.getByText("Join"))
}

describe("the pin card's Join", () => {
    it("states the fixed amount and automatic readiness before joining from the map", () => {
        const join = vi.fn(() => Promise.resolve())
        fresh()
        useClashes.setState({clashes: {[open.id]: {...open, buyIn: 10}}})
        useGuides.getState().mark("clash", "mode")
        showPins(join)

        fireEvent.click(screen.getByRole("button", {name: /waiting/i}))
        const button = screen.getByText("Join")
        const terms = document.getElementById(button.getAttribute("aria-describedby")!)
        expect(terms?.textContent).toMatch(/Buy-in · 10 tiles.*Everyone joins ready/)
        fireEvent.click(button)
        expect(join).toHaveBeenCalledWith(open.id, 10)
    })

    it("explains Flag Chase once even when both earlier games are known and the rules no longer offer it", async () => {
        const join = vi.fn(() => Promise.resolve())
        fresh()
        useClashes.setState({clashes: {[open.id]: {...open, game: "flag"}}})
        useGuides.getState().mark("clash", "mode")
        useGuides.getState().mark("loopClash", "mode")
        showPins(join)

        fireEvent.click(screen.getByRole("button", {name: /waiting/i}))
        expect(screen.getByText("Flag Chase")).toBeTruthy()
        fireEvent.click(screen.getByText("Join"))
        expect(join).not.toHaveBeenCalled()
        expect(await screen.findByText(/gold ring behind/)).toBeTruthy()
        expect(screen.getByText(/gold ring behind the carrier: the flag is yours/)).toBeTruthy()
        expect(screen.getByText("Ram a rival: it spins out")).toBeTruthy()
        expect(screen.getByText("Tap a bonus to use it: turbo, shield or auto-fire")).toBeTruthy()
        expect(screen.queryByText("Guns fire on their own")).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Close"}))
        expect(marked(useGuides.getState().marks, "flagClash", "mode")).toBe(true)

        tapJoin()
        expect(join).toHaveBeenCalledWith(open.id, undefined)
    })

    it("stands the mode card in front of a first Join, which joins and opens the room after Got it", async () => {
        const join = vi.fn(() => Promise.resolve())
        fresh()
        showPins(join)

        tapJoin()
        expect(join).not.toHaveBeenCalled()
        fireEvent.click(await screen.findByRole("button", {name: "Got it"}))

        expect(join).toHaveBeenCalledWith("l-4", undefined)
        await waitFor(() => expect(useClashDoor.getState().shown).toBe("l-4"))
        expect(marked(useGuides.getState().marks, "clash", "mode")).toBe(true)
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
    })

    it.each([
        ["the close button", () => fireEvent.click(screen.getByRole("button", {name: "Close"}))],
        ["Escape", () => fireEvent.keyDown(document, {key: "Escape"})],
        ["a tap outside", () => fireEvent.click(document.querySelector(".modal")!)],
    ])("closed by %s, joins nothing, and lets the next Join straight through", async (_, close) => {
        const join = vi.fn(() => Promise.resolve())
        fresh()
        showPins(join)

        tapJoin()
        await screen.findByRole("button", {name: "Got it"})
        close()

        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
        expect(join).not.toHaveBeenCalled()
        expect(useClashDoor.getState().shown).toBeUndefined()
        expect(marked(useGuides.getState().marks, "clash", "mode")).toBe(true)

        tapJoin()
        expect(join).toHaveBeenCalledWith("l-4", undefined)
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
    })

    it("joins at once for an account whose marks are not known yet", () => {
        const join = vi.fn(() => Promise.resolve())
        fresh(false)
        showPins(join)

        tapJoin()

        expect(join).toHaveBeenCalledWith("l-4", undefined)
    })

    it("says at Join that it is free and how many joins are left today", () => {
        fresh()
        useClashes.setState({allowance: {organised: 0, joined: 1, dayEndsAt: 0}})
        showPins(vi.fn(() => Promise.resolve()))

        fireEvent.click(screen.getByRole("button", {name: /waiting/i}))

        expect(screen.getByText("Free · 2 of 3 left today")).toBeTruthy()
    })

    it("offers no Join and no cost once the day's joins are used", () => {
        fresh()
        useClashes.setState({allowance: {organised: 0, joined: 3, dayEndsAt: 0}})
        showPins(vi.fn(() => Promise.resolve()))

        fireEvent.click(screen.getByRole("button", {name: /waiting/i}))

        expect(screen.queryByText("Join")).toBeNull()
        expect(screen.queryByText(/^Free/)).toBeNull()
    })
})

describe("the pin card on a mouse's hover", () => {
    it("stays open while the mouse crosses from the pin to its card, and closes once it is gone", () => {
        vi.useFakeTimers()
        try {
            fresh()
            showPins(() => Promise.resolve())
            const pin = document.querySelector(".clash-pin")!
            fireEvent.pointerEnter(pin, {pointerType: "mouse"})
            expect(document.querySelector(".clash-pin-card")).not.toBeNull()

            fireEvent.pointerLeave(pin, {pointerType: "mouse"})
            act(() => vi.advanceTimersByTime(HOVER_GRACE_MS - 1))
            expect(document.querySelector(".clash-pin-card")).not.toBeNull()
            fireEvent.pointerEnter(pin, {pointerType: "mouse"})
            act(() => vi.advanceTimersByTime(HOVER_GRACE_MS))
            expect(document.querySelector(".clash-pin-card")).not.toBeNull()

            fireEvent.pointerLeave(pin, {pointerType: "mouse"})
            act(() => vi.advanceTimersByTime(HOVER_GRACE_MS))
            expect(document.querySelector(".clash-pin-card")).toBeNull()
        } finally {
            vi.useRealTimers()
        }
    })
})
