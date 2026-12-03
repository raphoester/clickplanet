import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {CoinService} from "../gen/grpc/coins/v1/coins_connect.ts"
import {MissionRate as MissionRatePb} from "../gen/grpc/coins/v1/coins_pb.ts"
import {BonusOffer as BonusOfferPb, FlagTimeOffer as FlagTimeOfferPb} from "../gen/grpc/coins/v1/rules_pb.ts"
import {TimePeriod} from "../gen/grpc/flags/v1/time_pb.ts"
import {Plan} from "../domain/shop.ts"
import {bonusKindOf, chargeKindOf} from "./bonusKind.ts"
import {
    BonusOffer,
    CoinRates,
    CoinsRead,
    CoinsReader,
    CoinsShop,
    FlagTimeOffer,
    FlagTimePurchase,
    FlagTimeSale,
    Purchase,
    PurchaseRefusedError,
} from "./coins.ts"
import {orderKindOf} from "./missionKind.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {Config, retrying, retryingAtOnce} from "./transport.ts"

export function newCoinServiceClient(config: Config): PromiseClient<typeof CoinService> {
    return createPromiseClient(CoinService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        useHttpGet: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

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

    public async readOffers(): Promise<BonusOffer[]> {
        const res = await retrying(() => this.client.getOffers({}), "GetOffers")
        return res.offers.flatMap(offerOf)
    }

    public async buy({requestId, kind, quantity, price}: Purchase): Promise<number> {
        const token = this.session.heldIdentity()
        if (!token) throw new Error("no session is held to buy with")

        const headers = new Headers({[SESSION_HEADER]: token})
        try {
            const res = await retryingAtOnce(() => this.client.buyBonus(
                {requestId, kind: bonusKindOf(kind), quantity, price: BigInt(price)}, {headers}), "BuyBonus")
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

function offerOf(offer: BonusOfferPb): BonusOffer[] {
    const kind = chargeKindOf(offer.kind)
    return kind ? [{kind, quantity: offer.quantity, price: Number(offer.price)}] : []
}

function coinRatesOf(rates: MissionRatePb[]): CoinRates {
    return Object.fromEntries(rates.flatMap((rate) => {
        const kind = orderKindOf(rate.kind)
        return kind && rate.per > 0 ? [[kind, {coins: rate.coins, per: rate.per}]] : []
    }))
}
