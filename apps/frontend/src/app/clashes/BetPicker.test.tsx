// @vitest-environment jsdom
import {afterEach, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import type {BoardGround} from "../viewer/globe.ts"
import BetPicker from "./BetPicker.tsx"

vi.mock("./smallPlanet.ts", () => ({
    SmallPlanet: class {
        show() {}
        fit() {}
        dispose() {}
    },
}))

afterEach(cleanup)

it("keeps the steps and slider in sync and submits the clamped bet", async () => {
    const ground = {board: "earth-2"} as BoardGround
    const tiles = Array.from({length: 125}, (_, i) => i + 1)
    const backend = {heldTiles: vi.fn().mockResolvedValue({board: ground.board, tiles})}
    const onBet = vi.fn()
    const onChange = vi.fn()
    render(<BetPicker backend={backend} ground={ground} mostBet={200} start={5} fixed
                      bet={{epicentre: 5, count: 60}} action="Place bet" onBet={onBet} onChange={onChange}/>)

    const slider = screen.getByRole<HTMLInputElement>("slider", {name: "Your bet"})
    const plusHundred = screen.getByRole<HTMLButtonElement>("button", {name: "+100"})
    const minusHundred = screen.getByRole<HTMLButtonElement>("button", {name: /^[-−]100$/})
    await waitFor(() => expect(slider.value).toBe("60"))
    expect(onChange).toHaveBeenNthCalledWith(1, {epicentre: 5, count: 60})

    fireEvent.click(plusHundred)
    expect(slider.value).toBe("125")
    expect(plusHundred.disabled).toBe(true)

    fireEvent.change(slider, {target: {value: "10"}})
    fireEvent.click(screen.getByRole("button", {name: "+1"}))
    expect(slider.value).toBe("11")

    fireEvent.click(minusHundred)
    expect(slider.value).toBe("0")
    expect(minusHundred.disabled).toBe(true)
    fireEvent.click(screen.getByRole("button", {name: "+10"}))
    fireEvent.click(screen.getByRole("button", {name: "Place bet"}))
    expect(onBet).toHaveBeenCalledWith({epicentre: 5, count: 10})
})
