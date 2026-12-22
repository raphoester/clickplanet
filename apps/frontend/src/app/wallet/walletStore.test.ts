// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FakeWallet} from "../../backends/fakeWallet.ts"
import type {ShopReport} from "../../backends/journeyBackend.ts"
import {type Wallet, WalletRefused} from "../../backends/wallet.ts"
import type {TopUp, WalletSpend} from "../../domain/wallet.ts"
import type {AccountState} from "../account/accountStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {reportShopTo} from "../shop/journey.ts"
import {rememberWalletVisit, savedRecovery, saveRecovery, visitFromWallet, type WalletVisit, withoutWalletReturn} from "./walletReturn.ts"
import {useWallet} from "./walletStore.ts"

const wallet = useWallet.getState
const confirm = () => wallet().confirm(wallet())
const frame = {sku: "frame.orbit", label: "Orbit"}
const freeze = {sku: "freeze", label: "Freeze"}
const flag = {sku: "flag.week", label: "A week", target: {kind: "flag", flag: "r-ana"} as const}
const pack = {quantity: 350, cents: 980}
const tick = () => vi.advanceTimersByTimeAsync(0)
const page = (params = "") => new URL("https://game.test/play" + params)
let stop: (() => void) | undefined

function setup(id: string | undefined = "ana", xsollaDemo?: "de" | "tr") {
    const listeners = new Set<() => void>()
    let state: AccountState
    let current: string | undefined = id
    function signIn(next?: string) {
        current = next
        state = {kind: "ready", offered: ["google"], accountId: next, me: {linked: next ? ["google"] : []}}
        listeners.forEach(fn => fn())
    }
    signIn(id)
    const account = {
        state: () => state, load: vi.fn(async () => signIn(current)),
        subscribe: (fn: () => void) => {
            listeners.add(fn)
            return () => { listeners.delete(fn) }
        },
    }
    const grant = vi.fn<ConstructorParameters<typeof FakeWallet>[2]>(() => true)
    const server = new FakeWallet(true, () => current, grant, () => wallet().refresh(), xsollaDemo)
    // Keep an in-memory server across page loads but exercise the real tab recovery path.
    const backend: Wallet = {
        catalog: vi.fn(() => server.catalog()),
        mine: vi.fn(() => server.mine()),
        repair: vi.fn(() => server.repair()),
        create: vi.fn(terms => server.create(terms)),
        topUp: vi.fn(order => server.topUp(order)),
        spend: vi.fn(terms => server.spend(terms)),
        receipt: vi.fn(operation => server.receipt(operation)),
    }
    const navigate = vi.fn()
    const reports: ShopReport[] = []
    reportShopTo(async report => { reports.push(report) })
    async function start(visit?: WalletVisit) {
        stop?.()
        stop = wallet().serve(backend, account, navigate, visit)
        await tick()
    }
    async function fund() {
        await server.create({...pack, operationId: crypto.randomUUID(), startsNow: true, liveMode: false})
    }
    async function live(balance = 0, topUpsPaused = false) {
        const catalog = {...(await server.catalog())!, liveMode: true, topUpsPaused}
        vi.mocked(backend.catalog).mockResolvedValue(catalog)
        vi.mocked(backend.mine).mockResolvedValue({balance, liveMode: true, activity: []})
        return catalog
    }
    async function buy(selection: typeof frame) {
        wallet().select(selection)
        await tick()
        confirm()
        await tick()
    }
    return {account, signIn, grant, server, backend, reports, navigate, start, fund, buy, live}
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
    stop?.()
    stop = undefined
    vi.useRealTimers()
    vi.restoreAllMocks()
    reportShopTo(undefined)
    sessionStorage.clear()
    useWallet.setState(useWallet.getInitialState(), true)
})

describe("wallet mode, identity and guest intent", () => {
    it("keeps an Xsolla choice on the reviewed request and checks the pending order without creating a second one", async () => {
        const {backend, server, start} = setup("ana", "de")
        server.respondTopUp("processing")
        await start()
        await tick()
        wallet().open()
        await tick()
        wallet().choose({quantity: 50, cents: 200})
        wallet().chooseMethod("paysafecard")
        expect(wallet()).toMatchObject({dialog: "topUp", method: "paysafecard", quote: {quantity: 50, cents: 200}})
        confirm()
        await tick()
        expect(backend.create).toHaveBeenCalledOnce()
        expect(vi.mocked(backend.create).mock.calls[0][0]).toMatchObject({method: "paysafecard", quantity: 50, cents: 200})
        expect(savedRecovery("ana", false).payment?.method).toBe("paysafecard")
        wallet().retry()
        await tick()
        expect(backend.create).toHaveBeenCalledOnce()
        expect(backend.topUp).toHaveBeenCalledOnce()
        expect(wallet().topUp).toMatchObject({method: "paysafecard", state: "processing"})
    })

    it("keeps checking its own order when the server names a method this tab does not know", async () => {
        const {backend, server, start} = setup("ana", "de")
        server.respondTopUp("processing")
        await start()
        await tick()
        wallet().open()
        await tick()
        wallet().choose({quantity: 50, cents: 200})
        wallet().chooseMethod("paysafecard")
        confirm()
        await tick()
        const created = wallet().topUp
        expect(created).toBeDefined()
        vi.mocked(backend.topUp).mockResolvedValueOnce({...created!, method: "unknown"})
        wallet().retry()
        await tick()
        expect(wallet().topUp).toMatchObject({id: created!.id, method: "unknown", state: "processing"})
        expect(savedRecovery("ana", false).payment?.id).toBe(created!.id)
    })

    it("restores only a matching sign-in choice, never the consent or an earlier no-charge prompt", async () => {
        const {backend, start, signIn, live} = setup()
        signIn()
        await start()
        wallet().open()
        wallet().choose(pack)
        const test = visitFromWallet(page(), true)
        expect(test).toMatchObject({signIn: true, liveMode: false, quote: pack})
        rememberWalletVisit({signIn: true, liveMode: false, quote: {quantity: 50, cents: 200}, method: "paysafecard"})
        expect(visitFromWallet(page(), true)?.method).toBe("paysafecard")
        stop?.()
        stop = undefined
        signIn("ana")
        await live()
        await start(test)
        expect(wallet()).toMatchObject({dialog: undefined, quote: undefined, selection: undefined})
        rememberWalletVisit({signIn: true, quote: pack})
        expect(visitFromWallet(page(), true)).toBeUndefined()
        signIn()
        wallet().select(frame)
        const intent = visitFromWallet(page(), true)
        expect(intent).toMatchObject({signIn: true, selection: frame, liveMode: true})
        signIn("ana")
        await tick()
        expect(wallet()).toMatchObject({dialog: "spend", selection: frame})
        await start({...intent, selection: undefined, quote: pack})
        expect(wallet()).toMatchObject({dialog: "topUp", quote: pack})
        await live(0, true)
        await start({...intent, selection: undefined, quote: pack})
        expect(wallet()).toMatchObject({dialog: "wallet", quote: undefined})
        expect(backend.create).not.toHaveBeenCalled()
        expect(backend.spend).not.toHaveBeenCalled()
    })

    it("keeps a voucher choice across sign-in and recovery, and drops a method this tab does not know", () => {
        rememberWalletVisit({signIn: true, liveMode: false, quote: {quantity: 50, cents: 200}, method: "paysafecard"})
        expect(visitFromWallet(page(), true)).toMatchObject({signIn: true, method: "paysafecard"})
        rememberWalletVisit({signIn: true, liveMode: false, quote: {quantity: 50, cents: 200}, method: "mobileBill" as "card"})
        expect(visitFromWallet(page(), true)).toBeUndefined()
        const operationId = crypto.randomUUID()
        saveRecovery("ana", {payment: {operationId, liveMode: false, quantity: 50, cents: 200, method: "epin"}})
        expect(savedRecovery("ana", false).payment).toMatchObject({operationId, method: "epin"})
        saveRecovery("ana", {payment: {operationId, liveMode: false, quantity: 50, cents: 200}})
        expect(savedRecovery("ana", false).payment).toMatchObject({method: "card"})
    })

    it("strips the parameters Pay Station adds to the return address", () => {
        const id = crypto.randomUUID()
        const back = new URL(`https://clickplanet.lol/play?order=${id}&shekels=paid&user_id=${id}&status=done&invoice_id=42&lang=pl`)
        expect(visitFromWallet(back, false)).toMatchObject({id, cancelled: false})
        expect(withoutWalletReturn(back).search).toBe("?lang=pl")
    })

    it("keeps mismatched private balances and their activity out of the shop", async () => {
        const {start, backend, live, fund} = setup()
        await fund()
        const wrong = await backend.mine()
        await live()
        vi.mocked(backend.mine).mockResolvedValue(wrong)
        await start()
        wallet().select(freeze)
        await tick()
        expect(wallet()).toMatchObject({balance: undefined, readError: true, activity: []})
        confirm()
        expect(backend.spend).not.toHaveBeenCalled()
    })

    it("discards saved test and legacy operations instead of reusing them for a live purchase", async () => {
        const {backend, start, live, buy} = setup()
        const spend = {operationId: crypto.randomUUID(), liveMode: false, selection: freeze, cost: 5}
        const payment = {operationId: crypto.randomUUID(), liveMode: false, ...pack}
        saveRecovery("ana", {spend, payment, retries: [spend]})
        expect(savedRecovery("ana", true)).toEqual({retries: []})
        const legacy = {operationId: spend.operationId, selection: freeze, cost: 5}
        sessionStorage.setItem("clickplanet-wallet-ana", JSON.stringify({
            until: Date.now() + 60_000,
            value: {spend: legacy, retries: [legacy], payment: {operationId: payment.operationId, ...pack}},
        }))
        expect(savedRecovery("ana", true)).toEqual({retries: []})
        saveRecovery("ana", {spend, payment, retries: [spend]})
        await live(350)
        await start()
        expect(wallet()).toMatchObject({dialog: undefined, pendingFreeze: false})
        expect(backend.receipt).not.toHaveBeenCalled()
        expect(backend.topUp).not.toHaveBeenCalled()
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        await tick()
        expect(vi.mocked(backend.create).mock.calls[0][0].operationId).not.toBe(payment.operationId)
        await buy(freeze)
        expect(vi.mocked(backend.spend).mock.calls[0][0].operationId).not.toBe(spend.operationId)
    })

    it("keeps actions closed until a successful catalog read, allows a retry and respects direct mode", async () => {
        const {backend, start} = setup()
        vi.mocked(backend.catalog).mockRejectedValueOnce(new Error())
        const started = start()
        expect(wallet().mode).toBe("loading")
        await started
        expect(wallet().mode).toBe("error")
        wallet().select(freeze)
        confirm()
        expect(backend.mine).not.toHaveBeenCalled()
        wallet().refresh()
        await tick()
        expect(wallet()).toMatchObject({mode: "shekels", balance: 0})
        vi.mocked(backend.catalog).mockResolvedValueOnce(undefined)
        await start()
        expect(wallet()).toMatchObject({mode: "direct", balance: undefined})
        expect(backend.spend).not.toHaveBeenCalled()
    })

    it("lets a guest browse and restores the chosen pack after sign-in without charging", async () => {
        const {backend, start, signIn, reports} = setup()
        signIn()
        await start()
        wallet().open()
        expect(wallet().dialog).toBe("wallet")
        expect(wallet().catalog?.packs).toHaveLength(5)
        expect(backend.mine).not.toHaveBeenCalled()
        wallet().choose(pack)
        expect(wallet().dialog).toBe("signIn")
        const visit = visitFromWallet(page(), true)
        expect(visit).toMatchObject({signIn: true, quote: pack})
        stop?.()
        stop = undefined
        signIn("ana")
        await start(visit)
        expect(wallet()).toMatchObject({dialog: "topUp", quote: pack, balance: 0})
        expect(visitFromWallet(page(), true)).toBeUndefined()
        expect(backend.create).not.toHaveBeenCalled()
        expect(reports.map(({event}) => event)).toEqual(["visit", "intent", "auth_required", "auth_return"])
    })

    it("reopens the pack list after sign-in when a familiar quantity has a new charge", async () => {
        const {backend, start} = setup()
        const stale = {quantity: 1000, cents: 3400}
        await start({signIn: true, liveMode: false, quote: stale})
        expect(wallet()).toMatchObject({dialog: "wallet", quote: undefined})
        wallet().choose(stale)
        confirm()
        expect(backend.create).not.toHaveBeenCalled()
        wallet().choose({quantity: 1000, cents: 2400})
        expect(wallet()).toMatchObject({dialog: "topUp", quote: {quantity: 1000, cents: 2400}})
        expect(backend.create).not.toHaveBeenCalled()
    })

    it("keeps in-page guest intent, records the pack list from a shortfall, and ignores forged choices", async () => {
        const {backend, start, signIn, reports} = setup()
        signIn()
        await start()
        wallet().select(freeze)
        signIn("ana")
        await tick()
        expect(wallet()).toMatchObject({dialog: "spend", selection: freeze, balance: 0})
        confirm()
        wallet().choose({quantity: 15, cents: 59}, true)
        expect(wallet().dialog).toBe("spend")
        wallet().back()
        expect(wallet().dialog).toBe("wallet")
        expect(reports.map(({event, product}) => [event, product])).toEqual([
            ["intent", "freeze"], ["auth_required", "freeze"], ["auth_return", "freeze"], ["visit", "shekels"],
        ])
        wallet().choose({quantity: 15, cents: 60})
        confirm()
        wallet().close()
        for (const sku of ["bonus", "unknown", "flag.month", "__proto__"]) wallet().select({sku, label: sku})
        expect(wallet().dialog).toBeUndefined()
        expect(backend.spend).not.toHaveBeenCalled()
        expect(backend.create).not.toHaveBeenCalled()
    })

    it("drops a late reply, pending controls and callbacks on a linked-to-linked account change", async () => {
        const {backend, start, signIn, fund} = setup()
        await fund()
        await start()
        const onDelivered = vi.fn()
        let answer!: (result: WalletSpend) => void
        vi.mocked(backend.spend).mockImplementationOnce(() => new Promise(resolve => { answer = resolve }))
        wallet().select({...flag, onDelivered})
        await tick()
        confirm()
        const [request, signal] = vi.mocked(backend.spend).mock.calls[0]
        expect(wallet().pendingTarget).toEqual(flag.target)
        signIn("bee")
        expect(signal?.aborted).toBe(true)
        expect(wallet()).toMatchObject({balance: undefined, activity: [], dialog: undefined, pendingTarget: undefined})
        answer({...request, id: crypto.randomUUID(), state: "delivered", balance: 225})
        await tick()
        expect(wallet()).toMatchObject({balance: 0, spend: undefined, pendingSku: undefined})
        expect(onDelivered).not.toHaveBeenCalled()
        expect(savedRecovery("bee")).toEqual({})
        expect(savedRecovery("ana").spend?.operationId).toBe(request.operationId)
    })
})

describe("streak repair", () => {
    const lostOn = "2026-12-22"
    const repair = {lostOn, days: 9, expiresAt: Date.parse("2026-12-23T00:00:00Z")}
    const selection = {sku: "repair", label: "Streak repair", repairDay: lostOn}
    beforeEach(() => vi.setSystemTime(new Date("2026-12-22T23:59:55Z")))

    it("resumes a checkout after midnight without tab storage and waits for explicit confirmation", async () => {
        const {backend, start, navigate} = setup()
        const id = crypto.randomUUID()
        const order: TopUp = {id, operationId: crypto.randomUUID(), sku: "repair", repairDay: lostOn, quantity: 15,
            cents: 60, state: "pending", liveMode: false, balance: 0, url: "https://checkout.stripe.com/x"}
        const read = vi.fn(async () => repair)
        backend.repair = read
        vi.mocked(backend.create).mockImplementationOnce(async ({operationId}) => ({...order, operationId}))
        await start()
        wallet().open()
        await tick()
        wallet().select(selection)
        await tick()
        wallet().choose({quantity: 15, cents: 60}, true)
        confirm()
        await tick()
        expect(navigate).toHaveBeenCalledWith(order.url)
        expect(savedRecovery("ana").payment?.selection).toEqual(selection)
        sessionStorage.clear()
        await vi.advanceTimersByTimeAsync(6_000)
        const extended = {...repair, expiresAt: Date.now() + 30 * 60_000}
        read.mockResolvedValue(extended)
        vi.mocked(backend.topUp).mockResolvedValueOnce({...order, url: undefined, state: "paid", balance: 15})
        vi.mocked(backend.mine).mockResolvedValue({balance: 15, liveMode: false, activity: []})
        await start({id})
        expect(wallet()).toMatchObject({dialog: "result", selection: undefined, repair: extended, topUp: {state: "paid"}})
        expect(backend.spend).not.toHaveBeenCalled()
        wallet().select(selection)
        await tick()
        vi.mocked(backend.spend).mockImplementationOnce(async terms => ({...terms, id: crypto.randomUUID(), state: "processing", balance: 0}))
        confirm()
        confirm()
        await tick()
        const receipt = wallet().spend!
        expect(backend.spend).toHaveBeenCalledOnce()
        expect(receipt).toMatchObject({sku: "repair", repairDay: lostOn, cost: 15})
        expect(wallet().deliveredRepair).toBe(0)
        wallet().close()
        vi.mocked(backend.receipt).mockResolvedValueOnce({...receipt, state: "delivered"})
        await vi.advanceTimersByTimeAsync(3_000)
        expect(wallet()).toMatchObject({deliveredRepair: 1, dialog: undefined, repair: undefined})
    })

    it("retires an expired review, a mismatched day and a previous account's delayed read", async () => {
        const {backend, start, fund, signIn} = setup()
        await fund()
        const read = vi.fn(async () => repair)
        backend.repair = read
        await start()
        wallet().open()
        await tick()
        wallet().select({...selection, repairDay: "2026-12-21"})
        expect(wallet().dialog).toBe("wallet")
        wallet().select(selection)
        await tick()
        const old = wallet()
        await vi.advanceTimersByTimeAsync(5_000)
        expect(wallet().repair).toBeUndefined()
        old.confirm(old)
        confirm()
        expect(backend.spend).not.toHaveBeenCalled()
        let answer!: (result: typeof repair) => void
        read.mockImplementationOnce(() => new Promise(resolve => { answer = resolve }))
        wallet().refreshRepair()
        signIn("bee")
        answer({...repair, expiresAt: Date.now() + 60_000})
        await tick()
        expect(wallet()).toMatchObject({buyerId: "bee", repair: undefined, dialog: undefined})
    })

    it("rejects a checkout or delivery for a different loss", async () => {
        const {backend, start, navigate} = setup()
        backend.repair = async () => repair
        const wrongDay = "2026-12-21"
        vi.mocked(backend.create).mockImplementationOnce(async ({operationId}) => ({
            operationId, sku: "repair", repairDay: wrongDay, quantity: 15, cents: 60,
            id: crypto.randomUUID(), state: "pending", liveMode: false, balance: 0, url: "https://checkout.stripe.com/x",
        }))
        await start()
        wallet().open()
        await tick()
        wallet().select(selection)
        await tick()
        wallet().choose({quantity: 15, cents: 60}, true)
        confirm()
        await tick()
        expect(navigate).not.toHaveBeenCalled()
        expect(wallet().error).toBe("unconfirmed")
        vi.mocked(backend.mine).mockResolvedValue({balance: 15, liveMode: false, activity: []})
        wallet().select(selection)
        await tick()
        vi.mocked(backend.spend).mockImplementationOnce(async terms => ({
            ...terms, id: crypto.randomUUID(), repairDay: wrongDay, state: "delivered", balance: 0,
        }))
        confirm()
        await tick()
        expect(wallet()).toMatchObject({error: "unconfirmed", deliveredRepair: 0, pendingSku: "repair"})
    })
})

describe("top-up reconciliation", () => {
    it("will not use a redirect or grant a spend returned for the wrong mode", async () => {
        const {backend, start, live, navigate} = setup()
        await live(350)
        await start()
        vi.mocked(backend.create).mockImplementationOnce(async ({operationId}) => ({
            ...pack, id: crypto.randomUUID(), operationId, sku: "", state: "pending", balance: 0,
            liveMode: false, url: "https://checkout.stripe.com/x",
        }))
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        await tick()
        expect(navigate).not.toHaveBeenCalled()
        expect(wallet()).toMatchObject({balance: 350, topUp: undefined, error: "unconfirmed"})
        const onDelivered = vi.fn()
        vi.mocked(backend.spend).mockImplementationOnce(async request => ({
            ...request, id: crypto.randomUUID(), state: "delivered", liveMode: false, balance: 345,
        }))
        wallet().select({...freeze, onDelivered})
        await tick()
        confirm()
        await tick()
        expect(wallet()).toMatchObject({balance: 350, spend: undefined, deliveredFreeze: 0, pendingFreeze: true, error: "unconfirmed"})
        expect(onDelivered).not.toHaveBeenCalled()
    })

    it("does not redirect if the mode changes while waiting for checkout", async () => {
        const {backend, start, navigate} = setup()
        await start()
        vi.mocked(backend.create).mockImplementationOnce(async ({operationId}) => ({
            ...pack, id: crypto.randomUUID(), operationId, sku: "", state: "pending", balance: 0,
            liveMode: false, url: "https://checkout.stripe.com/x",
        }))
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        useWallet.setState({catalog: {...wallet().catalog!, liveMode: true}})
        await tick()
        expect(navigate).not.toHaveBeenCalled()
        expect(wallet()).toMatchObject({topUp: undefined, error: "unconfirmed"})
    })

    it("reopens a dismissed checkout as a result without redirecting when its reply arrives", async () => {
        const {backend, start, navigate} = setup()
        await start()
        let answer!: (result: TopUp) => void
        vi.mocked(backend.create).mockImplementationOnce(() => new Promise(resolve => { answer = resolve }))
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        const [{operationId}] = vi.mocked(backend.create).mock.calls[0]
        wallet().close()
        wallet().open()
        expect(wallet()).toMatchObject({dialog: "result", busy: true, topUp: undefined, canRetry: false})
        wallet().choose(pack)
        confirm()
        wallet().retry()
        expect(backend.topUp).not.toHaveBeenCalled()
        expect(backend.create).toHaveBeenCalledOnce()
        expect(backend.spend).not.toHaveBeenCalled()
        answer({...pack, id: crypto.randomUUID(), operationId, sku: "", state: "pending", balance: 0,
            liveMode: false, url: "https://checkout.stripe.com/x"})
        await tick()
        expect(wallet()).toMatchObject({dialog: "result", busy: false, topUp: {state: "pending"}})
        expect(navigate).not.toHaveBeenCalled()
    })

    it("reopens a dismissed receipt verification without starting another request", async () => {
        const {backend, start, navigate} = setup()
        const id = crypto.randomUUID()
        let answer!: (result: TopUp) => void
        vi.mocked(backend.topUp).mockImplementationOnce(() => new Promise(resolve => { answer = resolve }))
        await start({id})
        wallet().close()
        wallet().open()
        expect(wallet()).toMatchObject({dialog: "result", busy: true, topUp: undefined, canRetry: false})
        expect(backend.topUp).toHaveBeenCalledOnce()
        expect(backend.create).not.toHaveBeenCalled()
        expect(backend.spend).not.toHaveBeenCalled()
        answer({...pack, id, operationId: crypto.randomUUID(), sku: "", state: "paid", balance: 350, liveMode: false})
        await tick()
        expect(wallet()).toMatchObject({dialog: "result", busy: false, topUp: {state: "paid"}})
        expect(navigate).not.toHaveBeenCalled()
    })

    it("checks a live return through delayed settlement and a refund while funding is paused", async () => {
        const {backend, start, live, navigate} = setup()
        await live()
        const id = crypto.randomUUID()
        const order: TopUp = {...pack, operationId: crypto.randomUUID(), id, balance: 0, liveMode: true, state: "pending", sku: ""}
        vi.mocked(backend.create).mockImplementationOnce(async ({operationId}) => ({
            ...order, operationId, url: "https://checkout.stripe.com/x",
        }))
        await start()
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        await tick()
        expect(navigate).toHaveBeenCalledOnce()
        expect(savedRecovery("ana").payment).toMatchObject({...pack, id, liveMode: true})
        const catalog = await live(0, true)
        const paid = {...order, state: "paid" as const, balance: 350}
        const reversed = {...order, state: "reversed" as const, refundedCents: 980, revokedShekels: 350}
        vi.mocked(backend.topUp).mockResolvedValueOnce({...paid, liveMode: false}).mockResolvedValueOnce(order)
            .mockResolvedValueOnce(paid).mockResolvedValue(reversed)
        await start(visitFromWallet(page("?shekels=paid&order=" + id), false))
        expect(wallet()).toMatchObject({error: "unconfirmed", topUp: undefined, balance: 0})
        wallet().retry()
        await tick()
        expect(wallet().topUp).toMatchObject({liveMode: true, state: "pending"})
        vi.mocked(backend.mine).mockResolvedValue({balance: 350, liveMode: true, activity: []})
        await vi.advanceTimersByTimeAsync(3_000)
        expect(wallet().topUp).toEqual(paid)
        vi.mocked(backend.mine).mockResolvedValue({
            liveMode: true, balance: 0, activity: [{...reversed, at: 1, delta: 0, cents: 0}],
        })
        wallet().refresh()
        await tick()
        expect(wallet().topUp).toEqual(reversed)
        vi.mocked(backend.catalog).mockResolvedValue({...catalog, enabled: false})
        await start({id})
        expect(wallet()).toMatchObject({mode: "direct", topUp: reversed})
        expect(backend.create).toHaveBeenCalledOnce()
        expect(navigate).toHaveBeenCalledOnce()
        expect(backend.spend).not.toHaveBeenCalled()
    })

    it("never revives a lost checkout while paused, even on a manual check", async () => {
        const {backend, start, live} = setup()
        saveRecovery("ana", {payment: {operationId: crypto.randomUUID(), liveMode: true, ...pack}})
        await live(0, true)
        await start()
        wallet().retry()
        await tick()
        expect(wallet()).toMatchObject({dialog: "result", error: "unconfirmed", quote: undefined})
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        expect(backend.create).not.toHaveBeenCalled()
    })

    it("accepts only unambiguous return references, stripping just the wallet parameters", () => {
        const id = crypto.randomUUID()
        for (const query of ["?shekels=paid", "?shekels=bad&order=" + id, "?shekels=paid&order=bad",
            "?shekels=paid&order=" + id + "&order=" + id, "?shekels=paid&order=" + id + "&shop=paid",
            "?shekels=paid&shekels=cancelled&order=" + id]) expect(visitFromWallet(page(query), false)).toBeUndefined()
        const url = page("?s=demo&shekels=paid&order=" + id + "#game")
        expect(withoutWalletReturn(url).href).toBe("https://game.test/play?s=demo#game")
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => { throw new Error() })
        expect(visitFromWallet(url, false)).toMatchObject({id, cancelled: false})
    })

    it("reports one cancellation, polls the same buyer order after reload and never writes on return", async () => {
        const {server, backend, start, reports} = setup()
        server.respondTopUp("pending")
        const order = await server.create({...pack, operationId: crypto.randomUUID(), startsNow: true, liveMode: false})
        const route = page("?shekels=cancelled&order=" + order.id)
        await start(visitFromWallet(route, false))
        expect(wallet()).toMatchObject({dialog: "result", cancelled: true, topUp: {state: "pending"}, balance: 0})
        await start(visitFromWallet(withoutWalletReturn(route), false))
        expect(reports.map(report => report.event)).toEqual(["cancel"])
        expect(JSON.stringify(reports)).not.toContain(order.id)
        expect(wallet().topUp?.state).toBe("pending")
        server.settleTopUp("paid")
        await vi.advanceTimersByTimeAsync(3_000)
        expect(wallet()).toMatchObject({balance: 350, topUp: {state: "paid"}, canRetry: false})
        expect(visitFromWallet(page(), false)).toBeUndefined()
        expect(backend.create).not.toHaveBeenCalled()
        expect(backend.spend).not.toHaveBeenCalled()
    })

    it("does not grant a fabricated paid redirect or leak a result after changing buyers", async () => {
        const {start, signIn, backend} = setup()
        await start(visitFromWallet(page("?shekels=paid&order=" + crypto.randomUUID()), false))
        expect(wallet()).toMatchObject({balance: 0, error: "unconfirmed", topUp: undefined})
        signIn("bee")
        await vi.advanceTimersByTimeAsync(5_000)
        expect(wallet()).toMatchObject({balance: 0, dialog: undefined, error: undefined})
        expect(backend.topUp).toHaveBeenCalledOnce()
        expect(backend.create).not.toHaveBeenCalled()
    })

    it("keeps a dismissed top-up poll out of the next review and an unconfirmed spend", async () => {
        const {server, backend, start, fund} = setup()
        await fund()
        await start()
        server.respondTopUp("pending")
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        await tick()
        expect(wallet().topUp?.state).toBe("pending")
        wallet().close()
        wallet().select(frame)
        await vi.advanceTimersByTimeAsync(3_000)
        expect(backend.topUp).toHaveBeenCalledOnce()
        expect(wallet()).toMatchObject({dialog: "spend", selection: frame, topUp: undefined, canRetry: false})
        vi.mocked(backend.spend).mockRejectedValueOnce(new Error())
        confirm()
        expect(wallet()).toMatchObject({dialog: "result", busy: true, topUp: undefined, spend: undefined})
        await vi.advanceTimersByTimeAsync(3_000)
        expect(wallet()).toMatchObject({dialog: "result", selection: frame, topUp: undefined, spend: undefined,
            error: "unconfirmed", canRetry: true, cancelled: false})
        expect(backend.topUp).toHaveBeenCalledOnce()
        expect(backend.spend).toHaveBeenCalledOnce()
    })

    it("refreshes only the displayed paid order when its refunds change, without a read loop", async () => {
        const {server, backend, start, fund} = setup()
        await fund()
        await start()
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        await tick()
        const paid = wallet().topUp!
        expect(paid).toMatchObject({...pack, state: "paid", balance: 700})
        wallet().refresh()
        await tick()
        expect(wallet().topUp).toBe(paid)
        expect(backend.topUp).not.toHaveBeenCalled()
        vi.mocked(backend.mine).mockClear()
        server.settleTopUp("reversed", paid.id, 280)
        await tick()
        expect(wallet().topUp).toMatchObject({...pack, id: paid.id, state: "paid", refundedCents: 280, balance: 600})
        server.settleTopUp("reversed", paid.id)
        await vi.advanceTimersByTimeAsync(6_000)
        expect(wallet().topUp).toMatchObject({...pack, id: paid.id, state: "reversed", refundedCents: 980, balance: 350})
        expect(vi.mocked(backend.topUp).mock.calls.map(([id]) => id)).toEqual([paid.id, paid.id])
        expect(backend.mine).toHaveBeenCalledTimes(2)
    })

    it("reuses the UUID on explicit reconfirmation after a lost request, never on a new pack", async () => {
        const {start, backend} = setup()
        await start()
        vi.mocked(backend.create).mockRejectedValueOnce(new Error())
        wallet().open()
        await tick()
        wallet().choose(pack)
        confirm()
        confirm()
        await tick()
        expect(wallet().error).toBe("unconfirmed")
        wallet().retry()
        await tick()
        expect(backend.create).toHaveBeenCalledOnce()
        expect(wallet()).toMatchObject({dialog: "topUp", quote: pack})
        confirm()
        await tick()
        expect(wallet().balance).toBe(350)
        wallet().open()
        await tick()
        wallet().choose({quantity: 50, cents: 200})
        confirm()
        await tick()
        const calls = vi.mocked(backend.create).mock.calls.map(([request]) => request.operationId)
        expect(calls[0]).toBe(calls[1])
        expect(calls[2]).not.toBe(calls[0])
    })

    it("verifies coalesced orders by ID and terms and restores an exact shortfall without spending", async () => {
        const {start, backend, navigate, reports} = setup()
        const id = crypto.randomUUID()
        const url = "https://checkout.stripe.com/x"
        const quote = {quantity: 75, cents: 267}
        vi.mocked(backend.create).mockImplementationOnce(async ({operationId}) =>
            ({id, operationId, liveMode: false, sku: frame.sku, ...quote, state: "pending", url, balance: 0}))
        await start()
        wallet().select(frame)
        await tick()
        wallet().choose(quote, true)
        confirm()
        await tick()
        expect(navigate).toHaveBeenCalledWith(url)
        const kept = JSON.stringify(sessionStorage)
        expect(kept).not.toMatch(/startsNow|https:|paid|consent/)
        expect(reports.map(r => r.event)).toEqual(["intent", "checkout"])
        const order: TopUp = {id, liveMode: false, operationId: crypto.randomUUID(), sku: frame.sku, ...quote, state: "paid", balance: 75}
        vi.mocked(backend.topUp).mockResolvedValue(order)
        vi.mocked(backend.mine).mockResolvedValue({liveMode: false, balance: 75, activity: []})
        await start(visitFromWallet(page("?shekels=paid&order=" + id), false))
        expect(wallet()).toMatchObject({selection: frame, balance: 75, topUp: order})
        expect(savedRecovery("ana").payment).toBeUndefined()
        expect(backend.spend).not.toHaveBeenCalled()
        expect(navigate).toHaveBeenCalledOnce()
    })
})

describe("spending and delivery", () => {
    it("keeps a paused live wallet's delayed purchase on its original mode through reload and compensation", async () => {
        const {backend, start, live, buy} = setup()
        await live(350, true)
        await start()
        vi.mocked(backend.spend).mockImplementationOnce(async request => ({
            ...request, id: crypto.randomUUID(), state: "processing", balance: 345,
        }))
        await buy(freeze)
        const pending = wallet().spend!
        expect(pending).toMatchObject({liveMode: true, state: "processing"})
        expect(savedRecovery("ana").spend).toMatchObject({liveMode: true, known: true})
        vi.mocked(backend.receipt).mockResolvedValueOnce({...pending, liveMode: false, state: "delivered"})
            .mockResolvedValue({...pending, state: "refunded", balance: 350})
        await start()
        expect(wallet()).toMatchObject({pendingFreeze: true, spend: undefined, error: "unconfirmed", deliveredFreeze: 0})
        wallet().retry()
        await tick()
        expect(wallet()).toMatchObject({pendingFreeze: false, spend: {liveMode: true, state: "refunded"}, balance: 350})
        expect(backend.spend).toHaveBeenCalledOnce()
        expect(backend.create).not.toHaveBeenCalled()
    })

    it("stages the requested choice when a previous lost spend is missing, keeping its UUID for later", async () => {
        const {backend, start, fund, buy} = setup()
        await fund()
        await start()
        vi.mocked(backend.spend).mockRejectedValueOnce(new Error())
        await buy(freeze)
        const first = vi.mocked(backend.spend).mock.calls[0][0]
        wallet().close()
        wallet().select(frame)
        await tick()
        expect(backend.receipt).toHaveBeenCalledWith(first.operationId, expect.anything())
        expect(wallet()).toMatchObject({dialog: "spend", selection: frame, pendingFreeze: false, pendingSku: undefined})
        expect(backend.spend).toHaveBeenCalledOnce()
        confirm()
        await tick()
        expect(wallet().spend).toMatchObject({sku: frame.sku, state: "delivered"})
        expect(wallet().spend?.operationId).not.toBe(first.operationId)
        wallet().close()
        await buy(freeze)
        expect(wallet().spend).toMatchObject({sku: freeze.sku, operationId: first.operationId, state: "delivered"})
    })

    it("refreshes the displayed submission receipt after rejection without granting it again", async () => {
        const {backend, start, fund, buy, grant} = setup()
        await fund()
        await start()
        const submission = {...flag, target: {kind: "submission" as const, id: crypto.randomUUID()}}
        await buy(submission)
        const spend = wallet().spend!
        expect(spend).toMatchObject({state: "delivered", balance: 225})
        expect(backend.receipt).not.toHaveBeenCalled()
        const reject = grant.mock.calls[0][2]
        reject()
        await tick()
        expect(wallet().spend).toMatchObject({id: spend.id, state: "refunded", balance: 350})
        expect(backend.receipt).toHaveBeenCalledWith(spend.operationId, expect.anything())
        wallet().refresh()
        await vi.advanceTimersByTimeAsync(6_000)
        expect(backend.receipt).toHaveBeenCalledOnce()
        expect(grant).toHaveBeenCalledOnce()
    })

    it("checks a lost response by UUID, blocks double submission and delivers only once", async () => {
        const {backend, start, fund, server, grant, reports} = setup()
        await fund()
        await start()
        const onDelivered = vi.fn()
        vi.mocked(backend.spend).mockImplementationOnce(async request => {
            await server.spend(request)
            throw new Error()
        })
        wallet().select({...flag, onDelivered})
        await tick()
        confirm()
        confirm()
        await tick()
        expect(wallet()).toMatchObject({error: "unconfirmed", pendingSku: flag.sku, pendingTarget: flag.target})
        expect(onDelivered).not.toHaveBeenCalled()
        wallet().close()
        wallet().retry()
        await tick()
        wallet().retry()
        await tick()
        expect(wallet()).toMatchObject({balance: 225, spend: {state: "delivered"}, pendingTarget: undefined})
        expect(grant).toHaveBeenCalledOnce()
        expect(backend.spend).toHaveBeenCalledOnce()
        expect(onDelivered).toHaveBeenCalledOnce()
        expect(reports).toHaveLength(1)
        expect(reports[0]).toMatchObject({event: "intent", product: "flag.week", promo: false})
    })

    it.each([freeze, flag])("releases a missing $sku, lets a different item through and preserves its first UUID", async selection => {
        const {backend, start, fund, buy} = setup()
        await fund()
        await start()
        vi.mocked(backend.spend).mockRejectedValueOnce(new Error())
        await buy(selection)
        expect(wallet().pendingSku).toBe(selection.sku)
        wallet().close()
        wallet().retry()
        await tick()
        expect(wallet()).toMatchObject({dialog: "spend", selection, pendingSku: undefined, pendingTarget: undefined, pendingFreeze: false})
        expect(backend.spend).toHaveBeenCalledOnce()
        wallet().close()
        await buy(frame)
        expect(wallet()).toMatchObject({balance: 275, spend: {sku: frame.sku, state: "delivered"}})
        wallet().close()
        await start()
        await buy(selection)
        expect(wallet().spend?.state).toBe("delivered")
        const ids = vi.mocked(backend.spend).mock.calls.map(([request]) => request.operationId)
        expect(ids).toHaveLength(3)
        expect(ids[0]).toBe(ids[2])
        expect(ids[0]).not.toBe(ids[1])
    })

    it("restores pending flag time after reload and refreshes the actual flags after delivery", async () => {
        const {backend, start, fund, buy, server} = setup()
        await fund()
        await start()
        const flags = vi.spyOn(useFlags.getState(), "refresh")
        const submission = vi.spyOn(useFlagSubmissions.getState(), "refresh")
        server.respondSpend("processing")
        await buy(flag)
        wallet().close()
        await start()
        expect(wallet()).toMatchObject({pendingTarget: flag.target, spend: {state: "processing"}})
        await server.settleSpend("delivered")
        wallet().retry()
        await tick()
        expect(wallet().pendingTarget).toBeUndefined()
        expect(flags).toHaveBeenCalledOnce()
        expect(submission).toHaveBeenCalledOnce()
        expect(backend.spend).toHaveBeenCalledOnce()
    })

    it("checks a saved receipt after the store is turned off, without offering another purchase", async () => {
        const {backend, start, fund, server, buy} = setup()
        await fund()
        await start()
        server.respondSpend("processing")
        await buy(flag)
        wallet().close()
        await server.settleSpend("delivered")
        vi.mocked(backend.catalog).mockResolvedValueOnce(undefined)
        await start()
        expect(wallet()).toMatchObject({mode: "direct", dialog: "result", spend: {state: "delivered"}})
        expect(wallet().pendingTarget).toBeUndefined()
        wallet().close()
        await buy(frame)
        expect(backend.spend).toHaveBeenCalledOnce()
    })

    it("does not re-open the old choice after the server definitively refuses to charge", async () => {
        const {backend, start, fund, buy} = setup()
        await fund()
        await start()
        vi.mocked(backend.spend).mockRejectedValueOnce(new WalletRefused())
        await buy(freeze)
        expect(wallet()).toMatchObject({pendingFreeze: false, pendingSku: undefined, canRetry: false, error: "unavailable"})
        wallet().close()
        await buy(frame)
        expect(wallet()).toMatchObject({balance: 275, spend: {state: "delivered", sku: frame.sku}})
        expect(backend.receipt).not.toHaveBeenCalled()
    })

    it("retains a freeze reservation on unknown delivery, even on a failed check, then reconciles the refund", async () => {
        const {backend, start, fund, server, buy} = setup()
        await fund()
        await start()
        server.respondSpend("processing")
        vi.mocked(backend.spend).mockImplementationOnce(async request => ({...await server.spend(request), state: "unknown"}))
        await buy(freeze)
        wallet().close()
        expect(wallet()).toMatchObject({pendingFreeze: true, deliveredFreeze: 0, balance: 345})
        vi.mocked(backend.receipt).mockRejectedValueOnce(new WalletRefused("not-found"))
        wallet().retry()
        await tick()
        expect(wallet()).toMatchObject({dialog: "result", error: "unconfirmed", pendingFreeze: true})
        await server.settleSpend("refunded")
        wallet().retry()
        await tick()
        expect(wallet()).toMatchObject({balance: 350, pendingFreeze: false, deliveredFreeze: 0, spend: {state: "refunded"}})
        expect(backend.spend).toHaveBeenCalledOnce()
    })
})
