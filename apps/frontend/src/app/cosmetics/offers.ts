import {
    collectionItems, CosmeticItem, CosmeticOffer, CosmeticOrder, expectedGrants, sameCosmeticOffer,
} from "../../domain/cosmetics.ts"
import type {ShopProduct} from "../shop/journey.ts"
import {supported} from "./collection/catalog.ts"
import type {CollectionOffer, CollectionOrder} from "./collection/index.ts"

function project(offer: CosmeticOffer, items: readonly CosmeticItem[]): CollectionOffer {
    const {productId, liveMode, amount, currency, season, endsAt} = offer
    return {productId, liveMode, amount, currency, season, endsAt, itemIds: items.map(item => item.itemId)}
}

export function offerOf(offer: CosmeticOffer): CollectionOffer {
    return project(offer, collectionItems(offer.items))
}

export function available(offer: CosmeticOffer): boolean {
    const now = Date.now()
    // Older servers cannot equip shared frames or deliver the Poland effect.
    // Keep reading their receipts but never start or resume those checkouts.
    if (offer.items.some(item => item.slot === "nameplate")) return false
    if (offer.productId === "pack.pl" &&
        !offer.items.some(item => item.slot === "effect" && item.itemId === "effect.pl")) return false
    const projected = offerOf(offer)
    return (offer.startsAt === undefined || offer.startsAt <= now) && (offer.endsAt === undefined || now < offer.endsAt)
        && projected.itemIds.length === offer.items.length && supported(projected)
}

// Pending is the only order which may still have its original Stripe page. Processing is never resumable.
// Neither a redirect nor this projection grants ownership.
export function ordersOf(pending: readonly CosmeticOrder[], verified: CosmeticOrder | undefined,
                         offers: readonly CosmeticOffer[], guarded: readonly string[] = []): CollectionOrder[] {
    const orders = new Map(pending.map(order => [order.orderId, order]))
    if (verified) orders.set(verified.orderId, verified)
    return [...orders.values()].map(({offer, state, orderId}) => {
        const current = offers.find(value => value.productId === offer.productId)
        const resumable = state === "pending" && !guarded.includes(orderId) && !!current && available(current)
            && sameCosmeticOffer(current, offer)
        return {
            offer: project(offer, expectedGrants(offer)), resumable,
            state: state === "paid" ? "confirmed" : state === "reversed" ? "refunded"
                : state === "processing" || state === "pending" ? "awaiting-payment" : state,
        }
    })
}

// Only the agreed catalog identifiers can leave the browser. Never send a username, order ID, or arbitrary slug.
export function journeyProduct(id?: string): ShopProduct | undefined {
    if (id === "nameplate.aurora" || id === "nameplate.solar" || id === "nameplate.tidal" ||
        id === "pack.pl" || id === "pack.pw" || id === "pack.void" || id === "frame.orbit" || id === "emotes.rivals") return id
    if (id && /^supporter\.(0|[1-9]\d{0,9})$/.test(id) && Number(id.slice(10)) <= 4294967295) {
        return id as `supporter.${number}`
    }
}
