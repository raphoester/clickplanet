import type {CheckoutTarget} from "../domain/shop.ts"
import type {Pack, StreakRepair, TopUp, WalletBalance, WalletCatalog, WalletSpend, WalletPaymentMethod} from "../domain/wallet.ts"

type Decision = {operationId: string, startsNow: boolean, liveMode: boolean, repairDay?: string}
export type BuyPack = Decision & Pack & {sku?: string, source?: string, method?: WalletPaymentMethod}
export type BuyGood = Decision & {sku: string, cost: number, target?: CheckoutTarget}

export interface Wallet {
    readonly demo?: boolean
    // A disabled or absent service leaves direct checkout in place. A failed read does not.
    catalog(): Promise<WalletCatalog | undefined>
    mine(signal?: AbortSignal): Promise<WalletBalance>
    repair(signal?: AbortSignal): Promise<StreakRepair | undefined>
    create(request: BuyPack, signal?: AbortSignal): Promise<TopUp>
    topUp(id: string, signal?: AbortSignal): Promise<TopUp>
    spend(request: BuyGood, signal?: AbortSignal): Promise<WalletSpend>
    receipt(operationId: string, signal?: AbortSignal): Promise<WalletSpend>
}

// All other errors are ambiguous. A missing response does not imply a failed charge.
export class WalletRefused extends Error {
    constructor(public readonly reason: "unavailable" | "not-found" = "unavailable", options?: ErrorOptions) {
        super(reason, options)
    }
}
