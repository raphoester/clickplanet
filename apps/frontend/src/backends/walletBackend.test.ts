import {afterEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError, type PromiseClient} from "@connectrpc/connect"
import {Timestamp} from "@bufbuild/protobuf"
import type {WalletService} from "../gen/grpc/shop/v1/wallet_connect.ts"
import {GetMyWalletResponse, GetWalletCatalogResponse, WalletSpend, WalletState, WalletTopUp} from "../gen/grpc/shop/v1/wallet_pb.ts"
import {gameClients} from "./clients.ts"
import {NoSession, SESSION_HEADER} from "./session.ts"
import {ConnectWallet} from "./walletBackend.ts"
import {WalletRefused} from "./wallet.ts"

const operationId = crypto.randomUUID()
const id = crypto.randomUUID()
const pack = {quantity: 50, cents: 200}
const terms = {...pack, operationId, startsNow: true}
const sku = "flag.week"
const target = {kind: "flag", flag: "r-ana"} as const
const spend = {sku, cost: 100, target, startsNow: true, operationId}
const order = new WalletTopUp({...pack, id, operationId, state: WalletState.PENDING, url: "https://checkout.stripe.com/x"})
const receipt = new WalletSpend({id, operationId, sku, cost: 100, state: WalletState.DELIVERED, target: {case: "flag", value: "r-ana"}})
function adapter(client: Record<string, unknown>, session = new NoSession()) {
    return new ConnectWallet(client as unknown as PromiseClient<typeof WalletService>, session)
}

function linked() {
    const session = new NoSession()
    session.identity = vi.fn(async () => "linked")
    return session
}

afterEach(() => vi.unstubAllGlobals())

describe("ConnectWallet", () => {
    it("exposes a public catalog, sends identity only on private POSTs and converts signed amounts at the edge", async () => {
        const calls: RequestInit[] = []
        const replies = [
            new GetWalletCatalogResponse(),
            new GetMyWalletResponse({balance: -18n, activity: [{
                id, operationId, sku, delta: -100n, state: WalletState.PROCESSING, at: Timestamp.fromDate(new Date(1_000)),
            }]}),
            order, order, receipt, receipt,
        ]
        vi.stubGlobal("fetch", async (_url: string, init: RequestInit) => {
            calls.push(init)
            return new Response(replies.shift()!.toBinary(), {headers: {"content-type": "application/proto"}})
        })
        const backend = new ConnectWallet(gameClients({baseUrl: "https://api.test"}).wallet, linked())
        expect(await backend.catalog()).toBeUndefined()
        expect(await backend.mine()).toEqual({
            balance: -18, activity: [{id, operationId, sku, delta: -100, cents: 0, refundedCents: 0, revokedShekels: 0, returnedShekels: 0, state: "processing", at: 1000}],
        })
        expect(await backend.create(terms)).toMatchObject({url: order.url, balance: 0})
        expect((await backend.topUp(id)).url).toBeUndefined()
        expect(await backend.spend(spend)).toMatchObject({target, state: "delivered"})
        expect(await backend.receipt(operationId)).toMatchObject({cost: 100, balance: 0})
        expect(calls.map(call => call.method)).toEqual(["GET", "POST", "POST", "POST", "POST", "POST"])
        expect(calls.map(call => new Headers(call.headers).get(SESSION_HEADER))).toEqual([null, ...Array(5).fill("linked")])
    })

    it("rejects incomplete tiers, excludes unknown goods, and distinguishes a missing service from a bad catalog", async () => {
        const getWalletCatalog = vi.fn().mockRejectedValueOnce(new ConnectError("", Code.Unimplemented))
            .mockResolvedValueOnce({enabled: true, packs: [], offers: []})
            .mockResolvedValueOnce({enabled: true, referenceUnitCents: 4,
                packs: [pack, {quantity: 250, cents: 950}, {quantity: 500, cents: 1800}, {quantity: 1000, cents: 3400}, {quantity: 1875, cents: 6000}],
                offers: [{sku, cost: 100}, {sku: "bomb", cost: 25}, {sku: "__proto__", cost: 5}]})
        const backend = adapter({getWalletCatalog})
        expect(await backend.catalog()).toBeUndefined()
        await expect(backend.catalog()).rejects.toThrow("tiers")
        expect((await backend.catalog())?.prices).toEqual({[sku]: 100})
    })

    it("does not mint or send a guest write, does not retry a write, and echoes exact terms and targets", async () => {
        const createTopUp = vi.fn().mockRejectedValueOnce(new ConnectError("", Code.Unavailable))
        await expect(adapter({createTopUp}).create(terms)).rejects.toBeInstanceOf(WalletRefused)
        expect(createTopUp).not.toHaveBeenCalled()
        const spendShekels = vi.fn().mockResolvedValue(receipt)
        const backend = adapter({createTopUp, spendShekels}, linked())
        await expect(backend.create({...terms, sku, source: "mail:demo"})).rejects.toBeInstanceOf(ConnectError)
        expect(createTopUp).toHaveBeenCalledOnce()
        expect(createTopUp.mock.calls[0][0]).toEqual({operationId, expectedCents: 200, quantity: 50, startsNow: true, sku, source: "mail:demo"})
        await expect(backend.spend({...spend, target: {kind: "submission", id}})).rejects.toThrow("different spend")
        expect(spendShekels.mock.calls[0][0]).toEqual({
            operationId, expectedShekels: 100, sku, startsNow: true, target: {case: "submissionId", value: id},
        })
    })

    it("reads original top-up terms with cumulative clawbacks and separates net activity from returns", async () => {
        const refund = {refundedCents: 50, revokedShekels: 12}
        const backend = adapter({
            getMyTopUp: async () => new WalletTopUp({...order, ...refund, state: WalletState.PAID}),
            getMyWallet: async () => new GetMyWalletResponse({activity: [
                {...refund, id, operationId, delta: 38n, cents: 150, state: WalletState.PAID},
                {id: crypto.randomUUID(), operationId: crypto.randomUUID(), sku, delta: 0n, returnedShekels: 100, state: WalletState.REFUNDED},
            ]}),
        }, linked())
        expect(await backend.topUp(id)).toMatchObject({...pack, ...refund, state: "paid"})
        const {activity} = await backend.mine()
        expect(activity[0]).toMatchObject({...refund, delta: 38, cents: 150, returnedShekels: 0})
        expect(activity[1]).toMatchObject({delta: 0, cents: 0, returnedShekels: 100, state: "refunded"})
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
