import {cosmeticFailure, CosmeticFailure, Cosmetics} from "../../backends/cosmetics.ts"
import {canonicalFrameId, CosmeticOrder, outstanding} from "../../domain/cosmetics.ts"

const ORDER_PARAM = "cosmeticOrder"
const TAB_KEY = "clickplanet-cosmetic-visit"
const CHECKS_KEY = "clickplanet-cosmetic-checks"
const INTENT_MS = 15 * 60_000
export const MAX_COSMETIC_CHECKS = 16
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const PRODUCT = /^[a-z0-9][a-z0-9._-]{0,63}$/
export const CHECK_FOR_MS = 120_000

export type CosmeticReturn = {route: "paid" | "cancelled", orderId: string}
export type CosmeticCheck = {orderId: string, until: number}
export type CosmeticVisit = {
    productId?: string
    itemId?: string
    inventory?: true
    back?: CosmeticReturn
    accountId?: string
}

export function cosmeticReturnOf(page: URL): CosmeticReturn | undefined {
    if (page.searchParams.has("shekels")) return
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

// A departure only associates the displayed piece with a future return for this exact order.
// Reloading a return or linking it to a buyer must not extend its lifetime.
export function rememberCosmeticVisit(visit?: CosmeticVisit, departure?: string): void {
    try {
        if (!visit) return window.sessionStorage.removeItem(TAB_KEY)
        const saved = visit.back && savedVisit()
        const until = saved && saved.visit.back?.orderId === visit.back?.orderId ? saved.until : Date.now() + INTENT_MS
        window.sessionStorage.setItem(TAB_KEY, JSON.stringify({...visit, departure, until}))
    } catch {
        // Email sign-in and the current return still work without tab storage.
    }
}

function savedVisit(): {visit: CosmeticVisit, until: number, departure?: string} | undefined {
    try {
        const saved = JSON.parse(window.sessionStorage.getItem(TAB_KEY) ?? "null") as
            (CosmeticVisit & {until: number, departure?: string}) | null
        const now = Date.now()
        if (!saved) return
        if (typeof saved.until !== "number" || saved.until <= now || saved.until > now + INTENT_MS) {
            window.sessionStorage.removeItem(TAB_KEY)
            return
        }
        const {back, departure, productId, itemId, inventory, accountId, until} = saved
        const visit: CosmeticVisit = {}
        if (departure !== undefined && (typeof departure !== "string" || !UUID.test(departure))) return
        if (back !== undefined) {
            if (!back || (back.route !== "paid" && back.route !== "cancelled")
                || typeof back.orderId !== "string" || !UUID.test(back.orderId)) return
            visit.back = {route: back.route, orderId: back.orderId}
        }
        if (accountId !== undefined) {
            if (typeof accountId !== "string" || !accountId) return
            visit.accountId = accountId
        }
        if (typeof productId === "string" && PRODUCT.test(productId)) {
            visit.productId = productId
            if (typeof itemId === "string" && PRODUCT.test(itemId)) visit.itemId = canonicalFrameId(itemId)
        } else if (!back && productId !== undefined) return
        else if (inventory === true && !back) visit.inventory = true
        return {visit, until, departure}
    } catch {
        // A missing or unreadable visit opens nothing.
    }
}

export function visitForReturn(back: CosmeticReturn): CosmeticVisit {
    const saved = savedVisit()
    const original = saved?.departure === back.orderId || saved?.visit.back?.orderId === back.orderId
    const visit = original ? {...saved.visit, back} : {back}
    rememberCosmeticVisit(visit)
    return visit
}

export function forgetCosmeticReturn(orderId: string): void {
    if (savedVisit()?.visit.back?.orderId === orderId) rememberCosmeticVisit()
}

// The destination changes with each redirect. The outstanding checks belong to the buyer, independently
// of that destination. Never persist an offer, a payment result or consent in these references.
export function newCosmeticCheck(orderId: string): CosmeticCheck {
    const saved = savedVisit()
    const until = saved?.visit.back?.orderId === orderId ? saved.until : Date.now() + INTENT_MS
    return {orderId, until}
}

export function savedCosmeticChecks(accountId: string): CosmeticCheck[] {
    return storedChecks(accountId)
}

// Before the profile arrives the only safe question is whether checkout needs to wait.
export function hasSavedCosmeticChecks(): boolean {
    return storedChecks().length > 0
}

function storedChecks(accountId?: string): CosmeticCheck[] {
    try {
        const raw = window.sessionStorage.getItem(CHECKS_KEY)
        if (!raw || raw.length > 4096) return []
        const saved = JSON.parse(raw)
        if (typeof saved?.accountId !== "string" || !saved.accountId || !Array.isArray(saved.checks)) return []
        if (accountId !== undefined && saved.accountId !== accountId) return []
        const now = Date.now()
        const checks = new Map<string, CosmeticCheck>()
        for (const entry of saved.checks.slice(-MAX_COSMETIC_CHECKS)) {
            if (!entry || typeof entry.orderId !== "string" || !UUID.test(entry.orderId) ||
                !Number.isSafeInteger(entry.until) || entry.until <= now || entry.until > now + INTENT_MS) continue
            checks.set(entry.orderId, {orderId: entry.orderId, until: entry.until})
        }
        const valid = [...checks.values()]
        // A far-future deadline must not become valid as the tab ages.
        if (accountId && valid.length !== saved.checks.length) saveCosmeticChecks(accountId, valid)
        return valid
    } catch {
        return []
    }
}

export function saveCosmeticChecks(accountId: string, checks: readonly CosmeticCheck[]): void {
    try {
        const refs = checks.filter(check => check.until > Date.now()).slice(-MAX_COSMETIC_CHECKS)
            .map(({orderId, until}) => ({orderId, until}))
        if (!refs.length) return window.sessionStorage.removeItem(CHECKS_KEY)
        window.sessionStorage.setItem(CHECKS_KEY, JSON.stringify({accountId, checks: refs}))
    } catch {
        // The current page still retains its buyer-only reads without tab storage.
    }
}

export function visitFromCosmetics(page: URL): CosmeticVisit | undefined {
    // A wallet return belongs to the top-up. Do not open a second dialog from a saved sign-in.
    if (page.searchParams.has("shekels")) return
    const back = cosmeticReturnOf(page)
    if (back) return visitForReturn(back)
    if (page.searchParams.has(ORDER_PARAM) || page.searchParams.has("shop") || page.searchParams.has("checkout")) {
        rememberCosmeticVisit()
        return
    }
    const saved = savedVisit()
    if (!saved?.departure) return saved?.visit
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
