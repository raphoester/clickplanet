import {absent} from "./clientTransport.ts"
import {PromiseClient} from "@connectrpc/connect"
import {PromoService} from "../gen/grpc/promo/v1/promo_connect.ts"
import {PromoBackend, TeaserCard} from "./promo.ts"
import {retrying} from "@clickplanet/net/transport.ts"

export class ConnectPromoBackend implements PromoBackend {
    constructor(private readonly client: PromiseClient<typeof PromoService>) {
    }

    public async teaser(battleId: string): Promise<TeaserCard[]> {
        try {
            const res = await retrying(() => this.client.getTeaser({battleId}), "GetTeaser")
            return res.cards.map(({backgroundUrl, headline, line}) => ({backgroundUrl, headline, line}))
        } catch (e) {
            if (absent(e)) return []
            throw e
        }
    }
}
