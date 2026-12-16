// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import MatchFinish from "./MatchFinish.tsx"

const places = [
    {country: "fr", me: true, colour: "blue", amount: 0.6, score: "60%"},
    {country: "de", me: false, colour: "orange", amount: 0.4, score: "40%"},
]

describe("match finish", () => {
    afterEach(cleanup)

    it("gives the winner a crowned flag and keeps every practice exit", () => {
        const again = vi.fn(), maps = vi.fn(), back = vi.fn()
        render(<MatchFinish places={places} won armed onDone={back} replay={{again, maps}}/>)
        const panel = screen.getByRole("dialog", {name: "Victory"})
        expect(panel.querySelector(".finish-crest .country-flag")).not.toBeNull()
        expect(panel.querySelector(".moment-sparks")).not.toBeNull()
        expect(panel.querySelector(".finish-broken")).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: /again|replay/i}))
        fireEvent.click(screen.getByRole("button", {name: /^maps$/i}))
        fireEvent.click(screen.getByRole("button", {name: /back/i}))
        expect(again).toHaveBeenCalledOnce()
        expect(maps).toHaveBeenCalledOnce()
        expect(back).toHaveBeenCalledOnce()
    })

    it("accepts a rematch during the entrance without allowing an accidental exit", () => {
        const again = vi.fn(), back = vi.fn()
        render(<MatchFinish places={places} won armed={false} onDone={back} replay={{again, maps: vi.fn()}}/>)
        fireEvent.click(screen.getByRole("button", {name: /again|replay/i}))
        fireEvent.click(screen.getByRole("button", {name: /map$/i}))
        expect(again).toHaveBeenCalledOnce()
        expect(back).not.toHaveBeenCalled()
    })

    it("puts the actual placement on the broken shield and honours the game's exit guard", () => {
        const onDone = vi.fn()
        const props = {places: [...places].reverse(), won: false, onDone}
        const {rerender} = render(<MatchFinish {...props} armed={false}/>)
        const panel = screen.getByRole("dialog", {name: "Defeat"})
        expect(panel.querySelector(".finish-broken")?.textContent).toBe("#2")
        expect(panel.querySelector(".finish-crest")).toBeNull()
        fireEvent.keyDown(document, {key: "Escape"})
        expect(onDone).not.toHaveBeenCalled()
        rerender(<MatchFinish {...props} armed/>)
        fireEvent.keyDown(document, {key: "Escape"})
        expect(onDone).toHaveBeenCalledOnce()
    })

    it("never celebrates a spectator or a cancelled clash, and retains its stakes and tiebreaker", () => {
        const scores = [{...places[0], detail: "10 cuts", tie: "Tie broken by cuts"}, places[1]]
        const {rerender} = render(<MatchFinish watching won places={scores} armed onDone={vi.fn()}>Payouts</MatchFinish>)
        const panel = screen.getByRole("dialog", {name: "Match over"})
        expect(panel.querySelector(".finish-crest, .finish-broken")).toBeNull()
        expect(screen.getByText("10 cuts")).toBeTruthy()
        expect(screen.getByText("Tie broken by cuts")).toBeTruthy()
        expect(screen.getByText("Payouts")).toBeTruthy()
        rerender(<MatchFinish won places={scores} title="Cancelled" armed onDone={vi.fn()}/>)
        expect(screen.getByRole("dialog", {name: "Cancelled"}).querySelector(".finish-crest, .finish-broken")).toBeNull()
    })
})
