// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {PurchaseRefusedError} from "../../backends/coins.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import FlagTimeTab from "./FlagTimeTab.tsx"

const SALE = {daysPlayed: 7, offers: [{period: "week", price: 384}, {period: "month", price: 960}]} as const

function shop(buys: () => Promise<number> = async () => 40): CoinsBackend {
    return {
        readBalance: vi.fn(async () => ({balance: 1000, missionRates: {}, daysPlayed: 8})),
        readOffers: vi.fn(async () => []),
        buy: vi.fn(),
        readFlagTime: vi.fn(async () => ({daysPlayed: SALE.daysPlayed, offers: [...SALE.offers]})),
        buyFlagTime: vi.fn(buys),
    }
}

afterEach(() => {
    cleanup()
    useCoins.setState(useCoins.getInitialState(), true)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    vi.useRealTimers()
})

describe("the flag time tab", () => {
    it("is locked under the days of play it needs, with how many are played", async () => {
        useCoins.setState({balance: 1000, daysPlayed: 6})
        render(<FlagTimeTab backend={shop()} onUse={vi.fn()}/>)

        expect(await screen.findByText("Unlocks after 7 days of play")).toBeTruthy()
        expect(screen.getByText("6 / 7")).toBeTruthy()
        expect(screen.getAllByRole("button").every((button) => (button as HTMLButtonElement).disabled)).toBe(true)
    })

    it("marks the length cheapest by the day the best value", async () => {
        useCoins.setState({balance: 1000, daysPlayed: 7})
        render(<FlagTimeTab backend={shop()} onUse={vi.fn()}/>)

        const best = (await screen.findByText("Best value")).closest("li")
        expect(best?.textContent).toContain("1 month")
    })

    it("buys a length with the price shown, and the balance the server answers", async () => {
        useCoins.setState({balance: 1000, daysPlayed: 7})
        const backend = shop()
        render(<FlagTimeTab backend={backend} onUse={vi.fn()}/>)

        fireEvent.click(await screen.findByRole("button", {name: "Buy 1 month of flag time for 960 coins"}))

        await screen.findByRole("button", {name: "Buy 1 month of flag time for 960 coins", description: undefined})
        expect(backend.buyFlagTime).toHaveBeenCalledWith(expect.objectContaining({period: "month", price: 960}))
        await act(async () => {})
        expect(useCoins.getState().balance).toBe(40)
        expect(screen.getByRole("button", {name: "Buy 1 week of flag time for 384 coins"})).toHaveProperty("disabled", true)
    })

    it("says why a purchase was refused", async () => {
        useCoins.setState({balance: 1000, daysPlayed: 7})
        render(<FlagTimeTab backend={shop(async () => {
            throw new PurchaseRefusedError(new Error("refused"))
        })} onUse={vi.fn()}/>)

        fireEvent.click(await screen.findByRole("button", {name: "Buy 1 week of flag time for 384 coins"}))

        expect((await screen.findByRole("alert")).textContent).toBe("Not unlocked yet")
    })

    it("shows the time held, which opens Your flags to use it", async () => {
        useCoins.setState({balance: 0, daysPlayed: 7})
        useFlagSubmissions.setState({read: true, credits: [{id: "coins:1", period: "month"}]})
        const onUse = vi.fn()
        render(<FlagTimeTab backend={shop()} onUse={onUse}/>)

        expect(await screen.findByText("1 month of flag time")).not.toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Use on a flag"}))

        expect(onUse).toHaveBeenCalled()
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "hub"}})
    })
})
