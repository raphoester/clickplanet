import {EntrySource, FlagTimePurchase, LedgerEntry, Purchase, PurchaseState} from "../gen/grpc/coins/v1/admin_pb.ts"
import {TimePeriod} from "../gen/grpc/flags/v1/time_pb.ts"
import {draftsOf, offerWords} from "../ops/coinRules.ts"

export function sourceLabel(source: EntrySource): string {
    switch (source) {
        case EntrySource.MISSIONS:
            return "Missions"
        case EntrySource.OPERATOR:
            return "Operator"
        case EntrySource.PURCHASE:
            return "Purchase"
        case EntrySource.REFUND:
            return "Refund"
        default:
            return `Source ${source}`
    }
}

export function signedOf(coins: bigint): string {
    return coins > 0n ? `+${coins}` : String(coins)
}

export function entryWords(entry: LedgerEntry): string {
    return [sourceLabel(entry.source), entry.reason, entry.client].filter(part => part !== "").join(" · ")
}

export function purchaseWords(purchase: Purchase): string {
    const [offer] = purchase.offer ? draftsOf(purchase.offer) : []
    return offer ? offerWords(offer) : "An offer of no item"
}

// Whether the item's keeper kept it: waiting for planet or progression, kept whole, or kept some and paid back the rest.
export function outcomeOf(purchase: Purchase): string {
    if (purchase.state !== PurchaseState.DELIVERED) return "Paid, not granted yet"
    if (purchase.offer?.item.case === "capacity") {
        return purchase.refunded === 0n ? "Upgraded" : `No upgrade, ${purchase.refunded} coins back`
    }
    if (purchase.refunded === 0n) return `Kept ${purchase.kept}`
    return `Kept ${purchase.kept}, ${purchase.refunded} coins back`
}

function periodLabel(period: TimePeriod): string {
    switch (period) {
        case TimePeriod.WEEK:
            return "a week"
        case TimePeriod.MONTH:
            return "a month"
        case TimePeriod.YEAR:
            return "a year"
        default:
            return `period ${period}`
    }
}

export function flagTimeWords(purchase: FlagTimePurchase): string {
    return `${periodLabel(purchase.period)} of flag time for ${purchase.price} coins`
}

// Whether the flags module holds the time: waiting for it, held as a credit, or refused and paid back.
export function flagTimeOutcomeOf(purchase: FlagTimePurchase): string {
    if (purchase.state !== PurchaseState.DELIVERED) return "Paid, not held yet"
    return purchase.refunded ? "Refused, paid back" : "Held"
}
