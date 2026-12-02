import {ChargeKind} from "../domain/bonus.ts"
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
    // The days played as progression last told the coins: flag time is sold from a number of them.
    daysPlayed?: number
}

export interface CoinsReader {
    // None until the page holds a session: the read never makes one.
    readBalance(): Promise<CoinsRead | undefined>
}

// quantity charges of a kind for price coins, as GetOffers lists them.
export type BonusOffer = {
    kind: ChargeKind
    quantity: number
    price: number
}

// One press of Buy: the same id on a retry, so the server spends the coins once.
export type Purchase = BonusOffer & {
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
    readOffers(): Promise<BonusOffer[]>
    // The balance once the price is spent. The charges come on planet's stream a moment later.
    buy(purchase: Purchase): Promise<number>
    readFlagTime(): Promise<FlagTimeSale>
    // The balance once the price is spent. The flags module holds the time a moment later, as a credit.
    buyFlagTime(purchase: FlagTimePurchase): Promise<number>
}

// The server refused the purchase: the offer is no longer on sale at that price, the level has not unlocked its kind,
// or the balance is under its price. It does not say which.
export class PurchaseRefusedError extends Error {
    constructor(cause: unknown) {
        super("the purchase was refused", {cause})
        this.name = "PurchaseRefusedError"
    }
}
