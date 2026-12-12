import {t, translator} from "../../i18n/page.ts"
import {nameOf} from "../cosmetics/collection/catalog.ts"

// Only top-ups carry money. A purchase can draw on several packs bought at different rates.
export function euros(cents: number): string {
    return translator().number(cents / 100, {style: "currency", currency: "EUR"})
}

export function productName(sku: string): string {
    switch (sku) {
        case "freeze": return t("shop.item.streakFreeze")
        case "flag.week": return t("credit.held", {count: 1, time: t("shop.plan.week")})
        case "flag.month": return t("credit.held", {count: 1, time: t("shop.plan.month")})
        case "flag.year": return t("credit.held", {count: 1, time: t("shop.plan.year")})
        default: return nameOf(sku)
    }
}
