import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import {retrying} from "@clickplanet/net/transport.ts"
import type {CosmeticService} from "../gen/grpc/shop/v1/cosmetics_connect.ts"
import {
    CosmeticItem as ItemPb, CosmeticOffer as OfferPb, CosmeticOrder as OrderPb, CosmeticOrderState as StatePb,
    CosmeticSlot as SlotPb,
} from "../gen/grpc/shop/v1/cosmetics_pb.ts"
import {
    canonicalFrameId, collectionItems, CosmeticCollection, CosmeticItem, CosmeticOffer, CosmeticOrder, CosmeticOrderState,
    CosmeticSlot, equipSlot, outstanding, wornBySlot, WornCosmetics,
} from "../domain/cosmetics.ts"
import {CosmeticCheckout, CosmeticPurchase, CosmeticRefusal, CosmeticRefusedError, Cosmetics} from "./cosmetics.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {absent} from "./clientTransport.ts"

const SLOTS: Record<SlotPb, CosmeticSlot | undefined> = {
    [SlotPb.UNSPECIFIED]: undefined,
    [SlotPb.NAMEPLATE]: "nameplate",
    [SlotPb.FRAME]: "frame",
    [SlotPb.EMOTE_PACK]: "emotes",
    [SlotPb.BADGE]: "badge",
    [SlotPb.EFFECT]: "effect",
}

const WIRE_SLOT = {
    frame: SlotPb.FRAME,
    emotes: SlotPb.EMOTE_PACK,
    badge: SlotPb.BADGE,
    effect: SlotPb.EFFECT,
}

const STATES: Record<StatePb, CosmeticOrderState | undefined> = {
    [StatePb.UNSPECIFIED]: undefined,
    [StatePb.PENDING]: "pending",
    [StatePb.PROCESSING]: "processing",
    [StatePb.PAID]: "paid",
    [StatePb.FAILED]: "failed",
    [StatePb.EXPIRED]: "expired",
    [StatePb.REVERSED]: "reversed",
}

function itemsOf(items: readonly ItemPb[]): CosmeticItem[] {
    return items.flatMap(({itemId, slot}) => {
        const known = SLOTS[slot]
        return itemId && known ? [{itemId, slot: known}] : []
    })
}

// A future slot can be skipped in a collection, but never show a bundle with pieces missing.
function offerOf(value: OfferPb): CosmeticOffer | undefined {
    const {productId, liveMode, amount, currency, country, season, startsAt, endsAt} = value
    const items = itemsOf(value.items)
    if (!productId || !amount || !/^[a-z]{3}$/.test(currency) || !items.length || items.length !== value.items.length) return
    return {
        productId, items, liveMode, amount, currency, country: country || undefined, season: season || undefined,
        startsAt: startsAt?.toDate().getTime(), endsAt: endsAt?.toDate().getTime(),
    }
}

function orderOf(value: OrderPb): CosmeticOrder | undefined {
    const offer = value.offer && offerOf(value.offer)
    const state = STATES[value.state]
    if (value.orderId && state && offer) return {orderId: value.orderId, state, offer}
}

const REFUSALS: Partial<Record<Code, CosmeticRefusal>> = {
    [Code.PermissionDenied]: "not-yours",
    [Code.Unauthenticated]: "not-yours",
    [Code.NotFound]: "not-found",
    [Code.AlreadyExists]: "owned",
    [Code.FailedPrecondition]: "unavailable",
    [Code.InvalidArgument]: "invalid",
}

export class ConnectCosmetics implements Cosmetics {
    constructor(
        private readonly client: PromiseClient<typeof CosmeticService>,
        private readonly session: SessionProvider,
    ) {
    }

    public async listCosmetics(): Promise<CosmeticOffer[]> {
        try {
            const {offers} = await retrying(() => this.client.listCosmetics({}), "ListCosmetics")
            return offers.flatMap((offer) => offerOf(offer) ?? [])
        } catch (e) {
            if (absent(e)) return []
            throw e
        }
    }

    public async getWornCosmetics(ids: readonly string[]): Promise<ReadonlyMap<string, WornCosmetics>> {
        const accountIds = [...ids]
        const {worn} = await retrying(() => this.client.getWornCosmetics({accountIds}), "GetWornCosmetics")
        return new Map(worn.map(({accountId, items}) => [accountId, wornBySlot(itemsOf(items))]))
    }

    public getMyCosmetics(signal?: AbortSignal): Promise<CosmeticCollection> {
        return this.asBuyer(signal, async (options) => {
            const res = await retrying(() => this.client.getMyCosmetics({}, options), "GetMyCosmetics", signal)
            return {
                owned: collectionItems(itemsOf(res.owned)),
                worn: wornBySlot(itemsOf(res.worn)),
                pendingOrders: res.pendingOrders.flatMap((order) => orderOf(order) ?? []).filter(outstanding),
            }
        })
    }

    public equipCosmetic(slot: CosmeticSlot, itemId = "", signal?: AbortSignal): Promise<void> {
        return this.asBuyer(signal, async (options) => {
            await this.client.equipCosmetic({slot: WIRE_SLOT[equipSlot(slot)], itemId: canonicalFrameId(itemId)}, options)
        })
    }

    public createCosmeticCheckout(request: CosmeticPurchase & {source?: string}, signal?: AbortSignal): Promise<CosmeticCheckout> {
        return this.asBuyer(signal, async (options) => {
            const {orderId, url} = await this.client.createCosmeticCheckout(request, options)
            if (!orderId) throw new Error("no cosmetic order to check")
            return {orderId, url}
        })
    }

    // One attempt per check. The return flow owns the deadline and the interval between checks.
    public getMyCosmeticOrder(orderId: string, signal?: AbortSignal): Promise<CosmeticOrder> {
        return this.asBuyer(signal, async (options) => {
            const res = await this.client.getMyCosmeticOrder({orderId}, options)
            const order = res.order && orderOf(res.order)
            if (!order || order.orderId !== orderId) throw new Error("could not read this cosmetic order")
            return order
        })
    }

    private async asBuyer<T>(signal: AbortSignal | undefined, send: (options: {headers: Headers, signal?: AbortSignal}) => Promise<T>): Promise<T> {
        const token = await this.session.identity()
        signal?.throwIfAborted()
        if (!token) throw new CosmeticRefusedError("not-yours")
        try {
            return await send({headers: new Headers({[SESSION_HEADER]: token}), signal})
        } catch (e) {
            const refusal = e instanceof ConnectError && REFUSALS[e.code]
            if (refusal) throw new CosmeticRefusedError(refusal, {cause: e})
            throw e
        }
    }
}
