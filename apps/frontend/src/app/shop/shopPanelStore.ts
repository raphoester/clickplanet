import {create} from "zustand"
import {isValidFlagName} from "../../domain/flagSubmissions.ts"
import {isOpenedCode} from "../../domain/flags.ts"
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
function rememberFlagIntent(intent: {name: string, plan?: Plan, entry?: ShopEntry} | {flag: string, entry: "country"}): void {
    if (useFlagSubmissions.getState().who !== "guest") return
    try {
        sessionStorage.setItem(INTENT, JSON.stringify({...intent, until: Date.now() + LIFETIME}))
    } catch {
        // The form still survives signing in here by email.
    }
}

export function makeFlag(name: string, plan: Plan | undefined, entry?: ShopEntry): void {
    if (plan) useShop.getState().choose(plan)
    const typed = name.trim()
    rememberFlagIntent({name: typed, plan, entry})
    useFlagForm.getState().open(typed, entry)
}

export function claimPickerFlag(flag: string): void {
    rememberFlagIntent({flag, entry: "country"})
    useFlagForm.getState().payFor(flag, false, "country")
}

export function forgetFlagIntent(): void {
    try {
        sessionStorage.removeItem(INTENT)
    } catch {
        // Tab storage is optional.
    }
}

function savedFlagIntent() {
    let saved: unknown
    try {
        saved = JSON.parse(sessionStorage.getItem(INTENT) ?? "null")
    } catch {
        return
    }
    if (!saved || typeof saved !== "object") return
    const {name, plan, entry, flag, until} = saved as Record<string, unknown>
    const now = Date.now()
    if (typeof until !== "number" || until <= now || until > now + LIFETIME) return
    if (entry === "country" && typeof flag === "string" && isOpenedCode(flag)) return {flag, entry} as const
    if (typeof name !== "string" || (name !== "" && !isValidFlagName(name))) return
    if (entry === "country" && plan === undefined) return {name, entry} as const
    if (plan !== "week" && plan !== "month" && plan !== "year") return
    return {name, plan, entry: entry === "menu" || entry === "flag" ? entry : undefined} as const
}

export function hasFlagIntent(): boolean {
    return savedFlagIntent() !== undefined
}

// Read once, only after a provider returned a signed-in account. Mail and payment returns have their own destinations.
export function resumeFlagIntent(afterSignIn: boolean): void {
    const saved = savedFlagIntent()
    forgetFlagIntent()
    if (!afterSignIn || !saved || useFlagForm.getState().shown || useFlagSubmissions.getState().who !== "player") return
    if (saved.flag !== undefined) claimPickerFlag(saved.flag)
    else makeFlag(saved.name, saved.plan, saved.entry)
    trackShop("auth_return", {product: "flag", entry: saved.entry})
}
