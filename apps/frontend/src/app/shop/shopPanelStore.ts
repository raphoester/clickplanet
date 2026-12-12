import {create} from "zustand"
import {isValidFlagName} from "../../domain/flagSubmissions.ts"
import type {Plan} from "../../domain/shop.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {ShopEntry, trackShop} from "./journey.ts"
import {useShop} from "./shopStore.ts"

export type ShopTab = "items" | "flagTime" | "collection"

type ShopPanelStore = {
    shown: boolean
    tab: ShopTab
    entry?: ShopEntry
    show: (tab: ShopTab, entry?: ShopEntry) => void
    close: () => void
}

export const useShopPanel = create<ShopPanelStore>()((set) => ({
    shown: false,
    tab: "items",
    show: (tab, entry) => set((state) => ({shown: true, tab, entry: state.shown ? state.entry : entry})),
    close: () => set({shown: false}),
}))

// The menu, phone and sale doors all show the flag before asking a guest to sign in.
export function openShopDoor(): void {
    useShopPanel.getState().show("flagTime", "menu")
}

const INTENT = "clickplanet-shop-flag"
const LIFETIME = 15 * 60_000

// The account's normal flag form handles both an email sign-in and the new flag. Only the trip to a provider
// needs a copy in this tab. The picture, consent and anything that could place an order stay out of it.
export function makeFlag(name: string, plan: Plan, entry?: ShopEntry): void {
    useShop.getState().choose(plan)
    const typed = name.trim()
    if (useFlagSubmissions.getState().who === "guest") {
        try {
            sessionStorage.setItem(INTENT, JSON.stringify({name: typed, plan, entry, until: Date.now() + LIFETIME}))
        } catch {
            // The form still survives signing in here by email.
        }
    }
    useFlagForm.getState().open(typed, entry)
}

export function forgetFlagIntent(): void {
    try {
        sessionStorage.removeItem(INTENT)
    } catch {
        // Tab storage is optional.
    }
}

// Read once, only after a provider returned a signed-in account. Mail and payment returns have their own destinations.
export function resumeFlagIntent(afterSignIn: boolean): void {
    let saved: unknown
    try {
        saved = JSON.parse(sessionStorage.getItem(INTENT) ?? "null")
    } catch {
        return
    } finally {
        forgetFlagIntent()
    }
    if (!afterSignIn || useFlagForm.getState().shown || !saved || typeof saved !== "object") return
    const {name, plan, entry, until} = saved as {name?: unknown, plan?: unknown, entry?: unknown, until?: unknown}
    const now = Date.now()
    if (typeof until !== "number" || until <= now || until > now + LIFETIME) return
    if (typeof name !== "string" || (name !== "" && !isValidFlagName(name))) return
    if (plan !== "week" && plan !== "month" && plan !== "year") return
    if (useFlagSubmissions.getState().who !== "player") return
    const origin = entry === "menu" || entry === "flag" ? entry : undefined
    makeFlag(name, plan, origin)
    trackShop("auth_return", {product: "flag", entry: origin})
}
