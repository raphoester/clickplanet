import {type Pack, type WalletPaymentMethod, validSelection, WALLET_ID} from "../../domain/wallet.ts"
import type {WalletSelection} from "./walletStore.ts"

export type WalletVisit = {
    id?: string, cancelled?: boolean, reportCancel?: boolean,
    signIn?: boolean, liveMode?: boolean, quote?: Pack, selection?: WalletSelection, method?: WalletPaymentMethod,
}
type Pending = {operationId: string, liveMode: boolean}
export type PendingSpend = Pending & {selection: WalletSelection, cost: number, known?: boolean}
export type PendingTopUp = Pending & Pack & {sku?: string, id?: string, selection?: WalletSelection, method?: WalletPaymentMethod}
type Recovery = {spend?: PendingSpend, payment?: PendingTopUp, retries?: PendingSpend[]}

const VISIT = "clickplanet-wallet-visit"
const WINDOW_MS = 2 * 60 * 60_000
const INTENT_MS = 15 * 60_000

// There is no proof of payment, consent or checkout URL in tab storage. The references only tell
// the game which buyer-scoped reads to make, and which original UUID to keep for a manual retry.
function keep(key: string, value: unknown, lifetime: number) {
    try {
        if (!value) window.sessionStorage.removeItem(key)
        else window.sessionStorage.setItem(key, JSON.stringify({until: Date.now() + lifetime, value}))
    } catch {
        // The current page and a fresh return URL still work without storage.
    }
}

function read<T>(key: string, lifetime: number): T | undefined {
    try {
        const raw = window.sessionStorage.getItem(key)
        if (!raw || raw.length > 4096) return
        const {until, value} = JSON.parse(raw)
        const now = Date.now()
        if (Number.isSafeInteger(until) && until > now && until <= now + lifetime) return value
        window.sessionStorage.removeItem(key)
    } catch {
        // An interrupted save must not prevent a new buyer-only lookup.
    }
}

function validChoice(choice: WalletSelection): boolean {
    return typeof choice?.label === "string" && choice.label.length > 0 && choice.label.length <= 512
        && choice.onDelivered === undefined && validSelection(choice.sku, choice.target, choice.repairDay)
}

function validMethod(method: unknown): method is WalletPaymentMethod {
    return method === undefined || method === "card" || method === "paysafecard" || method === "phoneCredit" || method === "epin"
}

export function rememberWalletVisit(visit?: WalletVisit) {
    keep(VISIT, visit, INTENT_MS)
}

export function visitFromWallet(page: URL, afterSignIn: boolean): WalletVisit | undefined {
    const params = page.searchParams
    if (params.has("shop") || params.has("checkout") || params.has("cosmeticOrder")) return
    if (params.has("shekels")) {
        const routes = params.getAll("shekels")
        const ids = params.getAll("order")
        if (routes.length !== 1 || !["paid", "cancelled"].includes(routes[0]) || ids.length !== 1 || !WALLET_ID.test(ids[0])) return
        const result = {id: ids[0].toLowerCase(), cancelled: routes[0] === "cancelled"}
        rememberWalletVisit(result)
        return {...result, reportCancel: result.cancelled}
    }
    const saved = read<WalletVisit>(VISIT, INTENT_MS)
    if (saved?.id && WALLET_ID.test(saved.id)) return {id: saved.id, cancelled: saved.cancelled === true}
    if (afterSignIn && saved?.signIn && typeof saved.liveMode === "boolean" && validMethod(saved.method)
        && (!saved.selection || validChoice(saved.selection))) {
        return {signIn: true, liveMode: saved.liveMode, selection: saved.selection, quote: saved.quote,
            method: saved.method ?? "card"}
    }
}

export function withoutWalletReturn(page: URL): URL {
    const clean = new URL(page)
    if (clean.searchParams.has("shekels")) {
        clean.searchParams.delete("shekels")
        clean.searchParams.delete("order")
        // Xsolla's Pay Station adds these to the return address. Only the server's answer counts.
        for (const name of ["user_id", "status", "invoice_id"]) clean.searchParams.delete(name)
    }
    return clean
}

function key(buyer: string) {
    return `clickplanet-wallet-${buyer}`
}

export function saveRecovery(buyer: string, {spend, payment, retries}: Recovery) {
    keep(key(buyer), spend || payment || retries?.length ? {spend, payment, retries} : undefined, WINDOW_MS)
}

export function savedRecovery(buyer: string, liveMode?: boolean): Recovery {
    // Older tabs never recorded the mode of the prompt. Never turn one of their
    // operation IDs into a new purchase. Returned order IDs still get a private read.
    const valid = (item: Pending) => item && WALLET_ID.test(item.operationId)
        && typeof item.liveMode === "boolean" && (liveMode === undefined || item.liveMode === liveMode)
    const validSpend = (spend: PendingSpend) => valid(spend) && validChoice(spend.selection)
        && Number.isSafeInteger(spend.cost) && spend.cost > 0
    const {spend, payment, retries} = read<Recovery>(key(buyer), WINDOW_MS) ?? {}
    const saved: Recovery = {}
    if (spend && validSpend(spend)) saved.spend = spend
    if (Array.isArray(retries)) saved.retries = retries.filter(validSpend)
    if (payment && valid(payment) && (!payment.id || WALLET_ID.test(payment.id))
        && Number.isSafeInteger(payment.quantity) && Number.isSafeInteger(payment.cents)
        && (!payment.selection || validChoice(payment.selection))
        && (!payment.sku || payment.selection?.sku === payment.sku)
        && validMethod(payment.method)) saved.payment = {...payment, method: payment.method ?? "card"}
    return saved
}
