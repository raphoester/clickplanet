import type {CosmeticCollection, CosmeticOffer, CosmeticOrder, CosmeticQuote, CosmeticSlot, WornCosmetics} from "../domain/cosmetics.ts"

export const MAX_WORN_ASKED = 100

export type CosmeticPurchase = CosmeticQuote & {startsNow: boolean}
export type CosmeticCheckout = {orderId: string, url: string}

export interface Cosmetics {
    listCosmetics(): Promise<readonly CosmeticOffer[]>
    getMyCosmetics(signal?: AbortSignal): Promise<CosmeticCollection>
    getWornCosmetics(accountIds: readonly string[]): Promise<ReadonlyMap<string, WornCosmetics>>
    equipCosmetic(slot: CosmeticSlot, itemId?: string, signal?: AbortSignal): Promise<void>
    // An empty URL means check this order. A non-empty one goes to the checkout page.
    createCosmeticCheckout(request: CosmeticPurchase & {source?: string}, signal?: AbortSignal): Promise<CosmeticCheckout>
    getMyCosmeticOrder(orderId: string, signal?: AbortSignal): Promise<CosmeticOrder>
}

export type CosmeticRefusal = "not-yours" | "not-found" | "owned" | "unavailable" | "invalid"
export type CosmeticFailure = CosmeticRefusal | "failed"

export class CosmeticRefusedError extends Error {
    constructor(public readonly refusal: CosmeticRefusal, options?: {cause?: unknown}) {
        super(`cosmetics refused: ${refusal}`, options)
        this.name = "CosmeticRefusedError"
    }
}

export function cosmeticFailure(error: unknown): CosmeticFailure {
    return error instanceof CosmeticRefusedError ? error.refusal : "failed"
}
