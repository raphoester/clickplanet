import type {ShopReport} from "../../backends/journeyBackend.ts"
import {deviceOf} from "../../domain/device.ts"
import type {WalletPaymentMethod} from "../../domain/wallet.ts"
import {visitSource} from "../flags/mailVisit.ts"

export type ShopEvent = "eligible" | "exposure" | "visit" | "impression" | "detail" | "preview" | "intent" |
    "auth_required" | "auth_return" | "checkout" | "cancel" | "equip"

export type ShopProduct = "shekels" | "freeze" | "flag" | "flag.week" | "flag.month" | "flag.year" | "nameplate.aurora" |
    "nameplate.solar" | "nameplate.tidal" | "pack.pl" | "pack.pw" | "pack.void" | "emotes.rivals" | "frame.orbit" | `supporter.${number}`

export type ShopEntry = "menu" | "profile" | "tag" | "chat" | "flag" | "mail" | "season" | "collection" | "country"

export type ShopContext = {
    product?: ShopProduct
    entry?: ShopEntry
    promo?: boolean
    experiment?: "control" | "variant" | "a" | "b"
    method?: WalletPaymentMethod
}

const TAB_KEY = "clickplanet-shop-journey"
const LIFETIME_MS = 30 * 60_000
const RANDOM_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/

type Journey = {id: string, expires: number}

function stored(): Journey | undefined {
    try {
        const kept = window.sessionStorage.getItem(TAB_KEY)
        if (!kept || kept.length > 80) return undefined
        const {id, expires} = JSON.parse(kept) as Partial<Journey>
        if (typeof id === "string" && RANDOM_ID.test(id) && typeof expires === "number") return {id, expires}
    } catch {
        // With storage disabled the journey lasts only until the page closes.
    }
}

function tabJourney(previous: Journey | undefined): Journey {
    const now = Date.now()
    const kept = previous ?? stored()
    if (kept && kept.expires > now && kept.expires <= now + LIFETIME_MS) return kept
    const next = {id: crypto.randomUUID(), expires: now + LIFETIME_MS}
    try {
        window.sessionStorage.setItem(TAB_KEY, JSON.stringify(next))
    } catch {
        // Keep only the in-memory copy.
    }
    return next
}

type Reporter = (report: ShopReport) => Promise<void>
let send: Reporter | undefined
let tab: Journey | undefined

export function reportShopTo(reporter: Reporter | undefined): void {
    send = reporter
    tab = undefined
}

// React can run the same display effect twice in one turn. Never collapse separate taps.
const displayed = new Set<string>()

export function trackShop(event: ShopEvent, {product, entry, promo, experiment, method}: ShopContext = {}): void {
    if (!send) return
    try {
        if (event === "exposure" || event === "visit" || event === "impression" || event === "detail") {
            const key = [event, product, entry, promo, experiment].join("/")
            if (displayed.has(key)) return
            displayed.add(key)
            queueMicrotask(() => displayed.delete(key))
        }
        tab = tabJourney(tab)
        void send({
            event, product, entry, promo, experiment, method,
            eventId: crypto.randomUUID(), journeyId: tab.id,
            device: deviceOf(navigator.userAgent, navigator.maxTouchPoints),
            source: visitSource() ? "mail" : "unknown",
        }).catch(() => {})
    } catch {
        // Storage, randomness and the transport are all optional to play.
    }
}
