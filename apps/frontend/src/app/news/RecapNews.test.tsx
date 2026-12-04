// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import RecapNews from "./RecapNews.tsx"
import {LossRecap} from "../../backends/lossRecaps.ts"

const RECAP: LossRecap = {
    tiles: 1204,
    takers: [{flag: "de", tiles: 820, tile: 41}, {flag: "it", tiles: 300, tile: 77}, {flag: "es", tiles: 84, tile: 9}],
    board: "earth-1",
}

function recap() {
    const strikeBack = vi.fn()
    const onDone = vi.fn()
    render(<RecapNews recap={RECAP} flag="fr" strikeBack={strikeBack} onDone={onDone}/>)
    return {strikeBack, onDone}
}

describe("RecapNews", () => {
    afterEach(cleanup)

    it("says what the flag lost and who took it, the most first", () => {
        recap()

        expect(screen.getByRole("status").textContent).toContain("France lost 1,204 tiles")
        expect(screen.getAllByRole("listitem").map((row) => row.textContent))
            .toEqual(["Germanytook 820 tiles", "Italytook 300 tiles", "Spaintook 84 tiles"])
    })

    it("strikes back at the most taken, then closes", () => {
        const {strikeBack, onDone} = recap()

        fireEvent.click(screen.getByRole("button", {name: "Strike back"}))

        expect(strikeBack).toHaveBeenCalledWith(41)
        expect(onDone).toHaveBeenCalledTimes(1)
    })

    it("strikes back at a taker of the list", () => {
        const {strikeBack, onDone} = recap()

        fireEvent.click(screen.getByRole("button", {name: /Italy/}))

        expect(strikeBack).toHaveBeenCalledWith(77)
        expect(onDone).toHaveBeenCalledTimes(1)
    })

    it("closes with no flight", () => {
        const {strikeBack, onDone} = recap()

        fireEvent.click(screen.getByRole("button", {name: "Close"}))

        expect(strikeBack).not.toHaveBeenCalled()
        expect(onDone).toHaveBeenCalledTimes(1)
    })
})
