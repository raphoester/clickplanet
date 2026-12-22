import {PromiseClient} from "@connectrpc/connect"
import {ClickService} from "../gen/grpc/planet/v1/planet_connect.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

export type LossTaker = {flag: string, tiles: number, tile: number}

export type LossRecap = {tiles: number, takers: LossTaker[], board: string}

export interface LossRecaps {
    recap(since: number, flag: string): Promise<LossRecap | undefined>
}

export class ConnectLossRecaps implements LossRecaps {
    constructor(
        private readonly client: Pick<PromiseClient<typeof ClickService>, "getLossRecap">,
        private readonly session: Pick<SessionProvider, "identity">,
    ) {
    }

    public async recap(since: number, flag: string): Promise<LossRecap | undefined> {
        const token = await this.session.identity()
        if (!token) return undefined

        const headers = new Headers({[SESSION_HEADER]: token})
        // A retry can repeat up to three days of ledger work for an optional news item.
        const res = await this.client.getLossRecap({sinceUnixMs: BigInt(since), countryId: flag}, {headers})
        if (!res.recap) return undefined
        return {
            tiles: res.recap.tiles,
            takers: res.recap.takers.map((taker) => ({flag: taker.countryId, tiles: taker.tiles, tile: taker.tileId})),
            board: res.recap.board,
        }
    }
}
