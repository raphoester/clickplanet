// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import type {Result} from "../../domain/match.ts"
import {ResultCard, type ResultCardProps} from "./ResultCard.tsx"

afterEach(cleanup)

const result: Result = {
    reason: "lastStanding",
    winner: 1,
    ranking: [{nation: 1, tiles: 40, flag: "ad"}, {nation: 0, tiles: 0, flag: "fr"}],
    seats: [
        {seat: 1, name: "Bo", nation: 1, bot: false, taken: 40, nationRank: 1, matchRank: 1},
        {seat: 0, name: "Ada", nation: 0, bot: false, taken: 12, nationRank: 1, matchRank: 2},
    ],
    you: 0,
}

function renderCard(over: Partial<ResultCardProps> = {}) {
    const props: ResultCardProps = {
        result, rematching: false, now: 0, onRematch: vi.fn(), onPlay: vi.fn(), onHome: vi.fn(), ...over,
    }
    render(<ResultCard {...props}/>)
    return props
}

describe("ResultCard", () => {
    it("says the winner wins", () => {
        renderCard()
        expect(screen.getByRole("heading").textContent).toBe("Andorra wins")
    })

    it("writes a long name whole", () => {
        renderCard({result: {...result, ranking: [{nation: 1, tiles: 40, flag: "li"}, {nation: 0, tiles: 0, flag: "gb"}]}})
        expect(screen.getByRole("heading").textContent).toBe("Liechtenstein wins")
    })

    it("goes home on Home, for a guest whose nation was knocked out too", () => {
        const props = renderCard()
        fireEvent.click(screen.getByRole("button", {name: "Home"}))
        expect(props.onHome).toHaveBeenCalledOnce()
        expect(props.onPlay).not.toHaveBeenCalled()
        expect(props.onRematch).not.toHaveBeenCalled()
    })

    it("keeps Home once the rematch plays and Rematch is gone", () => {
        renderCard({next: {phase: "playing", seats: []} as unknown as ResultCardProps["next"]})
        expect(screen.queryByRole("button", {name: /Rematch/})).toBeNull()
        expect(screen.getByRole("button", {name: "Home"})).toBeTruthy()
    })
})
