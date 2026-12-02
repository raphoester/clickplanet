import {ChargeKind} from "../domain/bonus.ts"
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

export interface CoinsShop {
    // The same list for everyone, in the order it is shown.
    readOffers(): Promise<BonusOffer[]>
    // The balance once the price is spent. The charges come on planet's stream a moment later.
    buy(purchase: Purchase): Promise<number>
}

// The server refused the purchase: the offer is no longer on sale at that price, the level has not unlocked its kind,
// or the balance is under its price. It does not say which.
export class PurchaseRefusedError extends Error {
    constructor(cause: unknown) {
        super("the purchase was refused", {cause})
        this.name = "PurchaseRefusedError"
    }
}
