// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {CoinsRead, Offer, Purchase, PurchaseRefusedError} from "../../backends/coins.ts"
import {ChargeKind} from "../../domain/bonus.ts"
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
    }
}

function signedIn(balance: number, level = 20) {
    useCoins.setState({balance})
    useLevel.setState({own: {level, xp: 0, levelXp: 0, nextLevelXp: 100}, unlocks: {shields: 3, bomb: 7, virus: 10}})
}

const balanceShown = () => document.querySelector(".shop-panel-balance")?.getAttribute("aria-label")
const row = (name: RegExp) => screen.getAllByRole("listitem").find((item) => name.test(item.textContent ?? ""))!
const buyIn = (name: RegExp) => within(row(name)).getByRole("button") as HTMLButtonElement

afterEach(() => {
    cleanup()
    useCoins.getState().forget()
    useCoins.setState({offers: undefined})
    useLevel.setState(useLevel.getInitialState(), true)
})

describe("ShopPanel", () => {
    it("shows the balance and one row per offer, in the server's order: the kind, how many, the price", async () => {
        signedIn(75)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)

        const bonuses = await screen.findByRole("region", {name: "Bonuses"})
        expect(within(bonuses).getAllByRole("listitem").map((item) => item.textContent)).toEqual([
            "Refill×125Buy", "Shield×2025Buy", "Bomb×150Buy", "Virus×1100Buy",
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

        expect(row(/Virus/).className).toContain("shop-panel-offer--locked")
        expect(within(row(/Virus/)).queryByRole("button")).toBeNull()
        expect(within(row(/Virus/)).getByRole("img", {name: "Unlocks at level 10"})).toBeTruthy()
        expect(buyIn(/Bomb/).disabled).toBe(false)
    })

    it("buys an offer: the balance goes down and the row says it was bought", async () => {
        signedIn(75)
        const backend = shop()
        render(<ShopPanel backend={backend} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/Bomb/)))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({offer: charges("bomb", 1, 50)}))
        expect(balanceShown()).toBe("25 coins")
        expect(buyIn(/Bomb/).textContent).toBe("Bought!")
    })

    it("says why a purchase was refused under its row", async () => {
        signedIn(75)
        render(<ShopPanel backend={shop(async () => {
            throw new PurchaseRefusedError(new Error("refused"))
        })} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/Bomb/)))

        expect(within(row(/Bomb/)).getByRole("alert").textContent).toBe("Not enough coins")
        expect(balanceShown()).toBe("25 coins")
    })

    it("shows the streak freezes in a section of their own: the ice cube, how many, the price", async () => {
        signedIn(150, 1)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)

        const freezes = await screen.findByRole("region", {name: "Streak freezes"})
        const [freeze] = within(freezes).getAllByRole("listitem")
        expect(within(freeze).getByRole("img", {name: "Streak freeze"})).toBeTruthy()
        expect(freeze.textContent).toBe("×1100Buy")
        const button = within(freeze).getByRole("button") as HTMLButtonElement
        expect(button.getAttribute("aria-label")).toBe("Buy Streak freeze ×1 for 100 coins")
        expect(button.disabled).toBe(false)
    })

    it("buys a streak freeze with the offer as shown", async () => {
        signedIn(150)
        const backend = shop(async () => 50)
        render(<ShopPanel backend={backend} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        await act(async () => fireEvent.click(buyIn(/^×1/)))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({offer: FREEZE}))
        expect(balanceShown()).toBe("50 coins")
    })

    it("shows no section with no offer", async () => {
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
