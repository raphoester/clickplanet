import type {Checkout} from "../domain/shopReturn.ts"
import type {Catalog, CheckoutTarget, Plan, Renewal} from "../domain/shop.ts"

// startsNow: the buyer asked for the flag to start at once, and knows the right to cancel ends when it starts.
// source: where the buyer came from, an opaque tag the shop counts the pages opened and paid by ("mail:<mail id>" in the
// visit a marketing mail's link started); none otherwise.
export type CheckoutRequest = {plan: Plan, target: CheckoutTarget, startsNow: boolean, source?: string, previousCheckoutId?: string}
export type CheckoutPage = {url: string, checkoutId?: string}

// Stripe may already have a payment in flight. The caller must read that checkout before offering any next step.
export class CheckoutInProgressError extends Error {
    constructor(public readonly checkoutId: string) {
        super("an existing checkout needs attention")
        this.name = "CheckoutInProgressError"
    }
}

// Time for a regional flag, paid on Stripe's own page.
export interface Shop {
    // The week, the month and the year, none while the shop is off, and the sale while one runs.
    catalog(): Promise<Catalog>
    // Stripe's page, which sends the buyer back to the game.
    checkout(request: CheckoutRequest): Promise<CheckoutPage>
    // The initial payment, never a flag verdict. None for a guest, an inaccessible checkout or an unknown state.
    myCheckout(checkoutId: string, signal?: AbortSignal): Promise<Checkout | undefined>
    // None for a guest.
    myRenewals(): Promise<Renewal[]>
    // The renewal as it is now: stopping, its time paid kept.
    stopRenewal(id: string): Promise<Renewal>
}

// not-yours: a guest's, or another account's submission or flag; unavailable: the shop off, a submission not approved,
// a flag closed 30 days ago or more, or one whose renewal runs.
export type ShopRefusal = "not-yours" | "not-found" | "unavailable" | "invalid"

// Why a payment page did not open: a refusal, or any other failure.
export type PayFailure = ShopRefusal | "failed"

// One class and not one per reason: each is said the same way, as one line under the buttons.
export class ShopRefusedError extends Error {
    constructor(public readonly refusal: ShopRefusal, options?: {cause?: unknown}) {
        super(`the shop refused: ${refusal}`, options)
        this.name = "ShopRefusedError"
    }
}
