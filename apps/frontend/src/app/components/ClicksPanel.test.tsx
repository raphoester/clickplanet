// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import ClicksPanel from "./ClicksPanel.tsx"
import {ReactElement} from "react"
import {ClickBudget} from "../../backends/clickBudget.ts"
import {Countries} from "../../domain/countries.ts"
import {useClickBudget} from "../clicks/clickBudgetStore.ts"
import {useCountry} from "../countryStore.ts"

afterEach(() => {
    cleanup()
    useClickBudget.setState({budget: undefined})
    useCountry.setState(useCountry.getInitialState(), true)
})

function panel(budget: ClickBudget, code: string, element: ReactElement): ReactElement {
    useClickBudget.setState({budget})
    useCountry.setState({country: Countries.get(code)!})
    return element
}

const TOLL = [{share: 0.1, slowdown: 1.5}, {share: 0.2, slowdown: 2.5}, {share: 0.3, slowdown: 4}]

function reading(overrides: Partial<ClickBudget> = {}): ClickBudget {
    return {tokens: 42, capacity: 60, perSecond: 0.05, readAt: performance.now(), ...overrides}
}

const steps = () => screen.getAllByRole("row").slice(1).map((row) => within(row).getAllByRole("cell").map((c) => c.textContent))
const here = () => screen.getAllByRole("row").filter((row) => row.getAttribute("aria-current") === "true")

describe("ClicksPanel", () => {
    it("replaces the old flag's toll with the cost of a Void action", () => {
        const price = {share: 0.21, slowdown: 2.5}
        render(panel(reading({tokens: 8, capacity: 15, price}), "fr", <ClicksPanel toll={TOLL} share={0.21} voidCost={4}/>))
        expect(screen.getByText("of 15")).toBeTruthy()
        expect(screen.getByText(/4 normal clicks/)).toBeTruthy()
        expect(screen.queryByText(/France/)).toBeNull()
        expect(screen.queryByRole("table")).toBeNull()
    })

    it("shows the clicks in hand against the bank", () => {
        render(panel(reading(), "fr", <ClicksPanel toll={TOLL}/>))

        expect(screen.getByText("42")).toBeTruthy()
        expect(screen.getByText("of 60")).toBeTruthy()
    })

    it.each([
        [-1, "debt"], [0, "low"], [0.8, "low"], [3.9, "low"], [4, null],
    ] as const)("shows the balance warning at %s clicks", (tokens, warning) => {
        render(panel(reading({tokens, perSecond: 0}), "fr", <ClicksPanel toll={TOLL}/>))

        expect(screen.getByText(String(Math.floor(tokens))).getAttribute("data-warning")).toBe(warning)
    })

    it("lists every step of the toll, and marks the one the country is on", () => {
        render(panel(reading({price: {slowdown: 4, share: 0.98}}), "fr", <ClicksPanel toll={TOLL}/>))

        expect(screen.getByText("France holds 98% of the map")).toBeTruthy()
        expect(steps()).toEqual([
            ["Under 10%", "Plain rate"],
            ["10%", "1.5× slower"],
            ["20%", "2.5× slower"],
            ["30%", "4× slower"],
        ])
        expect(here().map((row) => within(row).getAllByRole("cell")[0].textContent)).toEqual(["30%"])
    })

    it("reads the share off the board when the server prices nothing", () => {
        render(panel(reading(), "bg", <ClicksPanel share={0.001} toll={TOLL}/>))

        expect(screen.getByText("Bulgaria holds 0.1% of the map")).toBeTruthy()
        expect(here().map((row) => within(row).getAllByRole("cell")[0].textContent)).toEqual(["Under 10%"])
    })

    it("draws no table against a server that sends no steps", () => {
        render(panel(reading(), "fr", <ClicksPanel share={0.5} toll={[]}/>))

        expect(screen.queryByRole("table")).toBeNull()
    })

    it("says who else spends from the bank", () => {
        render(panel(reading({sharedWith: "network"}), "fr", <ClicksPanel toll={TOLL}/>))

        expect(screen.getByText("Shared with everyone on your network")).toBeTruthy()
    })

    it("offers a guest to click faster, at the server's multiplier", () => {
        const onSignIn = vi.fn()
        render(panel(reading({linkedMultiplier: 2}), "fr", <ClicksPanel toll={TOLL} onSignIn={onSignIn}/>))

        fireEvent.click(screen.getByRole("button", {name: "Sign in: clicks 2× faster"}))
        expect(onSignIn).toHaveBeenCalledTimes(1)
    })

    it("offers nothing to a player who is not a guest", () => {
        render(panel(reading({linkedMultiplier: 2}), "fr", <ClicksPanel toll={TOLL}/>))

        expect(screen.queryByRole("button")).toBeNull()
    })
})
