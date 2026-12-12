// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import fr from "../../i18n/locales/fr.json"
import {speak} from "../../i18n/page.ts"
import {ENGLISH_TRANSLATOR, Translator} from "../../i18n/translator.ts"
import {describeEnd} from "../endTime.ts"
import {useMoveOffer} from "../moveOffer/moveOfferStore.ts"
import ShopMove from "./ShopMove.tsx"

const now = Date.UTC(2026, 11, 12, 12)
const seasonId = "current"
const rule = "One free move per season to any playable flag. Buying a flag never adds a move."
const pauses = "Moves pause during battles and for the hour before daily scoring."
const limit = "Free · 1× per season"

beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(now)
})

afterEach(() => {
    cleanup()
    speak(ENGLISH_TRANSLATOR)
    vi.useRealTimers()
    useMoveOffer.getState().serve(undefined)
})

describe("a move before paying for a flag", () => {
    it("keeps an unknown allowance out of the store", () => {
        const {container} = render(<ShopMove/>)
        expect(container.textContent).toBe("")
    })

    it("hides the disclosure when the round ends", () => {
        useMoveOffer.getState().receive({state: "available", seasonId, tiles: 7, roundEndsAt: now + 1_000})
        const {container} = render(<ShopMove/>)
        expect(screen.getByText(limit)).toBeTruthy()
        act(() => vi.advanceTimersByTime(1_000))
        expect(container.textContent).toBe("")
    })

    it("keeps keyboard focus in the dialog when the focused rules expire", () => {
        useMoveOffer.getState().receive({state: "available", seasonId, tiles: 7, roundEndsAt: now + 1_000})
        render(<div role="dialog" tabIndex={-1}>
            <button type="button" tabIndex={-1}>Other tab</button>
            <button type="button">Flags</button>
            <ShopMove/>
        </div>)
        screen.getByText(limit).closest("summary")!.focus()
        act(() => vi.advanceTimersByTime(1_000))
        expect(document.activeElement).toBe(screen.getByRole("button", {name: "Flags"}))
    })

    it("shows the count and seasonal allowance, with the rules behind a single disclosure", () => {
        const closesAt = now + 5_000
        useMoveOffer.getState().receive({state: "available", seasonId, tiles: 1240, closesAt})
        const {container} = render(<ShopMove/>)
        const details = container.querySelector("details")!
        const summary = screen.getByText(limit).closest("summary")!
        expect(details.open).toBe(false)
        expect(summary.contains(screen.getByText("Bring your 1,240 tiles"))).toBe(true)
        expect(screen.getByText("1,240").closest('[aria-hidden="true"]')).toBeTruthy()
        expect(summary.textContent).not.toContain(rule)
        expect(summary.textContent).not.toContain(pauses)
        expect(details.textContent).not.toContain(describeEnd(closesAt, now))
        details.scrollIntoView = vi.fn()
        fireEvent.click(summary)
        expect(details.open).toBe(true)
        fireEvent(details, new Event("toggle"))
        expect(details.scrollIntoView).toHaveBeenCalledWith({block: "nearest"})
        expect(screen.getByText(`${rule} ${pauses}`)).toBeTruthy()
        expect(useMoveOffer.getState().offer).toBeUndefined()
        expect(screen.queryByRole("button")).toBeNull()
        fireEvent.click(summary)
        expect(details.open).toBe(false)
        act(() => vi.advanceTimersByTime(5_000))
        expect(screen.queryByText(/Bring your/)).toBeNull()
        expect(screen.queryByText(limit)).toBeNull()
        expect(screen.getByText("Tile moves paused")).toBeTruthy()
    })

    it("formats the visible count and its spoken equivalent in the player's locale", () => {
        speak(new Translator("fr", fr, "fr-FR"))
        useMoveOffer.getState().receive({state: "available", seasonId, tiles: 1680})
        render(<ShopMove/>)
        expect(screen.getByText("1 680").textContent).toBe("1\u202f680")
        expect(screen.getByText("Apporte tes 1 680 cases")).toBeTruthy()
    })

    it("never promises a move merely because the flag change timer has elapsed", () => {
        const changeableAt = now + 60_000
        const closesAt = now + 90_000
        useMoveOffer.getState().receive({state: "paused", seasonId, tiles: 1, changeableAt, closesAt})
        render(<ShopMove/>)
        expect(screen.getByText(`Next flag change at ${describeEnd(changeableAt, now)}.`)).toBeTruthy()
        expect(screen.queryByText(/Moves close/)).toBeNull()
        act(() => vi.advanceTimersByTime(60_000))
        expect(screen.queryByText(/Next flag change/)).toBeNull()
        expect(screen.getByText("Tile moves paused")).toBeTruthy()
        expect(screen.queryByText(/Bring your/)).toBeNull()
        act(() => useMoveOffer.getState().receive({state: "available", seasonId, tiles: 1, closesAt}))
        expect(screen.getByText("Bring your 1 tile")).toBeTruthy()
    })

    it.each([
        ["used", "Move used this season"],
        ["empty", "No tiles to move"],
    ] as const)("shows %s without an invitation to buy or move", (state, line) => {
        useMoveOffer.getState().receive({state, seasonId, tiles: 0})
        render(<ShopMove/>)
        expect(screen.getByText(line).closest("summary")).toBeTruthy()
        expect(screen.queryByText(limit)).toBeNull()
        expect(screen.queryByText(/Bring your/)).toBeNull()
    })
})
