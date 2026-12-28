import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import {CoinService} from "../gen/grpc/coins/v1/coins_connect.ts"
import {MissionRate as MissionRatePb} from "../gen/grpc/coins/v1/coins_pb.ts"
import {FlagTimeOffer as FlagTimeOfferPb, Offer as OfferPb} from "../gen/grpc/coins/v1/rules_pb.ts"
import {TimePeriod} from "../gen/grpc/flags/v1/time_pb.ts"
import {Plan} from "../domain/shop.ts"
import {bonusKindOf, chargeKindOf} from "./bonusKind.ts"
import {
    CoinRates,
    CoinsRead,
    CoinsReader,
    CoinsShop,
    FlagTimeOffer,
    FlagTimePurchase,
    FlagTimeSale,
    Offer,
    Purchase,
    PurchaseRefusedError,
} from "./coins.ts"
import {orderKindOf} from "./missionKind.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {retrying, retryingAtOnce} from "@clickplanet/net/transport.ts"

export class ConnectCoinsBackend implements CoinsReader, CoinsShop {
    constructor(
        private readonly client: PromiseClient<typeof CoinService>,
        private readonly session: SessionProvider,
    ) {
    }

    public async readBalance(): Promise<CoinsRead | undefined> {
        const token = this.session.heldIdentity()
        if (!token) return undefined

        const headers = new Headers({[SESSION_HEADER]: token})
        const res = await retrying(() => this.client.getBalance({}, {headers}), "GetBalance")
        return {balance: Number(res.balance), missionRates: coinRatesOf(res.missionRates), daysPlayed: Number(res.daysPlayed)}
    }

    public async readOffers(): Promise<Offer[]> {
        const res = await retrying(() => this.client.getOffers({}), "GetOffers")
        return res.offers.flatMap(offerOf)
    }

    public async buy({requestId, offer}: Purchase): Promise<number> {
        const token = this.session.heldIdentity()
        if (!token) throw new Error("no session is held to buy with")

        const headers = new Headers({[SESSION_HEADER]: token})
        try {
            const res = await retryingAtOnce(() => this.client.buy({requestId, offer: wireOffer(offer)}, {headers}), "Buy")
            return Number(res.balance)
        } catch (e) {
            if (e instanceof ConnectError && e.code === Code.FailedPrecondition) throw new PurchaseRefusedError(e)
            throw e
        }
    }

    public async readFlagTime(): Promise<FlagTimeSale> {
        const res = await retrying(() => this.client.getOffers({}), "GetOffers")
        return {daysPlayed: res.flagTime?.daysPlayed ?? 0, offers: res.flagTime?.offers.flatMap(flagTimeOfferOf) ?? []}
    }

    public async buyFlagTime({requestId, period, price}: FlagTimePurchase): Promise<number> {
        const token = this.session.heldIdentity()
        if (!token) throw new Error("no session is held to buy with")

        const headers = new Headers({[SESSION_HEADER]: token})
        try {
            const res = await retryingAtOnce(() => this.client.buyFlagTime(
                {requestId, period: TIME_PERIODS[period], price: BigInt(price)}, {headers}), "BuyFlagTime")
            return Number(res.balance)
        } catch (e) {
            if (e instanceof ConnectError && e.code === Code.FailedPrecondition) throw new PurchaseRefusedError(e)
            throw e
        }
    }
}

const PERIODS: Record<TimePeriod, Plan | undefined> = {
    [TimePeriod.UNSPECIFIED]: undefined,
    [TimePeriod.WEEK]: "week",
    [TimePeriod.MONTH]: "month",
    [TimePeriod.YEAR]: "year",
}

const TIME_PERIODS: Record<Plan, TimePeriod> = {
    week: TimePeriod.WEEK,
    month: TimePeriod.MONTH,
    year: TimePeriod.YEAR,
}

// A period this build does not know is dropped.
function flagTimeOfferOf(offer: FlagTimeOfferPb): FlagTimeOffer[] {
    const period = PERIODS[offer.period]
    return period ? [{period, price: Number(offer.price)}] : []
}

function offerOf(offer: OfferPb): Offer[] {
    const price = {coins: Number(offer.price)}
    switch (offer.item.case) {
        case "charges": {
            const charge = chargeKindOf(offer.item.value.kind)
            return charge ? [{item: {kind: "charges", charge, quantity: offer.item.value.quantity}, price}] : []
        }
        case "capacity": {
            const charge = chargeKindOf(offer.item.value.kind)
            if (charge !== "shields" && charge !== "spreadClicks") return []
            return [{item: {kind: "capacity", charge, level: offer.item.value.level}, price}]
        }
        case "streakFreezes":
            return [{item: {kind: "streakFreezes", quantity: offer.item.value.quantity}, price}]
        case undefined:
            return []
    }
}

function wireOffer({item, price}: Offer): OfferPb {
    switch (item.kind) {
        case "charges":
            return new OfferPb({
                item: {case: item.kind, value: {kind: bonusKindOf(item.charge), quantity: item.quantity}},
                price: BigInt(price.coins),
            })
        case "capacity":
            return new OfferPb({
                item: {case: item.kind, value: {kind: bonusKindOf(item.charge), level: item.level}},
                price: BigInt(price.coins),
            })
        case "streakFreezes":
            return new OfferPb({item: {case: "streakFreezes", value: {quantity: item.quantity}}, price: BigInt(price.coins)})
    }
}

function coinRatesOf(rates: MissionRatePb[]): CoinRates {
    return Object.fromEntries(rates.flatMap((rate) => {
        const kind = orderKindOf(rate.kind)
        return kind && rate.per > 0 ? [[kind, {coins: rate.coins, per: rate.per}]] : []
    }))
}
