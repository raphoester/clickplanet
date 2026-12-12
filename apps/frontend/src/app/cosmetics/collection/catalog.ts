import {t, translator} from "../../../i18n/page.ts"
import type {Key} from "../../../i18n/translator.ts"
import {countrySets} from "../countrySets.ts"
import type {CollectionOffer, CollectionOrder} from "./collectionTypes.ts"

export const categories = {
    nameplate: "collection.nameplates",
    pack: "collection.sets",
    frame: "collection.frames",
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
for (const {pack, nameplate, frame, emotes} of Object.values(countrySets)) {
    for (const piece of [pack, nameplate, frame, emotes]) names.set(piece.id, piece.name)
}

export function categoryOf(productId: string): Category | undefined {
    const prefix = productId.split(".")[0]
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

export function kindOf(itemId: string): string {
    if (itemId.startsWith("nameplate.")) return t("collection.nameplate")
    if (itemId.startsWith("frame.")) return t("collection.frame")
    if (itemId.startsWith("emotes.")) return t("collection.emotePack")
    return t("collection.supporterPin")
}

export function knownItem(id: string): boolean {
    return (!id.startsWith("pack.") && names.has(id)) || /^(badge|frame)\.(?:demo|(?:season[._-]?|s)?\d+)$/.test(id)
}

// Only offer products this build can name. Which pieces are in a set is the server's decision.
export function supported({productId, itemIds}: CollectionOffer): boolean {
    if (!names.has(productId) && !productId.startsWith("supporter.")) return false
    return itemIds.length > 0 && itemIds.every(knownItem)
}

export type Product = {
    offer: CollectionOffer
    order?: CollectionOrder["state"]
    reserved: boolean
    resumable?: boolean
}

// Returning to an order must work after the sale closes. New purchases only ever use a current offer.
export function productsOf(catalog: readonly CollectionOffer[], orders: readonly CollectionOrder[]): Product[] {
    const products = new Map<string, Product>()
    const reserved = new Set(orders.filter(o => o.state === "awaiting-payment").flatMap(o => o.offer.itemIds))
    for (const offer of catalog) {
        products.set(offer.productId, {offer, reserved: offer.itemIds.some(id => reserved.has(id))})
    }
    for (const {offer, state, resumable} of orders) {
        products.set(offer.productId, {offer, order: state, reserved: false, resumable})
    }
    return [...products.values()].filter(product => supported(product.offer))
}

// Offers use the currency's smallest unit, including currencies without cents.
export function priceOf({amount, currency}: CollectionOffer): string | undefined {
    if (!Number.isSafeInteger(amount) || amount <= 0 || !/^[a-z]{3}$/i.test(currency)) return undefined
    const options = {style: "currency", currency} as const
    const {maximumFractionDigits} = new Intl.NumberFormat(translator().locale, options).resolvedOptions()
    return translator().number(amount / 10 ** (maximumFractionDigits ?? 2), options)
}
