// @vitest-environment jsdom
import type {ComponentProps} from "react"
import {act, cleanup, render, screen, within} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import FlagLayer from "./FlagLayer.tsx"
import type FlagScreen from "./FlagScreen.tsx"

vi.mock("../../../i18n/load.ts", () => ({provinceNamesOf: async () => ({english: {}, own: {}})}))
vi.mock("./FlagScreen.tsx", () => ({
    default: ({solo, onAgain, onDone}: ComponentProps<typeof FlagScreen>) => <>
        <span>{solo?.name} {solo?.setup.level}</span>
        <span>{solo?.setup.teamOf.length} players at {solo?.setup.playersPerFlag} per flag</span>
        <button type="button" onClick={onAgain}>Replay</button>
        <button type="button" onClick={onDone}>Maps</button>
    </>,
}))

afterEach(cleanup)

it("previews the flag count as the players and ratio change and passes the ratio to the round", async () => {
    render(<FlagLayer country="fr" sleep={vi.fn()}/>)
    await act(async () => screen.getByRole("button", {name: "Flag Chase"}).click())
    const option = (group: string, value: string) => within(screen.getByRole("group", {name: group})).getByRole("button", {name: value})
    expect(option("Players per flag", "8").getAttribute("aria-pressed")).toBe("true")
    expect(screen.getByRole("status").textContent).toBe("1")
    act(() => option("Countries", "4").click())
    act(() => option("Players per country", "4").click())
    expect(screen.getByRole("status").textContent).toBe("2")
    act(() => option("Players per flag", "4").click())
    expect(screen.getByRole("status").textContent).toBe("4")
    act(() => screen.getByRole("button", {name: "Play"}).click())
    expect(screen.getByText("16 players at 4 per flag")).toBeTruthy()
})

it("starts practice on Normal and keeps the selected difficulty across replays and map changes", async () => {
    render(<FlagLayer country="fr" sleep={vi.fn()}/>)
    const click = (name: string) => act(() => screen.getByRole("button", {name}).click())
    await act(async () => screen.getByRole("button", {name: "Flag Chase"}).click())
    expect(screen.getByRole("radio", {checked: true}).textContent).toBe("Normal")

    act(() => screen.getByRole("radio", {name: "Easy"}).click())
    click("Ohio")
    click("Play")
    const first = screen.getByText("Ohio easy")
    click("Replay")
    expect(screen.getByText("Ohio easy")).not.toBe(first)

    click("Maps")
    expect(screen.getByRole("radio", {checked: true}).textContent).toBe("Easy")
    click("Iowa")
    click("Play")
    expect(screen.getByText("Iowa easy")).toBeTruthy()
})
