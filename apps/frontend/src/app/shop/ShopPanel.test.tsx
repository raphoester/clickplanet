// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {CoinsRead, Offer, Purchase, PurchaseRefusedError} from "../../backends/coins.ts"
import {ChargeKind} from "../../domain/bonus.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {useLevel} from "../level/levelStore.ts"
import CoinBalance from "../coins/CoinBalance.tsx"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import ShopPanel from "./ShopPanel.tsx"

const charges = (charge: ChargeKind, quantity: number, coins: number): Offer =>
    ({item: {kind: "charges", charge, quantity}, price: {coins}})
const FREEZE: Offer = {item: {kind: "streakFreezes", quantity: 1}, price: {coins: 100}}

const OFFERS: Offer[] = [
    charges("refill", 1, 25),
    charges("shields", 20, 25),
    charges("bomb", 1, 50),
    charges("virus", 1, 100),
    FREEZE,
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

const balanceShown = () => document.querySelector(".shop-panel-balance")?.getAttribute("aria-label")
const card = (name: RegExp) => screen.getAllByRole("listitem").find((item) => name.test(item.textContent ?? ""))!
const buyIn = (name: RegExp) => within(card(name)).getByRole("button") as HTMLButtonElement

afterEach(() => {
    cleanup()
    useCoins.getState().forget()
    useCoins.setState({offers: undefined})
    useLevel.setState(useLevel.getInitialState(), true)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
})

describe("ShopPanel", () => {
    it("shows the balance and a card per bonus, in the server's order: how many, the kind, the price", async () => {
        signedIn(75)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)

        const bonuses = await screen.findByRole("region", {name: "Bonuses"})
        expect(within(bonuses).getAllByRole("listitem").map((item) => item.textContent)).toEqual([
            "×1Refill25", "×20Shield25", "×1Bomb50", "×1Virus100",
        ])
        expect(screen.getByRole("dialog", {name: "Shop"})).toBeTruthy()
        expect(balanceShown()).toBe("75 coins")
        expect(buyIn(/Bomb/).getAttribute("aria-label")).toBe("Buy Bomb ×1 for 50 coins")
    })

    it("turns Buy off for an offer that costs more than the balance", async () => {
        signedIn(40)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        expect(buyIn(/Refill/).disabled).toBe(false)
        expect(buyIn(/Bomb/).disabled).toBe(true)
    })

    it("shows a kind the level has not unlocked locked, with its level and no Buy", async () => {
        signedIn(500, 7)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        expect(card(/Virus/).className).toContain("shop-card--locked")
        expect(within(card(/Virus/)).queryByRole("button")).toBeNull()
        expect(within(card(/Virus/)).getByRole("img", {name: "Unlocks at level 10"})).toBeTruthy()
        expect(buyIn(/Bomb/).disabled).toBe(false)
    })

    it("buys an offer: the balance goes down and the card says it was bought", async () => {
        signedIn(75)
        const backend = shop()
        render(<ShopPanel backend={backend} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/Bomb/)))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({offer: charges("bomb", 1, 50)}))
        expect(balanceShown()).toBe("25 coins")
        expect(buyIn(/Bomb/).textContent).toBe("Bought!")
    })

    it("says why a purchase was refused under its card", async () => {
        signedIn(75)
        render(<ShopPanel backend={shop(async () => {
            throw new PurchaseRefusedError(new Error("refused"))
        })} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/Bomb/)))

        expect(within(card(/Bomb/)).getByRole("alert").textContent).toBe("Not enough coins")
        expect(balanceShown()).toBe("25 coins")
    })

    it("shows the streak freezes on a shelf of their own, which no level locks, and buys one as shown", async () => {
        signedIn(150, 1)
        const backend = shop(async () => 50)
        render(<ShopPanel backend={backend} onClose={() => {}}/>)

        const freezes = await screen.findByRole("region", {name: "Streak freezes"})
        const [freeze] = within(freezes).getAllByRole("listitem")
        expect(freeze.textContent).toBe("×1Streak freeze100")
        const button = within(freeze).getByRole("button") as HTMLButtonElement
        expect(button.getAttribute("aria-label")).toBe("Buy Streak freeze ×1 for 100 coins")

        await act(async () => fireEvent.click(button))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({offer: FREEZE}))
        expect(balanceShown()).toBe("50 coins")
    })

    it("shows no shelf with no offer", async () => {
        signedIn(75)
        render(<ShopPanel backend={{...shop(), readOffers: async () => [charges("bomb", 1, 50)]}} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        expect(screen.queryByRole("region", {name: "Streak freezes"})).toBeNull()
    })

    it("says it is loading until the offers are read", () => {
        signedIn(75)
        const backend = {...shop(), readOffers: () => new Promise<Offer[]>(() => {})}
        render(<ShopPanel backend={backend} onClose={() => {}}/>)

        expect(screen.getByText("Loading…")).toBeTruthy()
    })

    it("opens on the bonuses, and its flag time tab counts the time held", async () => {
        signedIn(75)
        useFlagSubmissions.setState({read: true, credits: [{id: "coins:1", period: "month"}, {id: "coins:2", period: "week"}]})
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)

        const bonuses = screen.getByRole("tab", {name: "Bonuses"})
        const flagTime = screen.getByRole("tab", {name: "Flag time"})
        expect(bonuses.getAttribute("aria-selected")).toBe("true")
        expect(flagTime.querySelector(".shop-panel-tab-badge")?.textContent).toBe("2")
        await screen.findAllByRole("listitem")

        fireEvent.click(flagTime)

        expect(flagTime.getAttribute("aria-selected")).toBe("true")
        expect(await screen.findByText("1 month of flag time")).toBeTruthy()
        expect(screen.queryByText("Refill")).toBeNull()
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
})
