// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {BonusOffer, CoinsRead, Purchase, PurchaseRefusedError} from "../../backends/coins.ts"
import {useLevel} from "../level/levelStore.ts"
import CoinBalance from "./CoinBalance.tsx"
import CoinShop from "./CoinShop.tsx"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {CoinsBackend, useCoins} from "./coinsStore.ts"

const OFFERS: BonusOffer[] = [
    {kind: "refill", quantity: 1, price: 25},
    {kind: "shields", quantity: 20, price: 25},
    {kind: "bomb", quantity: 1, price: 50},
    {kind: "virus", quantity: 1, price: 100},
]

function shop(buys: (purchase: Purchase) => Promise<number> = async () => 25): CoinsBackend & {buy: ReturnType<typeof vi.fn>} {
    return {
        readBalance: vi.fn(async (): Promise<CoinsRead> => ({balance: 25, missionRates: {}})),
        readOffers: vi.fn(async () => OFFERS),
        buy: vi.fn(buys),
        readFlagTime: vi.fn(async () => ({daysPlayed: 7, offers: []})),
        buyFlagTime: vi.fn(),
    }
}

function signedIn(balance: number, level = 20) {
    useCoins.setState({balance})
    useLevel.setState({own: {level, xp: 0, levelXp: 0, nextLevelXp: 100}, unlocks: {shields: 3, bomb: 7, virus: 10}})
}

const balanceShown = () => document.querySelector(".coin-shop-balance")?.getAttribute("aria-label")
const row = (name: RegExp) => screen.getAllByRole("listitem").find((item) => name.test(item.textContent ?? ""))!
const buyIn = (name: RegExp) => within(row(name)).getByRole("button") as HTMLButtonElement

afterEach(() => {
    cleanup()
    useCoins.getState().forget()
    useCoins.setState({offers: undefined})
    useLevel.setState(useLevel.getInitialState(), true)
})

describe("CoinShop", () => {
    it("shows the balance and a card per offer, in the server's order: how many, the kind, the price", async () => {
        signedIn(75)
        render(<CoinShop backend={shop()} onClose={() => {}}/>)

        const rows = await screen.findAllByRole("listitem")
        expect(rows.map((item) => item.textContent)).toEqual([
            "×1Refill25", "×20Shield25", "×1Bomb50", "×1Virus100",
        ])
        expect(screen.getByRole("dialog", {name: "Shop"})).toBeTruthy()
        expect(balanceShown()).toBe("75 coins")
        expect(buyIn(/Bomb/).getAttribute("aria-label")).toBe("Buy Bomb ×1 for 50 coins")
    })

    it("turns Buy off for an offer that costs more than the balance", async () => {
        signedIn(40)
        render(<CoinShop backend={shop()} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        expect(buyIn(/Refill/).disabled).toBe(false)
        expect(buyIn(/Bomb/).disabled).toBe(true)
    })

    it("shows a kind the level has not unlocked locked, with its level and no Buy", async () => {
        signedIn(500, 7)
        render(<CoinShop backend={shop()} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        expect(row(/Virus/).className).toContain("coin-card--locked")
        expect(within(row(/Virus/)).queryByRole("button")).toBeNull()
        expect(within(row(/Virus/)).getByRole("img", {name: "Unlocks at level 10"})).toBeTruthy()
        expect(buyIn(/Bomb/).disabled).toBe(false)
    })

    it("buys an offer: the balance goes down and the row says it was bought", async () => {
        signedIn(75)
        const backend = shop()
        render(<CoinShop backend={backend} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/Bomb/)))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({kind: "bomb", quantity: 1, price: 50}))
        expect(balanceShown()).toBe("25 coins")
        expect(buyIn(/Bomb/).textContent).toBe("Bought!")
    })

    it("says why a purchase was refused under its row", async () => {
        signedIn(75)
        render(<CoinShop backend={shop(async () => {
            throw new PurchaseRefusedError(new Error("refused"))
        })} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/Bomb/)))

        expect(within(row(/Bomb/)).getByRole("alert").textContent).toBe("Not enough coins")
        expect(balanceShown()).toBe("25 coins")
    })

    it("says it is loading until the offers are read", () => {
        signedIn(75)
        const backend = {...shop(), readOffers: () => new Promise<BonusOffer[]>(() => {})}
        render(<CoinShop backend={backend} onClose={() => {}}/>)

        expect(screen.getByText("Loading…")).toBeTruthy()
    })
})

describe("CoinBalance", () => {
    it("opens the shop from the dock's chip", async () => {
        signedIn(75)
        render(<CoinBalance backend={shop()}/>)

        fireEvent.click(screen.getByRole("button", {name: "75 coins"}))

        expect(await screen.findByRole("dialog", {name: "Shop"})).toBeTruthy()
    })

    it("shows nothing for a guest", () => {
        render(<CoinBalance backend={shop()}/>)

        expect(screen.queryByRole("button")).toBeNull()
    })

    it("opens on the bonuses, and its flag time tab counts the time held", async () => {
        signedIn(75)
        useFlagSubmissions.setState({read: true, credits: [{id: "coins:1", period: "month"}, {id: "coins:2", period: "week"}]})
        render(<CoinShop backend={shop()} onClose={() => {}}/>)

        const bonuses = screen.getByRole("tab", {name: "Bonuses"})
        const flagTime = screen.getByRole("tab", {name: "Flag time"})
        expect(bonuses.getAttribute("aria-selected")).toBe("true")
        expect(flagTime.querySelector(".coin-shop-tab-badge")?.textContent).toBe("2")
        await screen.findAllByRole("listitem")

        fireEvent.click(flagTime)

        expect(flagTime.getAttribute("aria-selected")).toBe("true")
        expect(await screen.findByText("1 month of flag time")).toBeTruthy()
        expect(screen.queryByText("Refill")).toBeNull()
        useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    })
})
