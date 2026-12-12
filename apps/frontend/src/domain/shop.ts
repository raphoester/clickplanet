import type {SoldFlag} from "./flags.ts"
import type {Held, Submission} from "./flagSubmissions.ts"

export type Plan = "week" | "month" | "year"

// A plan on sale: its amount in the currency's smallest unit, taxes included (400 is 4.00 EUR).
export type PlanPrice = {plan: Plan, amount: number, currency: string, renews: boolean}

// A sale over every plan, while it runs by the server's clock: percentOff taken off each plan's first payment, until
// endsAt (milliseconds since the epoch, excluded). A week is paid once; a month or a year then renews at its full price.
export type Sale = {percentOff: number, endsAt: number}

// What the shop sells: the plans, none while it is off, and the sale over them while one runs.
export type Catalog = {plans: PlanPrice[], sale?: Sale}

export function saleRuns(sale: Sale | undefined, now: number): sale is Sale {
    return sale !== undefined && now < sale.endsAt
}

// A plan's first payment during the sale, in the currency's smallest unit: 200 for a week at 400, half off.
export function salePriceOf(price: PlanPrice, sale: Sale): PlanPrice {
    return {...price, amount: price.amount - Math.round(price.amount * sale.percentOff / 100)}
}

// Compare a month and a year on the same 365-day basis before rounding either daily rate.
function dailyOf({plan, amount}: PlanPrice): number {
    if (plan === "week") return amount / 7
    return (plan === "month" ? amount * 12 : amount) / 365
}

// A plan's price spread over a day, rounded up to the smallest unit: never told cheaper than it is.
export function perDayOf(price: PlanPrice): number {
    return Math.ceil(dailyOf(price))
}

// Only a unique lowest daily rate earns the ribbon.
export function bestValueOf(plans: readonly PlanPrice[]): Plan | undefined {
    const [best, next] = [...plans].sort((a, b) => dailyOf(a) - dailyOf(b))
    return next && dailyOf(best) < dailyOf(next) ? best.plan : undefined
}

// Keep a choice or a checkout still offered. Otherwise prefer the one-time week, then the lowest first charge.
// The same percentage applies to every term, so a sale can tie two charges but cannot reverse their order.
export function pickedOf(plans: readonly PlanPrice[], chosen: Plan | undefined, resumed?: Plan): PlanPrice | undefined {
    if (plans.length === 0) return undefined
    return plans.find(({plan}) => plan === chosen)
        ?? plans.find(({plan}) => plan === resumed)
        ?? plans.find(({plan, renews}) => plan === "week" && !renews)
        ?? plans.reduce((lowest, price) => price.amount < lowest.amount ? price : lowest)
}

// What a payment is for: an approved submission of a new flag, which its first payment opens, or a flag: one the account
// holds, or one whose time ended, which the payment claims.
export type CheckoutTarget = {kind: "submission", id: string} | {kind: "flag", flag: string}

export type RenewalState = "renewing" | "stopping"

// A plan that renews, until periodEndsAt (milliseconds since the epoch): its next payment, or its end once stopping.
export type Renewal = {id: string, plan: Plan, target: CheckoutTarget, state: RenewalState, periodEndsAt: number}

// A new flag not paid yet: sent and waiting for its review, or approved before it was paid.
// A flag a person looks at again is paid for once approved.
export function payable(submission: Submission): boolean {
    if (submission.state === "waiting" && submission.appealed) return false
    // Its flag could never open: the server refuses the checkout.
    if (submission.nameTaken) return false
    return (submission.state === "waiting" || submission.state === "approved") && !submission.paid
}

export function awaitsPayment(submissions: readonly Submission[]): boolean {
    return submissions.some(payable)
}

// The renewal of a flag: one on the flag, or on the submission that opened it.
export function flagRenewal(renewals: readonly Renewal[], flag: string, submissions: readonly Submission[]): Renewal | undefined {
    const openedFrom = new Set(submissions.filter((submission) => submission.flag === flag).map(({id}) => id))
    return renewals.find(({target}) => target.kind === "flag" ? target.flag === flag : openedFrom.has(target.id))
}

// A held flag's time, as its holder reads it: a renewal that runs or stops, the time more can be added to, or its
// removal.
export type FlagTime =
    | {kind: "renews", renewal: Renewal}
    | {kind: "stopping", renewal: Renewal}
    | {kind: "open", endsAt: number}
    | {kind: "closed", closedAt: number}
    | {kind: "removed", removedAt: number}
    | {kind: "none"}

export function flagTimeOf(sold: SoldFlag | undefined, closed: boolean, renewal: Renewal | undefined): FlagTime {
    if (sold === undefined) return {kind: "none"}
    if (sold.removed) return {kind: "removed", removedAt: sold.closedAt ?? 0}
    if (renewal) return renewal.state === "renewing" ? {kind: "renews", renewal} : {kind: "stopping", renewal}
    return closed ? {kind: "closed", closedAt: sold.closedAt ?? 0} : {kind: "open", endsAt: sold.endsAt}
}

// A flag a payment can go to, as the account's flags name it: a new flag not paid yet, or a flag it holds.
export type PayTarget = {kind: "submission", submission: Submission} | {kind: "flag", flag: string}

// The one flag a payment goes to when the player names none: its only flag to pay for, else none, and the player picks.
export function onlyPayTarget(submissions: readonly Submission[], held: readonly Held[]): PayTarget | undefined {
    const targets: PayTarget[] = [
        ...submissions.filter(payable).map((submission) => ({kind: "submission" as const, submission})),
        ...held.filter(({removalNote}) => removalNote === undefined).map(({code}) => ({kind: "flag" as const, flag: code})),
    ]
    return targets.length === 1 ? targets[0] : undefined
}
