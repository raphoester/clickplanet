// @vitest-environment jsdom
import {readFileSync} from "node:fs"
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {CoinsRead, Offer, Purchase, PurchaseRefusedError} from "../../backends/coins.ts"
import {FAKE_OFFERS} from "../../backends/fakeCoinsBackend.ts"
import {ChargeKind, NO_CHARGES} from "../../domain/bonus.ts"
import {useBonus} from "../bonus/bonusStore.ts"
import {BASIC_BONUSES, RULES} from "../../testdata/bonusRules.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {useLevel} from "../level/levelStore.ts"
import {useMoveOffer} from "../moveOffer/moveOfferStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import CoinBalance from "../coins/CoinBalance.tsx"
import {COINS_READ_AGAIN_MS, CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import ShopPanel from "./ShopPanel.tsx"
import ShopPlace from "./ShopPlace.tsx"
import {openShopDoor, useShopPanel} from "./shopPanelStore.ts"
import {useShop} from "./shopStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"

const charges = (charge: ChargeKind, quantity: number, coins: number): Offer =>
    ({item: {kind: "charges", charge, quantity}, price: {coins}})
const FREEZE: Offer = {item: {kind: "streakFreezes", quantity: 1}, price: {coins: 100}}
const MORE_SHIELDS: Offer = {item: {kind: "capacity", charge: "shields", level: 1}, price: {coins: 150}}
const MORE_SPREAD: Offer = {item: {kind: "capacity", charge: "spreadClicks", level: 1}, price: {coins: 300}}
const SECOND_SPREAD: Offer = {item: {kind: "capacity", charge: "spreadClicks", level: 2}, price: {coins: 600}}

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
const panelStyles = readFileSync("src/app/shop/ShopPanel.css", "utf8")
const card = (name: RegExp) => screen.getAllByRole("listitem").find((item) => name.test(item.textContent ?? ""))!
const buyIn = (name: RegExp) => within(card(name)).getByRole("button") as HTMLButtonElement

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    sessionStorage.clear()
    useShopPanel.setState(useShopPanel.getInitialState(), true)
    useShop.setState(useShop.getInitialState(), true)
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useCoins.getState().forget()
    useCoins.setState({offers: undefined})
    useLevel.setState(useLevel.getInitialState(), true)
    useBonus.setState(useBonus.getInitialState(), true)
    useWallet.setState(useWallet.getInitialState(), true)
    useMoveOffer.getState().serve(undefined)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
})

describe("ShopPanel", () => {
    it("draws both balances as pills and opens the wallet from the plus sign", async () => {
        signedIn(25)
        const open = vi.fn()
        useWallet.setState({mode: "shekels", linked: true, balance: 0, open})
        render(<>
            <style>{panelStyles}</style>
            <ShopPanel backend={shop()} onClose={() => {}}/>
        </>)
        await screen.findAllByRole("listitem")

        const coins = document.querySelector(".shop-panel-balance")!
        const wallet = screen.getByRole("button", {name: /Get Shekels.*0 Shekels/})
        const plus = wallet.querySelector<HTMLElement>(".shop-wallet-plus")!
        expect(coins.classList).toContain("pill")
        expect(wallet.classList).toContain("pill")
        expect(wallet.querySelector(".shekel-icon")).toBeTruthy()
        const round = getComputedStyle(plus)
        expect(parseFloat(round.width)).toBeGreaterThan(0)
        expect(round.width).toBe(round.height)
        expect(round.borderRadius).toBe("50%")

        fireEvent.click(plus)
        expect(open).toHaveBeenCalledOnce()

        act(() => useWallet.setState({busy: true}))
        expect((wallet as HTMLButtonElement).disabled).toBe(false)
        await userEvent.click(plus)
        expect(open).toHaveBeenCalledTimes(2)
    })

    it("keeps the dialog and tabs in place while each category starts at the top", async () => {
        signedIn(75)
        render(<>
            <style>{panelStyles}</style>
            <ShopPanel backend={shop()} onClose={() => {}} collection={{label: "Collection", content: "My items"}}/>
        </>)
        await screen.findAllByRole("listitem")
        const dialog = screen.getByRole("dialog")
        const tabs = screen.getByRole("tablist")
        const scroller = () => dialog.querySelector<HTMLElement>(".shop-panel-scroll")!
        const height = getComputedStyle(dialog).height
        expect(parseFloat(height)).toBeGreaterThan(0)

        for (const name of ["Collection", "Your flag", "Bonuses"]) {
            scroller().scrollTop = 100
            fireEvent.click(within(tabs).getByRole("tab", {name}))
            expect(screen.getByRole("dialog")).toBe(dialog)
            expect(screen.getByRole("tablist")).toBe(tabs)
            expect(getComputedStyle(dialog).height).toBe(height)
            expect(scroller().contains(tabs)).toBe(false)
            expect(scroller().scrollTop).toBe(0)
        }
    })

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

    it("removes offers for disabled charges when the rules change with the shop open", async () => {
        signedIn(100)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)
        const bonuses = await screen.findByRole("region", {name: "Bonuses"})
        act(() => useBonus.getState().setRules(BASIC_BONUSES))
        expect(within(bonuses).getAllByRole("listitem").map((item) => item.textContent)).toEqual(["×1Bomb50"])
    })

    it("turns Buy off for an offer that costs more than the balance", async () => {
        signedIn(40)
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)
        await screen.findAllByRole("listitem")

        expect(buyIn(/Refill/).disabled).toBe(false)
        expect(buyIn(/Bomb/).disabled).toBe(true)
    })

    it("separates permanent storage from packs, using the active limits, level and balance", () => {
        signedIn(225, 2)
        useCoins.setState({offers: [...OFFERS, MORE_SHIELDS, MORE_SPREAD]})
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)
        const shelf = () => screen.queryByRole("region", {name: "Permanent storage"})
        expect(shelf()).toBeNull()

        act(() => useBonus.getState().setRules(RULES))
        const storage = within(shelf()!)
        expect(storage.getByRole("img", {name: "Unlocks at level 3"})).toBeTruthy()
        expect(storage.getByRole("button", {name: "Raise the Spread limit from 8 to 9 for 300 coins"})).toHaveProperty("disabled", true)
        expect(storage.getByRole("img", {name: "75 coins"})).toBeTruthy()
        expect(within(screen.getByRole("region", {name: "Bonuses"})).getAllByRole("listitem")).toHaveLength(4)

        act(() => useBonus.getState().setRules({...RULES, spreadUnlimited: true}))
        expect(storage.queryByText("Spread")).toBeNull()
        act(() => useBonus.getState().setRules({...RULES, spreadOff: true, shieldsOff: true}))
        expect(shelf()).toBeNull()
    })

    it("keeps packs visible with all nine upgrades, hiding disabled and unlimited kinds as rules change", () => {
        signedIn(2000)
        useCoins.setState({offers: [...FAKE_OFFERS]})
        useBonus.setState({rules: RULES})
        render(<ShopPanel backend={shop()} onClose={() => {}}/>)
        const shelf = within(screen.getByRole("region", {name: "Permanent storage"}))
        const toggle = shelf.getByRole("button", {name: "Permanent storage"})
        expect(toggle.getAttribute("aria-expanded")).toBe("false")
        expect(screen.getByRole("button", {name: "Buy Refill ×1 for 25 coins"})).toBeTruthy()
        fireEvent.click(toggle)
        expect(shelf.getAllByRole("listitem")).toHaveLength(9)
        for (const name of ["Refill", "Virus", "Bomb"]) {
            expect(shelf.getByRole("button", {name: new RegExp(`Raise the ${name} limit from 1 to 2`)})).toBeTruthy()
        }
        for (const name of ["Enclose", "Trap", "Mine", "Rally"]) {
            expect(shelf.getByRole("button", {name: `Raise the ${name} limit from 3 to 4 for 300 coins`})).toBeTruthy()
        }
        expect(screen.getByRole("button", {name: "Buy Rally ×1 for 100 coins"})).toBeTruthy()
        act(() => useBonus.getState().setRules({...RULES, enclosuresUnlimited: true, minesOff: true, ralliesOff: true}))
        expect(shelf.getAllByRole("listitem")).toHaveLength(6)
        expect(shelf.queryByText("Enclose")).toBeNull()
        expect(shelf.queryByText("Mine")).toBeNull()
        expect(screen.queryAllByText("Rally")).toHaveLength(0)
    })

    it("buys a fourth Rally slot separately from the Rally that can fill it", async () => {
        vi.useFakeTimers()
        signedIn(400)
        useCoins.setState({offers: [...FAKE_OFFERS]})
        useBonus.setState({rules: RULES, charges: {...NO_CHARGES, rallies: 3}})
        const backend = shop(async () => 100)
        render(<ShopPanel backend={backend} onClose={() => {}}/>)
        fireEvent.click(screen.getByRole("button", {name: "Permanent storage"}))
        const upgrade = screen.getByRole("button", {name: "Raise the Rally limit from 3 to 4 for 300 coins"})
        await act(async () => fireEvent.click(upgrade))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({
            offer: {item: {kind: "capacity", charge: "rally", level: 1}, price: {coins: 300}},
        }))
        expect(balanceShown()).toBe("100 coins")
        act(() => useBonus.getState().setCharges({...NO_CHARGES, rallies: 3, storageLevels: {rally: 1}}))
        expect(screen.getByText("Owned")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Buy Rally ×1 for 100 coins"})).toHaveProperty("disabled", false)
    })

    it("sells space on a full stack, stays pending across tabs and shows ownership only from the inventory", async () => {
        vi.useFakeTimers()
        signedIn(600)
        useCoins.setState({offers: [...FAKE_OFFERS]})
        useBonus.setState({rules: {...RULES, shields: 60, storageLimits: {...RULES.storageLimits, shields: [63, 66, 69]}},
            charges: {...NO_CHARGES, shields: 60}})
        const backend = shop(async () => 450)
        render(<ShopPanel backend={backend} onClose={() => {}} collection={{label: "Collection", content: "My items"}}/>)
        fireEvent.click(screen.getByRole("button", {name: "Permanent storage"}))
        const upgrade = () => screen.queryByRole("button", {name: "Raise the Shield limit from 60 to 63 for 150 coins"})
        await act(async () => fireEvent.click(upgrade()!))

        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({offer: MORE_SHIELDS}))
        expect(balanceShown()).toBe("450 coins")
        fireEvent.click(screen.getByRole("tab", {name: "Collection"}))
        fireEvent.click(screen.getByRole("tab", {name: "Bonuses"}))
        expect(screen.getByText("Pending")).toBeTruthy()
        expect(upgrade()).toBeNull()
        expect(screen.getByRole("button", {name: /Raise the Spread limit/})).toHaveProperty("disabled", false)
        expect(screen.getByRole("button", {name: "Buy Shield ×20 for 25 coins"})).toHaveProperty("disabled", false)

        act(() => useBonus.getState().setCharges({...NO_CHARGES, shields: 60, storageLevels: {shields: 1}}))
        expect(screen.getByRole("button", {name: "Raise the Shield limit from 63 to 66 for 300 coins"})).toBeTruthy()
        expect(screen.queryByText("Pending")).toBeNull()
        await act(async () => vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS))
        expect(upgrade()).toBeNull()
        expect(screen.getByText("63")).toBeTruthy()
        expect(backend.buy).toHaveBeenCalledTimes(1)
    })

    it("offers only the next level, updates both limits on a rules change and shows the final level as owned", async () => {
        vi.useFakeTimers()
        signedIn(1000)
        useCoins.setState({offers: [SECOND_SPREAD, MORE_SPREAD]})
        useBonus.setState({rules: RULES})
        const backend = shop(async () => 400)
        render(<ShopPanel backend={backend} onClose={() => {}}/>)
        const shelf = () => screen.queryByRole("region", {name: "Permanent storage"})
        expect(within(shelf()!).getAllByRole("listitem")).toHaveLength(1)
        expect(screen.getByText("Lv 0")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Raise the Spread limit from 8 to 9 for 300 coins"})).toBeTruthy()

        act(() => useBonus.getState().setCharges({...NO_CHARGES, storageLevels: {spreadClicks: 1}}))
        expect(screen.getByText("Lv 1")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Raise the Spread limit from 9 to 10 for 600 coins"})).toBeTruthy()
        act(() => useBonus.getState().setRules({...RULES, spreadClicks: 32, storageLimits: {spreadClicks: [32, 32, 32]}}))
        expect(within(shelf()!).getByText("Paused")).toBeTruthy()
        expect(within(shelf()!).getByText("Lv 1")).toBeTruthy()
        expect(within(shelf()!).getByText("32")).toBeTruthy()
        expect(within(shelf()!).queryByRole("button", {name: /Raise/})).toBeNull()
        act(() => useBonus.getState().setRules({...RULES, storageLimits: {}}))
        expect(shelf()).toBeNull()
        act(() => useBonus.getState().setRules({...RULES, spreadClicks: 16, storageLimits: {spreadClicks: [18, 20, 22]}}))
        expect(within(shelf()!).queryByText("Paused")).toBeNull()
        const second = screen.getByRole("button", {name: "Raise the Spread limit from 18 to 20 for 600 coins"})
        await act(async () => fireEvent.click(second))
        expect(backend.buy).toHaveBeenCalledWith(expect.objectContaining({offer: SECOND_SPREAD}))
        expect(screen.getByText("Pending")).toBeTruthy()
        act(() => useBonus.getState().setCharges({...NO_CHARGES, storageLevels: {spreadClicks: 2}}))
        expect(within(shelf()!).queryByRole("button", {name: /Raise/})).toBeNull()
        expect(screen.getByText("Lv 2")).toBeTruthy()
        expect(screen.getByText("Owned")).toBeTruthy()
        act(() => useBonus.getState().setRules(RULES))
        expect(screen.getByText("10")).toBeTruthy()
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

        // Keep the delayed balance refresh in this test, even on a busy runner.
        vi.useFakeTimers()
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

        vi.useFakeTimers()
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
        const flagTime = screen.getByRole("tab", {name: "Your flag"})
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
        render(<><CoinBalance/><ShopPlace backend={shop()}/></>)

        fireEvent.click(screen.getByRole("button", {name: "75 coins"}))

        expect(await screen.findByRole("dialog", {name: "Shop"})).toBeTruthy()
    })

    it("shows nothing for a guest", () => {
        render(<><CoinBalance/><ShopPlace backend={shop()}/></>)

        expect(screen.queryByRole("button")).toBeNull()
    })
})

describe("the world stage", () => {
    const plans = [
        {plan: "year", amount: 5600, currency: "eur", renews: true},
        {plan: "week", amount: 550, currency: "eur", renews: false},
        {plan: "month", amount: 950, currency: "eur", renews: true},
    ] as const

    function visit(who: "guest" | "player") {
        useFlagSubmissions.setState({who})
        useShop.setState({plans})
        openShopDoor()
    }

    it("keeps the move disclosure in the shop's Tab loop and separate from the flag offer", async () => {
        const user = userEvent.setup()
        visit("player")
        useMoveOffer.getState().receive({state: "available", seasonId: "active", tiles: 27})
        render(<ShopPlace backend={shop()}/>)
        const summary = screen.getByText("Bring your 27 tiles").closest("summary")!
        screen.getByRole("button", {name: "Plans"}).focus()
        await user.tab()
        expect(document.activeElement).toBe(summary)
        await user.click(summary)
        expect(screen.getByText(/Buying a flag never adds a move/)).toBeTruthy()
        expect(useFlagForm.getState().shown).toBe(false)
        expect(useMoveOffer.getState().offer).toBeUndefined()
        act(() => useMoveOffer.getState().receive(undefined))
        expect(screen.queryByText(/Bring your/)).toBeNull()
        expect(screen.getByRole("button", {name: "Make my flag"})).toBeTruthy()
    })

    it("lets a guest name a place and choose the actual weekly offer before sign-in or a coin read", () => {
        visit("guest")
        const backend = shop()
        render(<ShopPlace backend={backend}/>)
        expect(screen.getByRole("heading", {name: "Put your hometown on the map"})).toBeTruthy()
        expect(document.querySelector(".world-price")?.textContent).toBe("€5.50 for 1 week · Paid once")
        expect(screen.queryByRole("tab", {name: "Collection"})).toBeNull()
        expect(backend.readFlagTime).not.toHaveBeenCalled()
        fireEvent.change(screen.getByRole("textbox", {name: "Your hometown"}), {target: {value: "  Kraków "}})
        fireEvent.click(screen.getByRole("button", {name: "Make my flag"}))
        expect(useShop.getState().chosen).toBe("week")
        expect(useFlagForm.getState()).toMatchObject({shown: true, draft: {name: "Kraków"}, step: {kind: "door", to: "make"}})
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(backend.buy).not.toHaveBeenCalled()
    })

    it("previews and carries the lowest first charge when the one-time week is missing", () => {
        visit("guest")
        useShop.setState({plans: [plans[0], plans[2]], chosen: "week"})
        render(<ShopPlace backend={shop()}/>)
        expect(document.querySelector(".world-price")?.textContent).toBe("€9.50 for 1 month · Every month")
        fireEvent.click(screen.getByRole("button", {name: "Make my flag"}))
        expect(useShop.getState().chosen).toBe("month")
    })

    it("keeps a previous choice and shows its first charge and full renewal during a sale", () => {
        visit("guest")
        useShop.setState({chosen: "year", sale: {percentOff: 25, endsAt: Date.now() + 60_000}})
        render(<ShopPlace backend={shop()}/>)
        expect(document.querySelector(".world-price")?.textContent).toBe("€42 for 1 year · Then €56 a year")
        fireEvent.click(screen.getByRole("button", {name: "Make my flag"}))
        expect(useShop.getState().chosen).toBe("year")
    })

    it("restores only the pending place and term when the provider succeeded, once", () => {
        visit("guest")
        const first = render(<ShopPlace backend={shop()}/>)
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "Brasov"}})
        fireEvent.click(screen.getByRole("button", {name: "Plans"}))
        fireEvent.click(screen.getByRole("button", {name: "Buy 1 month of flag time for €9.50"}))
        first.unmount()
        useFlagForm.setState(useFlagForm.getInitialState(), true)
        useShop.setState({chosen: undefined})
        useFlagSubmissions.setState({read: true, who: "player"})
        const landed = render(<ShopPlace backend={shop()} afterSignIn/>)
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "make"}, draft: {name: "Brasov"}})
        expect(useShop.getState().chosen).toBe("month")
        landed.unmount()
        useFlagForm.getState().close()
        render(<ShopPlace backend={shop()} afterSignIn/>)
        expect(useFlagForm.getState().shown).toBe(false)
    })

    it("does not restore a guest draft over a mail, checkout or ordinary visit", () => {
        visit("guest")
        const first = render(<ShopPlace backend={shop()}/>)
        fireEvent.click(screen.getByRole("button", {name: "Make my flag"}))
        first.unmount()
        useFlagForm.getState().close()
        useFlagSubmissions.setState({who: "player", read: true})
        const entered = render(<ShopPlace backend={shop()} afterSignIn={false}/>)
        expect(useFlagForm.getState().shown).toBe(false)
        entered.unmount()
        render(<ShopPlace backend={shop()} afterSignIn/>)
        expect(useFlagForm.getState().shown).toBe(false)
    })

    it("retains the place across keyboard category changes and closes with Escape", async () => {
        visit("guest")
        render(<ShopPlace backend={shop()}/>)
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "Bavaria"}})
        fireEvent.keyDown(screen.getByRole("tab", {name: "Your flag"}), {key: "ArrowRight"})
        await screen.findByRole("region", {name: "Bonuses"})
        expect(document.activeElement).toBe(screen.getByRole("tab", {name: "Bonuses"}))
        fireEvent.keyDown(screen.getByRole("tab", {name: "Bonuses"}), {key: "ArrowLeft"})
        expect(screen.getByRole("textbox")).toHaveProperty("value", "Bavaria")
        fireEvent.keyDown(document, {key: "Escape"})
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("shows cash plans while coins are loading, and distinguishes renewal prices during a real sale", async () => {
        visit("player")
        useShop.setState({sale: {percentOff: 50, endsAt: Date.now() + 60_000}})
        render(<ShopPlace backend={{...shop(), readFlagTime: () => new Promise(() => {})}}/>)
        expect(document.querySelector(".world-price")?.textContent).toBe("€2.75 for 1 week · Paid once")
        fireEvent.click(screen.getByRole("button", {name: "Plans"}))
        expect(screen.getByRole("status").textContent).toBe("Loading…")
        expect(screen.getByText("Then €9.50 a month")).toBeTruthy()
        expect(screen.getByText("Then €56 a year")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Buy 1 year of flag time for €28"}))
        expect(useShop.getState().chosen).toBe("year")
    })

    it("lets a player retry unavailable coin offers without hiding euro plans", async () => {
        visit("player")
        signedIn(100)
        const backend = shop()
        vi.mocked(backend.readFlagTime).mockRejectedValueOnce(new Error("offline"))
            .mockResolvedValueOnce({daysPlayed: 7, offers: [{price: 55, period: "week"}]})
        render(<ShopPlace backend={backend}/>)
        fireEvent.click(screen.getByRole("button", {name: "Plans"}))
        const alert = await screen.findByRole("alert")
        expect(screen.getByRole("button", {name: "Buy 1 week of flag time for €5.50"})).toBeTruthy()
        fireEvent.click(within(alert).getByRole("button", {name: "Try again"}))
        await screen.findByRole("button", {name: "Buy 1 week of flag time for 55 coins"})
        expect(screen.queryByRole("alert")).toBeNull()
    })
})
