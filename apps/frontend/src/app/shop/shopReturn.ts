import {useEffect} from "react"
import type {Shop} from "../../backends/shop.ts"
import {awaitsPayment, CheckoutTarget, payable} from "../../domain/shop.ts"
import {Checkout, ShopNotice, ShopReturn, shopReturnOf} from "../../domain/shopReturn.ts"
import type {AccountStore} from "../account/accountStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {useNews} from "../news/newsStore.ts"
import {buyerOf, sameBuyer} from "./buyer.ts"
import {trackShop} from "./journey.ts"
import {hasFlagIntent} from "./shopPanelStore.ts"
import {useShop} from "./shopStore.ts"

export const PAID_READ_EVERY_MS = 3_000
export const PAID_READ_FOR_MS = 120_000
const MANUAL_READ_MS = 10_000
const RETURN_KEY = "clickplanet-flag-checkout"
type Tab = Pick<Storage, "getItem" | "setItem" | "removeItem"> | null
export type ShopVisit = ShopReturn & {until: number, fromAddress?: true}

function tab(): Tab {
    try {
        return window.sessionStorage
    } catch {
        return null
    }
}

// Leaving for Stripe, before the tab can be restored by Back without either return URL.
export function rememberDeparture(checkout: string, storage: Tab = tab()): ShopVisit {
    const visit: ShopVisit = {route: "cancelled", checkout, until: Date.now() + PAID_READ_FOR_MS}
    try {
        storage?.setItem(RETURN_KEY, JSON.stringify(visit))
    } catch {
        // With storage off, a regular return URL still carries the reference.
    }
    return visit
}

// Save only the lookup reference and its original deadline, before replacing the address. No receipt in storage.
export function visitFromShop(page: URL, storage: Tab = tab()): ShopVisit | undefined {
    if (page.searchParams.has("cosmeticOrder")) return undefined
    const back = shopReturnOf(page)
    const until = Date.now() + PAID_READ_FOR_MS
    try {
        if (back) {
            if (back.checkout) storage?.setItem(RETURN_KEY, JSON.stringify({...back, until}))
            else storage?.removeItem(RETURN_KEY)
        } else {
            const saved = JSON.parse(storage?.getItem(RETURN_KEY) ?? "null") as Partial<ShopVisit> | null
            if (saved && typeof saved.until === "number" && saved.until > 0 && saved.until <= until) {
                const url = new URL(page.origin)
                url.searchParams.set("shop", saved.route ?? "")
                url.searchParams.set("checkout", saved.checkout ?? "")
                const read = shopReturnOf(url)
                if (read?.checkout) return {...read, until: saved.until}
            }
            if (saved) storage?.removeItem(RETURN_KEY)
        }
    } catch {
        // The current trip still works when the browser refuses storage.
    }
    // A cached checkout or an in-page review also uses the cancelled recovery path. Neither is a cancellation.
    return back && {...back, until, fromAddress: true}
}

// A paid flag can still be waiting for approval or delivery. On a legacy return we don't know which flag to refresh.
function refreshFlags(until: number, checkout?: Checkout): () => void {
    useFlagSubmissions.getState().refresh()
    useShop.getState().refresh()
    const target = checkout?.target
    if (target?.kind === "flag") return () => {} // Time added comes on the flags stream.
    const timer = setInterval(() => {
        const {read, submissions, refresh} = useFlagSubmissions.getState()
        const submission = submissions.find((item) => item.id === target?.id)
        const waiting = submission ? submission.state === "waiting" || payable(submission) : !target && awaitsPayment(submissions)
        if ((read && !waiting) || Date.now() >= until) clearInterval(timer)
        else refresh()
    }, PAID_READ_EVERY_MS)
    return () => clearInterval(timer)
}

// Restore only the buyer's still-eligible target. Never interrupt a form they opened while the read was in flight.
function restore({target, plan}: Checkout): (close?: boolean) => void {
    const form = useFlagForm.getState()
    let opened: typeof form | undefined
    const open = () => {
        const {read, submissions, held} = useFlagSubmissions.getState()
        const flags = useFlags.getState()
        if (!read || (target.kind === "flag" && !flags.read)) return
        stop()
        if (form.shown || useFlagForm.getState() !== form) return
        if (target.kind === "submission") {
            const own = submissions.find((submission) => submission.id === target.id)
            if (!own || !payable(own)) return
            useShop.getState().choose(plan)
            form.showPaywall(own)
        } else {
            const sold = flags.catalog.soldOf(target.flag)
            const holds = held.some(({code}) => code === target.flag)
            if (!sold || sold.removed || (!holds && !flags.catalog.closedFlag(target.flag))) return
            useShop.getState().choose(plan)
            form.payFor(target.flag)
        }
        opened = useFlagForm.getState()
    }
    const stopFlags = useFlags.subscribe(open)
    const stopSubmissions = useFlagSubmissions.subscribe(open)
    function stop(close = false) {
        stopFlags()
        stopSubmissions()
        if (close && opened === useFlagForm.getState()) form.close()
    }
    open()
    return stop
}

type Buyer = Pick<AccountStore, "state" | "subscribe">

// A URL can never confirm a payment. Read only the buyer's checkout, never create another, and ignore late answers
// after a change of account. A pending session can still be paid, even after the buyer used Stripe's Back button.
export function returnFromShop(back: ShopVisit, shop: Pick<Shop, "myCheckout">, account: Buyer, storage: Tab = tab(),
                               afterSignIn = false): () => void {
    const {checkout, route, until} = back
    // A previous checkout can still be unresolved when the player starts another flag. Reconcile it and keep
    // its duplicate guard, but don't push the old target in front of the new draft while the map is loading.
    const preferDraft = afterSignIn && !back.fromAddress && hasFlagIntent()
    let stopped = false
    let buyer: ReturnType<typeof buyerOf>
    let restored = false
    let notice: ShopNotice | undefined
    let delay = 2_000
    let retry: ReturnType<typeof setTimeout> | undefined
    let request: AbortController | undefined
    let manualTimeout: ReturnType<typeof setTimeout> | undefined
    let stopRestore: (close?: boolean) => void = () => {}
    let stopFlags = () => {}
    const tell = (next: ShopNotice) => {
        if (next !== notice) useNews.getState().tellShop(next)
        notice = next
    }
    const forget = () => {
        try {
            // A second checkout can leave this tab before the first one's final read lands.
            const kept = JSON.parse(storage?.getItem(RETURN_KEY) ?? "null") as Partial<ShopVisit> | null
            if (kept?.checkout === checkout) storage?.removeItem(RETURN_KEY)
        } catch {
            // A kept reference can only trigger another buyer-only read on refresh.
        }
    }
    const stop = () => {
        stopped = true
        stopAccount()
        stopShop()
        stopRestore()
        stopFlags()
        clearTimeout(retry)
        clearTimeout(manualTimeout)
        clearTimeout(expiry)
        request?.abort()
    }
    const offerCheck = () => {
        const {awaiting} = useShop.getState()
        if (awaiting && awaiting.id === checkout) {
            const state = awaiting.state === "checking" ? "unconfirmed" : awaiting.state
            const check = () => {
                if (useShop.getState().awaiting?.check === check) void read(true)
            }
            useShop.setState({awaiting: {...awaiting, state, check}})
        } else if (!awaiting && Date.now() >= until) tell("unconfirmed")
    }
    // Expiry ends automatic checks, never the Stripe session. A later refresh makes one bounded read.
    const expiry = until > Date.now() ? setTimeout(() => {
        clearTimeout(retry)
        stopRestore()
        clearTimeout(manualTimeout)
        request?.abort()
        request = undefined
        if (!buyer) stopAccount()
        offerCheck()
    }, until - Date.now()) : undefined

    const read = async (manual = false) => {
        if (!checkout || stopped || request || (!manual && Date.now() >= until)) return
        const {awaiting} = useShop.getState()
        if (awaiting && awaiting.id !== checkout) return
        clearTimeout(retry)
        const attempt = new AbortController()
        request = attempt
        if (awaiting?.check) useShop.setState({awaiting: {...awaiting, check: undefined}})
        if (manual) {
            manualTimeout = setTimeout(() => {
                attempt.abort()
                request = undefined
                offerCheck()
            }, MANUAL_READ_MS)
        }
        const result = await shop.myCheckout(checkout, attempt.signal).catch(() => "offline" as const)
        if (stopped || attempt.signal.aborted) return
        request = undefined
        clearTimeout(manualTimeout)
        if (result === undefined) {
            clearTimeout(expiry)
            forget()
            tell("unconfirmed")
            const {awaiting} = useShop.getState()
            if (awaiting?.id === checkout) {
                useShop.setState({awaiting: {id: checkout, target: awaiting.target, state: "unconfirmed"}})
                offerCheck()
            }
            return
        }
        if (result !== "offline") {
            const {state, target} = result
            if (back.fromAddress && route === "cancelled" && notice === "checking" && state === "pending") {
                trackShop("cancel", {product: `flag.${result.plan}`})
            }
            tell(state)
            const pending = state === "pending" || state === "refundPending"
            // Only a buyer who left checkout can explicitly reopen that same session. A successful return
            // awaiting its webhook never offers a payment action.
            const resume = state === "pending" && route === "cancelled" ? {id: checkout, plan: result.plan} : undefined
            useShop.setState({awaiting: pending ? {id: checkout, target, state, resume} : undefined})
            if (!manual && !preferDraft && !restored && route === "cancelled" && (state === "pending" || state === "expired" || state === "failed")) {
                restored = true
                stopRestore = restore(result)
            }
            if (!pending) {
                forget()
                clearTimeout(expiry)
                if (state === "paid" || state === "reversed") {
                    stopRestore(true)
                    stopFlags = refreshFlags(until, result)
                }
                return
            }
        }
        // The buyer can check for an expired provider session even during automatic backoff.
        offerCheck()
        if (Date.now() >= until) return
        retry = setTimeout(() => void read(), delay)
        delay = Math.min(delay * 2, 15_000)
    }

    const start = () => {
        const state = account.state()
        if (state.kind === "loading" && !buyer) return
        const next = buyerOf(state)
        if (!next || (buyer && !sameBuyer(buyer, next))) {
            if (!buyer || notice === "checking") tell("unconfirmed")
            // An emailed sign-in can finish without navigating. Never switch buyers once a read started.
            if (!buyer && checkout && Date.now() < until) return
            if (buyer && checkout && useShop.getState().awaiting?.id === checkout) useShop.setState({awaiting: undefined})
            stopRestore(true)
            stop()
            return
        }
        const started = !!buyer
        buyer = next
        if (started) return
        if (!checkout) {
            tell("unconfirmed")
            clearTimeout(expiry)
            if (route === "paid") stopFlags = refreshFlags(until)
            return
        }
        tell("checking")
        void read(Date.now() >= until)
    }
    const stopAccount = account.subscribe(start)
    // A replacement may arrive after dismissal, without going through review(). The old reader must then
    // lose its timers, callbacks and in-flight reply, even for the same target.
    const stopShop = useShop.subscribe(({awaiting}) => {
        if (awaiting && awaiting.id !== checkout) stop()
    })
    const {awaiting} = useShop.getState()
    if (awaiting && awaiting.id !== checkout) stop()
    else start()
    return stop
}

export function useShopReturn(back: ShopVisit | undefined, shop: Shop, account: AccountStore, afterSignIn = false): void {
    useEffect(() => {
        let stop = back && returnFromShop(back, shop, account, tab(), afterSignIn)
        const review = (checkout: string, target: CheckoutTarget) => {
            stop?.()
            useShop.setState({awaiting: {id: checkout, target, state: "checking"}})
            stop = returnFromShop(rememberDeparture(checkout), shop, account)
        }
        const returned = (event: PageTransitionEvent) => {
            if (!event.persisted) return
            const visit = visitFromShop(new URL(window.location.href))
            if (!visit) return
            stop?.()
            stop = returnFromShop(visit, shop, account)
        }
        useShop.setState({review})
        window.addEventListener("pageshow", returned)
        return () => {
            stop?.()
            useShop.setState({review: undefined})
            window.removeEventListener("pageshow", returned)
        }
    }, [back, shop, account, afterSignIn])
}
