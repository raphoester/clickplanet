import {ChargeKind, StorageKind} from "../domain/bonus.ts"
import {Plan} from "../domain/shop.ts"
import {MissionOrder} from "./missions.ts"

// Coins for every `per` of a mission's goal, floored, as the server counts it. 0 coins: the kind pays XP alone.
export type CoinRate = {
    coins: number
    per: number
}

export type CoinRates = Readonly<Partial<Record<MissionOrder["kind"], CoinRate>>>

// What GetBalance answers the caller.
export type CoinsRead = {
    balance: number
    // What each kind of mission pays in coins.
    missionRates: CoinRates
    // The days played, as progression counts them: flag time is sold from a number of them.
    daysPlayed?: number
}

export interface CoinsReader {
    // None until the page holds a session: the read never makes one.
    readBalance(): Promise<CoinsRead | undefined>
}

// Planet keeps charges and permanent storage levels. Progression keeps streak freezes.
export type ShopItem =
    | {kind: "charges", charge: ChargeKind, quantity: number}
    | {kind: "capacity", charge: StorageKind, level: number}
    | {kind: "streakFreezes", quantity: number}

export function itemKey(item: ShopItem): string {
    switch (item.kind) {
        case "streakFreezes": return `${item.kind}:${item.quantity}`
        case "charges": return `${item.kind}:${item.charge}:${item.quantity}`
        case "capacity": return `${item.kind}:${item.charge}:${item.level}`
    }
}

// Whether two offers sell the same item, whatever their price.
export function sameItem(a: ShopItem, b: ShopItem): boolean {
    return itemKey(a) === itemKey(b)
}

// What an offer costs. Coins alone for now: a price in euros would be another case of this union.
export type Price = {coins: number}

// One item for its price, as GetOffers lists them.
export type Offer = {
    item: ShopItem
    price: Price
}

// One press of Buy: the offer as shown, price included, and the same id on a retry, so the server spends the coins once.
export type Purchase = {
    offer: Offer
    requestId: string
}

// A week, a month or a year of flag time for price coins.
export type FlagTimeOffer = {
    period: Plan
    price: number
}

// The flag time on sale, and the days an account must have played to buy it.
export type FlagTimeSale = {
    daysPlayed: number
    offers: FlagTimeOffer[]
}

export type FlagTimePurchase = FlagTimeOffer & {
    requestId: string
}

export interface CoinsShop {
    // The same list for everyone, in the order it is shown.
    readOffers(): Promise<Offer[]>
    // The balance once the price is spent. The item reaches the module that keeps it a moment later.
    buy(purchase: Purchase): Promise<number>
    readFlagTime(): Promise<FlagTimeSale>
    // The balance once the price is spent. The flags module holds the time a moment later, as a credit.
    buyFlagTime(purchase: FlagTimePurchase): Promise<number>
}

// The server refused the purchase: the offer is no longer on sale at that price, the level has not unlocked its kind of charge,
// or the balance is under its price. It does not say which.
export class PurchaseRefusedError extends Error {
    constructor(cause: unknown) {
        super("the purchase was refused", {cause})
        this.name = "PurchaseRefusedError"
    }
}
