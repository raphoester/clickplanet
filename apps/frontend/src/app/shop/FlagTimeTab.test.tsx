// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {PurchaseRefusedError} from "../../backends/coins.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import {PlanPrice} from "../../domain/shop.ts"
import FlagTimeTab from "./FlagTimeTab.tsx"
import {useShop} from "./shopStore.ts"

const PLANS: PlanPrice[] = [
    {plan: "week", amount: 400, currency: "eur", renews: false},
    {plan: "month", amount: 1000, currency: "eur", renews: true},
]
const APPROVED = {id: "s-1", name: "Bavaria", flag: "", state: "approved", submittedAt: 1, decidedAt: 2, paid: false} as const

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
    useShop.setState({plans: [], sale: undefined, chosen: undefined})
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

    it("keeps a pending spend locked across tab remounts until its answer arrives", async () => {
        let answer: (balance: number) => void = () => {}
        const backend = shop(() => new Promise((resolve) => answer = resolve))
        useCoins.setState({balance: 1000, daysPlayed: 7})
        const first = render(<FlagTimeTab backend={backend} onUse={vi.fn()}/>)
        const week = {name: "Buy 1 week of flag time for 384 coins"}
        fireEvent.click(await screen.findByRole("button", week))
        first.unmount()

        render(<FlagTimeTab backend={backend} onUse={vi.fn()}/>)
        const again = await screen.findByRole("button", week)
        expect(again).toHaveProperty("disabled", true)
        fireEvent.click(again)
        expect(backend.buyFlagTime).toHaveBeenCalledTimes(1)

        await act(async () => answer(616))
        expect(again).toHaveProperty("disabled", false)
        expect(useCoins.getState()).toMatchObject({balance: 616, buying: undefined})
    })

    it("does not settle a delayed spend against a different player", async () => {
        let answer: (balance: number) => void = () => {}
        const backend = shop(() => new Promise((resolve) => answer = resolve))
        useCoins.setState({balance: 1000, daysPlayed: 7})
        const first = render(<FlagTimeTab backend={backend} onUse={vi.fn()}/>)
        fireEvent.click(await screen.findByRole("button", {name: "Buy 1 week of flag time for 384 coins"}))
        first.unmount()
        useCoins.getState().forget()
        useCoins.setState({balance: 55})
        await act(async () => answer(616))
        expect(useCoins.getState()).toMatchObject({balance: 55, buying: undefined})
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

    it("sells each length in euros too, gate or no gate, as the shop prices it", async () => {
        useCoins.setState({balance: 0, daysPlayed: 2})
        useShop.setState({plans: PLANS})
        render(<FlagTimeTab backend={shop()} onUse={vi.fn()}/>)

        const euros = await screen.findByRole("button", {name: "Buy 1 month of flag time for €10"})
        expect(euros).toHaveProperty("disabled", false)
        expect(screen.getByRole("button", {name: "Buy 1 month of flag time for 960 coins"})).toHaveProperty("disabled", true)
    })

    it("sells in euros alone a length the coins do not sell", async () => {
        useCoins.setState({balance: 1000, daysPlayed: 7})
        useShop.setState({plans: [...PLANS, {plan: "year", amount: 6000, currency: "eur", renews: true}]})
        render(<FlagTimeTab backend={shop()} onUse={vi.fn()}/>)

        const year = (await screen.findByRole("button", {name: "Buy 1 year of flag time for €60"})).closest("li")
        expect(year?.querySelector("button[aria-label$='coins']")).toBeNull()
        expect(year?.className).not.toContain("shop-ticket--best")
    })

    it("takes a payment in euros to the account's only flag to pay for, the length picked", async () => {
        useCoins.setState({balance: 0, daysPlayed: 7})
        useShop.setState({plans: PLANS})
        useFlagSubmissions.setState({read: true, submissions: [APPROVED]})
        const onUse = vi.fn()
        render(<FlagTimeTab backend={shop()} onUse={onUse}/>)

        fireEvent.click(await screen.findByRole("button", {name: "Buy 1 week of flag time for €4"}))

        expect(onUse).toHaveBeenCalled()
        expect(useShop.getState().chosen).toBe("week")
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "pay", submission: APPROVED}})
    })

    it("opens the account's flags to pick one when it has several, or none", async () => {
        useCoins.setState({balance: 0, daysPlayed: 7})
        useShop.setState({plans: PLANS})
        useFlagSubmissions.setState({read: true, submissions: [APPROVED], held: [{code: "r-k3p9x2ma0b"}]})
        render(<FlagTimeTab backend={shop()} onUse={vi.fn()}/>)

        fireEvent.click(await screen.findByRole("button", {name: "Buy 1 month of flag time for €10"}))

        expect(useShop.getState().chosen).toBe("month")
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "hub"}})
    })
})
