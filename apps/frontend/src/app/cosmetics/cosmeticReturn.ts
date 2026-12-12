import {cosmeticFailure, CosmeticFailure, Cosmetics} from "../../backends/cosmetics.ts"
import {CosmeticOrder, outstanding} from "../../domain/cosmetics.ts"

const ORDER_PARAM = "cosmeticOrder"
const TAB_KEY = "clickplanet-cosmetic-visit"
const INTENT_MS = 15 * 60_000
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const PRODUCT = /^[a-z0-9][a-z0-9._-]{0,63}$/
export const CHECK_FOR_MS = 120_000

export type CosmeticReturn = {route: "paid" | "cancelled", orderId: string}
export type CosmeticVisit = {productId?: string, itemId?: string, back?: CosmeticReturn}

export function cosmeticReturnOf(page: URL): CosmeticReturn | undefined {
    const routes = page.searchParams.getAll("shop")
    const route = routes[0]
    const ids = page.searchParams.getAll(ORDER_PARAM)
    if (routes.length !== 1 || (route !== "paid" && route !== "cancelled") || page.searchParams.has("checkout")) return
    if (ids.length === 1 && UUID.test(ids[0])) return {route, orderId: ids[0].toLowerCase()}
}

export function withoutCosmeticReturn(page: URL): URL {
    const clean = new URL(page)
    if (clean.searchParams.has(ORDER_PARAM)) {
        clean.searchParams.delete(ORDER_PARAM)
        clean.searchParams.delete("shop")
        clean.searchParams.delete("checkout")
    }
    return clean
}

// Keep just the product or the order lookup through OAuth. Neither consent nor any payment state crosses the trip.
export function rememberCosmeticVisit(visit?: CosmeticVisit): void {
    try {
        if (visit) window.sessionStorage.setItem(TAB_KEY, JSON.stringify({...visit, until: Date.now() + INTENT_MS}))
        else window.sessionStorage.removeItem(TAB_KEY)
    } catch {
        // Email sign-in and the current return still work without tab storage.
    }
}

export function visitFromCosmetics(page: URL): CosmeticVisit | undefined {
    if (page.searchParams.has(ORDER_PARAM)) {
        const back = cosmeticReturnOf(page)
        rememberCosmeticVisit(back && {back})
        return back && {back}
    }
    if (page.searchParams.has("shop") || page.searchParams.has("checkout")) {
        rememberCosmeticVisit()
        return
    }
    try {
        const visit = JSON.parse(window.sessionStorage.getItem(TAB_KEY) ?? "null") as (CosmeticVisit & {until: number}) | null
        const now = Date.now()
        if (!visit || typeof visit.until !== "number" || visit.until <= now || visit.until > now + INTENT_MS) return
        const {back, productId, itemId} = visit
        if (back && (back.route === "paid" || back.route === "cancelled")
            && typeof back.orderId === "string" && UUID.test(back.orderId)) {
            return {back: {route: back.route, orderId: back.orderId}}
        }
        if (back !== undefined) return
        if (productId === undefined) return {}
        if (typeof productId === "string" && PRODUCT.test(productId)) {
            return typeof itemId === "string" && PRODUCT.test(itemId) ? {productId, itemId} : {productId}
        }
    } catch {
        // A missing or unreadable visit opens nothing.
    }
}

export type OrderFailure = CosmeticFailure | "timeout"

// Only reads. One at a time, bounded even when a read stalls. A manual check starts a new window.
export function watchCosmeticOrder(
    backend: Pick<Cosmetics, "getMyCosmeticOrder">,
    orderId: string,
    found: (order: CosmeticOrder) => void,
    failed: (failure: OrderFailure) => void,
): () => void {
    const request = new AbortController()
    let retry: ReturnType<typeof setTimeout> | undefined
    let delay = 2_000
    const timeout = setTimeout(() => {
        stop()
        failed("timeout")
    }, CHECK_FOR_MS)

    function stop() {
        clearTimeout(timeout)
        clearTimeout(retry)
        request.abort()
    }

    async function read() {
        let order: CosmeticOrder
        try {
            order = await backend.getMyCosmeticOrder(orderId, request.signal)
            if (order.orderId !== orderId) throw new Error("another cosmetic order")
        } catch (e) {
            if (request.signal.aborted) return
            const failure = cosmeticFailure(e)
            if (failure === "failed") schedule()
            else stop()
            failed(failure)
            return
        }
        if (request.signal.aborted) return
        if (outstanding(order)) schedule()
        else stop()
        found(order)
    }

    function schedule() {
        retry = setTimeout(() => void read(), delay)
        delay = Math.min(15_000, delay * 2)
    }

    void read()
    return stop
}
