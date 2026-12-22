import {t, translator} from "../../i18n/page.ts"
import type {ShekelSaleName} from "../../domain/wallet.ts"
import {nameOf} from "../cosmetics/collection/catalog.ts"

// Only top-ups carry money. A purchase can draw on several packs bought at different rates.
export function euros(cents: number): string {
    return translator().number(cents / 100, {style: "currency", currency: "EUR"})
}

// A price set alone in the display face: Arabic's right-to-left mark drawn there 4px wide put the digits off centre, so
// the mark goes and its box takes the direction instead.
export function eurosAlone(cents: number): {text: string, dir?: "rtl"} {
    const text = euros(cents)
    return text.startsWith("\u200f") ? {text: text.slice(1), dir: "rtl"} : {text}
}

const SALE_TITLES = {
    sale: "nudge.shekelSale.head.sale",
    blackFriday: "nudge.shekelSale.head.blackFriday",
    christmas: "nudge.shekelSale.head.christmas",
    newYear: "nudge.shekelSale.head.newYear",
    seasonStart: "nudge.shekelSale.head.seasonStart",
} as const satisfies Record<ShekelSaleName, string>

export function saleTitle(name: ShekelSaleName): string {
    return t(SALE_TITLES[name])
}

export function productName(sku: string): string {
    switch (sku) {
        case "freeze": return t("shop.item.streakFreeze")
        case "repair": return t("streak.repair.item")
        case "flag.week": return t("credit.held", {count: 1, time: t("shop.plan.week")})
        case "flag.month": return t("credit.held", {count: 1, time: t("shop.plan.month")})
        case "flag.year": return t("credit.held", {count: 1, time: t("shop.plan.year")})
        default: return nameOf(sku)
    }
}
