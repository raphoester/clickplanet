import {
    canonicalFrameId, CosmeticCollection, CosmeticItem, CosmeticOffer, CosmeticOrder, CosmeticOrderState,
    CosmeticSlot, equipSlot, expectedGrants, outstanding, sameCosmeticOffer, wearing, WornCosmetics,
} from "../domain/cosmetics.ts"
import {CosmeticCheckout, CosmeticPurchase, CosmeticRefusedError, Cosmetics, MAX_WORN_ASKED} from "./cosmetics.ts"
import type {Season} from "./season.ts"
import {WALLET_GOODS} from "../domain/wallet.ts"

function samples({number, startsAt, endsAt}: Season): CosmeticOffer[] {
    const season = String(number)
    const single = (productId: string, slot: CosmeticSlot, amount: number): CosmeticOffer => ({
        productId, items: [{itemId: productId, slot}], liveMode: false, amount, currency: "eur",
    })
    const pack = (theme: string, country?: string): CosmeticOffer => ({
        productId: `pack.${theme}`, country, liveMode: false, amount: 500, currency: "eur",
        items: [
            {itemId: `frame.${theme}`, slot: "frame"},
            {itemId: `emotes.${theme}`, slot: "emotes"},
            {itemId: `effect.${theme}`, slot: "effect"},
        ],
    })
    return [
        single("nameplate.solar", "frame", 299),
        single("nameplate.aurora", "frame", 299),
        single("nameplate.tidal", "frame", 299),
        pack("pl", "pl"),
        single("frame.orbit", "frame", 299),
        single("emotes.rivals", "emotes", 199),
        {
            productId: `supporter.${season}`, season, startsAt, endsAt, liveMode: false, amount: 599, currency: "eur",
            items: [{itemId: `badge.${season}`, slot: "badge"}, {itemId: `frame.${season}`, slot: "frame"}],
        },
        pack("pw", "pw"),
        pack("void"),
    ]
}

type Outcome = Exclude<CosmeticOrderState, "reversed"> | "cancelled"
type Purchase = {accountId: string, order: CosmeticOrder, timer?: ReturnType<typeof setTimeout>}

// In memory for the life of the fake game. The return URL and the later "webhook" are independent.
export class FakeCosmetics implements Cosmetics {
    public offers: CosmeticOffer[]
    public on = true
    public directCheckout = true
    public readonly sources: (string | undefined)[] = []
    private readonly purchases = new Map<string, Purchase>()
    private readonly grants = new Map<string, CosmeticItem[]>()
    private readonly worn = new Map<string, WornCosmetics>()
    private next?: {outcome: Outcome, delay: number}

    constructor(
        private readonly account: () => string | undefined,
        private readonly origin: string,
        season: Season,
    ) {
        this.offers = samples(season)
    }

    // One checkout only. Leave pending/processing until settle() for a long delay or a missed webhook.
    public respond(outcome: Outcome, delay = 2_000): void {
        this.next = {outcome, delay}
    }

    public settle(state: Exclude<CosmeticOrderState, "pending">, orderId?: string): void {
        const purchase = orderId ? this.purchases.get(orderId) : [...this.purchases.values()].pop()
        if (!purchase) throw new CosmeticRefusedError("not-found")
        const {accountId, order} = purchase
        if (state === "reversed" ? order.state !== "paid" : !outstanding(order)) return
        clearTimeout(purchase.timer)
        purchase.order = {...order, state}
        if (state !== "reversed") return
        let worn = this.worn.get(accountId) ?? {}
        for (const {slot, itemId} of expectedGrants(order.offer)) {
            if (worn[slot] === itemId) worn = wearing(worn, slot)
        }
        this.worn.set(accountId, worn)
    }

    // A wallet grant adds pieces directly to inventory, with no euro checkout or payment record.
    public grant(buyer: string, productId: string): boolean {
        if (buyer !== this.account() || !this.on) return false
        const offer = this.offers.find(item => item.productId === productId)
        if (!offer || offer.liveMode) return false
        const items = expectedGrants(offer)
        const reserved = this.ordersOf(buyer).filter(outstanding).flatMap(order => expectedGrants(order.offer))
        const held = [...this.owned(buyer), ...reserved]
        if (items.some(item => held.some(piece => piece.itemId === item.itemId))) return false
        this.grants.set(buyer, [...this.grants.get(buyer) ?? [], ...items])
        return true
    }

    private owned(buyer: string) {
        return [...owned(this.ordersOf(buyer)), ...this.grants.get(buyer) ?? []]
    }

    public async listCosmetics(): Promise<CosmeticOffer[]> {
        const now = Date.now()
        return this.on ? this.offers.filter(({productId, startsAt, endsAt}) =>
            (this.directCheckout || WALLET_GOODS.some(sku => sku === productId)) &&
            (startsAt === undefined || startsAt <= now) && (endsAt === undefined || now < endsAt)) : []
    }

    public async getMyCosmetics(): Promise<CosmeticCollection> {
        const accountId = this.buyer()
        const orders = this.ordersOf(accountId)
        return {
            owned: this.owned(accountId),
            worn: this.worn.get(accountId) ?? {},
            pendingOrders: orders.filter(outstanding),
        }
    }

    public async getWornCosmetics(ids: readonly string[]): Promise<ReadonlyMap<string, WornCosmetics>> {
        if (ids.length > MAX_WORN_ASKED) throw new CosmeticRefusedError("invalid")
        const found = new Map<string, WornCosmetics>()
        for (const id of ids) {
            const worn = this.worn.get(id)
            if (worn && Object.keys(worn).length) found.set(id, worn)
        }
        return found
    }

    public async equipCosmetic(slot: CosmeticSlot, itemId?: string): Promise<void> {
        const buyer = this.buyer()
        slot = equipSlot(slot)
        if (itemId) itemId = canonicalFrameId(itemId)
        if (itemId && !this.owned(buyer).some((item) => item.slot === slot && item.itemId === itemId)) {
            throw new CosmeticRefusedError("unavailable")
        }
        this.worn.set(buyer, wearing(this.worn.get(buyer) ?? {}, slot, itemId))
    }

    public async createCosmeticCheckout(
        {productId, startsNow, liveMode, amount, currency, source}: CosmeticPurchase & {source?: string}, signal?: AbortSignal,
    ): Promise<CosmeticCheckout> {
        const accountId = this.buyer()
        if (!this.directCheckout) throw new CosmeticRefusedError("unavailable")
        if (!startsNow || (source && !/^[A-Za-z0-9:-]{1,64}$/.test(source))) throw new CosmeticRefusedError("invalid")
        const offer = (await this.listCosmetics()).find((o) => o.productId === productId)
        signal?.throwIfAborted()
        if (!offer || liveMode || offer.liveMode || amount !== offer.amount || currency !== offer.currency) {
            throw new CosmeticRefusedError("unavailable")
        }

        // No await between looking at reservations and keeping this one, even for simultaneous attempts.
        const orders = this.ordersOf(accountId)
        const pending = orders.filter(outstanding)
        const reserved = pending.find((o) => o.offer.productId === productId)
        const orderId = reserved?.orderId ?? crypto.randomUUID()
        if (reserved && !sameCosmeticOffer(offer, reserved.offer)) throw new CosmeticRefusedError("unavailable")
        if (reserved?.state === "processing") return {orderId, url: ""}
        if (!reserved) {
            const ids = new Set(expectedGrants(offer).map(item => item.itemId))
            const overlaps = ({itemId}: CosmeticItem) => ids.has(itemId)
            if (this.owned(accountId).some(overlaps)) throw new CosmeticRefusedError("owned")
            if (pending.some(o => expectedGrants(o.offer).some(overlaps))) throw new CosmeticRefusedError("unavailable")
            const order: CosmeticOrder = {orderId, state: "pending", offer: structuredClone(offer)}
            this.purchases.set(orderId, {accountId, order})
            this.sources.push(source)
        }
        const purchase = this.purchases.get(orderId)!
        const {outcome, delay} = this.next ?? {outcome: "paid", delay: 2_000}
        this.next = undefined
        if (outcome !== "cancelled" && outcome !== "pending" && !purchase.timer) {
            purchase.timer = setTimeout(() => this.settle(outcome, orderId), delay)
        }
        const route = outcome === "cancelled" ? "cancelled" : "paid"
        return {orderId, url: `${this.origin}/play?shop=${route}&cosmeticOrder=${orderId}`}
    }

    public async getMyCosmeticOrder(orderId: string): Promise<CosmeticOrder> {
        const purchase = this.purchases.get(orderId)
        if (this.buyer() !== purchase?.accountId) throw new CosmeticRefusedError("not-found")
        return purchase.order
    }

    private buyer(): string {
        const id = this.account()
        if (!id) throw new CosmeticRefusedError("not-yours")
        return id
    }

    private ordersOf(buyer: string): CosmeticOrder[] {
        return [...this.purchases.values()].filter(({accountId}) => accountId === buyer).map(({order}) => order)
    }
}

function owned(orders: readonly CosmeticOrder[]): readonly CosmeticItem[] {
    return orders.filter(({state}) => state === "paid").flatMap(({offer}) => expectedGrants(offer))
}
