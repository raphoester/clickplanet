// Old checkout snapshots still distinguish the two slots. Keep them intact for resuming.
export type CosmeticSlot = "nameplate" | "frame" | "emotes" | "badge" | "effect"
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

export function sameCosmeticQuote(a: CosmeticQuote, b: CosmeticQuote): boolean {
    return a.productId === b.productId && a.liveMode === b.liveMode && a.amount === b.amount && a.currency === b.currency
}

// Compare the original item and slot pairs, even if they look identical in today's collection.
export function sameCosmeticOffer(a: CosmeticOffer, b: CosmeticOffer): boolean {
    if (!sameCosmeticQuote(a, b) || a.endsAt !== b.endsAt || a.startsAt !== b.startsAt
        || a.season !== b.season || a.country !== b.country || a.items.length !== b.items.length) return false
    const remaining = new Map(a.items.map(item => [item.itemId, item.slot]))
    return b.items.every(({itemId, slot}) => remaining.get(itemId) === slot && remaining.delete(itemId))
}

export function canonicalFrameId(id: string): string {
    return id === "nameplate.pl" ? "frame.pl" : id
}

export function equipSlot(slot: CosmeticSlot) {
    return slot === "nameplate" ? "frame" : slot
}

// The old Poland set granted both designs. It now contributes just one wearable frame.
export function collectionItems(items: readonly CosmeticItem[]): readonly CosmeticItem[] {
    const pieces = new Map<string, CosmeticItem>()
    let changed = false
    for (const item of items) {
        const itemId = canonicalFrameId(item.itemId)
        const slot = equipSlot(item.slot)
        if (itemId === item.itemId && slot === item.slot) pieces.set(itemId, item)
        else {
            pieces.set(itemId, {itemId, slot})
            changed = true
        }
    }
    return changed || pieces.size !== items.length ? [...pieces.values()] : items
}

// Earlier Poland orders reserve and deliver the effect too. Keep this projection out of
// checkout comparisons and never infer ownership from a receipt or a partial inventory.
export function expectedGrants({productId, items}: CosmeticOffer): readonly CosmeticItem[] {
    const pieces = collectionItems(items)
    if (productId === "pack.pl" && items.some(item => item.slot === "frame" && item.itemId === "frame.pl")
        && !pieces.some(item => item.itemId === "effect.pl")) {
        return [...pieces, {itemId: "effect.pl", slot: "effect"}]
    }
    return pieces
}

export function currentWorn(worn: WornCosmetics): WornCosmetics {
    const id = worn.frame || worn.nameplate
    const frame = id && canonicalFrameId(id)
    if (!("nameplate" in worn) && worn.frame === frame) return worn
    const next = {...worn}
    delete next.nameplate
    if (frame) next.frame = frame
    return next
}

export function wornBySlot(items: readonly CosmeticItem[]): WornCosmetics {
    return currentWorn(Object.fromEntries(items.map(({slot, itemId}) => [slot, itemId])))
}

export function wearing(worn: WornCosmetics, slot: CosmeticSlot, itemId?: string): WornCosmetics {
    worn = currentWorn(worn)
    slot = equipSlot(slot)
    if (itemId) itemId = canonicalFrameId(itemId)
    if (worn[slot] === itemId) return worn
    const next = {...worn}
    if (itemId) next[slot] = itemId
    else delete next[slot]
    return next
}
