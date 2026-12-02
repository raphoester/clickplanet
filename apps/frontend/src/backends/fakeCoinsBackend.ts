import {
    BonusOffer,
    CoinRates,
    CoinsRead,
    CoinsReader,
    CoinsShop,
    FlagTimePurchase,
    FlagTimeSale,
    Purchase,
    PurchaseRefusedError,
} from "./coins.ts"
import {MissionsBackend} from "./missions.ts"
import {ChargeKind} from "../domain/bonus.ts"
import {coinsOf} from "../domain/coins.ts"
import {Plan} from "../domain/shop.ts"

// The default rule set's rates, as GetBalance answers them.
export const FAKE_COIN_RATES: CoinRates = {
    takeFor: {coins: 1, per: 10},
    takeFrom: {coins: 1, per: 5},
    takeIn: {coins: 0, per: 1},
    takeFromIn: {coins: 3, per: 5},
    catchBoxes: {coins: 10, per: 1},
    answerQuizzes: {coins: 15, per: 1},
    shieldTiles: {coins: 20, per: 1},
    fortifyTiles: {coins: 1, per: 1},
    bombIn: {coins: 25, per: 1},
}

// The default rule set's offers, as GetOffers answers them.
export const FAKE_OFFERS: readonly BonusOffer[] = [
    {kind: "refill", quantity: 1, price: 25},
    {kind: "spreadClicks", quantity: 4, price: 25},
    {kind: "shields", quantity: 20, price: 25},
    {kind: "encloseClicks", quantity: 3, price: 50},
    {kind: "bomb", quantity: 1, price: 50},
    {kind: "virus", quantity: 1, price: 100},
    {kind: "mine", quantity: 2, price: 100},
    {kind: "trap", quantity: 2, price: 100},
    {kind: "rally", quantity: 1, price: 100},
]

// The default flag time on sale, as GetOffers answers it.
export const FAKE_FLAG_TIME: FlagTimeSale = {
    daysPlayed: 7,
    offers: [{period: "week", price: 19200}, {period: "month", price: 48000}, {period: "year", price: 288000}],
}

// The fake flags module: the time bought, held as a credit.
export type FakeFlagTime = {
    grantCredit(period: Plan): unknown
}

// The fake planet's hand: how many of the charges granted it kept.
export type FakeHand = {
    grantCharges(kind: ChargeKind, quantity: number): number
}

// How long the fake waits before it pays back what the hand did not keep, as the server's coins module does.
export const FAKE_REFUND_MS = 1_000

// Credits each mission the fake missions pay, once, as the server does when missions tell it done. Sells the default
// offers: the price spent at once, the charges granted to the hand, and what it did not keep paid back a moment later.
export class FakeCoinsBackend implements CoinsReader, CoinsShop {
    private balance = 0
    private readonly credited = new Set<string>()
    private readonly bought = new Map<string, number>()
    private daysPlayed = 10

    constructor(
        missions: Pick<MissionsBackend, "follow">,
        private readonly hand: FakeHand,
        private readonly flagTime: FakeFlagTime = {grantCredit: () => undefined},
    ) {
        missions.follow((day) => {
            for (const mission of day.missions) {
                if (!mission.paid || this.credited.has(mission.id)) continue
                this.credited.add(mission.id)
                this.balance += coinsOf(mission.order.goal, FAKE_COIN_RATES[mission.order.kind]) ?? 0
            }
        })
    }

    public async readBalance(): Promise<CoinsRead> {
        return {balance: this.balance, missionRates: FAKE_COIN_RATES, daysPlayed: this.daysPlayed}
    }

    public async readOffers(): Promise<BonusOffer[]> {
        return [...FAKE_OFFERS]
    }

    public async buy({requestId, kind, quantity, price}: Purchase): Promise<number> {
        if (this.bought.has(requestId)) return this.balance
        const onSale = FAKE_OFFERS.some((offer) => offer.kind === kind && offer.quantity === quantity && offer.price === price)
        if (!onSale || this.balance < price) throw new PurchaseRefusedError(new Error("refused by the fake"))

        this.balance -= price
        this.bought.set(requestId, price)
        const kept = this.hand.grantCharges(kind, quantity)
        const back = price - Math.floor(price * kept / quantity)
        if (back > 0) setTimeout(() => this.balance += back, FAKE_REFUND_MS)
        return this.balance
    }

    public async readFlagTime(): Promise<FlagTimeSale> {
        return {daysPlayed: FAKE_FLAG_TIME.daysPlayed, offers: [...FAKE_FLAG_TIME.offers]}
    }

    public async buyFlagTime({requestId, period, price}: FlagTimePurchase): Promise<number> {
        if (this.bought.has(requestId)) return this.balance
        const onSale = FAKE_FLAG_TIME.offers.some((offer) => offer.period === period && offer.price === price)
        if (!onSale || this.balance < price || this.daysPlayed < FAKE_FLAG_TIME.daysPlayed) {
            throw new PurchaseRefusedError(new Error("refused by the fake"))
        }
        this.balance -= price
        this.bought.set(requestId, price)
        setTimeout(() => this.flagTime.grantCredit(period), FAKE_REFUND_MS)
        return this.balance
    }

    // The console's: the days played progression tells the coins.
    public playDays(days: number): void {
        this.daysPlayed = days
    }

    // The console's: coins out of nowhere, as an operator's grant.
    public giveCoins(coins: number): void {
        this.balance += coins
    }
}
