// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, renderHook, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FakeFlagsBackend} from "../../backends/fakeFlagsBackend.ts"
import {FakeFlagSubmissions} from "../../backends/fakeFlagSubmissions.ts"
import {FakeShop} from "../../backends/fakeShop.ts"
import {FakeWallet} from "../../backends/fakeWallet.ts"
import type {FlagSubmitter} from "../../backends/flags.ts"
import type {CheckoutPage, Shop} from "../../backends/shop.ts"
import type {Submission} from "../../domain/flagSubmissions.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import type {Renewal} from "../../domain/shop.ts"
import type {WalletCatalog} from "../../domain/wallet.ts"
import {COMPACT} from "../compact.ts"
import {type CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import FlagPayScreen from "../flags/FlagPayScreen.tsx"
import FlagPaywall from "../flags/FlagPaywall.tsx"
import {useFlags} from "../flags/flagsStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import SaleNudge from "../nudges/SaleNudge.tsx"
import {useSaleNudge} from "../nudges/useSaleNudge.ts"
import {useWallet, type WalletStore} from "../wallet/walletStore.ts"
import {hasFlagOffers, useShopDoor} from "./flagOffers.ts"
import PlanOffer from "./PlanOffer.tsx"
import SaleTag from "./SaleTag.tsx"
import {openShopDoor, useShopPanel} from "./shopPanelStore.ts"
import ShopPlace from "./ShopPlace.tsx"
import {useShop} from "./shopStore.ts"

const plans = [{plan: "month", currency: "eur", amount: 1000, renews: true}] as const
const sale = {percentOff: 50, endsAt: Date.now() + 60_000}
// A changed cost catches a page that accidentally uses a hard-coded price.
const catalog: WalletCatalog = {enabled: true, liveMode: false, topUpsPaused: false, referenceUnitCents: 4, smallestTopUp: 15, packs: [], prices: {"flag.week": 105, "flag.month": 350, "flag.year": 3000}}
const picture = {url: "/test.png", width: 768, height: 512, stretch: false, focusX: 0.5, focusY: 0.5}
const target = {kind: "submission", id: "s-1"} as const
const submission: Submission = {id: target.id, name: "Bavaria", flag: "", state: "waiting", submittedAt: 1, decidedAt: 0, paid: false}
const select = vi.fn<WalletStore["select"]>()
const shop: Shop = {catalog: vi.fn(), checkout: vi.fn(), myCheckout: vi.fn(), myRenewals: vi.fn(), stopRenewal: vi.fn()}
const coins: CoinsBackend = {
    readBalance: vi.fn(), readOffers: vi.fn(), buy: vi.fn(), buyFlagTime: vi.fn(),
    readFlagTime: vi.fn(async () => ({daysPlayed: 7, offers: [{period: "month" as const, price: 960}]})),
}
const submitter: FlagSubmitter = {
    uploadPicture: vi.fn(), submitFlag: vi.fn(), myFlags: vi.fn(), appealSubmission: vi.fn(), setAnthem: vi.fn(), useCredit: vi.fn(),
}
const review = () => render(<FlagPaywall submission={submission} shooter={() => new Promise(() => {})}
                                          submitter={submitter} shop={shop} toCheckout={vi.fn()}/>)

beforeEach(() => {
    useShop.setState({plans, sale})
    useWallet.setState({mode: "shekels", catalog, select})
})

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
    vi.clearAllMocks()
    sessionStorage.clear()
    useWallet.setState(useWallet.getInitialState(), true)
    useCoins.setState(useCoins.getInitialState(), true)
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
    useFlags.setState(useFlags.getInitialState(), true)
    useShop.setState(useShop.getInitialState(), true)
    useShopPanel.setState(useShopPanel.getInitialState(), true)
})

describe("flag time with Shekels", () => {
    it("quotes the guest from the wallet alone and restores the chosen draft without buying", () => {
        useShop.setState({plans: []})
        useFlagSubmissions.setState({who: "guest"})
        openShopDoor()
        const first = render(<ShopPlace backend={coins}/>)
        expect(screen.getByRole("img", {name: "105 Shekels"}).closest(".world-price")?.textContent).toContain("1 week · Paid once")
        fireEvent.change(screen.getByRole("textbox"), {target: {value: "  Bavaria "}})
        fireEvent.click(screen.getByRole("button", {name: "Plans"}))
        expect(screen.getAllByText("Paid once")).toHaveLength(3)
        expect(document.body.textContent).not.toMatch(/€|%|Every month/)
        expect(coins.readFlagTime).not.toHaveBeenCalled()
        fireEvent.click(screen.getByRole("button", {name: "Buy 1 month of flag time for 350 Shekels"}))
        expect(useFlagForm.getState()).toMatchObject({shown: true, draft: {name: "Bavaria"}})
        first.unmount()
        useFlagForm.setState(useFlagForm.getInitialState(), true)
        useShop.setState({chosen: undefined})
        useFlagSubmissions.setState({who: "player", read: true})
        render(<ShopPlace afterSignIn backend={coins}/>)
        expect(useFlagForm.getState()).toMatchObject({shown: true, step: {kind: "make"}, draft: {name: "Bavaria"}})
        expect(useShop.getState().chosen).toBe("month")
        expect(select).not.toHaveBeenCalled()
        expect(shop.checkout).not.toHaveBeenCalled()
    })

    it("keeps coin credits available independently of wallet offers", async () => {
        useCoins.setState({balance: 1000, daysPlayed: 7})
        useFlagSubmissions.setState({who: "player", read: true, credits: [{id: "coins:1", period: "month"}]})
        useWallet.setState({catalog: {...catalog, prices: {"flag.week": 105}}})
        openShopDoor()
        render(<ShopPlace backend={coins}/>)
        expect(await screen.findByRole("button", {name: /960 coins/})).toHaveProperty("disabled", false)
        expect(screen.getByRole("button", {name: /105 Shekels/})).toBeTruthy()
        expect(screen.queryByRole("button", {name: /350 Shekels/})).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Use on a flag"}))
        expect(useFlagForm.getState().step.kind).toBe("hub")
        expect(select).not.toHaveBeenCalled()
    })

    it("pins one purchase button on a phone and keeps delivery distinct from approval", () => {
        vi.stubGlobal("matchMedia", (query: string) => ({matches: query === COMPACT}))
        const refresh = vi.fn(async () => undefined)
        useFlagSubmissions.setState({refresh})
        review()
        expect(screen.getByRole("radio", {name: /1 week.*105 Shekels/})).toHaveProperty("ariaChecked", "true")
        expect(screen.getAllByText("Paid once")).toHaveLength(3)
        expect(screen.getByText(/Your time starts on approval/)).toBeTruthy()
        expect(document.body.textContent).not.toMatch(/€|%|Every month|Stripe|Black Friday/)
        expect(screen.queryByRole("checkbox")).toBeNull()
        fireEvent.click(screen.getByRole("radio", {name: /1 year/}))
        const buy = screen.getByRole("button", {name: /Buy 1 year of flag time for Bavaria for 3,000 Shekels/})
        expect(buy.closest(".modal-footer")).toBeTruthy()
        fireEvent.click(buy)
        expect(select).toHaveBeenCalledOnce()
        expect(select.mock.calls[0][0]).toMatchObject({target, sku: "flag.year"})
        expect(shop.checkout).not.toHaveBeenCalled()
        act(() => select.mock.calls[0][0].onDelivered?.())
        expect(refresh).toHaveBeenCalledOnce()
        act(() => useFlagSubmissions.setState({submissions: [{...submission, paid: true}]}))
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.getByText(/will open if approved/)).toBeTruthy()
    })

    it.each(["approved", "rejected"])("keeps a top-up separate and recovers one delayed demo purchase before the flag is %s", async (verdict) => {
        const flags = new FakeFlagsBackend(async () => picture)
        const submissions = new FakeFlagSubmissions(flags, async () => true, async () => picture, 0)
        const store = new FakeShop(flags, submissions, async () => true, location.origin, 0, 0)
        const uploadId = await submissions.uploadPicture(new Blob(["flag"], {type: "image/png"}))
        const sent = await submissions.submitFlag({name: "Bavaria", uploadId, pin: {latitude: 48, longitude: 11}})
        const target = {kind: "submission", id: sent.id}
        const grant = vi.spyOn(store, "grantTime")
        const wallet = new FakeWallet(true, () => "buyer", (buyer, spend, onRejected) =>
            !!spend.target && spend.sku === "flag.month" && store.grantTime("month", spend.target, () => buyer === "buyer", onRejected),
            () => useWallet.getState().refresh())
        const navigate = vi.fn()
        useWallet.setState(useWallet.getInitialState(), true)
        const stop = useWallet.getState().serve(wallet, {
            state: () => ({kind: "ready", offered: [], accountId: "buyer", me: {linked: ["google"]}}),
            subscribe: () => () => {}, load: vi.fn(),
        }, navigate)
        try {
            await vi.waitFor(() => expect(useWallet.getState().balance).toBe(0))
            useFlagSubmissions.getState().serve(submissions)
            useShop.getState().choose("month")
            render(<FlagPaywall submission={sent} shooter={() => new Promise(() => {})}
                                submitter={submissions} shop={store} toCheckout={navigate}/>)
            const buy = () => fireEvent.click(screen.getByRole("button", {name: /Buy 1 month.*350 Shekels/}))
            await act(async () => { buy() })
            const {choose, confirm, close} = useWallet.getState()
            expect(useWallet.getState()).toMatchObject({dialog: "spend", selection: {target, sku: "flag.month"}})
            act(() => choose({quantity: 350, cents: 980}, true))
            await act(async () => confirm(useWallet.getState()))
            expect(useWallet.getState()).toMatchObject({balance: 350, topUp: {state: "paid"}})
            expect(grant).not.toHaveBeenCalled()
            expect((await wallet.mine()).activity).toHaveLength(1)
            act(close)

            wallet.respondSpend("processing")
            await act(async () => { buy() })
            await act(async () => confirm(useWallet.getState()))
            act(close)
            expect(useWallet.getState().pendingTarget).toEqual(target)
            expect(screen.queryByRole("radio")).toBeNull()
            await wallet.settleSpend("delivered")
            await act(async () => { fireEvent.click(screen.getByRole("button", {name: "Check payment"})) })
            expect(useWallet.getState()).toMatchObject({balance: 0, spend: {target, sku: "flag.month", state: "delivered"}})
            expect(useWallet.getState().pendingTarget).toBeUndefined()
            expect(grant).toHaveBeenCalledOnce()
            expect(await screen.findByText(/will open if approved/)).toBeTruthy()
            await act(async () => {
                close()
                if (verdict === "approved") await submissions.approve()
                else submissions.reject()
                await useFlagSubmissions.getState().refresh()
            })
            if (verdict === "approved") {
                expect(screen.getByText(/is in the game/)).toBeTruthy()
                expect(useWallet.getState().balance).toBe(0)
            } else {
                expect(screen.getByText("It was not approved.")).toBeTruthy()
                expect(useWallet.getState().balance).toBe(350)
                expect(useWallet.getState().activity[0]).toMatchObject({state: "refunded", delta: 0})
            }
            expect(screen.queryByRole("radio")).toBeNull()
            expect(await store.myRenewals()).toEqual([])
            expect(navigate).not.toHaveBeenCalled()
            expect(store.sources).toEqual([])
        } finally {
            cleanup()
            useFlagSubmissions.getState().serve(undefined)
            stop()
        }
    })

    it("lets a previous subscriber stop renewal before adding time to the held flag", async () => {
        const code = "r-k3p9x2ma0b"
        const endsAt = Date.now() + 60_000
        const renewal: Renewal = {id: "renewal", target, state: "renewing", plan: "month", periodEndsAt: endsAt}
        vi.mocked(shop.stopRenewal).mockResolvedValueOnce({...renewal, state: "stopping"})
        useShop.setState({plans: [], renewals: [renewal]})
        useFlags.setState({catalog: FlagCatalog.BUILT_IN.withFlags([{code, name: "Bavaria", closed: false, sold: {picture, endsAt}}])})
        useFlagSubmissions.setState({held: [{code}], submissions: [{...submission, state: "opened", flag: code, paid: true}]})
        useFlagForm.getState().payFor(code, true)
        render(<FlagPayScreen flag={code} fromHub shooter={() => new Promise(() => {})}
                              submitter={submitter} shop={shop} toCheckout={vi.fn()}/>)
        expect(screen.getByText(/^Renews on/)).toBeTruthy()
        expect(screen.queryByRole("radio")).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Stop renewal"}))
        const buy = await screen.findByRole("button", {name: /Buy 1 week.*Bavaria/})
        expect(shop.stopRenewal).toHaveBeenCalledWith("renewal")
        expect(screen.getByText(/^Ends on/)).toBeTruthy()
        fireEvent.click(buy)
        expect(select.mock.calls[0][0]).toMatchObject({sku: "flag.week", target: {kind: "flag", flag: code}})
        act(() => select.mock.calls[0][0].onDelivered?.())
        expect(useFlagForm.getState().step.kind).toBe("hub")
        expect(shop.checkout).not.toHaveBeenCalled()
    })

    it("checks a previous checkout without offering a resume, a credit or a fresh spend", () => {
        const check = vi.fn()
        useShop.setState({awaiting: {id: "old", target, state: "pending", check, resume: {plan: "year", id: "old"}}})
        useFlagSubmissions.setState({submissions: [{...submission, state: "approved"}], credits: [{id: "coins:1", period: "week"}]})
        review()
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByText(/Pick a plan/)).toBeNull()
        expect(screen.queryByRole("button", {name: /checkout|Use 1 week|Buy|Switch to/})).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Check payment"}))
        expect(check).toHaveBeenCalledOnce()
        expect(shop.checkout).not.toHaveBeenCalled()
    })

    it("blocks credits and duplicate spends during recovery, and blocks a spend while applying a credit", () => {
        const retry = vi.fn()
        useWallet.setState({pendingTarget: target, retry})
        useFlagSubmissions.setState({submissions: [{...submission, state: "approved"}], credits: [{id: "coins:1", period: "week"}]})
        review()
        expect(screen.queryByRole("button", {name: /Use 1 week|Buy/})).toBeNull()
        expect(screen.queryByText(/Pick a plan/)).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Check payment"}))
        expect(retry).toHaveBeenCalledOnce()
        act(() => useWallet.setState({pendingTarget: {kind: "flag", flag: "other"}}))
        expect(screen.getByRole("button", {name: "Use 1 week"})).toBeTruthy()
        act(() => useShop.setState({applyingCredit: {...target, creditId: "coins:1"}}))
        const buy = screen.getByRole("button", {name: /Buy 1 week/})
        expect(buy).toHaveProperty("disabled", true)
        fireEvent.click(buy)
        expect(select).not.toHaveBeenCalled()
    })

    it("suppresses stale and queued promotions while loading, on error, and with an active wallet", () => {
        const {result: door} = renderHook(useShopDoor)
        const {result: nudge} = renderHook(() => useSaleNudge({guided: false, battlePlays: false}, Date.now()))
        const close = vi.fn()
        const refresh = vi.fn()
        render(<><SaleTag/><SaleNudge sale={sale} onOpen={vi.fn()} onClose={close}/></>)
        review()
        expect(door.current).toEqual({selling: true, promo: false})
        expect(hasFlagOffers()).toBe(true)
        expect(nudge.current.due).toBeUndefined()
        expect(close).toHaveBeenCalledOnce()
        act(() => useWallet.setState({mode: "loading"}))
        expect(hasFlagOffers()).toBe(false)
        expect(screen.queryByRole("radio")).toBeNull()
        act(() => useWallet.setState({mode: "error", refresh}))
        expect(door.current).toEqual({selling: true, promo: false})
        expect(screen.queryByRole("radio")).toBeNull()
        expect(document.body.textContent).not.toMatch(/€|%|Stripe|Black Friday/)
        fireEvent.click(screen.getByRole("button", {name: "Try again"}))
        expect(refresh).toHaveBeenCalledOnce()
        act(() => useWallet.setState({mode: "direct"}))
        expect(door.current).toEqual({selling: true, promo: true})
        expect(nudge.current.due).toBe(sale)
        expect(screen.getByRole("button", {name: "Pay €5"})).toBeTruthy()
    })

    it("never redirects a late direct checkout after the store changes mode", async () => {
        let finish!: (page: CheckoutPage) => void
        vi.mocked(shop.checkout).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
        useWallet.setState({mode: "direct"})
        const toCheckout = vi.fn()
        render(<PlanOffer shop={shop} plans={plans} target={target} starts="approved" toCheckout={toCheckout}/>)
        fireEvent.click(screen.getByRole("checkbox"))
        fireEvent.click(screen.getByRole("button", {name: "Pay €5"}))
        act(() => useWallet.setState({mode: "shekels"}))
        expect(screen.getByRole("button", {name: /Buy 1 week/})).toHaveProperty("disabled", true)
        await act(async () => finish({url: "https://checkout.invalid/b", checkoutId: "old"}))
        expect(toCheckout).not.toHaveBeenCalled()
        expect(screen.queryByRole("radio")).toBeNull()
        expect(useShop.getState().awaiting).toMatchObject({target, id: "old", state: "pending"})
    })
})
