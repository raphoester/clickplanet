import {Key} from "../../i18n/translator.ts"
import {Refusal} from "../coins/coinsStore.ts"

// What the shop says under an offer it did not sell.
export const REFUSALS: Record<Refusal, Key> = {
    tooFew: "shop.refusal.tooFew",
    locked: "shop.refusal.locked",
    priceChanged: "shop.refusal.priceChanged",
    failed: "shop.refusal.notBought",
}
