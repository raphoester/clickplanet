import type {CheckoutTarget} from "./shop.ts"

export type WalletPaymentMethod = "card" | "paysafecard" | "phoneCredit" | "epin"
export type Pack = {quantity: number, cents: number}
export type WalletPack = Pack & {methods?: WalletPaymentMethod[]}
export type WalletCatalog = {
    enabled: boolean
    liveMode: boolean
    topUpsPaused: boolean
    referenceUnitCents: number
    packs: WalletPack[]
    prices: Record<string, number>
}
export type WalletState = "pending" | "processing" | "paid" | "expired" | "failed" | "reversed" | "delivered" | "refunded" | "unknown"
type Operation = {id: string, operationId: string, sku: string, state: WalletState}
type Reversal = {refundedCents?: number, revokedShekels?: number}
export type WalletActivity = Operation & Reversal & {delta: number, cents: number, at: number, returnedShekels?: number}
type Balance = {liveMode: boolean, balance: number}
export type TopUpMethod = WalletPaymentMethod | "unknown"
export type TopUp = Operation & Reversal & Pack & Balance & {url?: string, method?: TopUpMethod}
export type WalletSpend = Operation & Balance & {cost: number, target?: CheckoutTarget}
export type WalletBalance = Balance & {activity: WalletActivity[]}

export const WALLET_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

// These are the goods this game can present and fulfill. Only a current server offer sets a price.
export const WALLET_GOODS = [
    "nameplate.solar", "nameplate.aurora", "nameplate.tidal", "frame.orbit", "pack.pl", "pack.pw", "emotes.rivals",
    "flag.week", "flag.month", "flag.year", "freeze",
] as const

export function validSelection(sku: string, target?: CheckoutTarget): boolean {
    if (!WALLET_GOODS.some(good => good === sku)) return false
    if (!sku.startsWith("flag.")) return target === undefined
    const value = target?.kind === "submission" ? target.id : target?.kind === "flag" ? target.flag : undefined
    return typeof value === "string" && value.length > 0
}

export function samePack(a: Pack, b?: Pack): boolean {
    return a.quantity === b?.quantity && a.cents === b.cents
}

export function methodsForQuote(catalog: WalletCatalog, quote: Pack, exact: boolean): WalletPaymentMethod[] {
    if (exact) return ["card"]
    const methods = catalog.packs.find(pack => samePack(pack, quote))?.methods
    return methods?.length ? methods : ["card"]
}

// The first tier starts at zero. Round the shortfall up to a multiple of five and the interpolated
// charge up to a whole cent. A debt can make the shortfall larger than any single top-up.
export function shortfall({enabled, topUpsPaused, packs}: WalletCatalog, cost: number, balance: number): Pack | undefined {
    if (!enabled || topUpsPaused || !Number.isSafeInteger(cost) || !Number.isSafeInteger(balance) || cost <= 0 || balance >= cost) return
    const quantity = Math.max(15, Math.ceil((cost - balance) / 5) * 5)
    let low = {quantity: 0, cents: 0}
    for (const high of packs) {
        if (quantity <= high.quantity) {
            const extra = (quantity - low.quantity) * (high.cents - low.cents)
            return {quantity, cents: low.cents + Math.ceil(extra / (high.quantity - low.quantity))}
        }
        low = high
    }
}
