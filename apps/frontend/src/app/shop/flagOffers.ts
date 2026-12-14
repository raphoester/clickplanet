import type {CheckoutTarget, Plan, Sale} from "../../domain/shop.ts"
import type {ShekelSale} from "../../domain/wallet.ts"
import {sameTarget} from "../../domain/shopReturn.ts"
import type {Key} from "../../i18n/translator.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {useShop} from "./shopStore.ts"

export const FLAG_TERMS: readonly Plan[] = ["week", "month", "year"]
export type ShekelPlan = {plan: Plan, sku: `flag.${Plan}`, cost: number}

// Never derive a token price, a discount or a renewal from the legacy catalog. It can still be in memory
// while the wallet catalog loads, even when the server no longer accepts new direct payments.
function shekelPlans(prices: Record<string, number> | undefined): ShekelPlan[] {
    if (!prices) return []
    return FLAG_TERMS.flatMap((plan) => {
        const sku = `flag.${plan}` as const
        const cost = prices[sku]
        return Number.isSafeInteger(cost) && cost > 0 ? [{plan, sku, cost}] : []
    })
}

export function useFlagSale() {
    const direct = useWallet((state) => state.mode === "direct")
    return useShop((state) => direct ? state.sale : undefined)
}

// An unavailable catalog still needs a door to the shop's retry control.
export function useShekelSale(): ShekelSale | undefined {
    return useWallet((state) => state.mode === "shekels" ? state.catalog?.sale : undefined)
}

// The sale the shop runs in its mode: the flag's plans' in direct mode, the Shekel packs' in wallet mode.
export function useShopSale(): Sale | undefined {
    const flag = useFlagSale()
    const shekels = useShekelSale()
    return flag ?? shekels
}

export function useShopDoor() {
    const mode = useWallet((state) => state.mode)
    const direct = useShop((state) => state.plans.length > 0)
    const sale = useShopSale()
    return {selling: mode === "direct" ? direct : mode !== "loading", promo: !!sale}
}

export function hasFlagOffers(): boolean {
    const {mode, catalog} = useWallet.getState()
    return mode === "direct" ? useShop.getState().plans.length > 0
        : mode === "shekels" && shekelPlans(catalog?.prices).length > 0
}

export function useFlagOffers() {
    const mode = useWallet((state) => state.mode)
    const prices = useWallet((state) => state.catalog?.prices)
    const direct = useShop((state) => state.plans)
    const plans = mode === "direct" ? direct : []
    const shekels = mode === "shekels" ? shekelPlans(prices) : []
    const sale = useFlagSale()
    return {plans, shekels, sale, selling: plans.length + shekels.length > 0}
}

export function pickedShekelPlan(plans: readonly ShekelPlan[], chosen?: Plan): ShekelPlan | undefined {
    return plans.find(({plan}) => plan === chosen) ?? plans[0]
}

// The hub and the review must never invite another payment while the first one can still deliver.
export function useFlagPayments() {
    const mode = useWallet((state) => state.mode)
    const pendingTarget = useWallet((state) => state.pendingTarget)
    const checkout = useShop((state) => state.awaiting)
    return (target: CheckoutTarget) => {
        const pending = !!pendingTarget && sameTarget(pendingTarget, target)
        const awaiting = checkout && sameTarget(checkout.target, target) ? checkout : undefined
        const checking = pending || mode !== "direct" && !!awaiting
        let notice: Key | undefined
        if (pending) notice = "news.shop.pending"
        else if (checking && awaiting) notice = `news.shop.${awaiting.state}`
        else if (mode === "loading") notice = "common.loading"
        else if (mode === "error") notice = "wallet.loadError"
        return {mode, pending, awaiting, checking, notice}
    }
}
