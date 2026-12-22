import {Code, ConnectError, type PromiseClient} from "@connectrpc/connect"
import {outcomeOf} from "@clickplanet/net/connection.ts"
import {pause} from "@clickplanet/net/pause.ts"
import {retrying} from "@clickplanet/net/transport.ts"
import type {WalletService} from "../gen/grpc/shop/v1/wallet_connect.ts"
import {ShekelSaleName as SaleName, WalletPaymentMethod as Method, WalletState as State, type WalletSpend as SpendPb, type WalletTopUp as TopUpPb} from "../gen/grpc/shop/v1/wallet_pb.ts"
import type {CheckoutTarget} from "../domain/shop.ts"
import {sameTarget} from "../domain/shopReturn.ts"
import {samePack, validSelection, WALLET_GOODS, WALLET_ID, type ShekelSaleName, type TopUp, type WalletBalance, type WalletCatalog,
    type StreakRepair, type WalletSpend, type WalletState, type WalletPaymentMethod} from "../domain/wallet.ts"
import {absent} from "./clientTransport.ts"
import {SESSION_HEADER, type SessionProvider} from "./session.ts"
import {type BuyGood, type BuyPack, type Wallet, WalletRefused} from "./wallet.ts"

const STATES: Record<State, WalletState> = {
    [State.UNSPECIFIED]: "unknown",
    [State.PENDING]: "pending",
    [State.PROCESSING]: "processing",
    [State.PAID]: "paid",
    [State.EXPIRED]: "expired",
    [State.FAILED]: "failed",
    [State.REVERSED]: "reversed",
    [State.DELIVERED]: "delivered",
    [State.REFUNDED]: "refunded",
}

const WALLET_READ_RETRY_DELAY_MS = 500

// A tab older than the server can meet a method it does not know: it drops that method, never the pack.
const METHODS: Partial<Record<Method, WalletPaymentMethod>> = {
    [Method.CARD]: "card", [Method.PAYSAFECARD]: "paysafecard", [Method.PHONE_CREDIT]: "phoneCredit", [Method.EPIN]: "epin",
}
const ENUM_METHODS: Record<WalletPaymentMethod, Method> = {
    card: Method.CARD, paysafecard: Method.PAYSAFECARD, phoneCredit: Method.PHONE_CREDIT, epin: Method.EPIN,
}

const SALE_NAMES: Partial<Record<SaleName, ShekelSaleName>> = {
    [SaleName.SALE]: "sale", [SaleName.BLACK_FRIDAY]: "blackFriday", [SaleName.CHRISTMAS]: "christmas",
    [SaleName.NEW_YEAR]: "newYear", [SaleName.SEASON_START]: "seasonStart",
}

function methodOf(method: Method): WalletPaymentMethod | undefined {
    return method === Method.UNSPECIFIED ? "card" : METHODS[method]
}

function amount(value: bigint): number {
    const n = Number(value)
    if (!Number.isSafeInteger(n)) throw new Error("invalid wallet amount")
    return n
}

function orderOf({id, operationId, sku, quantity, cents, state, balance, liveMode, url, refundedCents, revokedShekels, method, repairDay}: TopUpPb): TopUp {
    if (!WALLET_ID.test(id) || !WALLET_ID.test(operationId) || !quantity || !cents) throw new Error("invalid top-up")
    if (sku === "repair" ? !validSelection(sku, undefined, repairDay) : repairDay) throw new Error("invalid repair target")
    const known = STATES[state]
    return {
        id, operationId, sku, quantity, cents, liveMode, balance: amount(balance), url: url || undefined, refundedCents, revokedShekels,
        method: methodOf(method) ?? "unknown", repairDay: repairDay || undefined,
        state: known === "delivered" || known === "refunded" ? "unknown" : known ?? "unknown",
    }
}

function receiptOf({id, operationId, sku, cost, target, state, balance, liveMode, repairDay}: SpendPb): WalletSpend {
    const where: CheckoutTarget | undefined = target.case === "submissionId" ? {kind: "submission", id: target.value}
        : target.case === "flag" ? {kind: "flag", flag: target.value} : undefined
    if (!WALLET_ID.test(id) || !WALLET_ID.test(operationId) || !cost || !validSelection(sku, where, repairDay || undefined)) {
        throw new Error("invalid spend receipt")
    }
    const known = STATES[state]
    return {
        id, operationId, sku, cost, target: where, repairDay: repairDay || undefined, liveMode, balance: amount(balance),
        state: known === "delivered" || known === "refunded" || known === "processing" ? known : "unknown",
    }
}

export class ConnectWallet implements Wallet {
    constructor(private readonly client: PromiseClient<typeof WalletService>, private readonly session: SessionProvider) {}

    public async catalog(): Promise<WalletCatalog | undefined> {
        try {
            const result = await retrying(() => this.client.getWalletCatalog({}), "GetWalletCatalog")
            // Even a disabled store can have receipts. Keep its mode, but expose no offers.
            const {enabled, liveMode, topUpsPaused, referenceUnitCents, smallestTopUp} = result
            if (!enabled) return {enabled, liveMode, topUpsPaused, referenceUnitCents, smallestTopUp, packs: [], prices: {}}
            const sale = result.sale && {
                name: SALE_NAMES[result.sale.name] ?? "sale", percentOff: result.sale.percentOff,
                endsAt: result.sale.endsAt?.toDate().getTime() ?? 0,
            }
            const packs = result.packs.map(({quantity, cents, methods, listCents}) => {
                const known = [...new Set((methods ?? []).map(m => METHODS[m]).filter(m => m !== undefined))]
                // A choice needs the card and one more method. Anything else is a card-only pack.
                return {quantity, cents, listCents, methods: known.includes("card") && known.length > 1 ? known : ["card" as const]}
            }).sort((a, b) => a.quantity - b.quantity)
            // A missing tier changes the shortfall interpolation. Check new offers only.
            // A receipt retains its original terms, even after a pack leaves the catalog.
            const sizes = [50, 125, 350, 1000, 3000]
            if (packs.length !== sizes.length || (packs[0].listCents ?? packs[0].cents) !== referenceUnitCents * packs[0].quantity ||
                packs.some(({quantity, cents}, i) => quantity !== sizes[i] || cents <= (packs[i - 1]?.cents ?? 0))) {
                throw new Error("invalid pack tiers")
            }
            // A struck price shows only beside a sale, and only above the price paid.
            if (packs.some(({cents, listCents}) => sale ? listCents === undefined || listCents <= cents : listCents !== undefined)
                || (sale && (!(sale.percentOff > 0 && sale.percentOff < 100) || !sale.endsAt))
                || !Number.isSafeInteger(smallestTopUp) || smallestTopUp < 15 || smallestTopUp % 5 !== 0 || smallestTopUp > 3000) {
                throw new Error("invalid wallet sale")
            }
            const prices: Record<string, number> = Object.create(null)
            for (const {sku, cost} of result.offers) {
                if (!WALLET_GOODS.some(good => good === sku)) continue
                if (!cost || sku in prices) throw new Error("invalid wallet offer")
                prices[sku] = cost
            }
            return {enabled, liveMode, topUpsPaused, referenceUnitCents, smallestTopUp, packs, prices, ...sale && {sale}}
        } catch (e) {
            if (absent(e)) return
            throw e
        }
    }

    public mine(signal?: AbortSignal): Promise<WalletBalance> {
        return this.buyer(signal, async options => {
            const read = () => this.client.getMyWallet({}, options)
            const {balance, activity, liveMode} = await read().catch(async error => {
                // A database deadline can surface as Internal. Retry the read once with the same buyer token.
                if (!(error instanceof ConnectError) || (error.code !== Code.Internal && outcomeOf(error) !== "missed")) throw error
                await pause(WALLET_READ_RETRY_DELAY_MS, signal)
                signal?.throwIfAborted()
                return read()
            })
            signal?.throwIfAborted()
            return {
                liveMode, balance: amount(balance),
                activity: activity.map(({id, operationId, sku, delta, cents, state, at, refundedCents, revokedShekels, returnedShekels}) => ({
                    refundedCents, revokedShekels, returnedShekels,
                    id, operationId, sku, delta: amount(delta), cents, state: STATES[state] ?? "unknown", at: at?.toDate().getTime() ?? 0,
                })),
            }
        })
    }

    public repair(signal?: AbortSignal): Promise<StreakRepair | undefined> {
        return this.buyer(signal, async options => {
            const {lostOn, days, expiresAt} = await this.client.getMyStreakRepair({}, options)
            if (!lostOn) return
            if (!validSelection("repair", undefined, lostOn) || days < 2 || !expiresAt) throw new Error("invalid streak repair")
            return {lostOn, days, expiresAt: expiresAt.toDate().getTime()}
        })
    }

    public create({operationId, quantity, cents, startsNow, liveMode, sku, source, method = "card", repairDay}: BuyPack, signal?: AbortSignal): Promise<TopUp> {
        return this.buyer(signal, async options => {
            const order = orderOf(await this.client.createTopUp({
                operationId, quantity, expectedCents: cents, startsNow, liveMode, sku, source,
                method: ENUM_METHODS[method], repairDay,
            }, options))
            if (order.liveMode !== liveMode || order.operationId !== operationId || order.sku !== (sku ?? "") || order.repairDay !== repairDay
                || !samePack(order, {quantity, cents}) || (order.method ?? "card") !== method) {
                throw new Error("different top-up")
            }
            return order
        })
    }

    public topUp(id: string, signal?: AbortSignal): Promise<TopUp> {
        return this.buyer(signal, async options => {
            const order = orderOf(await this.client.getMyTopUp({id}, options))
            if (order.id !== id) throw new Error("different top-up")
            return {...order, url: undefined}
        })
    }

    public spend({operationId, sku, cost, startsNow, liveMode, target, repairDay}: BuyGood, signal?: AbortSignal): Promise<WalletSpend> {
        return this.buyer(signal, async options => {
            const spend = receiptOf(await this.client.spendShekels({
                operationId, sku, expectedShekels: cost, startsNow, liveMode, repairDay,
                target: target?.kind === "submission" ? {case: "submissionId", value: target.id}
                    : target && {case: "flag", value: target.flag},
            }, options))
            if (spend.liveMode !== liveMode || spend.operationId !== operationId || spend.sku !== sku || spend.cost !== cost || spend.repairDay !== repairDay ||
                (target && (!spend.target || !sameTarget(target, spend.target)))) throw new Error("different spend")
            return spend
        })
    }

    public receipt(operationId: string, signal?: AbortSignal): Promise<WalletSpend> {
        return this.buyer(signal, async options => {
            const receipt = receiptOf(await this.client.getMySpend({operationId}, options))
            if (receipt.operationId !== operationId) throw new Error("different spend")
            return receipt
        })
    }

    private async buyer<T>(signal: AbortSignal | undefined, send: (options: {headers: Headers, signal?: AbortSignal}) => Promise<T>): Promise<T> {
        const token = await this.session.identity()
        signal?.throwIfAborted()
        if (!token) throw new WalletRefused()
        try {
            return await send({headers: new Headers({[SESSION_HEADER]: token}), signal})
        } catch (e) {
            if (e instanceof ConnectError) {
                if (e.code === Code.NotFound) throw new WalletRefused("not-found", {cause: e})
                if ([Code.Unauthenticated, Code.PermissionDenied, Code.InvalidArgument, Code.FailedPrecondition, Code.AlreadyExists].includes(e.code)) {
                    throw new WalletRefused("unavailable", {cause: e})
                }
            }
            throw e
        }
    }
}
