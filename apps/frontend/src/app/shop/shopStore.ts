import {useEffect} from "react"
import {create} from "zustand"
import type {AccountStore} from "../account/accountStore.ts"
import {buyerOf, sameBuyer} from "./buyer.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {Shop} from "../../backends/shop.ts"
import {CheckoutTarget, Plan, PlanPrice, Renewal, Sale, saleRuns} from "../../domain/shop.ts"

// setTimeout's longest wait: a sale that ends later is checked again then.
const LONGEST_WAIT_MS = 2 ** 31 - 1

export type CreditUse = CheckoutTarget & {creditId: string, checking?: boolean, check?: () => void}

type ShopStore = {
    // None while the shop is off, or until a read: then no plan and no pay button shows.
    plans: readonly PlanPrice[]
    // While a sale runs: dropped at its end with no read.
    sale?: Sale
    // The last term the player chose in the shop or on a flag, or the one restored after checkout.
    chosen?: Plan
    choose: (plan: Plan) => void
    // A return with no final outcome yet. Do not offer to pay for that target again.
    awaiting?: {
        id: string
        target: CheckoutTarget
        state: "pending" | "refundPending" | "checking" | "unconfirmed"
        check?: () => void
        resume?: {id: string, plan: Plan}
    }
    // A previous checkout found while paying or using a credit needs the same buyer-only read as a return from Stripe.
    review?: (checkout: string, target: CheckoutTarget) => void
    // A credit may not be spent on a target while Stripe's page for it is opening.
    opening?: CheckoutTarget
    // A credit may still be in flight after leaving the paywall. It and Stripe cannot pay for the same target.
    applyingCredit?: CreditUse
    // Invalidate a slow checkout when the account changes, even before React unmounts the offer.
    generation: number
    // The account's renewals; none for a guest.
    renewals: readonly Renewal[]
    // None forgets them. A signed-in account's renewals are read too.
    serve: (shop: Shop | undefined, signedIn?: boolean) => void
    refresh: () => void
    // A renewal as an answer says it now.
    renewed: (renewal: Renewal) => void
}

export const useShop = create<ShopStore>()((set) => {
    let shop: Shop | undefined
    let signedIn = false
    let served = 0
    let saleEnds: ReturnType<typeof setTimeout> | undefined

    const keepSale = (sale: Sale | undefined) => {
        clearTimeout(saleEnds)
        saleEnds = undefined
        if (!saleRuns(sale, Date.now())) {
            set({sale: undefined})
            return
        }
        set({sale})
        saleEnds = setTimeout(() => keepSale(sale), Math.min(sale.endsAt - Date.now(), LONGEST_WAIT_MS))
    }

    const readPlans = (from: Shop, generation: number) => from.catalog().then(
        ({plans, sale}) => {
            if (generation !== served) return
            set({plans})
            keepSale(sale)
        },
        (e: unknown) => console.error("could not read the plans on sale", e),
    )

    return {
        generation: 0,
        plans: [],
        choose: (chosen) => set({chosen}),
        renewals: [],
        serve: (next, linked = false) => {
            shop = next
            signedIn = linked
            served += 1
            set({plans: [], renewals: [], awaiting: undefined, opening: undefined, applyingCredit: undefined, generation: served})
            keepSale(undefined)
            if (next !== undefined) void readPlans(next, served)
        },
        refresh: () => {
            const from = shop
            if (from === undefined) return
            const generation = served
            void readPlans(from, generation)
            if (!signedIn) return
            from.myRenewals().then(
                (renewals) => {
                    if (generation === served) set({renewals})
                },
                (e: unknown) => console.error("could not read your renewals", e),
            )
        },
        renewed: (renewal) => set(({renewals}) => ({
            renewals: renewals.map((kept) => kept.id === renewal.id ? renewal : kept),
        })),
    }
})

// The plans for every page, read at once (a GET: none while the shop is off), and a signed-in account's renewals, read
// when the flag's place or the shop opens.
export function useShopFeed(shop: Shop, account: Pick<AccountStore, "state" | "subscribe">): void {
    useEffect(() => {
        const {serve} = useShop.getState()
        let current = buyerOf(account.state())
        serve(shop, !!current)
        // Discard the old offer synchronously. A guest signing in keeps the draft or claim they came for.
        const stop = account.subscribe(() => {
            const previous = current
            current = buyerOf(account.state())
            if (sameBuyer(previous, current)) return
            if (previous) {
                useFlagForm.getState().close()
                useShop.setState({chosen: undefined})
            }
            serve(shop, !!current)
        })
        return () => {
            stop()
            serve(undefined)
        }
    }, [shop, account])
}
