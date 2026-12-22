import type {ReactNode} from "react"
import {useEffect} from "react"
import {create} from "zustand"
import {type Wallet, WalletRefused} from "../../backends/wallet.ts"
import type {CheckoutTarget} from "../../domain/shop.ts"
import {sameTarget} from "../../domain/shopReturn.ts"
import {
    type Pack, methodsForQuote, samePack, shortfall, type TopUp, type WalletPaymentMethod, validSelection, WALLET_GOODS, WALLET_ID,
    type StreakRepair, type WalletActivity, type WalletCatalog, type WalletSpend,
} from "../../domain/wallet.ts"
import type {AccountStore} from "../account/accountStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {visitSource} from "../flags/mailVisit.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {buyerOf, sameBuyer} from "../shop/buyer.ts"
import {trackShop} from "../shop/journey.ts"
import {useShop} from "../shop/shopStore.ts"
import {
    type PendingSpend, type PendingTopUp, rememberWalletVisit, savedRecovery, saveRecovery, type WalletVisit,
} from "./walletReturn.ts"

type Account = Pick<AccountStore, "state" | "subscribe" | "load">
type Navigate = (url: string) => void
// art: the item's own picture, shown beside its name in the review.
export type WalletSelection = {
    sku: string, label: string, art?: ReactNode, target?: CheckoutTarget, repairDay?: string, onDelivered?: () => void,
}

export type WalletStore = {
    mode: "loading" | "direct" | "shekels" | "error"
    catalog?: WalletCatalog
    demo: boolean
    linked: boolean
    buyerId?: string
    balance?: number
    activity: WalletActivity[]
    loading: boolean
    readError: boolean
    dialog?: "signIn" | "wallet" | "spend" | "topUp" | "result"
    selection?: WalletSelection
    quote?: Pack
    method: WalletPaymentMethod
    exact: boolean
    busy: boolean
    error?: "unavailable" | "unconfirmed"
    topUp?: TopUp
    spend?: WalletSpend
    cancelled: boolean
    canRetry: boolean
    pendingTarget?: CheckoutTarget
    pendingSku?: string
    pendingFreeze: boolean
    deliveredFreeze: number
    repair?: StreakRepair
    repairLoading: boolean
    repairError: boolean
    deliveredRepair: number
    refreshRepair: () => void
    open: () => void
    select: (selection: WalletSelection) => void
    choose: (pack: Pack, exact?: boolean) => void
    chooseMethod: (method: WalletPaymentMethod) => void
    back: () => void
    close: () => void
    confirm: (review: WalletStore) => void
    retry: () => void
    refresh: () => void
    // Reads the catalog again without leaving the shop's mode: a sale that starts or ends.
    refreshCatalog: () => void
    check: (item: WalletActivity) => void
    serve: (backend: Wallet, account: Account, navigate: Navigate, visit?: WalletVisit) => () => void
}

const CLOSED = {
    dialog: undefined, selection: undefined, quote: undefined, method: "card" as WalletPaymentMethod, exact: false, error: undefined,
    topUp: undefined, spend: undefined, cancelled: false, canRetry: false,
}
const EMPTY = {
    ...CLOSED, linked: false, busy: false, loading: false, readError: false, balance: undefined, activity: [],
    pendingTarget: undefined, pendingSku: undefined, pendingFreeze: false, deliveredFreeze: 0,
    buyerId: undefined, repair: undefined, repairLoading: false, repairError: false, deliveredRepair: 0,
}
type Check = {liveMode?: boolean} & (
    {kind: "spend", operationId: string, requested?: WalletSelection} | {kind: "topUp", id?: string}
)

function waiting(state: string) {
    return state === "pending" || state === "processing" || state === "unknown"
}

function matches({selection: {sku, target, repairDay}, cost}: PendingSpend, other: Pick<WalletSelection, "sku" | "target" | "repairDay">, price: number) {
    return sku === other.sku && cost === price && repairDay === other.repairDay &&
        (target ? !!other.target && sameTarget(target, other.target) : !other.target)
}

function eligible(state: WalletStore, selection: WalletSelection) {
    const {sku, target, repairDay} = selection
    return validSelection(sku, target, repairDay) && (sku !== "repair" ||
        (!state.repairLoading && !state.repairError && !!state.repair && state.repair.lostOn === repairDay && state.repair.expiresAt > Date.now()))
}

// Time added after a verified credit is for spending, never for starting another repair checkout.
export function canFundRepair(day?: string) {
    return day === undefined || day === new Date().toISOString().slice(0, 10)
}

function product(selection?: WalletSelection) {
    const sku = WALLET_GOODS.find(good => good === selection?.sku)
    return sku === "repair" ? "shekels" : sku ?? "shekels"
}

// Xsolla's sandbox and live Pay Station have different origins: a test order never opens the live page.
function validXsollaPage(page: URL, liveMode: boolean) {
    return page.origin === (liveMode ? "https://secure.xsolla.com" : "https://sandbox-secure.xsolla.com")
        && page.pathname === "/paystation4/" && !page.username && !page.password && !page.hash
        && [...page.searchParams.keys()].length === 1 && page.searchParams.has("token")
        && !!page.searchParams.get("token")
}

// History is net. A reversal can change a completed receipt, but only its own buyer-scoped
// lookup has the original terms. A partial refund leaves a top-up in the paid state.
function changedRefund({activity, topUp, spend}: WalletStore): Check | undefined {
    if (topUp?.state === "paid") {
        const row = activity.find(item => item.id === topUp.id)
        if (row && (row.state === "reversed" || (row.refundedCents ?? 0) > (topUp.refundedCents ?? 0))) {
            return {kind: "topUp", id: topUp.id, liveMode: topUp.liveMode}
        }
    }
    if (spend?.state === "delivered" && activity.some(item => item.id === spend.id && item.state === "refunded")) {
        return {kind: "spend", operationId: spend.operationId, liveMode: spend.liveMode}
    }
}

export const useWallet = create<WalletStore>()((set, get) => {
    let backend: Wallet
    let account: Account
    let navigate: Navigate
    let visit: WalletVisit | undefined
    let buyer: ReturnType<typeof buyerOf>
    let session = new AbortController()
    let catalogRead = 0
    let walletRead = 0
    let repairRead = 0
    let repairEnd: ReturnType<typeof setTimeout> | undefined
    let profileWait: ReturnType<typeof setTimeout> | undefined
    let timer: ReturnType<typeof setTimeout> | undefined
    let until = 0
    let dismissals = 0
    // A dismissed check must not release a flag, freeze or collection reservation. A top-up has
    // its own identity and can never be interpreted as a spend, even if it quotes the same SKU.
    let purchase: PendingSpend | undefined
    let payment: PendingTopUp | undefined
    let checking: Check | undefined
    // A definitive missing receipt releases the hold. A later, explicit confirmation of the
    // same choice still reuses its UUID in case the original request reached the server late.
    let retries: PendingSpend[] = []

    function remember() {
        if (buyer?.accountId && !backend.demo) saveRecovery(buyer.accountId, {spend: purchase, payment, retries})
        const pending = purchase?.selection
        set({pendingSku: pending?.sku, pendingFreeze: pending?.sku === "freeze", pendingTarget: pending?.target})
    }

    function resetBuyer() {
        session.abort()
        session = new AbortController()
        walletRead++
        repairRead++
        clearTimeout(repairEnd)
        clearTimeout(profileWait)
        clearTimeout(timer)
        payment = purchase = checking = undefined
        buyer = undefined
        retries = []
        set(EMPTY)
    }

    function forgetVisit() {
        visit = undefined
        rememberWalletVisit()
    }

    function follow() {
        const state = account.state()
        const next = buyerOf(state)
        if (buyer && !sameBuyer(buyer, next)) {
            forgetVisit()
            resetBuyer()
        }
        const previous = buyer
        buyer = next
        const {mode, catalog} = get()
        if (mode === "loading" || mode === "error" || state.kind === "loading") return
        if (visit?.signIn && (!catalog?.enabled || visit.liveMode !== catalog.liveMode)) {
            forgetVisit()
            set(CLOSED)
        }
        if (!buyer) {
            if (visit?.id || (visit?.signIn && catalog)) set({dialog: "signIn", selection: visit.selection})
            return
        }
        if (previous?.accountId && previous.accountId === buyer.accountId && get().linked) return
        const saved = buyer.accountId && !backend.demo ? savedRecovery(buyer.accountId, catalog?.liveMode) : undefined
        if (mode === "direct" && !visit?.id && !saved?.spend && !saved?.payment) return
        set({linked: true, buyerId: buyer.accountId})
        // Don't expose the previous buyer's saved intent while the profile is still on its way.
        clearTimeout(profileWait)
        if (!buyer.accountId) {
            set({loading: true, dialog: visit ? "wallet" : get().dialog})
            profileWait = setTimeout(() => set({loading: false, readError: true}), 8_000)
            return
        }
        if (saved) {
            purchase = saved.spend
            payment = saved.payment
            retries = saved.retries ?? []
            remember()
        }
        void readBalance()
        if (get().dialog === "wallet" || purchase?.selection.sku === "repair" || payment?.sku === "repair") void readRepair()
        if (visit?.id) {
            const original = payment?.id === visit.id ? payment : undefined
            set({...CLOSED, dialog: "result", selection: original?.selection, cancelled: !!visit.cancelled})
            begin({kind: "topUp", id: visit.id, liveMode: original?.liveMode})
            void verify()
        } else if (visit?.signIn && catalog) {
            const {selection, quote, method} = visit
            forgetVisit()
            trackShop("auth_return", {product: product(selection)})
            const pack = quote && !catalog.topUpsPaused && catalog.packs.find(pack => samePack(pack, quote))
            if (pack) set({...CLOSED, dialog: "topUp", quote: pack, method: method ?? "card"})
            else set({...CLOSED, dialog: selection && catalog.prices[selection.sku] ? "spend" : "wallet", selection})
        } else if (purchase || payment) {
            const selection = purchase ? purchase.selection : payment?.selection
            set({...CLOSED, dialog: "result", selection})
            begin(purchase ? {kind: "spend", operationId: purchase.operationId, liveMode: purchase.liveMode}
                : {kind: "topUp", id: payment?.id, liveMode: payment?.liveMode})
            void verify()
        }
    }

    let saleEnd: ReturnType<typeof setTimeout> | undefined

    // A sale's prices are refused from its end: read the list again then, with no reload.
    function watchSale(catalog?: WalletCatalog) {
        clearTimeout(saleEnd)
        saleEnd = undefined
        if (!catalog?.sale) return
        const wait = catalog.sale.endsAt - Date.now()
        saleEnd = setTimeout(() => void readMode(true), Math.min(Math.max(wait, 0) + 500, 2 ** 31 - 1))
    }

    async function readMode(quiet = false) {
        const read = ++catalogRead
        if (!quiet || get().mode !== "shekels") set({mode: "loading"})
        try {
            const catalog = await backend.catalog()
            if (read !== catalogRead) return
            if (catalog && typeof catalog.liveMode !== "boolean") throw new Error("missing wallet mode")
            set({catalog, mode: catalog?.enabled ? "shekels" : "direct"})
            watchSale(catalog)
            follow()
        } catch {
            if (read !== catalogRead) return
            if (!quiet || get().mode !== "shekels") set({mode: "error", catalog: undefined})
            else if (get().catalog?.sale) saleEnd = setTimeout(() => void readMode(true), 30_000)
        }
    }

    function requireMode(liveMode: boolean, expected?: boolean) {
        const {catalog} = get()
        if (typeof liveMode !== "boolean" || (catalog && catalog.liveMode !== liveMode) ||
            (expected !== undefined && expected !== liveMode)) throw new Error("different wallet mode")
    }

    // Eligibility belongs to this buyer, independently of the dismissed moment or any tab's checkout.
    // A verified payment can extend the deadline. A stale read must never undo a delivery or that extension.
    async function readRepair() {
        if (!buyer?.accountId || get().mode !== "shekels" || !get().catalog?.prices.repair) return
        const read = ++repairRead
        set({repairLoading: true, repairError: false})
        try {
            const repair = await backend.repair(session.signal)
            if (read !== repairRead) return
            clearTimeout(repairEnd)
            const left = repair ? repair.expiresAt - Date.now() : 0
            set({repair: left > 0 ? repair : undefined, repairLoading: false})
            if (left > 0) repairEnd = setTimeout(() => set({repair: undefined}), left)
        } catch {
            if (read === repairRead) set({repair: undefined, repairLoading: false, repairError: true})
        }
    }

    async function readBalance() {
        if (!buyer?.accountId || get().mode !== "shekels") return
        const read = ++walletRead
        set({loading: true})
        try {
            const current = await backend.mine(session.signal)
            if (read !== walletRead) return
            requireMode(current.liveMode)
            set({balance: current.balance, activity: current.activity, readError: false, loading: false})
            if (get().busy) return
            if (get().dialog === "result") {
                const refund = changedRefund(get())
                if (refund) {
                    begin(refund)
                    void verify("activity")
                }
                return
            }
            // A second tab can also have a spend in progress. Read the actual receipt for its target.
            const pending = current.activity.find(item => item.delta < 0 && !item.cents && waiting(item.state))
            if (!purchase && !checking && pending && WALLET_ID.test(pending.operationId)) {
                begin({kind: "spend", operationId: pending.operationId})
                void verify("activity")
            }
        } catch {
            if (read === walletRead) set({readError: true, loading: false, balance: undefined, activity: []})
        }
    }

    function begin(check: Check) {
        clearTimeout(timer)
        checking = {...check, liveMode: check.liveMode ?? get().catalog?.liveMode}
        until = Date.now() + 120_000
    }

    function later() {
        clearTimeout(timer)
        if (Date.now() < until && checking && (checking.kind === "spend" || checking.id)) {
            timer = setTimeout(() => void verify(), 3_000)
        }
    }

    function finish(receipt: WalletSpend | TopUp, refreshBalance = true) {
        requireMode(receipt.liveMode, checking?.liveMode)
        if (checking) checking.liveMode = receipt.liveMode
        const pending = waiting(receipt.state)
        let delivered: (() => void) | undefined
        const result: Partial<WalletStore> = {busy: false, balance: receipt.balance}
        // A dismissed operation can still settle while the buyer reviews something else.
        // Apply its balance and delivery, but keep the receipt and retry controls off that review.
        if (get().dialog === "result") {
            result.canRetry = pending
            result.error = undefined
            result.spend = "cost" in receipt ? receipt : undefined
            result.topUp = "quantity" in receipt ? receipt : undefined
        }
        if ("cost" in receipt) {
            const own = purchase?.operationId === receipt.operationId ? purchase : undefined
            if (own && (own.liveMode !== receipt.liveMode || !matches(own, receipt, receipt.cost))) throw new Error("unrelated receipt")
            if (pending && !purchase) {
                const {sku, target, repairDay, operationId, cost, liveMode} = receipt
                purchase = {operationId, liveMode, cost, selection: {sku, target, repairDay, label: sku}}
            }
            if (pending && purchase?.operationId === receipt.operationId) purchase.known = true
            if (!pending && own) purchase = undefined
            if (receipt.state === "delivered") {
                if (receipt.sku === "freeze") result.deliveredFreeze = get().deliveredFreeze + 1
                if (receipt.sku === "repair") {
                    repairRead++
                    clearTimeout(repairEnd)
                    result.repair = undefined
                    result.repairLoading = false
                    result.repairError = false
                    result.deliveredRepair = get().deliveredRepair + 1
                }
                delivered = own?.selection.onDelivered
                if (receipt.target && !delivered) {
                    void useFlags.getState().refresh()
                    void useFlagSubmissions.getState().refresh()
                    useShop.getState().refresh()
                }
            }
        } else {
            // Coalesced checkouts can have another tab's original operation ID on read.
            // Match the server order ID and the original terms, never SKU alone.
            if (payment && (payment.id === receipt.id || !payment.id && payment.operationId === receipt.operationId)) {
                if (payment.liveMode !== receipt.liveMode || !samePack(payment, receipt) ||
                    (payment.sku ?? "") !== receipt.sku || payment.selection?.repairDay !== receipt.repairDay ||
                    receipt.method !== "unknown" && (payment.method ?? "card") !== (receipt.method ?? "card")) {
                    throw new Error("unrelated top-up")
                }
                payment = pending ? {...payment, id: receipt.id} : undefined
            }
            if (visit?.id === receipt.id) {
                if (visit.reportCancel && receipt.state === "pending") trackShop("cancel", {product: "shekels"})
                visit = {...visit, reportCancel: false}
                if (!pending) forgetVisit()
            }
        }
        if (pending) later()
        else checking = undefined
        remember()
        set(result)
        if ((receipt.state === "paid" && (!receipt.sku || receipt.sku === "repair")) ||
            (receipt.sku === "repair" && receipt.state === "refunded")) void readRepair()
        if (refreshBalance) void readBalance()
        try {
            delivered?.()
        } catch (e) {
            // A stale caller cannot turn a verified delivery back into a failed payment.
            console.error("could not refresh the purchase", e)
        }
    }

    function failed(rejected: boolean, refreshBalance = true) {
        if (rejected) {
            if (get().selection?.sku === "repair") void readRepair()
            if (checking?.kind === "spend" && checking.operationId === purchase?.operationId) purchase = undefined
            if (checking?.kind === "topUp") payment = undefined
            checking = undefined
            remember()
        } else later()
        if (get().dialog === "result") set({busy: false, error: rejected ? "unavailable" : "unconfirmed", canRetry: !rejected})
        else set({busy: false})
        if (refreshBalance) void readBalance()
    }

    // Only the explicit confirm action below can write. A missed reply first triggers a read.
    // Even when no operation can be found, a second press must approve the same terms again.
    async function verify(source: "manual" | "activity" | "poll" = "poll") {
        const check = checking
        if (!check || !buyer?.accountId || get().busy) return
        // An activity-triggered check already has a fresh balance. Never chain it back into mine().
        const refreshBalance = source !== "activity"
        const {signal} = session
        clearTimeout(timer)
        set({busy: true, canRetry: false})
        try {
            if (check.kind === "spend") {
                const receipt = await backend.receipt(check.operationId, signal)
                if (signal.aborted) return
                if (receipt.operationId !== check.operationId) throw new Error("different receipt")
                finish(receipt, refreshBalance)
            } else {
                if (!check.id && payment) {
                    const {activity, liveMode} = await backend.mine(signal)
                    if (signal.aborted) return
                    requireMode(liveMode, payment.liveMode)
                    check.id = activity.find(item => item.operationId === payment?.operationId && item.cents > 0)?.id
                    if (!check.id && source === "manual" && get().mode === "shekels" && !get().catalog?.topUpsPaused
                        && get().dialog === "result") {
                        const {quantity, cents, selection, sku} = payment
                        set({...CLOSED, dialog: "topUp", busy: false, quote: {quantity, cents}, selection, exact: !!sku})
                        return
                    }
                }
                if (!check.id) throw new Error("missing order")
                const order = await backend.topUp(check.id, signal)
                if (signal.aborted) return
                if (order.id !== check.id) throw new Error("different order")
                finish(order, refreshBalance)
            }
        } catch (e) {
            if (signal.aborted) return
            if (source === "manual" && e instanceof WalletRefused && e.reason === "not-found" && check.kind === "spend"
                && purchase?.operationId === check.operationId && get().mode === "shekels" && !purchase.known
                && purchase.liveMode === get().catalog?.liveMode) {
                const selection = check.requested ?? purchase.selection
                retries = [...retries, purchase].slice(-8)
                purchase = checking = undefined
                remember()
                if (get().dialog === "result") set({...CLOSED, busy: false, dialog: "spend", selection})
                else set({busy: false})
                return
            }
            failed(false, refreshBalance)
        }
    }

    function retry(requested?: WalletSelection) {
        if (get().busy || !buyer?.accountId) return
        if (purchase && (requested || get().dialog !== "result")) {
            begin({kind: "spend", operationId: purchase.operationId, requested, liveMode: purchase.liveMode})
            set({...CLOSED, dialog: "result", selection: purchase.selection})
        }
        if (!checking) return
        until = Date.now() + 120_000
        set({dialog: "result"})
        void verify("manual")
    }

    // The checkbox approves the immutable snapshot that rendered it. A stale event
    // must not take its mode, balance or prices from a newer review.
    async function confirm(review: WalletStore) {
        if (review !== get()) return
        const {busy, loading, readError, mode, catalog, balance, selection, dialog, quote, exact, method} = review
        if (busy || loading || readError || mode !== "shekels" || !catalog?.enabled || balance === undefined || !buyer?.accountId) return
        if (selection && !eligible(review, selection)) return
        const {liveMode} = catalog
        const {signal} = session
        if (dialog === "spend" && selection) {
            const {sku, target, repairDay} = selection
            const cost = catalog.prices[sku]
            if (!cost || balance < cost) return
            if (purchase) return retry(selection)
            const previous = retries.find(item => item.liveMode === liveMode && matches(item, selection, cost))
            const operationId = previous?.operationId ?? crypto.randomUUID()
            if (!previous && (sku === "flag.week" || sku === "flag.month" || sku === "flag.year")) {
                trackShop("intent", {product: sku, entry: useFlagForm.getState().entry, promo: false})
            }
            retries = retries.filter(item => item !== previous)
            purchase = {operationId, liveMode, selection, cost}
            begin({kind: "spend", operationId, liveMode})
            remember()
            set({...CLOSED, dialog: "result", selection, busy: true})
            try {
                const receipt = await backend.spend({sku, cost, target, repairDay, operationId, startsNow: true, liveMode}, signal)
                if (signal.aborted) return
                if (receipt.operationId !== operationId) throw new Error("different spend")
                finish(receipt)
            } catch (e) {
                if (!signal.aborted) failed(e instanceof WalletRefused)
            }
        } else if (dialog === "topUp" && quote) {
            if (catalog.topUpsPaused) return
            if (!canFundRepair(selection?.repairDay)) return get().back()
            const offered = methodsForQuote(catalog, quote, exact)
            if (!offered.includes(method)) return
            const sku = exact ? selection?.sku : undefined
            const repairDay = exact ? selection?.repairDay : undefined
            if (exact ? !sku || !samePack(quote, shortfall(catalog, catalog.prices[sku], balance))
                : !catalog.packs.some(pack => samePack(pack, quote))) {
                set({...CLOSED, dialog: "result", error: "unavailable"})
                return
            }
            const operationId = payment && payment.liveMode === liveMode && samePack(quote, payment)
                && payment.sku === sku && payment.selection?.repairDay === repairDay && (payment.method ?? "card") === method
                ? payment.operationId : crypto.randomUUID()
            payment = {...quote, liveMode, sku, operationId, selection, method}
            begin({kind: "topUp", liveMode})
            remember()
            const dismissalsAtConfirmation = dismissals
            set({...CLOSED, dialog: "result", selection, busy: true})
            try {
                const order = await backend.create({...quote, liveMode, sku, repairDay, operationId, source: visitSource(), startsNow: true, method}, signal)
                if (signal.aborted) return
                requireMode(order.liveMode, liveMode)
                if (order.operationId !== operationId || !samePack(quote, order) || order.sku !== (sku ?? "")
                    || order.repairDay !== repairDay || (order.method ?? "card") !== method) throw new Error("different order")
                begin({kind: "topUp", id: order.id, liveMode})
                const current = get()
                // Reopening the pending result does not restore permission to redirect.
                if (order.state === "pending" && order.url && dismissalsAtConfirmation === dismissals && current.dialog === "result" &&
                    current.mode === "shekels" && current.catalog?.enabled && !current.catalog.topUpsPaused) {
                    const page = new URL(order.url)
                    if (method === "card" && (page.protocol !== "https:" || page.host !== "checkout.stripe.com")) throw new Error("invalid checkout page")
                    if (method !== "card" && !validXsollaPage(page, liveMode)) throw new Error("invalid checkout page")
                    payment.id = order.id
                    remember()
                    set({busy: false, topUp: order, canRetry: true})
                    trackShop("checkout", {product: "shekels", method})
                    navigate(order.url)
                } else finish(order)
            } catch (e) {
                if (!signal.aborted) failed(e instanceof WalletRefused)
            }
        }
    }

    function stage(selection?: WalletSelection) {
        const {mode, linked, busy, catalog} = get()
        if (busy || mode !== "shekels" || !catalog) return
        if (selection && (!eligible(get(), selection) || !catalog.prices[selection.sku])) return
        if (!selection) trackShop("visit", {product: "shekels"})
        else if (selection.sku === "freeze") trackShop("intent", {product: "freeze"})
        if (!linked && selection) {
            visit = {signIn: true, liveMode: catalog.liveMode, selection}
            rememberWalletVisit(visit)
            trackShop("auth_required", {product: product(selection)})
            set({...CLOSED, dialog: "signIn", selection})
            return
        }
        if (selection && purchase) return retry(selection)
        set({...CLOSED, dialog: selection ? "spend" : "wallet", selection})
        if (!selection || selection.sku === "repair") void readRepair()
        void readBalance()
    }

    return {
        ...EMPTY, mode: "direct", demo: false,
        open: () => {
            const {busy, dialog, mode} = get()
            if (!busy) stage()
            else if (!dialog && mode === "shekels") set({dialog: "result"})
        },
        select: stage,
        choose: (pack, exact = false) => {
            const {busy, loading, readError, selection, catalog, mode, dialog, linked, balance} = get()
            if (busy || loading || readError || (linked && balance === undefined)) return
            if (!catalog || catalog.topUpsPaused || mode !== "shekels") return
            if (exact && !canFundRepair(selection?.repairDay)) return get().back()
            if (exact ? dialog !== "spend" || !selection || !eligible(get(), selection) || balance === undefined ||
                !samePack(pack, shortfall(catalog, catalog.prices[selection.sku], balance))
                : dialog !== "wallet" || !catalog.packs.some(p => samePack(pack, p))) return
            trackShop("intent", {product: "shekels"})
            const quote = {quantity: pack.quantity, cents: pack.cents}
            const method = methodsForQuote(catalog, pack, exact)[0]
            if (!linked) {
                visit = {signIn: true, liveMode: catalog.liveMode, quote, method}
                rememberWalletVisit(visit)
                trackShop("auth_required", {product: "shekels"})
                set({...CLOSED, dialog: "signIn", quote})
                return
            }
            set({dialog: "topUp", quote, exact, method: exact ? "card" : method})
        },
        chooseMethod: method => {
            const {catalog, dialog, quote, exact, busy} = get()
            if (busy || dialog !== "topUp" || !quote) return
            if (!catalog) return
            const offered = methodsForQuote(catalog, quote, exact)
            if (!offered.includes(method)) return
            set({method})
        },
        back: () => {
            if (get().busy) return
            const {dialog, selection} = get()
            if (dialog === "topUp" && selection) set({...CLOSED, dialog: "spend", selection})
            else if (dialog === "signIn" || get().mode !== "shekels") get().close()
            else {
                if (dialog === "spend") trackShop("visit", {product: "shekels"})
                set({...CLOSED, dialog: "wallet"})
            }
        },
        close: () => {
            dismissals++
            forgetVisit()
            set(CLOSED)
        },
        confirm: review => void confirm(review),
        retry: () => retry(),
        check: item => {
            if (get().busy || !buyer?.accountId || !waiting(item.state)) return
            if (!get().activity.some(entry => entry.id === item.id && entry.operationId === item.operationId)) return
            if (!WALLET_ID.test(item.id) || !WALLET_ID.test(item.operationId)) return
            set({...CLOSED, dialog: "result"})
            begin(item.cents > 0 || !item.sku ? {kind: "topUp", id: item.id} : {kind: "spend", operationId: item.operationId})
            void verify()
        },
        refreshCatalog: () => {
            if (backend) void readMode(true)
        },
        refreshRepair: () => void readRepair(),
        refresh: () => {
            if (get().repair || get().repairError || get().dialog === "wallet" || get().selection?.sku === "repair") void readRepair()
            if (get().mode === "error") void readMode()
            else if (buyer && !buyer.accountId && get().linked) void account.load()
            else if (checking && !get().busy) void verify()
            else void readBalance()
        },
        serve: (from, who, go, back) => {
            backend = from
            account = who
            navigate = go
            visit = back
            set({demo: !!from.demo, catalog: undefined})
            const stop = who.subscribe(follow)
            void readMode()
            return () => {
                stop()
                catalogRead++
                watchSale()
                resetBuyer()
                set({mode: "direct", catalog: undefined, demo: false})
            }
        },
    }
})

// The wallet refreshes its offer on open and after funding. The other doors ask when they appear,
// including when the account or catalog arrived after a loss was announced.
export function useRepair(refresh: boolean, accountId?: string) {
    const buyer = useWallet(s => s.mode === "shekels" && s.catalog?.prices.repair ? s.buyerId : undefined)
    const repair = useWallet(s => s.repair)
    const owner = buyer && (!accountId || buyer === accountId) ? buyer : undefined
    useEffect(() => {
        if (refresh && owner) useWallet.getState().refreshRepair()
    }, [refresh, owner])
    return owner ? repair : undefined
}

export function useWalletFeed(backend: Wallet, account: Account, go: Navigate, visit?: WalletVisit) {
    useEffect(() => {
        const {serve, refresh} = useWallet.getState()
        const stop = serve(backend, account, go, visit)
        const wake = () => {
            if (document.visibilityState === "visible") refresh()
        }
        document.addEventListener("visibilitychange", wake)
        window.addEventListener("pageshow", wake)
        return () => {
            stop()
            document.removeEventListener("visibilitychange", wake)
            window.removeEventListener("pageshow", wake)
        }
    }, [backend, account, go, visit])
}
