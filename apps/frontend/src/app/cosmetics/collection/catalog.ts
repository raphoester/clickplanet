import {t, translator} from "../../../i18n/page.ts"
import type {Key} from "../../../i18n/translator.ts"
import type {WalletStore} from "../../wallet/walletStore.ts"
import {cosmeticSets} from "../cosmeticSets.ts"
import type {CollectionOffer, CollectionOrder} from "./collectionTypes.ts"

export const categories = {
    frame: "collection.frames",
    pack: "collection.sets",
    emotes: "collection.emotes",
    supporter: "collection.supporters",
} as const satisfies Record<string, Key>

export type Category = keyof typeof categories

const names = new Map<string, Key>([
    ["nameplate.solar", "collection.sunwing"],
    ["nameplate.aurora", "collection.polarIce"],
    ["nameplate.tidal", "collection.tidal"],
    ["frame.orbit", "collection.orbit"],
    ["emotes.rivals", "collection.rivals"],
])
for (const {pack, frame, emotes, effect} of Object.values(cosmeticSets)) {
    for (const piece of [pack, frame, emotes, effect]) names.set(piece.id, piece.name)
}

export function categoryOf(id: string): Category | undefined {
    const prefix = id.split(".")[0]
    // The first three frames keep their published product and item IDs.
    if (prefix === "nameplate") return "frame"
    return Object.hasOwn(categories, prefix) ? prefix as Category : undefined
}

export function nameOf(id: string, season?: string): string {
    const key = names.get(id)
    if (key) return t(key)
    const raw = season || id.slice(id.indexOf(".") + 1)
    const number = /^(?:season[._-]?|s)?(\d+)$/.exec(raw)?.[1]
    const edition = number && Number.isSafeInteger(Number(number))
        ? translator().number(Number(number), {useGrouping: false}) : raw
    if (id.startsWith("badge.")) return t("collection.pin", {season: edition})
    if (id.startsWith("frame.")) return t("collection.seasonFrame", {season: edition})
    return t("collection.supporter", {season: edition})
}

export function kindKey(itemId: string): Key {
    if (categoryOf(itemId) === "frame") return "collection.frame"
    if (itemId.startsWith("emotes.")) return "collection.emotePack"
    if (itemId.startsWith("effect.")) return "collection.effect"
    return "collection.supporterPin"
}

export function kindOf(itemId: string): string {
    return t(kindKey(itemId))
}

export function knownItem(id: string): boolean {
    return (!id.startsWith("pack.") && names.has(id)) || /^(badge|frame)\.(?:demo|(?:season[._-]?|s)?\d+)$/.test(id)
}

// Only offer products this build can name. Which pieces are in a set is the server's decision.
export function supported({productId, itemIds}: CollectionOffer): boolean {
    if (!categoryOf(productId) || (!names.has(productId) && !productId.startsWith("supporter."))) return false
    return itemIds.length > 0 && itemIds.every(knownItem)
}

export type Product = {
    offer: CollectionOffer
    order?: CollectionOrder["state"]
    reserved: boolean
    resumable?: boolean
    price?: {cash: string} | {shekels: number}
}

// Returning to an order must work after the sale closes. New purchases only ever use a current offer.
export function productsOf(catalog: readonly CollectionOffer[], orders: readonly CollectionOrder[],
                           mode: WalletStore["mode"], prices?: Record<string, number>): Product[] {
    const products = new Map<string, Product>()
    const reserved = new Set(orders.filter(o => o.state === "awaiting-payment" || o.state === "processing"
        || mode !== "direct" && o.state === "confirmed").flatMap(o => o.offer.itemIds))
    for (const offer of catalog) {
        const price = priceOf(offer, mode, prices)
        products.set(offer.productId, {offer, price, reserved: offer.itemIds.some(id => reserved.has(id))})
    }
    for (const {offer, state, resumable} of orders) {
        const price = resumable && mode === "direct" ? priceOf(offer, mode) : undefined
        products.set(offer.productId, {offer, price, order: state, reserved: false, resumable})
    }
    return [...products.values()].filter(product => supported(product.offer))
}

// A missing wallet quote must never fall back to the cash terms carried by the cosmetic catalog.
function priceOf({productId, amount, currency}: CollectionOffer, mode: WalletStore["mode"],
                 prices?: Record<string, number>): Product["price"] {
    if (mode === "shekels") {
        const shekels = prices?.[productId]
        if (shekels && Number.isSafeInteger(shekels) && shekels > 0) return {shekels}
        return
    }
    if (mode !== "direct") return
    // Direct offers use the currency's smallest unit, including currencies without cents.
    if (!Number.isSafeInteger(amount) || amount <= 0 || !/^[a-z]{3}$/i.test(currency)) return undefined
    const options = {style: "currency", currency} as const
    const {maximumFractionDigits} = new Intl.NumberFormat(translator().locale, options).resolvedOptions()
    return {cash: translator().number(amount / 10 ** (maximumFractionDigits ?? 2), options)}
}
