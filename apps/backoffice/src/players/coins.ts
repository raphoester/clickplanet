import {EntrySource, LedgerEntry, Purchase, PurchaseState} from "../gen/grpc/coins/v1/admin_pb.ts"
import {chargeLabel} from "../ops/coinRules.ts"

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
    return `${purchase.quantity} × ${chargeLabel(purchase.kind)} for ${purchase.price} coins`
}

// Whether the hand kept the charges: waiting for planet, kept whole, or kept some and paid back the rest.
export function outcomeOf(purchase: Purchase): string {
    if (purchase.state !== PurchaseState.DELIVERED) return "Paid, not granted yet"
    if (purchase.refunded === 0n) return `Kept ${purchase.kept}`
    return `Kept ${purchase.kept}, ${purchase.refunded} coins back`
}
