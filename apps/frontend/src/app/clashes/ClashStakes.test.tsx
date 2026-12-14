// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import type {Clash, ClashPlayer} from "../../backends/clashes.ts"
import ClashStakes from "./ClashStakes.tsx"
import {closedHead, useClashes} from "./clashesStore.ts"

const player = (accountId: string, country: string): ClashPlayer =>
    ({accountId, country, bet: {epicentre: 5, count: 10}, ready: true, short: false, stake: []})

const clash: Clash = {
    id: "l-1", version: 9, organiser: "a-1", board: "earth-2", province: 173, centre: 5, teamSize: 1, phase: "cancelled",
    players: [player("a-1", "fr"), player("a-2", "de")], openedAt: 1,
}

afterEach(() => {
    cleanup()
    useClashes.setState(useClashes.getInitialState(), true)
})

describe("the match's end card", () => {
    it("tells a clash called off after its match as called off, the bet kept, and no takings", () => {
        useClashes.setState({clashes: {[clash.id]: clash}, mine: clash.id, me: "a-1", closed: {[clash.id]: "organiserLeft"}})

        render(<ClashStakes/>)

        expect(screen.getByText("The organiser left. The clash is off. You keep your bet.")).toBeTruthy()
        expect(document.querySelector(".clash-takings-group")).toBeNull()
        expect(closedHead("organiserLeft")).toBe("clashes.calledOff")
    })
})
