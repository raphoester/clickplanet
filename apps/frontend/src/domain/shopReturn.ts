import type {CheckoutTarget, Plan} from "./shop.ts"

// These are routes back to the game. Either can lead to any payment state.
export type ShopReturn = {route: "paid" | "cancelled", checkout?: string}
export type CheckoutState = "pending" | "paid" | "reversed" | "failed" | "expired" | "refundPending"
export type Checkout = {state: CheckoutState, plan: Plan, target: CheckoutTarget}
export type ShopNotice = CheckoutState | "checking" | "unconfirmed"

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export function shopReturnOf(url: URL): ShopReturn | undefined {
    if (url.searchParams.has("cosmeticOrder")) return undefined
    const route = url.searchParams.get("shop")
    if (route !== "paid" && route !== "cancelled") return undefined
    const ids = url.searchParams.getAll("checkout")
    return ids.length === 1 && UUID.test(ids[0]) ? {route, checkout: ids[0]} : {route}
}

export function withoutShopReturn(url: URL): URL {
    const stripped = new URL(url)
    if (shopReturnOf(url)) {
        stripped.searchParams.delete("shop")
        stripped.searchParams.delete("checkout")
    }
    return stripped
}

export function sameTarget(a: CheckoutTarget, b: CheckoutTarget): boolean {
    return a.kind === "submission" ? b.kind === "submission" && a.id === b.id : b.kind === "flag" && a.flag === b.flag
}
