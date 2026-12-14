import type {WalletFunding} from "../gen/grpc/shop/v1/admin_pb.ts"
import {WalletPaymentMethod} from "../gen/grpc/shop/v1/wallet_pb.ts"

// Only card top-ups are our own charges. Xsolla sells the card-free ones and pays out a part.
export function cardFunding(funding: WalletFunding): {topUps: number, grossEurCents: bigint} {
    if (!funding.methods.length) return funding
    return funding.methods.find(row => row.method === WalletPaymentMethod.CARD) ?? {topUps: 0, grossEurCents: 0n}
}

const recordedPlaces = 4

export function xsollaPayouts(funding: WalletFunding | undefined, currency: string, places: number): bigint | undefined {
    const rows = funding?.methods.flatMap(row => row.xsolla).filter(row => row.payoutCurrency.toLowerCase() === currency) ?? []
    if (!rows.length) return undefined
    const sum = rows.reduce((sum, row) => sum + fixed(row.payout), 0n)
    const scale = 10n ** BigInt(recordedPlaces - places)
    return (sum + scale / 2n) / scale
}

export function xsollaCurrencies(funding: WalletFunding | undefined): string[] {
    return [...new Set(funding?.methods.flatMap(row => row.xsolla.map(x => x.payoutCurrency.toLowerCase())) ?? [])]
}

function fixed(amount: string): bigint {
    const [whole, fraction = ""] = amount.split(".")
    return BigInt(whole + fraction.padEnd(recordedPlaces, "0").slice(0, recordedPlaces))
}
