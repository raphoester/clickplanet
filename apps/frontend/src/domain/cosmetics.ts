export type CosmeticSlot = "nameplate" | "frame" | "emotes" | "badge"
export type CosmeticItem = {itemId: string, slot: CosmeticSlot}
export type WornCosmetics = Readonly<Partial<Record<CosmeticSlot, string>>>

export type CosmeticOffer = {
    productId: string
    items: readonly CosmeticItem[]
    liveMode: boolean
    // Tax-inclusive, in the currency's smallest unit.
    amount: number
    currency: string
    country?: string
    season?: string
    startsAt?: number
    endsAt?: number
}

// Echo the offer the buyer reviewed, even if a newer catalog arrives before checkout.
export type CosmeticQuote = Pick<CosmeticOffer, "productId" | "liveMode" | "amount" | "currency">

export type CosmeticOrderState = "pending" | "processing" | "paid" | "failed" | "expired" | "reversed"
export type CosmeticOrder = {
    orderId: string
    state: CosmeticOrderState
    // The terms at checkout, even after the offer disappears.
    offer: CosmeticOffer
}

export type CosmeticCollection = {
    owned: readonly CosmeticItem[]
    worn: WornCosmetics
    pendingOrders: readonly CosmeticOrder[]
}

export function outstanding({state}: CosmeticOrder): boolean {
    return state === "pending" || state === "processing"
}

export function wornBySlot(items: readonly CosmeticItem[]): WornCosmetics {
    return Object.fromEntries(items.map(({slot, itemId}) => [slot, itemId]))
}

export function wearing(worn: WornCosmetics, slot: CosmeticSlot, itemId?: string): WornCosmetics {
    if (worn[slot] === itemId) return worn
    const next = {...worn}
    if (itemId) next[slot] = itemId
    else delete next[slot]
    return next
}
