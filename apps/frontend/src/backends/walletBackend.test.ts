import {afterEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError, type PromiseClient} from "@connectrpc/connect"
import {Timestamp} from "@bufbuild/protobuf"
import type {WalletService} from "../gen/grpc/shop/v1/wallet_connect.ts"
import {GetMyWalletResponse, GetWalletCatalogResponse, ShekelSaleName, WalletPaymentMethod, WalletSpend, WalletState, WalletTopUp} from "../gen/grpc/shop/v1/wallet_pb.ts"
import {gameClients} from "./clients.ts"
import {NoSession, SESSION_HEADER} from "./session.ts"
import {ConnectWallet} from "./walletBackend.ts"
import {WalletRefused} from "./wallet.ts"

const operationId = crypto.randomUUID()
const id = crypto.randomUUID()
const pack = {quantity: 50, cents: 200}
const tiers = [
    pack, {quantity: 125, cents: 400}, {quantity: 350, cents: 980}, {quantity: 1000, cents: 2400}, {quantity: 3000, cents: 6000},
]
const terms = {...pack, operationId, startsNow: true, liveMode: false}
const sku = "flag.week"
const target = {kind: "flag", flag: "r-ana"} as const
const spend = {sku, cost: 125, target, startsNow: true, liveMode: false, operationId}
const order = new WalletTopUp({...pack, id, operationId, state: WalletState.PENDING, url: "https://checkout.stripe.com/x"})
const receipt = new WalletSpend({id, operationId, sku, cost: 125, state: WalletState.DELIVERED, target: {case: "flag", value: "r-ana"}})
function adapter(client: Record<string, unknown>, session = new NoSession()) {
    return new ConnectWallet(client as unknown as PromiseClient<typeof WalletService>, session)
}

function linked() {
    const session = new NoSession()
    session.identity = vi.fn(async () => "linked")
    return session
}

afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
})

describe("ConnectWallet", () => {
    it("reads a buyer's loss without a saved selection and binds each confirmation to its UTC date", async () => {
        const repairDay = "2026-12-22"
        const expiresAt = new Date("2026-12-23T00:19:00Z")
        const getMyStreakRepair = vi.fn().mockResolvedValueOnce({}).mockResolvedValueOnce({
            lostOn: repairDay, days: 37, expiresAt: Timestamp.fromDate(expiresAt),
        })
        const paid = new WalletTopUp({...order, sku: "repair", repairDay, state: WalletState.PAID, url: "", balance: 50n})
        const delivered = new WalletSpend({id, operationId, sku: "repair", repairDay, cost: 15, state: WalletState.DELIVERED})
        const createTopUp = vi.fn(async () => paid)
        const spendShekels = vi.fn(async () => delivered)
        const backend = adapter({getMyStreakRepair, createTopUp, spendShekels, getMyTopUp: async () => paid}, linked())
        expect(await backend.repair()).toBeUndefined()
        expect(await backend.topUp(id)).toMatchObject({repairDay, sku: "repair", state: "paid"})
        expect(await backend.repair()).toEqual({lostOn: repairDay, days: 37, expiresAt: expiresAt.getTime()})
        expect(getMyStreakRepair.mock.calls[1][1].headers.get(SESSION_HEADER)).toEqual("linked")
        expect(spendShekels).not.toHaveBeenCalled()
        await backend.create({...terms, sku: "repair", repairDay})
        expect(createTopUp).toHaveBeenCalledWith(expect.objectContaining({repairDay}), expect.anything())
        const purchase = {sku: "repair", repairDay, cost: 15, startsNow: true, liveMode: false, operationId}
        expect(await backend.spend(purchase)).toMatchObject({repairDay, state: "delivered"})
        expect(spendShekels).toHaveBeenCalledWith(expect.objectContaining({repairDay}), expect.anything())
        await expect(backend.spend({...purchase, repairDay: "2026-12-23"})).rejects.toThrow("different spend")
        await expect(backend.create({...terms, sku: "repair", repairDay: "2026-12-23"})).rejects.toThrow("different top-up")
    })

    it("exposes a public catalog, sends identity only on private POSTs and converts signed amounts at the edge", async () => {
        const calls: RequestInit[] = []
        const replies = [
            new GetWalletCatalogResponse(),
            new GetMyWalletResponse({balance: -18n, activity: [{
                id, operationId, sku, delta: -125n, state: WalletState.PROCESSING, at: Timestamp.fromDate(new Date(1_000)),
            }]}),
            order, order, receipt, receipt,
        ]
        vi.stubGlobal("fetch", async (_url: string, init: RequestInit) => {
            calls.push(init)
            return new Response(replies.shift()!.toBinary(), {headers: {"content-type": "application/proto"}})
        })
        const backend = new ConnectWallet(gameClients({baseUrl: "https://api.test"}).wallet, linked())
        expect(await backend.catalog()).toMatchObject({enabled: false, liveMode: false})
        expect(await backend.mine()).toEqual({
            liveMode: false, balance: -18, activity: [{id, operationId, sku, delta: -125, cents: 0, refundedCents: 0, revokedShekels: 0, returnedShekels: 0, state: "processing", at: 1000}],
        })
        expect(await backend.create(terms)).toMatchObject({url: order.url, balance: 0})
        expect((await backend.topUp(id)).url).toBeUndefined()
        expect(await backend.spend(spend)).toMatchObject({target, state: "delivered"})
        expect(await backend.receipt(operationId)).toMatchObject({cost: 125, balance: 0})
        expect(calls.map(call => call.method)).toEqual(["GET", "POST", "POST", "POST", "POST", "POST"])
        expect(calls.map(call => new Headers(call.headers).get(SESSION_HEADER))).toEqual([null, ...Array(5).fill("linked")])
    })

    it("retries a transient wallet read once with the same buyer token", async () => {
        vi.useFakeTimers()
        const fetch = vi.fn<(url: string, init: RequestInit) => Promise<Response>>()
            .mockResolvedValueOnce(Response.json({code: "internal", message: "internal error"}, {status: 500}))
            .mockResolvedValueOnce(new Response(new GetMyWalletResponse({liveMode: true}).toBinary(), {
                headers: {"content-type": "application/proto"},
            }))
        vi.stubGlobal("fetch", fetch)
        const session = linked()
        const backend = new ConnectWallet(gameClients({baseUrl: "https://api.test"}).wallet, session)
        const result = backend.mine()
        await vi.advanceTimersByTimeAsync(500)
        await expect(result).resolves.toEqual({balance: 0, activity: [], liveMode: true})
        expect(session.identity).toHaveBeenCalledOnce()
        expect(fetch).toHaveBeenCalledTimes(2)
        for (const [url, init] of fetch.mock.calls) {
            expect(url).toBe("https://api.test/shop.v1.WalletService/GetMyWallet")
            expect(init.method).toBe("POST")
            expect(new Headers(init.headers).get(SESSION_HEADER)).toBe("linked")
        }
    })

    it("cancels the scheduled wallet retry when the buyer changes", async () => {
        vi.useFakeTimers()
        const fetch = vi.fn(async () => Response.json({code: "unavailable"}, {status: 503}))
        vi.stubGlobal("fetch", fetch)
        const backend = new ConnectWallet(gameClients({baseUrl: "https://api.test"}).wallet, linked())
        const session = new AbortController()
        const reason = new DOMException("buyer changed", "AbortError")
        const result = expect(backend.mine(session.signal)).rejects.toBe(reason)
        await vi.advanceTimersByTimeAsync(0)
        expect(fetch).toHaveBeenCalledOnce()
        session.abort(reason)
        await vi.advanceTimersByTimeAsync(500)
        await result
        expect(fetch).toHaveBeenCalledOnce()
    })

    it.each([
        {code: Code.Unavailable, attempts: 2, error: ConnectError},
        {code: Code.PermissionDenied, attempts: 1, error: WalletRefused},
        {code: Code.Canceled, attempts: 1, error: ConnectError},
    ])("caps wallet read attempts at $attempts for Connect code $code", async ({code, attempts, error}) => {
        vi.useFakeTimers()
        const getMyWallet = vi.fn().mockRejectedValue(new ConnectError("", code))
        const result = expect(adapter({getMyWallet}, linked()).mine()).rejects.toBeInstanceOf(error)
        await vi.runAllTimersAsync()
        await result
        expect(getMyWallet).toHaveBeenCalledTimes(attempts)
    })

    it("rejects incomplete tiers, excludes unknown goods, and distinguishes a missing service from a bad catalog", async () => {
        const getWalletCatalog = vi.fn().mockRejectedValueOnce(new ConnectError("", Code.Unimplemented))
            .mockResolvedValueOnce({enabled: true, packs: [], offers: []})
            .mockResolvedValueOnce({enabled: true, liveMode: false, topUpsPaused: false, referenceUnitCents: 4, smallestTopUp: 15,
                packs: [...tiers].reverse(),
                offers: [{sku, cost: 125}, {sku: "bomb", cost: 25}, {sku: "__proto__", cost: 5}]})
        const backend = adapter({getWalletCatalog})
        expect(await backend.catalog()).toBeUndefined()
        await expect(backend.catalog()).rejects.toThrow("tiers")
        const catalog = await backend.catalog()
        expect(catalog?.prices).toEqual({[sku]: 125})
        expect(catalog?.packs).toEqual(tiers.map(tier => ({...tier, methods: ["card"]})))
    })

    it("rejects a mismatched reference or a missing tier but can still read retired offers", async () => {
        const getWalletCatalog = vi.fn()
            .mockResolvedValueOnce({enabled: true, referenceUnitCents: 5, smallestTopUp: 15, packs: tiers, offers: []})
            .mockResolvedValueOnce({enabled: true, referenceUnitCents: 4, smallestTopUp: 15, packs: tiers.slice(0, -1), offers: []})
        const retired = {quantity: 1875, cents: 6000}
        const backend = adapter({
            getWalletCatalog,
            getMyTopUp: async () => new WalletTopUp({...order, ...retired, state: WalletState.PAID}),
            getMySpend: async () => new WalletSpend({...receipt, sku: "flag.year", cost: retired.quantity}),
        }, linked())
        await expect(backend.catalog()).rejects.toThrow("tiers")
        await expect(backend.catalog()).rejects.toThrow("tiers")
        expect(await backend.topUp(id)).toMatchObject({...retired, state: "paid"})
        expect(await backend.receipt(operationId)).toMatchObject({sku: "flag.year", cost: 1875, state: "delivered"})
    })

    it("keeps live mode when funding is paused or the store closes, including on private reads", async () => {
        const getWalletCatalog = vi.fn().mockResolvedValueOnce(new GetWalletCatalogResponse({
            enabled: true, liveMode: true, topUpsPaused: true, referenceUnitCents: 4, smallestTopUp: 15, offers: [{sku, cost: 125}],
            packs: tiers,
        })).mockResolvedValueOnce(new GetWalletCatalogResponse({liveMode: true}))
        const backend = adapter({
            getWalletCatalog, getMyWallet: async () => new GetMyWalletResponse({liveMode: true}),
            getMyTopUp: async () => new WalletTopUp({...order, liveMode: true}),
            getMySpend: async () => new WalletSpend({...receipt, liveMode: true}),
        }, linked())
        expect(await backend.catalog()).toMatchObject({enabled: true, liveMode: true, topUpsPaused: true, prices: {[sku]: 125}})
        expect(await backend.catalog()).toMatchObject({enabled: false, liveMode: true, prices: {}, packs: []})
        expect((await backend.mine()).liveMode).toBe(true)
        expect(await backend.topUp(id)).toMatchObject({liveMode: true, url: undefined})
        expect((await backend.receipt(operationId)).liveMode).toBe(true)
    })

    it.each([true, false])("echoes liveMode=%s and rejects a different mode on either write", async liveMode => {
        const createTopUp = vi.fn().mockResolvedValueOnce(new WalletTopUp({...order, liveMode: !liveMode}))
            .mockResolvedValueOnce(new WalletTopUp({...order, liveMode}))
        const spendShekels = vi.fn().mockResolvedValueOnce(new WalletSpend({...receipt, liveMode: !liveMode}))
            .mockResolvedValueOnce(new WalletSpend({...receipt, liveMode}))
        const backend = adapter({createTopUp, spendShekels}, linked())
        await expect(backend.create({...terms, liveMode})).rejects.toThrow("different top-up")
        await expect(backend.spend({...spend, liveMode})).rejects.toThrow("different spend")
        expect(createTopUp.mock.calls[0][0]).toMatchObject({liveMode, quantity: pack.quantity, expectedCents: pack.cents})
        expect(spendShekels.mock.calls[0][0]).toMatchObject({liveMode, expectedShekels: spend.cost})
        expect(await backend.create({...terms, liveMode})).toMatchObject({liveMode, url: order.url})
        expect(await backend.spend({...spend, liveMode})).toMatchObject({liveMode, state: "delivered"})
    })

    it("does not mint or send a guest write, does not retry a write, and echoes exact terms and targets", async () => {
        const createTopUp = vi.fn().mockRejectedValueOnce(new ConnectError("", Code.Unavailable))
        await expect(adapter({createTopUp}).create(terms)).rejects.toBeInstanceOf(WalletRefused)
        expect(createTopUp).not.toHaveBeenCalled()
        const spendShekels = vi.fn().mockResolvedValue(receipt)
        const backend = adapter({createTopUp, spendShekels}, linked())
        await expect(backend.create({...terms, sku, source: "mail:demo"})).rejects.toBeInstanceOf(ConnectError)
        expect(createTopUp).toHaveBeenCalledOnce()
        expect(createTopUp.mock.calls[0][0]).toEqual({operationId, expectedCents: 200, quantity: 50, startsNow: true, liveMode: false, sku, source: "mail:demo", method: WalletPaymentMethod.CARD})
        await expect(backend.spend({...spend, target: {kind: "submission", id}})).rejects.toThrow("different spend")
        expect(spendShekels.mock.calls[0][0]).toEqual({
            operationId, expectedShekels: 125, sku, startsNow: true, liveMode: false, target: {case: "submissionId", value: id},
        })
        spendShekels.mockRejectedValueOnce(new ConnectError("", Code.Unavailable))
        await expect(backend.spend(spend)).rejects.toMatchObject({code: Code.Unavailable})
        expect(spendShekels).toHaveBeenCalledTimes(2)
    })

    it("reads card-free methods per pack, live or test, and drops a method this tab does not know", async () => {
        const unknown = 99 as WalletPaymentMethod
        const methods = [
            [WalletPaymentMethod.CARD, WalletPaymentMethod.PAYSAFECARD, WalletPaymentMethod.PHONE_CREDIT],
            [WalletPaymentMethod.CARD, WalletPaymentMethod.EPIN, unknown],
            [WalletPaymentMethod.CARD, unknown],
            [WalletPaymentMethod.PAYSAFECARD],
            [],
        ]
        for (const liveMode of [false, true]) {
            const getWalletCatalog = vi.fn().mockResolvedValue(new GetWalletCatalogResponse({
                enabled: true, liveMode, referenceUnitCents: 4, smallestTopUp: 15, packs: tiers.map((tier, i) => ({...tier, methods: methods[i]})),
            }))
            expect((await adapter({getWalletCatalog}).catalog())?.packs.map(pack => pack.methods)).toEqual([
                ["card", "paysafecard", "phoneCredit"], ["card", "epin"], ["card"], ["card"], ["card"],
            ])
        }
    })

    it("reads a sale as facts, an unknown name as a plain sale, and refuses a sale without its list prices", async () => {
        const endsAt = Date.UTC(2026, 11, 1)
        const onSale = tiers.map(tier => ({...tier, cents: Math.ceil(tier.cents * 0.7), listCents: tier.cents}))
        const sold = (name: number, packs: {quantity: number, cents: number, listCents?: number}[] = onSale) => new GetWalletCatalogResponse({
            enabled: true, referenceUnitCents: 4, smallestTopUp: 20, packs,
            sale: {name, percentOff: 30, endsAt: Timestamp.fromDate(new Date(endsAt))},
        })
        const getWalletCatalog = vi.fn()
            .mockResolvedValueOnce(sold(ShekelSaleName.CHRISTMAS))
            .mockResolvedValueOnce(sold(99))
            .mockResolvedValueOnce(sold(ShekelSaleName.SALE, tiers))
        const backend = adapter({getWalletCatalog})
        const catalog = await backend.catalog()
        expect(catalog?.sale).toEqual({name: "christmas", percentOff: 30, endsAt})
        expect(catalog?.smallestTopUp).toBe(20)
        expect(catalog?.packs[2]).toMatchObject({quantity: tiers[2].quantity, cents: Math.ceil(tiers[2].cents * 0.7), listCents: tiers[2].cents})
        expect((await backend.catalog())?.sale?.name).toBe("sale")
        await expect(backend.catalog()).rejects.toThrow("invalid wallet sale")
    })

    it("sends the chosen method, checks its echo and reads an order paid by an unknown method as unknown", async () => {
        const xsollaOrder = new WalletTopUp({...order, url: "https://sandbox-secure.xsolla.com/paystation4/?token=abc", method: WalletPaymentMethod.PHONE_CREDIT})
        const createTopUp = vi.fn().mockResolvedValue(xsollaOrder)
        const backend = adapter({createTopUp}, linked())
        expect(await backend.create({...terms, method: "phoneCredit"})).toMatchObject({method: "phoneCredit", url: xsollaOrder.url})
        expect(createTopUp.mock.calls[0][0].method).toBe(WalletPaymentMethod.PHONE_CREDIT)
        await expect(backend.create({...terms, method: "paysafecard"})).rejects.toThrow("different top-up")
        const strange = adapter({getMyTopUp: async () => new WalletTopUp({...order, method: 99 as WalletPaymentMethod})}, linked())
        expect(await strange.topUp(id)).toMatchObject({id, method: "unknown"})
        const echo = adapter({createTopUp: async () => new WalletTopUp({...order, method: 99 as WalletPaymentMethod})}, linked())
        await expect(echo.create(terms)).rejects.toThrow("different top-up")
        const old = adapter({getMyTopUp: async () => new WalletTopUp({...order, method: WalletPaymentMethod.UNSPECIFIED})}, linked())
        expect(await old.topUp(id)).toMatchObject({method: "card"})
    })

    it("reads original top-up terms with cumulative clawbacks and separates net activity from returns", async () => {
        const refund = {refundedCents: 50, revokedShekels: 12}
        const backend = adapter({
            getMyTopUp: async () => new WalletTopUp({...order, ...refund, state: WalletState.PAID}),
            getMyWallet: async () => new GetMyWalletResponse({activity: [
                {...refund, id, operationId, delta: 38n, cents: 150, state: WalletState.PAID},
                {id: crypto.randomUUID(), operationId: crypto.randomUUID(), sku, delta: 0n, returnedShekels: 125, state: WalletState.REFUNDED},
            ]}),
        }, linked())
        expect(await backend.topUp(id)).toMatchObject({...pack, ...refund, state: "paid"})
        const {activity} = await backend.mine()
        expect(activity[0]).toMatchObject({...refund, delta: 38, cents: 150, returnedShekels: 0})
        expect(activity[1]).toMatchObject({delta: 0, cents: 0, returnedShekels: 125, state: "refunded"})
    })

    it("never treats a future state or PAID on a spend as delivery and rejects mismatched references", async () => {
        const backend = adapter({
            getMySpend: async () => new WalletSpend({...receipt, state: WalletState.PAID}),
            getMyTopUp: async () => new WalletTopUp({...order, state: 999 as WalletState}),
            getMyWallet: async () => new GetMyWalletResponse({balance: 999999999999999999n}),
        }, linked())
        expect((await backend.receipt(operationId)).state).toBe("unknown")
        expect((await backend.topUp(id)).state).toBe("unknown")
        await expect(backend.receipt(crypto.randomUUID())).rejects.toThrow("different spend")
        await expect(backend.topUp(crypto.randomUUID())).rejects.toThrow("different top-up")
        await expect(backend.mine()).rejects.toThrow("invalid wallet amount")
    })
})
