import type {CheckoutTarget} from "./shop.ts"

export type WalletPaymentMethod = "card" | "paysafecard" | "phoneCredit" | "epin"
export type Pack = {quantity: number, cents: number}
// listCents only while a sale runs: the server's price before the cut.
export type WalletPack = Pack & {methods?: WalletPaymentMethod[], listCents?: number}
// The name picks the title only. A name this tab does not know reads as a plain sale.
export type ShekelSaleName = "sale" | "blackFriday" | "christmas" | "newYear" | "seasonStart"
export type ShekelSale = {name: ShekelSaleName, percentOff: number, endsAt: number}
export type WalletCatalog = {
    enabled: boolean
    liveMode: boolean
    topUpsPaused: boolean
    referenceUnitCents: number
    packs: WalletPack[]
    prices: Record<string, number>
    // The fewest Shekels a shortfall buys: a smaller charge would cost more in fees than it brings.
    smallestTopUp: number
    sale?: ShekelSale
}
export type WalletState = "pending" | "processing" | "paid" | "expired" | "failed" | "reversed" | "delivered" | "refunded" | "unknown"
type Operation = {id: string, operationId: string, sku: string, state: WalletState}
export type StreakRepair = {lostOn: string, days: number, expiresAt: number}
type Reversal = {refundedCents?: number, revokedShekels?: number}
export type WalletActivity = Operation & Reversal & {delta: number, cents: number, at: number, returnedShekels?: number}
type Balance = {liveMode: boolean, balance: number}
export type TopUpMethod = WalletPaymentMethod | "unknown"
export type TopUp = Operation & Reversal & Pack & Balance & {url?: string, method?: TopUpMethod, repairDay?: string}
export type WalletSpend = Operation & Balance & {cost: number, target?: CheckoutTarget, repairDay?: string}
export type WalletBalance = Balance & {activity: WalletActivity[]}

export const WALLET_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

// These are the goods this game can present and fulfill. Only a current server offer sets a price.
export const WALLET_GOODS = [
    "nameplate.solar", "nameplate.aurora", "nameplate.tidal", "frame.orbit", "pack.pl", "pack.pw", "pack.void", "emotes.rivals",
    "flag.week", "flag.month", "flag.year", "freeze", "repair",
] as const

export function validSelection(sku: string, target?: CheckoutTarget, repairDay?: string): boolean {
    if (sku === "repair") return target === undefined && typeof repairDay === "string" && /^\d{4}-\d{2}-\d{2}$/.test(repairDay)
    if (repairDay !== undefined || !WALLET_GOODS.some(good => good === sku)) return false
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

// The server's quote, repeated: the first tier starts at zero, the shortfall rounds up to a multiple of five and
// to the server's smallest top-up, and the charge interpolated between the packs' current prices rounds up to a
// whole cent. The server refuses any other amount. A debt can make the shortfall larger than any single top-up.
export function shortfall({enabled, topUpsPaused, packs, smallestTopUp}: WalletCatalog, cost: number, balance: number): Pack | undefined {
    if (!enabled || topUpsPaused || !Number.isSafeInteger(cost) || !Number.isSafeInteger(balance) || cost <= 0 || balance >= cost) return
    const quantity = Math.max(smallestTopUp, Math.ceil((cost - balance) / 5) * 5)
    let low = {quantity: 0, cents: 0}
    for (const high of packs) {
        if (quantity <= high.quantity) {
            const extra = (quantity - low.quantity) * (high.cents - low.cents)
            return {quantity, cents: low.cents + Math.ceil(extra / (high.quantity - low.quantity))}
        }
        low = high
    }
}
