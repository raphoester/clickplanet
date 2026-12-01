import {createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {CoinService} from "../gen/grpc/coins/v1/coins_connect.ts"
import {MissionRate as MissionRatePb} from "../gen/grpc/coins/v1/coins_pb.ts"
import {CoinRates, CoinsRead, CoinsReader} from "./coins.ts"
import {orderKindOf} from "./missionKind.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {Config, retrying} from "./transport.ts"

export function newCoinServiceClient(config: Config): PromiseClient<typeof CoinService> {
    return createPromiseClient(CoinService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        useHttpGet: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

export class ConnectCoinsBackend implements CoinsReader {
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
        return {balance: Number(res.balance), missionRates: coinRatesOf(res.missionRates)}
    }
}

function coinRatesOf(rates: MissionRatePb[]): CoinRates {
    return Object.fromEntries(rates.flatMap((rate) => {
        const kind = orderKindOf(rate.kind)
        return kind && rate.per > 0 ? [[kind, {coins: rate.coins, per: rate.per}]] : []
    }))
}
