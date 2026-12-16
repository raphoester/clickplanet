// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import type {Clash, ClashPlayer} from "../../backends/clashes.ts"
import ClashStakes from "./ClashStakes.tsx"
import {closedHead, endedAs, useClashes} from "./clashesStore.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"

const player = (accountId: string, country: string): ClashPlayer =>
    ({accountId, country, bet: {epicentre: 5, count: 10}, ready: true, short: false, stake: []})

const clash: Clash = {
    id: "l-1", version: 9, organiser: "a-1", board: "earth-2", province: 173, centre: 5, teamSize: 1, game: "plane", phase: "cancelled",
    players: [player("a-1", "fr"), player("a-2", "de")], openedAt: 1, kicked: [],
}

afterEach(() => {
    cleanup()
    useClashes.setState(useClashes.getInitialState(), true)
    useMinigames.setState({cut: false})
})

describe("the match's end card", () => {
    it("tells a clash called off after its match as called off, the bet kept, and no takings", () => {
        useClashes.setState({clashes: {[clash.id]: clash}, mine: clash.id, me: "a-1", closed: {[clash.id]: "organiserLeft"}})

        render(<ClashStakes/>)

        expect(screen.getByText("The organiser left. The clash is off. You keep your bet.")).toBeTruthy()
        expect(document.querySelector(".clash-takings-group")).toBeNull()
        expect(closedHead("organiserLeft")).toBe("clashes.calledOff")
    })

    it("tells a match cut before its clash's cancel as called off, the bet kept, and never as tiles moving", () => {
        useClashes.setState({clashes: {[clash.id]: {...clash, phase: "playing"}}, mine: clash.id, me: "a-1"})
        useMinigames.setState({cut: true})

        render(<ClashStakes/>)

        expect(screen.getByText("The clash is off. You keep your bet.")).toBeTruthy()
        expect(screen.queryByText("Moving the tiles…")).toBeNull()
        expect(closedHead(endedAs(useClashes.getState(), true) ?? "kicked")).toBe("clashes.calledOff")
    })

    it("never tells a player back after the match that its clash was called off", () => {
        useClashes.setState({clashes: {[clash.id]: {...clash, phase: "finished"}}, mine: clash.id, me: "a-1"})
        useMinigames.setState({cut: true})

        render(<ClashStakes/>)

        expect(endedAs(useClashes.getState(), true)).toBeUndefined()
        expect(screen.queryByText("The clash is off. You keep your bet.")).toBeNull()
    })

    it("tells a test clash's end with a Test chip and its ranking, never tiles moving or a tile count", () => {
        const test: Clash = {...clash, phase: "finished", test: true}
        useClashes.setState({clashes: {[test.id]: test}, mine: test.id, me: "a-1"})

        const {rerender} = render(<ClashStakes/>)
        expect(screen.getByText("Test")).toBeTruthy()
        expect(screen.queryByText("Moving the tiles…")).toBeNull()

        useClashes.setState({results: {[test.id]: {ranking: ["fr", "de"], outcomes: [{accountId: "a-1", won: 5, lost: 0}, {accountId: "a-2", won: 0, lost: 5}], gifts: []}}})
        rerender(<ClashStakes/>)

        expect(document.querySelector(".clash-takings-winner")?.textContent).toContain("France")
        expect(document.querySelectorAll(".chip-gain, .chip-loss")).toHaveLength(0)
    })
})
