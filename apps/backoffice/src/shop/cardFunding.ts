import type {WalletFunding} from "../gen/grpc/shop/v1/admin_pb.ts"
import {WalletPaymentMethod} from "../gen/grpc/shop/v1/wallet_pb.ts"

// Only card top-ups are our own charges. Xsolla sells the card-free ones and pays out a part.
export function cardFunding(funding: WalletFunding): {topUps: number, grossEurCents: bigint} {
    if (!funding.methods.length) return funding
    return funding.methods.find(row => row.method === WalletPaymentMethod.CARD) ?? {topUps: 0, grossEurCents: 0n}
}
