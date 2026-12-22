// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {FakeAccountBackend} from "../../backends/fakeAccountBackend.ts"
import {FAKE_YOU} from "../../backends/fakeAccounts.ts"
import {FakePresenceBackend} from "../../backends/fakePresenceBackend.ts"
import {FakeWallet} from "../../backends/fakeWallet.ts"
import {NoSession} from "../../backends/session.ts"
import {AccountStore} from "../account/accountStore.ts"
import Modal from "../components/Modal.tsx"
import StreakMoment from "../streak/StreakMoment.tsx"
import {BROKEN_REVEAL} from "../../domain/streakMoment.ts"
import {SpendButton} from "./ShekelAmount.tsx"
import WalletLayer from "./WalletLayer.tsx"
import {useWallet} from "./walletStore.ts"

let stop: (() => void) | undefined
afterEach(() => {
    cleanup()
    stop?.()
    vi.useRealTimers()
    vi.restoreAllMocks()
    sessionStorage.clear()
    useWallet.setState(useWallet.getInitialState(), true)
})

async function shop(linked = true, {liveMode = false, topUpsPaused = false, balance = 0, xsollaDemo = undefined as "de" | "tr" | undefined} = {}) {
    const backend = new FakeAccountBackend()
    backend.offerSignIn(["google"])
    if (linked) await backend.completeSignIn("Ana")
    const account = new AccountStore(backend, backend, backend, new NoSession(), {
        navigate: vi.fn(), remember: vi.fn(), claimFlag: vi.fn(), language: {language: "en", picked: false}, optOutOfEmails: vi.fn(),
    })
    await account.load()
    const grant = vi.fn(() => true)
    const presence = new FakePresenceBackend()
    const wallet = new FakeWallet(true, () => FAKE_YOU, grant, undefined, xsollaDemo, presence)
    const charge = vi.spyOn(wallet, "create")
    const spend = vi.spyOn(wallet, "spend")
    if (liveMode || topUpsPaused) {
        const catalog = (await wallet.catalog())!
        vi.spyOn(wallet, "catalog").mockResolvedValue({...catalog, liveMode, topUpsPaused})
        vi.spyOn(wallet, "mine").mockResolvedValue({liveMode, balance, activity: []})
    }
    const navigate = vi.fn()
    await act(async () => { stop = useWallet.getState().serve(wallet, account, navigate) })
    render(<WalletLayer account={account}/>)
    return {account, wallet, charge, spend, grant, navigate, presence, user: userEvent.setup()}
}

const button = (name: string | RegExp) => screen.getByRole("button", {name}) as HTMLButtonElement
const agree = () => screen.getByRole("checkbox") as HTMLInputElement
const open = () => act(async () => useWallet.getState().open())
const broken = {kind: "broken" as const, accountId: FAKE_YOU, from: 9, to: 0, best: 23, freezesHeld: 1}

function expectNoRepairDeadline() {
    expect(screen.queryByRole("timer")).toBeNull()
    expect(screen.queryByText(/^Confirm the repair before/)).toBeNull()
}

describe("Shekels", () => {
    it("keeps a dismissed loss in the wallet and requires a separate spend after topping up", async () => {
        vi.useFakeTimers()
        vi.setSystemTime(new Date("2026-12-22T23:59:50Z"))
        const {charge, spend, presence} = await shop()
        presence.missDays(2)
        const close = vi.fn()
        const loss = render(<StreakMoment moment={broken} play={vi.fn()} onClose={close}/>)
        await act(async () => vi.advanceTimersByTimeAsync(BROKEN_REVEAL.ready * 1000))
        expect(useWallet.getState().repair?.expiresAt).toBe(Date.parse("2026-12-23T00:00:00Z"))
        expect(screen.getByRole("heading", {name: "Save your streak!"})).toBeTruthy()
        expectNoRepairDeadline()
        expect(screen.queryByText(/find this offer again/)).toBeNull()
        expect(screen.queryByRole("button", {name: "Not now"})).toBeNull()
        const restore = () => button("Restore my 9-day streak 15 Shekels")
        expect(restore()).toBeTruthy()
        fireEvent.click(button("Continue without restoring"))
        expect(close).toHaveBeenCalledOnce()
        loss.unmount()
        expect(charge).not.toHaveBeenCalled()
        expect(spend).not.toHaveBeenCalled()

        await open()
        expectNoRepairDeadline()
        await act(async () => restore().click())
        expectNoRepairDeadline()
        fireEvent.click(button(/^Top up 15 Shekels/))
        expectNoRepairDeadline()
        expect(screen.getByText(/confirm the repair on your receipt/)).toBeTruthy()
        fireEvent.click(agree())
        const extended = Date.now() + 30 * 60_000
        await act(async () => button(/Pay.*€0.60/).click())
        expect(charge.mock.calls[0][0]).toMatchObject({sku: "repair", repairDay: "2026-12-22", quantity: 15})
        expect(screen.getByText("Shekels added")).toBeTruthy()
        expect(screen.queryByRole("timer")).toBeNull()
        expect(screen.getByText(/^Confirm the repair before/)).toBeTruthy()
        expect(document.querySelector("time")?.dateTime).toBe(new Date(extended).toISOString())
        expect(restore()).toBeTruthy()
        expect(spend).not.toHaveBeenCalled()
        fireEvent.click(button("OK"))
        await act(async () => vi.advanceTimersByTimeAsync(15_000))

        await open()
        expectNoRepairDeadline()
        expect(useWallet.getState().repair?.expiresAt).toBe(extended)
        await act(async () => restore().click())
        expectNoRepairDeadline()
        expect(agree().checked).toBe(false)
        expect(button(/Spend.*15/).disabled).toBe(true)
        fireEvent.click(agree())
        await act(async () => button(/Spend.*15/).click())
        expect(spend).toHaveBeenCalledOnce()
        expect(spend.mock.calls[0][0]).toMatchObject({sku: "repair", repairDay: "2026-12-22", cost: 15})
        expect(screen.getByText("Streak saved!")).toBeTruthy()
        expect(useWallet.getState().deliveredRepair).toBe(1)
        fireEvent.click(button("OK"))
        await open()
        expect(screen.queryByRole("button", {name: /Restore my/})).toBeNull()
    })

    it("retires the offer at the server deadline even without a visible countdown", async () => {
        vi.useFakeTimers()
        vi.setSystemTime(new Date("2026-12-22T23:59:58Z"))
        const {charge, spend, presence} = await shop()
        presence.missDays(2)
        const close = vi.fn()
        render(<StreakMoment moment={broken} play={vi.fn()} onClose={close}/>)
        await act(async () => vi.advanceTimersByTimeAsync(BROKEN_REVEAL.ready * 1000))
        expect(button(/Restore my/)).toBeTruthy()
        expectNoRepairDeadline()
        await act(async () => vi.advanceTimersByTimeAsync(2_000))
        expect(screen.queryByRole("button", {name: /Restore my/})).toBeNull()
        expect(screen.getByRole("heading", {name: "Streak lost"})).toBeTruthy()
        fireEvent.click(button("OK"))
        expect(close).toHaveBeenCalledOnce()
        expect(charge).not.toHaveBeenCalled()
        expect(spend).not.toHaveBeenCalled()
    })

    it("offers a repair on a verified pack receipt even without a saved selection", async () => {
        const {wallet, user, spend} = await shop()
        const lostOn = new Date().toISOString().slice(0, 10)
        vi.spyOn(wallet, "repair").mockResolvedValue({days: 12, lostOn, expiresAt: Date.now() + 60_000})
        await open()
        await user.click(button(/Add 50/))
        await user.click(agree())
        await user.click(button(/Pay.*€2.00/))
        expect(useWallet.getState().selection).toBeUndefined()
        await user.click(button("Restore my 12-day streak 15 Shekels"))
        expect(agree().checked).toBe(false)
        expect(spend).not.toHaveBeenCalled()
    })

    it("explains an expired repair on the receipt without losing the credit", async () => {
        const {wallet, user, presence, spend} = await shop()
        presence.missDays(2)
        await open()
        await user.click(button(/Restore my/))
        await user.click(button(/^Top up 15 Shekels/))
        await user.click(agree())
        vi.spyOn(wallet, "repair").mockResolvedValue(undefined)
        await user.click(button(/Pay.*€0.60/))
        expect(screen.getByText("This streak can no longer be restored.")).toBeTruthy()
        expect(useWallet.getState().balance).toBe(15)
        expect(spend).not.toHaveBeenCalled()
    })

    it("reopens a delayed repair payment and checks it before offering to spend", async () => {
        vi.useFakeTimers()
        vi.setSystemTime(new Date("2026-12-22T23:59:50Z"))
        const {charge, spend, wallet, presence} = await shop()
        presence.missDays(2)
        const close = vi.fn()
        const loss = render(<StreakMoment moment={broken} play={vi.fn()} onClose={close}/>)
        await act(async () => vi.advanceTimersByTimeAsync(BROKEN_REVEAL.ready * 1000))
        await act(async () => button(/Restore my/).click())
        expect(close).toHaveBeenCalledOnce()
        loss.unmount()
        wallet.respondTopUp("processing")
        fireEvent.click(button(/^Top up 15 Shekels/))
        fireEvent.click(agree())
        await act(async () => button(/Pay.*€0.60/).click())
        expect(screen.getByText("Processing")).toBeTruthy()
        expectNoRepairDeadline()
        fireEvent.click(button("OK"))
        await open()
        await act(async () => button(/Restore my/).click())
        expect(screen.queryByRole("button", {name: /^Top up 15/})).toBeNull()
        expectNoRepairDeadline()
        wallet.settleTopUp("paid")
        await act(async () => button("Check status").click())
        expect(screen.getByText("Shekels added")).toBeTruthy()
        expect(button(/Restore my/)).toBeTruthy()
        expect(charge).toHaveBeenCalledOnce()
        expect(spend).not.toHaveBeenCalled()
    })

    it("keeps public packs visible while a balance read stalls or fails, and unlocks them after retry", async () => {
        const {user, wallet, charge} = await shop(true, {liveMode: true, balance: 20})
        let fail!: (error: Error) => void
        vi.mocked(wallet.mine).mockImplementationOnce(() => new Promise<never>((_, reject) => { fail = reject }))
            .mockResolvedValueOnce({liveMode: true, balance: 12, activity: []})

        await open()
        const dialog = within(screen.getByRole("dialog", {name: "Shekels"}))
        const packs = () => dialog.getAllByRole<HTMLButtonElement>("button", {name: /^Add /})
        expect(dialog.getByRole("status")).toBeTruthy()
        expect(packs()).toHaveLength(5)
        expect(packs().every(pack => pack.disabled)).toBe(true)
        expect(dialog.queryByRole("img", {name: "20 Shekels"})).toBeNull()
        expect(dialog.getByRole<HTMLButtonElement>("button", {name: "Recent activity"}).disabled).toBe(true)

        await act(async () => fail(new Error("balance read failed")))
        expect(dialog.getByRole("alert")).toBeTruthy()
        expect(packs()).toHaveLength(5)
        expect(packs().every(pack => pack.disabled)).toBe(true)
        const {catalog, choose} = useWallet.getState()
        act(() => choose(catalog!.packs[0]))
        expect(useWallet.getState().dialog).toBe("wallet")
        expect(dialog.queryByRole("img", {name: "20 Shekels"})).toBeNull()
        await user.click(packs()[0])
        expect(screen.queryByRole("checkbox")).toBeNull()
        expect(charge).not.toHaveBeenCalled()

        await user.click(dialog.getByRole("button", {name: "Try again"}))
        expect(dialog.getByRole("img", {name: "12 Shekels"})).toBeTruthy()
        expect(dialog.queryByRole("alert")).toBeNull()
        expect(packs().every(pack => !pack.disabled)).toBe(true)
        expect(dialog.getByRole<HTMLButtonElement>("button", {name: "Recent activity"}).disabled).toBe(false)
    })

    it("offers card, paysafecard and phone credit, names Xsolla as the seller, and sends the method", async () => {
        const {user, charge, navigate} = await shop(true, {xsollaDemo: "de"})
        await open()
        await user.click(button(/Add 50/))
        expect(screen.getByRole("radio", {name: "Card"})).toHaveProperty("checked", true)
        expect(screen.queryByText(/Xsolla sells you this top-up/)).toBeNull()
        await user.click(screen.getByRole("radio", {name: "paysafecard"}))
        expect(screen.getByText(/Xsolla sells you this top-up/)).toBeTruthy()
        expect(screen.getByRole("radio", {name: "Phone credit"})).toBeTruthy()
        expect(agree()).toHaveProperty("checked", false)
        await user.click(agree())
        charge.mockImplementationOnce(async request => ({id: "order", operationId: request.operationId, sku: "", quantity: 50, cents: 200,
            state: "pending", balance: 0, liveMode: false, method: "paysafecard",
            url: "https://sandbox-secure.xsolla.com/paystation4/?token=sample"}))
        await user.click(button(/Pay.*€2.00/))
        expect(charge).toHaveBeenCalledOnce()
        expect(charge.mock.calls[0][0]).toMatchObject({method: "paysafecard", quantity: 50, cents: 200, liveMode: false})
        expect(navigate).toHaveBeenCalledWith("https://sandbox-secure.xsolla.com/paystation4/?token=sample")
    })

    it("unchecks consent on a method change and offers no phone credit above 125 Shekels", async () => {
        const {user, charge} = await shop(true, {xsollaDemo: "de"})
        await open()
        await user.click(button(/Add 125/))
        await user.click(screen.getByRole("radio", {name: "paysafecard"}))
        await user.click(agree())
        await user.click(screen.getByRole("radio", {name: "Phone credit"}))
        expect(agree()).toHaveProperty("checked", false)
        await user.click(agree())
        await user.click(button(/Pay.*€4.00/))
        expect(charge.mock.calls[0][0]).toMatchObject({method: "phoneCredit", quantity: 125, cents: 400})

        await act(async () => useWallet.getState().close())
        await open()
        await user.click(button(/Add 350/))
        expect(screen.getByRole("radio", {name: "paysafecard"})).toBeTruthy()
        expect(screen.queryByRole("radio", {name: "Phone credit"})).toBeNull()
    })

    it("shows no choice for the 3,000 pack or a country without a card-free method", async () => {
        const {user} = await shop(true, {xsollaDemo: "de"})
        await open()
        await user.click(button(/Add 3,000/))
        expect(screen.queryByRole("radio")).toBeNull()
        expect(screen.queryByText(/Xsolla/)).toBeNull()
        cleanup()
        useWallet.setState(useWallet.getInitialState(), true)
        stop?.()
        await shop(true)
        await open()
        await user.click(button(/Add 50/))
        expect(screen.queryByRole("radio")).toBeNull()
    })

    it("opens only the live Pay Station for a live order", async () => {
        const {user, charge, navigate} = await shop(true, {liveMode: true, xsollaDemo: "de"})
        await open()
        await user.click(button(/Add 50/))
        await user.click(screen.getByRole("radio", {name: "paysafecard"}))
        await user.click(agree())
        charge.mockImplementationOnce(async request => ({id: "order", operationId: request.operationId, sku: "", quantity: 50, cents: 200,
            state: "pending", balance: 0, liveMode: true, method: "paysafecard",
            url: "https://sandbox-secure.xsolla.com/paystation4/?token=sample"}))
        await user.click(button(/Pay.*€2.00/))
        expect(navigate).not.toHaveBeenCalled()
        expect(useWallet.getState().error).toBe("unconfirmed")

        await act(async () => useWallet.getState().close())
        await open()
        await user.click(button(/Add 50/))
        await user.click(screen.getByRole("radio", {name: "paysafecard"}))
        await user.click(agree())
        charge.mockImplementationOnce(async request => ({id: "order2", operationId: request.operationId, sku: "", quantity: 50, cents: 200,
            state: "pending", balance: 0, liveMode: true, method: "paysafecard",
            url: "https://secure.xsolla.com/paystation4/?token=sample"}))
        await user.click(button(/Pay.*€2.00/))
        expect(navigate).toHaveBeenCalledWith("https://secure.xsolla.com/paystation4/?token=sample")
    })

    it("hides top-up methods while funding is paused", async () => {
        await shop(true, {topUpsPaused: true, xsollaDemo: "de"})
        await open()
        expect(screen.getByText(/Top-ups are paused/)).toBeTruthy()
        expect(screen.queryByRole("button", {name: /^Add /})).toBeNull()
        expect(screen.queryByRole("radio")).toBeNull()
    })

    it("refuses a Pay Station page outside Xsolla's exact origin", async () => {
        const {user, charge, navigate} = await shop(true, {xsollaDemo: "de"})
        await open()
        await user.click(button(/Add 50/))
        await user.click(screen.getByRole("radio", {name: "paysafecard"}))
        await user.click(agree())
        charge.mockImplementationOnce(async request => ({id: "order", operationId: request.operationId, sku: "", quantity: 50, cents: 200,
            state: "pending", balance: 0, liveMode: false, method: "paysafecard",
            url: "https://sandbox-secure.xsolla.com.evil/paystation4/?token=sample"}))
        await user.click(button(/Pay.*€2.00/))
        expect(charge).toHaveBeenCalledOnce()
        expect(navigate).not.toHaveBeenCalled()
        expect(useWallet.getState().error).toBe("unconfirmed")
    })

    it("asks the signed-in buyer to approve both real amounts and links to the Shekel terms", async () => {
        const {account, user, wallet, charge, spend} = await shop(false, {liveMode: true})
        await open()
        expect(screen.getByText("Top-ups cost real money")).toBeTruthy()
        expect(screen.queryByText(/No real charge/)).toBeNull()
        await user.click(button(/Add 3,000/))
        expect(screen.queryByRole("checkbox", {name: /I agree to pay/})).toBeNull()
        await act(async () => account.completeSignIn("Ana", "state"))
        const consent = screen.getByRole("checkbox", {name: /I agree to pay €60.00 once for 3,000 Shekels/})
        expect(button(/Pay.*€60.00/).disabled).toBe(true)
        for (const [name, path] of [["Terms of sale", "/sale#shekels"], ["Refunds", "/refunds#shekels"]]) {
            const link = screen.getByRole("link", {name})
            expect(link.getAttribute("href")).toBe(path)
            expect(link.getAttribute("target")).toBe("_blank")
            expect(link.getAttribute("rel")).toBe("noopener noreferrer")
        }
        expect(charge).not.toHaveBeenCalled()
        await user.click(consent)
        charge.mockImplementationOnce(async ({operationId, quantity, cents}) => ({
            operationId, id: crypto.randomUUID(), quantity, cents, sku: "", state: "paid", balance: quantity, liveMode: true,
        }))
        vi.mocked(wallet.mine).mockResolvedValue({liveMode: true, balance: 3000, activity: []})
        await user.click(button(/Pay.*€60.00/))
        expect(charge).toHaveBeenCalledOnce()
        expect(charge.mock.calls[0][0]).toMatchObject({liveMode: true, startsNow: true, quantity: 3000, cents: 6000})
        expect(screen.getByText("Shekels added")).toBeTruthy()
        expect(screen.queryByText(/No real charge/)).toBeNull()
        expect(spend).not.toHaveBeenCalled()
    })

    it("draws a Shekel price in the Shekels' colour, never the euros' blue", async () => {
        await shop()
        render(<SpendButton sku="nameplate.solar" label="Sunwing"/>)
        const price = button("Buy Sunwing for 75 Shekels")
        expect(price.classList.contains("button-shekels")).toBe(true)
        expect(price.classList.contains("button-euros")).toBe(false)
    })

    it("requires fresh consent for a real shortfall even if the earlier test quote was identical", async () => {
        const {user, charge, spend} = await shop()
        render(<SpendButton sku="nameplate.solar" label="Sunwing"/>)
        await user.click(button("Buy Sunwing for 75 Shekels"))
        await user.click(button(/^Top up 75 Shekels/))
        await user.click(agree())
        expect(button(/Pay.*€2.67/).disabled).toBe(false)
        const previous = useWallet.getState()
        act(() => useWallet.setState({catalog: {...previous.catalog!, liveMode: true}}))
        expect(screen.queryByText(/No real charge/)).toBeNull()
        expect(screen.getByRole("checkbox", {name: /I agree to pay €2.67 once for 75 Shekels/})).toHaveProperty("checked", false)
        expect(button(/Pay.*€2.67/).disabled).toBe(true)
        act(() => previous.confirm(previous))
        expect(charge).not.toHaveBeenCalled()
        expect(spend).not.toHaveBeenCalled()
    })

    it("keeps a paused live wallet readable, checks orders and allows only funded item purchases", async () => {
        const {user, wallet, charge, spend} = await shop(true, {liveMode: true, topUpsPaused: true, balance: 20})
        const payment = {id: crypto.randomUUID(), operationId: crypto.randomUUID(), sku: "", cents: 200}
        vi.mocked(wallet.mine).mockResolvedValue({
            liveMode: true, balance: 20, activity: [{...payment, state: "pending", at: 1, delta: 0}],
        })
        const check = vi.spyOn(wallet, "topUp").mockResolvedValue({...payment, quantity: 50, state: "expired", liveMode: true, balance: 20})
        await open()
        expect(screen.getByText(/Top-ups are paused/)).toBeTruthy()
        expect(screen.getByRole("img", {name: "20 Shekels"})).toBeTruthy()
        expect(screen.queryByRole("button", {name: /^Add /})).toBeNull()
        await user.click(button("Recent activity"))
        await user.click(button("Check status"))
        expect(check).toHaveBeenCalledOnce()
        expect(screen.getByText("Expired")).toBeTruthy()
        expect(screen.queryByText(/No real charge/)).toBeNull()
        await user.click(button("OK"))
        render(<><SpendButton sku="frame.orbit" label="Orbit"/><SpendButton sku="freeze" label="Streak freeze"/></>)
        await user.click(button("Buy Orbit for 75 Shekels"))
        expect(screen.getByText(/Top-ups are paused/)).toBeTruthy()
        expect(screen.queryByRole("button", {name: /Top up|See all packs/})).toBeNull()
        expect(screen.queryByRole("checkbox")).toBeNull()
        await user.click(button("Close"))
        await user.click(button("Buy Streak freeze for 5 Shekels"))
        expect(screen.getByRole("dialog").textContent).not.toMatch(/€|No real charge/)
        expect(agree().checked).toBe(false)
        await user.click(agree())
        spend.mockImplementationOnce(async request => ({
            ...request, id: crypto.randomUUID(), state: "delivered", balance: 15,
        }))
        await user.click(button(/Spend.*5/))
        expect(spend.mock.calls[0][0]).toMatchObject({liveMode: true, startsNow: true, cost: 5, sku: "freeze"})
        expect(screen.getByText("Purchase complete")).toBeTruthy()
        expect(charge).not.toHaveBeenCalled()
    })

    it("uses the receipt mode after the store closes and shows no test promise before verification", async () => {
        await shop()
        act(() => useWallet.setState({mode: "direct", catalog: undefined, dialog: "result", busy: true}))
        expect(screen.queryByText(/No real charge/)).toBeNull()
        act(() => useWallet.setState({
            busy: false,
            topUp: {liveMode: true, id: "receipt", operationId: "op", sku: "", state: "reversed",
                balance: 0, quantity: 50, cents: 200, revokedShekels: 50, refundedCents: 200},
        }))
        expect(screen.getByText("Top-ups cost real money")).toBeTruthy()
        expect(screen.getByText("Refunds")).toBeTruthy()
        expect(screen.queryByText(/No real charge/)).toBeNull()
    })

    it("lets a guest compare all the packs and sign in without agreeing to pay", async () => {
        const {user, account, charge, spend} = await shop(false)
        await open()
        expect(screen.getAllByRole("button", {name: /^Add /}).map(b => b.getAttribute("aria-label"))).toEqual([
            "Add 50 Shekels for €2.00", "Add 125 Shekels for €4.00", "Add 350 Shekels for €9.80",
            "Add 1,000 Shekels for €24.00", "Add 3,000 Shekels for €60.00",
        ])
        for (const [quantity, unit, saving] of [
            ["50", "€0.04", ""], ["125", "€0.032", "20%"], ["350", "€0.028", "30%"],
            ["1,000", "€0.024", "40%"], ["3,000", "€0.02", "50%"],
        ]) {
            const price = unit + " per Shekel"
            const description = saving ? `${price} ${saving} less per Shekel than the pack of 50` : price
            const pack = screen.getByRole("button", {name: new RegExp("^Add " + quantity + " "), description})
            expect(within(pack).getByText(price)).toBeTruthy()
            expect(pack.querySelector(".wallet-pack-rate bdi")?.textContent).toBe(saving ? "-" + saving : undefined)
        }
        expect(screen.queryByText("Balance")).toBeNull()
        await user.click(button(/Add 3,000/))
        expect(button("Sign in with Google")).toBeTruthy()
        await act(async () => account.completeSignIn("Ana", "state"))
        expect(screen.getByText("Test shop · No real charge")).toBeTruthy()
        expect(screen.getByText("€0.02 per Shekel")).toBeTruthy()
        expect(screen.getByText("50% less per Shekel than the pack of 50")).toBeTruthy()
        expect(agree().checked).toBe(false)
        expect(button(/Pay.*€60.00/).disabled).toBe(true)
        expect(charge).not.toHaveBeenCalled()
        expect(spend).not.toHaveBeenCalled()
    })

    it("shows excess at the minimum top-up, then requires a separate spend with a fresh check", async () => {
        const {user, charge, spend, grant} = await shop()
        const delivered = vi.fn()
        render(<SpendButton sku="freeze" label="Streak freeze" onDelivered={delivered}/>)
        await user.click(button("Buy Streak freeze for 5 Shekels"))
        const topUpButton = button("Top up 15 Shekels €0.60")
        expect(screen.getByRole("dialog").textContent?.replace(topUpButton.textContent ?? "", "")).not.toContain("€")
        expect(screen.getByText(/You need/).textContent).toContain("5")
        expect(button("See all packs")).toBeTruthy()
        await user.click(button(/^Top up 15 Shekels/))
        expect(screen.getByText("Left after buying Streak freeze").parentElement?.textContent).toContain("10")
        expect(screen.getByText(/This only adds Shekels/)).toBeTruthy()
        await user.click(agree())
        await user.click(button("Back"))
        await user.click(button(/^Top up 15 Shekels/))
        expect(button(/Pay.*€0.60/).disabled).toBe(true)
        await user.click(agree())
        await user.click(button(/Pay.*€0.60/))
        expect(charge).toHaveBeenCalledOnce()
        expect(screen.getByText("Shekels added")).toBeTruthy()
        expect(screen.getByText("€0.60")).toBeTruthy()
        expect(spend).not.toHaveBeenCalled()
        expect(delivered).not.toHaveBeenCalled()

        await user.click(button("Streak freeze 5 Shekels"))
        expect(spend).not.toHaveBeenCalled()
        expect(screen.getByRole("dialog").textContent).not.toContain("€")
        expect(screen.getByText("Balance after").textContent).toContain("10")
        expect(agree().checked).toBe(false)
        expect(button(/Spend.*5/).disabled).toBe(true)
        await user.click(agree())
        await user.click(button(/Spend.*5/))
        expect(spend).toHaveBeenCalledOnce()
        expect(screen.getByText("Purchase complete")).toBeTruthy()
        expect(screen.getByRole("dialog").textContent).not.toContain("€")
        expect(grant).toHaveBeenCalledOnce()
        expect(delivered).toHaveBeenCalledOnce()

        await user.click(button("OK"))
        await open()
        await user.click(button("Recent activity"))
        const [purchase, topUp] = screen.getAllByRole("listitem")
        expect(purchase.textContent).toContain("Streak freeze")
        expect(purchase.textContent).not.toContain("€")
        expect(topUp.textContent).toContain("€0.60")
        expect(topUp.textContent).toContain("Top up")
    })

    it("holds focus above the calling dialog and returns it without closing the caller", async () => {
        const {user} = await shop()
        const close = vi.fn()
        render(<Modal title="Collection" onClose={close}>
            <SpendButton sku="frame.orbit" label="Orbit"/>
        </Modal>)
        const opener = button("Buy Orbit for 75 Shekels")
        await user.click(opener)
        const wallet = screen.getByRole("dialog", {name: "Get Shekels"})
        const first = within(wallet).getByRole("button", {name: "Close"})
        const last = within(wallet).getByRole("button", {name: "See all packs"})
        first.focus()
        await user.tab({shift: true})
        expect(document.activeElement).toBe(last)
        await user.tab()
        expect(document.activeElement).toBe(first)
        fireEvent.keyDown(document, {key: "Escape"})
        expect(close).not.toHaveBeenCalled()
        expect(document.activeElement).toBe(opener)
        expect(screen.getByRole("dialog", {name: "Collection"})).toBeTruthy()
    })

    it("retires the exact quote when a balance refresh changes the gap", async () => {
        const {user, charge} = await shop()
        render(<SpendButton sku="nameplate.solar" label="Sunwing"/>)
        await user.click(button("Buy Sunwing for 75 Shekels"))
        await user.click(button(/^Top up 75 Shekels/))
        expect(button(/Pay.*€2.67/).disabled).toBe(true)
        await user.click(agree())
        act(() => useWallet.setState({balance: 25}))
        expect(screen.getByRole("alert").textContent).toBe("The price changed")
        expect(screen.queryByRole("checkbox")).toBeNull()
        await user.click(button("Back"))
        const topUp = button("Top up 50 Shekels €2.00")
        expect(screen.getByRole("dialog").textContent?.replace(topUp.textContent ?? "", "")).not.toContain("€")
        await user.click(topUp)
        expect(button(/Pay.*€2.00/).disabled).toBe(true)
        expect(charge).not.toHaveBeenCalled()
    })

    it("reads a pending top-up again without starting another payment", async () => {
        const {user, wallet, charge} = await shop()
        wallet.respondTopUp("processing")
        await open()
        await user.click(button(/Add 350/))
        await user.click(agree())
        await user.click(button(/Pay.*€9.80/))
        expect(screen.getByText("Processing")).toBeTruthy()
        expect(screen.queryByText("Shekels added")).toBeNull()
        await user.click(button("OK"))
        await open()
        await user.click(button("Recent activity"))
        wallet.settleTopUp("failed")
        await user.click(button("Check status"))
        expect(screen.getByText("Failed")).toBeTruthy()
        expect(screen.queryByText("Shekels added")).toBeNull()
        expect(charge).toHaveBeenCalledOnce()
    })

    it("resets consent when the balance changes and never quotes euros for flag time", async () => {
        const {user, wallet, spend} = await shop()
        await wallet.create({quantity: 3000, cents: 6000, operationId: crypto.randomUUID(), startsNow: true, liveMode: false})
        render(<SpendButton sku="flag.year" label="1 year for Bavaria" target={{kind: "submission", id: "bavaria"}}/>)
        await user.click(button("Buy 1 year for Bavaria for 3,000 Shekels"))
        expect(screen.getByRole("dialog").textContent).not.toContain("€")
        expect(screen.getByText("Balance after").textContent).toContain("0")
        expect(screen.queryByRole("link")).toBeNull()
        await user.click(agree())
        act(() => useWallet.setState({balance: 3025}))
        expect(agree().checked).toBe(false)
        expect(button(/Spend.*3,000/).disabled).toBe(true)
        expect(spend).not.toHaveBeenCalled()
    })

    it("keeps earlier receipt checks in direct mode and never treats a cancelled return as proof", async () => {
        const {user, charge} = await shop()
        const retry = vi.fn()
        act(() => useWallet.setState({
            mode: "direct", dialog: "result", cancelled: true, retry, canRetry: true,
            topUp: {liveMode: false, id: "checkout", operationId: "op", sku: "", state: "pending", balance: 0, quantity: 50, cents: 200},
        }))
        expect(screen.getByText(/You left checkout/)).toBeTruthy()
        expect(screen.queryByText("Shekels added")).toBeNull()
        await user.click(button("Check status"))
        expect(retry).toHaveBeenCalledOnce()
        expect(charge).not.toHaveBeenCalled()
        act(() => useWallet.setState({error: "unconfirmed"}))
        expect(screen.getByRole("alert").textContent).toContain("couldn’t verify")
        expect(screen.queryByText("Failed")).toBeNull()
    })

    it.each([
        {state: "paid", revokedShekels: 50, refundedCents: 190, net: "€7.60", refund: "€1.90"},
        {state: "reversed", revokedShekels: 250, refundedCents: 950, net: "€0.00", refund: "€9.50"},
    ] as const)("keeps the original net total and refund for a retired pack in a $state receipt and history", async row => {
        const {user} = await shop()
        const {state, revokedShekels, refundedCents, net, refund} = row
        const order = {liveMode: false, id: "receipt", operationId: "operation", sku: "flag.month", state, revokedShekels, refundedCents}
        const check = () => {
            expect(screen.getByText("Net total")).toBeTruthy()
            expect(screen.getByText(net)).toBeTruthy()
            expect(screen.getByText(refund)).toBeTruthy()
            expect(screen.getByRole("img", {name: `${250 - revokedShekels} Shekels`})).toBeTruthy()
            expect(screen.getByText("Refunds").parentElement?.textContent).toContain(`-${revokedShekels}`)
        }
        act(() => useWallet.setState({dialog: "result", topUp: {...order, balance: 12, quantity: 250, cents: 950}}))
        check()
        act(() => useWallet.setState({
            dialog: "wallet", balance: 12, activity: [{...order, delta: 250 - revokedShekels, cents: 950 - refundedCents, at: 1}],
        }))
        await user.click(button("Recent activity"))
        check()
    })

    it("shows a gift as a credit without a purchase or payment receipt", async () => {
        const {user} = await shop()
        act(() => useWallet.setState({
            dialog: "wallet", balance: 125, activity: [
                {id: "one", operationId: "one", sku: "wallet.gift", state: "delivered", delta: 125, cents: 0, at: 1},
            ],
        }))
        await user.click(button("Recent activity"))
        const gift = screen.getByRole("listitem")
        expect(within(gift).getByText("Gift")).toBeTruthy()
        expect(within(gift).getByText("Shekels added")).toBeTruthy()
        expect(within(gift).getByRole("img", {name: "125 Shekels"}).textContent).toBe("+125")
        expect(gift.textContent).not.toContain("€")
        expect(within(gift).queryByRole("button")).toBeNull()
    })

    it("shows the original amount of a returned spend unsigned and leaves the amount blank when unknown", async () => {
        const {user} = await shop()
        const refund = {state: "refunded", delta: 0, cents: 0, at: 1} as const
        act(() => useWallet.setState({
            dialog: "wallet", activity: [
                {...refund, id: "one", operationId: "a", sku: "flag.week", returnedShekels: 100},
                {...refund, id: "two", operationId: "b", sku: "freeze"},
            ],
        }))
        await user.click(button("Recent activity"))
        const [flag, freeze] = screen.getAllByRole("listitem")
        expect(within(flag).getByRole("img", {name: "100 Shekels"}).textContent).toBe("100")
        expect(within(freeze).queryByRole("img")).toBeNull()
        expect(screen.getAllByText("Shekels returned")).toHaveLength(2)
        expect(screen.getByRole("dialog").textContent).not.toContain("€")
    })
})
