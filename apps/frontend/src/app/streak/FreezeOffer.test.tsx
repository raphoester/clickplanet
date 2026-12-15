// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, renderHook, screen, waitFor, within} from "@testing-library/react"
import {FakeAccountBackend} from "../../backends/fakeAccountBackend.ts"
import {FAKE_YOU} from "../../backends/fakeAccounts.ts"
import {FakeClipsBackend} from "../../backends/fakeClipsBackend.ts"
import {FakeEmailsBackend} from "../../backends/fakeEmailsBackend.ts"
import {FakePresenceBackend} from "../../backends/fakePresenceBackend.ts"
import {FakeWallet} from "../../backends/fakeWallet.ts"
import {PlayerCards} from "../../backends/playerCards.ts"
import {NO_PROGRESS, type Progress} from "../../backends/progression.ts"
import {NoSession} from "../../backends/session.ts"
import AccountPanel from "../account/AccountPanel.tsx"
import {AccountStore} from "../account/accountStore.ts"
import ProfileModal from "../account/ProfileModal.tsx"
import {useBadges} from "../badges/badgesStore.ts"
import {COINS_READ_AGAIN_MS, type CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import OfferShelf from "../shop/OfferShelf.tsx"
import {useWallet, useWalletFeed} from "../wallet/walletStore.ts"
import {useStreakMoment} from "./useStreakMoment.ts"

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.restoreAllMocks()
    useBadges.getState().serve(undefined)
    useWallet.setState(useWallet.getInitialState(), true)
    useCoins.setState(useCoins.getInitialState(), true)
})

function wallet(linked = true) {
    const select = vi.fn(() => useWallet.setState({dialog: linked ? "spend" : "signIn"}))
    useWallet.setState({
        mode: "shekels", linked, select, balance: linked ? 20 : undefined,
        catalog: {enabled: true, liveMode: false, topUpsPaused: false, referenceUnitCents: 4, smallestTopUp: 15, prices: {freeze: 5}, packs: []},
    })
    return select
}

function coins(): CoinsBackend {
    return {
        readBalance: vi.fn(async () => ({balance: 200, missionRates: {}})),
        readOffers: vi.fn(async () => [
            {item: {kind: "charges" as const, charge: "refill" as const, quantity: 1}, price: {coins: 25}},
            {item: {kind: "streakFreezes" as const, quantity: 1}, price: {coins: 100}},
            {item: {kind: "streakFreezes" as const, quantity: 2}, price: {coins: 190}},
        ]),
        buy: vi.fn(async () => 200),
        readFlagTime: vi.fn(),
        buyFlagTime: vi.fn(),
    }
}

function button(name: string) {
    return screen.getByRole("button", {name}) as HTMLButtonElement
}

const shekels = () => button("Buy 1 streak freeze for 5 Shekels")
const earned = () => button("Buy Streak freeze ×1 for 100 coins")
const stock = (freezesHeld: number, freezeLimit = 2): Progress => ({...NO_PROGRESS, freezesHeld, freezeLimit})

async function profile(layout: string, initialWallet?: "empty" | "funded") {
    const backend = new FakeAccountBackend()
    await backend.completeSignIn("Ana")
    const account = new AccountStore(backend, backend, backend, new NoSession(), {
        navigate: vi.fn(), remember: vi.fn(), claimFlag: vi.fn(), language: {language: "en", picked: false}, optOutOfEmails: vi.fn(),
    })
    await account.load()
    const state = account.state()
    if (state.kind !== "ready") throw new Error("Missing test account")
    const presence = new FakePresenceBackend()
    const fake = new FakeWallet(true, () => FAKE_YOU,
        (buyer, spend) => buyer === FAKE_YOU && spend.sku === "freeze" && presence.grantFreezes(1) === 1)
    const navigate = vi.fn()
    if (initialWallet) {
        if (initialWallet === "funded") await fake.create({operationId: crypto.randomUUID(), quantity: 50, cents: 200, startsNow: true, liveMode: false})
        renderHook(() => useWalletFeed(fake, account, navigate))
        await waitFor(() => expect(useWallet.getState().balance).toBeDefined())
    }
    const playerInfo = new PlayerCards(presence, presence)
    const read = vi.spyOn(playerInfo, "playerInfo")
    const props = {playerInfo, clips: new FakeClipsBackend(), emails: new FakeEmailsBackend()}
    render(layout === "phone" ? <AccountPanel {...props} store={account} state={state} onDelete={vi.fn()}/>
        : <ProfileModal {...props} account={account} onClose={vi.fn()}/>)
    return {read, presence, fake, navigate}
}

describe("streak freeze purchases", () => {
    it.each(["phone", "desktop"])("refreshes the %s stats only on verified delivery and enforces the cap", async layout => {
        const select = wallet()
        const {read, presence} = await profile(layout)
        await screen.findByText("1 streak freeze left")
        const buy = shekels()
        expect(buy.disabled).toBe(false)
        await act(async () => {
            buy.click()
            expect(select).toHaveBeenCalledWith(expect.objectContaining({sku: "freeze", label: "1 streak freeze"}))
            useWallet.setState({dialog: undefined, pendingFreeze: true})
            buy.click() // A second press can arrive before React disables the button.
        })
        expect(select).toHaveBeenCalledTimes(1)
        await screen.findByRole("button", {name: "Check status"})
        expect(shekels().disabled).toBe(true)
        expect(read).toHaveBeenCalledTimes(1)
        expect(read).toHaveBeenCalledWith(FAKE_YOU, true)
        expect(screen.getByText("1 streak freeze left")).toBeTruthy()

        presence.grantFreezes(1)
        await act(async () => useWallet.setState({pendingFreeze: false, deliveredFreeze: 1}))
        await screen.findByText("2 streak freezes left")
        expect(read).toHaveBeenCalledTimes(2)
        expect(screen.getByText("Freeze limit reached")).toBeTruthy()
        expect(shekels().disabled).toBe(true)
    })

    it.each(["phone", "desktop"])("preserves the original %s freeze stat with the wallet off", async layout => {
        const {read} = await profile(layout)
        await screen.findByText("Streak freezes")
        expect(read).toHaveBeenCalledWith(FAKE_YOU)
        expect(screen.queryByRole("button", {name: /Shekels/})).toBeNull()
    })

    it("keeps a top-up separate and checks a dismissed spend with the fake wallet before showing delivery", async () => {
        const {fake, read, navigate} = await profile("phone", "empty")
        const spend = vi.spyOn(fake, "spend")
        await screen.findByText("1 streak freeze left")
        await act(async () => fireEvent.click(shekels()))
        const walletState = useWallet.getState
        expect(walletState().selection).toMatchObject({sku: "freeze"})
        act(() => walletState().choose({quantity: 15, cents: 60}, true))
        await act(async () => walletState().confirm(walletState()))
        expect(walletState().balance).toBe(15)
        expect(spend).not.toHaveBeenCalled()
        act(() => walletState().close())
        fake.respondSpend("processing")
        await act(async () => fireEvent.click(shekels()))
        await act(async () => {
            walletState().confirm(walletState())
            walletState().confirm(walletState())
        })
        expect(spend).toHaveBeenCalledTimes(1)
        expect(walletState().balance).toBe(10)
        act(() => walletState().close())
        expect(shekels().disabled).toBe(true)
        await fake.settleSpend("delivered")
        expect(read).toHaveBeenCalledTimes(1)
        await act(async () => fireEvent.click(button("Check status")))
        await screen.findByText("2 streak freezes left")
        expect(read).toHaveBeenCalledTimes(2)
        expect(spend).toHaveBeenCalledTimes(1)
        expect(navigate).not.toHaveBeenCalled()
    })

    it("keeps charges and larger packs coin-only and blocks both prices while the wallet is open or pending", async () => {
        const select = wallet()
        useCoins.setState({balance: 300})
        const backend = coins()
        const progress = {progress: vi.fn(async () => stock(1))}
        renderHook(() => useStreakMoment({accountId: FAKE_YOU, progress}))
        render(<OfferShelf backend={backend}/>)
        await screen.findByText("1 streak freeze left")
        const bonuses = screen.getByRole("region", {name: "Bonuses"})
        expect(within(bonuses).getAllByRole("button")).toHaveLength(1)
        expect(button("Buy Refill ×1 for 25 coins").disabled).toBe(false)
        expect(button("Buy Streak freeze ×2 for 190 coins").disabled).toBe(true)
        expect(screen.getAllByRole("button", {name: /Shekels/})).toHaveLength(1)
        expect(earned().disabled).toBe(false)
        act(() => {
            shekels().click()
            earned().click()
        })
        expect(select).toHaveBeenCalledTimes(1)
        expect(backend.buy).not.toHaveBeenCalled()
        act(() => useWallet.setState({dialog: undefined, pendingFreeze: true}))
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
        expect(button("Buy Refill ×1 for 25 coins").disabled).toBe(false)
        expect(progress.progress).toHaveBeenCalledTimes(1)
        expect(progress.progress).toHaveBeenCalledWith(FAKE_YOU, true)
    })

    it("rechecks a refunded freeze when another tab fills the last spot and keeps the refunded balance", async () => {
        const {presence, read} = await profile("phone", "funded")
        await screen.findByText("1 streak freeze left")
        await act(async () => fireEvent.click(shekels()))
        presence.grantFreezes(1)
        await act(async () => useWallet.getState().confirm(useWallet.getState()))
        expect(useWallet.getState()).toMatchObject({balance: 50, deliveredFreeze: 0, spend: {state: "refunded"}})
        act(() => useWallet.getState().close())
        await screen.findByText("Freeze limit reached")
        expect(read).toHaveBeenCalledTimes(2)
        expect(shekels().disabled).toBe(true)
    })

    it("keeps the coin grant locked across a shelf change and checks progression after settlement", async () => {
        const select = wallet()
        useCoins.setState({balance: 300})
        const backend = coins()
        const presence = new FakePresenceBackend()
        renderHook(() => useStreakMoment({accountId: FAKE_YOU, progress: presence}))
        const shelf = render(<OfferShelf backend={backend}/>)
        await screen.findByText("1 streak freeze left")
        vi.useFakeTimers()
        await act(async () => {
            earned().click()
            shekels().click()
            earned().click()
        })
        expect(backend.buy).toHaveBeenCalledTimes(1)
        expect(select).not.toHaveBeenCalled()
        expect(shekels().disabled).toBe(true)
        shelf.unmount()
        await act(async () => { render(<OfferShelf backend={backend}/>) })
        fireEvent.click(shekels())
        fireEvent.click(earned())
        expect(select).not.toHaveBeenCalled()
        expect(backend.buy).toHaveBeenCalledTimes(1)
        presence.grantFreezes(1)
        await act(async () => vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS))
        expect(screen.getByText("2 streak freezes left")).toBeTruthy()
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
    })

    it("discards the previous player's stock and waits for a new limit, even if the old read finishes later", async () => {
        wallet()
        useCoins.setState({balance: 300})
        let finish!: (value: Progress) => void
        const progress = {progress: vi.fn(async () => stock(0, 0))
            .mockImplementationOnce(() => new Promise<Progress>(resolve => { finish = resolve }))}
        const account = renderHook(id => useStreakMoment({accountId: id, progress}), {initialProps: "old"})
        render(<OfferShelf backend={coins()}/>)
        await screen.findByRole("button", {name: /100 coins/})
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
        account.rerender("new")
        await screen.findByText("Freeze limit reached")
        await act(async () => finish(stock(0, 8)))
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
    })

    it("fails closed on a missing limit, retries and ignores stock read before a confirmed delivery", async () => {
        wallet()
        useCoins.setState({balance: 300})
        let finish!: (value: Progress) => void
        const progress = {progress: vi.fn(async () => stock(4, 4))
            .mockResolvedValueOnce(NO_PROGRESS)
            .mockImplementationOnce(() => new Promise<Progress>(resolve => { finish = resolve }))}
        renderHook(() => useStreakMoment({accountId: FAKE_YOU, progress}))
        render(<OfferShelf backend={coins()}/>)
        await screen.findByRole("button", {name: "Try again"})
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
        fireEvent.click(button("Try again"))
        act(() => useWallet.setState({deliveredFreeze: 1}))
        await screen.findByText("4 streak freezes left")
        await act(async () => finish(stock(3, 4)))
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
        progress.progress.mockResolvedValueOnce(stock(3, 4))
        fireEvent(document, new Event("visibilitychange"))
        await screen.findByText("3 streak freezes left")
        expect(earned().disabled).toBe(false)
        expect(shekels().disabled).toBe(false)
    })

    it("respects the server's free slots when the displayed stock already accounts for a missed day", async () => {
        wallet()
        useCoins.setState({balance: 300})
        const progress = {progress: vi.fn(async () => ({...stock(1, 2), freezeSlots: 0}))}
        renderHook(() => useStreakMoment({accountId: FAKE_YOU, progress}))
        render(<OfferShelf backend={coins()}/>)
        await screen.findByText("1 streak freeze left")
        expect(screen.getByText("Freeze limit reached")).toBeTruthy()
        expect(earned().disabled).toBe(true)
        expect(shekels().disabled).toBe(true)
    })

    it("lets a guest browse and sign in even when there are no coin offers", async () => {
        const select = wallet(false)
        useCoins.setState({offers: []})
        render(<OfferShelf backend={coins()}/>)
        expect(screen.queryByText(/€|EUR/)).toBeNull()
        fireEvent.click(shekels())
        expect(select).toHaveBeenCalledTimes(1)
        expect(useWallet.getState().dialog).toBe("signIn")
    })
})
