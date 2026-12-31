import {
    CoinRates,
    CoinsRead,
    CoinsReader,
    CoinsShop,
    FlagTimePurchase,
    FlagTimeSale,
    Offer,
    Purchase,
    PurchaseRefusedError,
    sameItem,
    ShopItem,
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

const charges = (charge: ChargeKind, quantity: number, coins: number): Offer =>
    ({item: {kind: "charges", charge, quantity}, price: {coins}})
const storage = (charge: ChargeKind, level: number, coins: number): Offer =>
    ({item: {kind: "capacity", charge, level}, price: {coins}})

// The default rule set's offers, as GetOffers answers them.
export const FAKE_OFFERS: readonly Offer[] = [
    charges("refill", 1, 25),
    charges("spreadClicks", 4, 25),
    charges("shields", 20, 25),
    charges("encloseClicks", 3, 50),
    charges("bomb", 1, 50),
    charges("virus", 1, 100),
    charges("mine", 2, 100),
    charges("trap", 2, 100),
    charges("rally", 1, 100),
    {item: {kind: "streakFreezes", quantity: 1}, price: {coins: 100}},
    storage("shields", 1, 150),
    storage("shields", 2, 300),
    storage("shields", 3, 600),
    storage("spreadClicks", 1, 300),
    storage("spreadClicks", 2, 600),
    storage("encloseClicks", 1, 300),
    storage("refill", 1, 1500),
    storage("virus", 1, 1200),
    storage("trap", 1, 300),
    storage("bomb", 1, 1200),
    storage("mine", 1, 300),
    storage("rally", 1, 300),
]

// The default flag time on sale, as GetOffers answers it.
export const FAKE_FLAG_TIME: FlagTimeSale = {
    daysPlayed: 7,
    offers: [{period: "week", price: 1344}],
}

// The fake flags module: the time bought, held as a credit.
export type FakeFlagTime = {
    grantCredit(period: Plan): unknown
}

// The fake planet's hand: how many of the charges granted it kept.
export type FakeHand = {
    grantCharges(kind: ChargeKind, quantity: number): number
    expandCapacity(kind: ChargeKind, level: number): boolean
}

// The fake progression: how many of the streak freezes granted it kept.
export type FakeFreezes = {
    grantFreezes(quantity: number): number
}

// How long the fake waits before it pays back what the hand did not keep, as the server's coins module does.
export const FAKE_REFUND_MS = 1_000

// Credits each mission the fake missions pay, once, as the server does when missions tell it done. Sells the default
// offers: the price spent at once, the charges granted to the hand and the freezes to progression, and what they did not
// keep paid back a moment later.
export class FakeCoinsBackend implements CoinsReader, CoinsShop {
    private balance = 0
    private readonly credited = new Set<string>()
    private readonly bought = new Map<string, number>()
    private daysPlayed = 10

    constructor(
        missions: Pick<MissionsBackend, "follow">,
        private readonly hand: FakeHand,
        private readonly freezes: FakeFreezes,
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

    public async readOffers(): Promise<Offer[]> {
        return [...FAKE_OFFERS]
    }

    public async buy({requestId, offer}: Purchase): Promise<number> {
        if (this.bought.has(requestId)) return this.balance
        const price = offer.price.coins
        const onSale = FAKE_OFFERS.some((other) => sameItem(other.item, offer.item) && other.price.coins === price)
        if (!onSale || this.balance < price) throw new PurchaseRefusedError(new Error("refused by the fake"))

        const kept = this.grant(offer.item)
        this.balance -= price
        this.bought.set(requestId, price)
        const back = offer.item.kind === "capacity" ? 0 : price - Math.floor(price * kept / offer.item.quantity)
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

    // The console's: the days played, as progression counts them.
    public playDays(days: number): void {
        this.daysPlayed = days
    }

    private grant(item: ShopItem): number {
        switch (item.kind) {
            case "capacity":
                if (!this.hand.expandCapacity(item.charge, item.level)) throw new PurchaseRefusedError(new Error("unavailable"))
                return item.level
            case "charges":
                return this.hand.grantCharges(item.charge, item.quantity)
            case "streakFreezes":
                return this.freezes.grantFreezes(item.quantity)
        }
    }

    // The console's: coins out of nowhere, as an operator's grant.
    public giveCoins(coins: number): void {
        this.balance += coins
    }
}
