import {sameTarget} from "../domain/shopReturn.ts"
import {samePack, shortfall, validSelection, WALLET_ID, type ShekelSale, type ShekelSaleName, type StreakRepair, type TopUp, type WalletBalance,
    type WalletCatalog, type WalletSpend} from "../domain/wallet.ts"
import type {FakePresenceBackend} from "./fakePresenceBackend.ts"
import {type BuyGood, type BuyPack, type Wallet, WalletRefused} from "./wallet.ts"

const CATALOG: WalletCatalog = {
    enabled: true, liveMode: false, topUpsPaused: false,
    referenceUnitCents: 4, smallestTopUp: 15,
    packs: [
        {quantity: 50, cents: 200, methods: ["card"]}, {quantity: 125, cents: 400, methods: ["card"]}, {quantity: 350, cents: 980, methods: ["card"]},
        {quantity: 1000, cents: 2400, methods: ["card"]}, {quantity: 3000, cents: 6000, methods: ["card"]},
    ],
    prices: {
        "nameplate.solar": 75, "nameplate.aurora": 75, "nameplate.tidal": 75, "frame.orbit": 75,
        "emotes.rivals": 50, "pack.pl": 125, "pack.pw": 125, "pack.void": 125, "flag.week": 125, "flag.month": 350, "flag.year": 3000, freeze: 5, repair: 15,
    },
}

// The server's floor under the worst case: Stripe's €0.50 minimum.
const FLOOR_CENTS = 50
const DAY_MS = 86_400_000
const AFTER_CREDIT_MS = 30 * 60_000

// The server's prices, repeated for the fake: a sale cuts each pack and rounds up once, and the smallest
// shortfall buys more Shekels until its price reaches the floor.
function catalogAt(sale: ShekelSale | undefined): WalletCatalog {
    const catalog = structuredClone(CATALOG)
    if (sale) {
        catalog.sale = {...sale}
        for (const pack of catalog.packs) {
            pack.listCents = pack.cents
            pack.cents = Math.ceil(pack.cents * (100 - sale.percentOff) / 100)
        }
    }
    let smallest = 15
    while ((shortfall({...catalog, smallestTopUp: smallest}, smallest, 0)?.cents ?? FLOOR_CENTS) < FLOOR_CENTS) smallest += 5
    catalog.smallestTopUp = smallest
    return catalog
}

type Payment = "pending" | "processing" | "failed" | "expired" | "paid"
type Delivery = "processing" | "delivered" | "refunded"
type Entry = {at: number, receipt: TopUp | WalletSpend, delivering?: boolean, creditedAt?: number}
type Ledger = {balance: number, entries: Map<string, Entry>}
type Grant = (buyer: string, spend: WalletSpend, onRejected: () => void) => boolean | Promise<boolean>

// All state lasts only for this fake game. The two next responses are independent of each other and
// of legacy checkout. A delayed grant is always resolved against the original buyer's ledger.
export class FakeWallet implements Wallet {
    private readonly books = new Map<string, Ledger>()
    private payment: Payment = "paid"
    private delivery: Delivery = "delivered"
    private sale?: ShekelSale

    constructor(
        public readonly demo: boolean,
        private readonly account: () => string | undefined,
        private readonly grant: Grant,
        private readonly changed?: () => void,
        private readonly xsollaDemo?: "de" | "tr",
        private readonly progression?: Pick<FakePresenceBackend, "lostStreak" | "repairStreak">,
    ) {}

    public respondTopUp(state: Payment) { this.payment = state }

    public startSale(minutes: number, percentOff: number, name: ShekelSaleName = "blackFriday"): string {
        if (!(percentOff > 0 && percentOff < 100) || !(minutes > 0)) return "a sale needs minutes and a percent between 1 and 99"
        this.sale = {name, percentOff, endsAt: Date.now() + minutes * 60_000}
        return `every Shekel pack is ${percentOff}% off for ${minutes} minutes`
    }

    public endSale(): string {
        this.sale = undefined
        return "the packs are back at their list price"
    }

    private currentCatalog(): WalletCatalog {
        if (this.sale && Date.now() >= this.sale.endsAt) this.sale = undefined
        return catalogAt(this.sale)
    }

    public respondSpend(state: Delivery) { this.delivery = state }

    public async catalog() {
        if (!this.demo) return
        const catalog = this.currentCatalog()
        if (!this.xsollaDemo || catalog.sale) return catalog
        // Germany: vouchers up to 1000 Shekels, phone credit up to 125. Turkey: E-PIN up to 1000.
        for (const pack of catalog.packs) {
            if (pack.quantity > 1000) continue
            if (this.xsollaDemo === "tr") pack.methods = ["card", "epin"]
            else pack.methods = pack.quantity <= 125 ? ["card", "paysafecard", "phoneCredit"] : ["card", "paysafecard"]
        }
        return catalog
    }

    private current() {
        const buyer = this.account()
        if (!buyer || !this.demo) throw new WalletRefused()
        const ledger = this.books.get(buyer) ?? {balance: 0, entries: new Map<string, Entry>()}
        this.books.set(buyer, ledger)
        return {buyer, ledger}
    }

    public async mine(): Promise<WalletBalance> {
        const {ledger} = this.current()
        const activity = [...ledger.entries.values()].reverse().map(({at, receipt}) => {
            const {id, operationId, sku, state} = receipt
            const returnedShekels = "cost" in receipt && state === "refunded" ? receipt.cost : 0
            const base = {id, operationId, sku, state, at, returnedShekels}
            if ("cost" in receipt) return {...base, cents: 0, delta: returnedShekels - receipt.cost}
            const {refundedCents = 0, revokedShekels = 0} = receipt
            const delta = state === "paid" ? receipt.quantity - revokedShekels : 0
            return {...base, cents: receipt.cents - refundedCents, delta, refundedCents, revokedShekels}
        })
        return {liveMode: false, balance: ledger.balance, activity}
    }

    public async repair(): Promise<StreakRepair | undefined> {
        const {buyer, ledger} = this.current()
        return this.repairFor(buyer, ledger)
    }

    private repairFor(buyer: string, ledger: Ledger): StreakRepair | undefined {
        const lost = this.progression?.lostStreak(buyer)
        if (!lost) return
        const start = Date.parse(lost.lostOn)
        const end = start + DAY_MS
        let expiresAt = end
        for (const {at, creditedAt, receipt} of ledger.entries.values()) {
            if ("cost" in receipt && receipt.repairDay === lost.lostOn && receipt.state !== "refunded") return
            if (at >= start && at < end && creditedAt !== undefined && receipt.state === "paid") {
                expiresAt = Math.max(expiresAt, Math.min(creditedAt + AFTER_CREDIT_MS, end + DAY_MS))
            }
        }
        const now = Date.now()
        if (now >= start && now < expiresAt) return {...lost, expiresAt}
    }

    public async create(request: BuyPack): Promise<TopUp> {
        const {operationId, quantity, cents, sku = "", startsNow, method = "card", repairDay} = request
        const {buyer, ledger} = this.current()
        if (request.liveMode !== false || !startsNow || !WALLET_ID.test(operationId)) throw new WalletRefused()
        if (method !== "card" && !(await this.catalog())?.packs.find(pack => pack.quantity === quantity)?.methods?.includes(method)
            || method !== "card" && sku) throw new WalletRefused()
        const kept = ledger.entries.get(operationId)?.receipt
        if (kept) {
            if (!("quantity" in kept) || !samePack(request, kept) || sku !== kept.sku || kept.repairDay !== repairDay ||
                (kept.method ?? "card") !== method) throw new WalletRefused()
            return {...kept, balance: ledger.balance}
        }
        if (sku === "repair") {
            const today = new Date(Date.now()).toISOString().slice(0, 10)
            if (repairDay !== today || repairDay !== this.repairFor(buyer, ledger)?.lostOn) throw new WalletRefused()
        } else if (repairDay !== undefined) throw new WalletRefused()
        const catalog = this.currentCatalog()
        const valid = sku ? samePack(request, shortfall(catalog, catalog.prices[sku], ledger.balance))
            : catalog.packs.some(pack => samePack(pack, request))
        if (!valid) throw new WalletRefused()
        const state = this.payment
        this.payment = "paid"
        if (state === "paid") ledger.balance += quantity
        const receipt = {id: crypto.randomUUID(), operationId, quantity, cents, sku, method, state, liveMode: false, balance: ledger.balance, repairDay}
        const at = Date.now()
        ledger.entries.set(operationId, {at, receipt, creditedAt: state === "paid" ? at : undefined})
        return {...receipt}
    }

    public async topUp(id: string): Promise<TopUp> {
        const {ledger} = this.current()
        const order = [...ledger.entries.values()].find(e => e.receipt.id === id)?.receipt
        if (!order || !("quantity" in order)) throw new WalletRefused("not-found")
        return {...order, balance: ledger.balance}
    }

    public settleTopUp(state: "paid" | "failed" | "expired" | "reversed", id?: string, cumulativeCents?: number): void {
        const {ledger} = this.current()
        const entry = [...ledger.entries.values()].reverse().find(e => "quantity" in e.receipt && (!id || e.receipt.id === id))
        if (!entry || !("quantity" in entry.receipt)) throw new WalletRefused("not-found")
        const order = entry.receipt
        if (state === "reversed" ? order.state !== "paid" : !["pending", "processing"].includes(order.state)) return
        if (state === "reversed") {
            const refunded = cumulativeCents ?? order.cents
            if (!Number.isSafeInteger(refunded) || refunded < 0 || refunded > order.cents) throw new WalletRefused()
            if (refunded <= (order.refundedCents ?? 0)) return
            const revoked = Math.floor(order.quantity * refunded / order.cents)
            ledger.balance -= revoked - (order.revokedShekels ?? 0)
            order.refundedCents = refunded
            order.revokedShekels = revoked
            if (refunded === order.cents) order.state = "reversed"
        } else {
            order.state = state
            if (state === "paid") {
                ledger.balance += order.quantity
                entry.creditedAt = Date.now()
            }
        }
        this.changed?.()
    }

    public async spend({sku, cost, target, startsNow, operationId, liveMode, repairDay}: BuyGood): Promise<WalletSpend> {
        const {buyer, ledger} = this.current()
        if (liveMode !== false || !startsNow || !WALLET_ID.test(operationId) || !validSelection(sku, target, repairDay)) throw new WalletRefused()
        const kept = ledger.entries.get(operationId)?.receipt
        if (kept) {
            if (!("cost" in kept) || kept.sku !== sku || kept.cost !== cost || kept.repairDay !== repairDay ||
                (target && (!kept.target || !sameTarget(target, kept.target)))) throw new WalletRefused()
            return structuredClone({...kept, balance: ledger.balance})
        }
        if (CATALOG.prices[sku] !== cost || ledger.balance < cost) throw new WalletRefused()
        if (sku === "repair" && repairDay !== this.repairFor(buyer, ledger)?.lostOn) throw new WalletRefused()
        for (const {receipt} of ledger.entries.values()) {
            if (!("cost" in receipt) || receipt.state !== "processing") continue
            if (target ? receipt.target && sameTarget(target, receipt.target) : receipt.sku === sku) throw new WalletRefused()
        }
        ledger.balance -= cost
        const receipt: WalletSpend = {
            id: crypto.randomUUID(), operationId, sku, cost, target: structuredClone(target), state: "processing", liveMode, balance: ledger.balance, repairDay,
        }
        ledger.entries.set(operationId, {at: Date.now(), receipt})
        const state = this.delivery
        this.delivery = "delivered"
        if (state !== "processing") await this.settleSpend(state, operationId)
        return structuredClone({...receipt, balance: ledger.balance})
    }

    public async settleSpend(state: "delivered" | "refunded", operationId?: string): Promise<void> {
        const {buyer, ledger} = this.current()
        const entry = operationId ? ledger.entries.get(operationId) : [...ledger.entries.values()].reverse().find(e => "cost" in e.receipt)
        if (!entry || !("cost" in entry.receipt)) throw new WalletRefused("not-found")
        const receipt = entry.receipt
        if (entry.delivering || receipt.state !== "processing") return
        entry.delivering = true
        try {
            const onRejected = () => {
                if (receipt.target?.kind !== "submission" || receipt.state !== "delivered") return
                receipt.state = "refunded"
                ledger.balance += receipt.cost
                if (buyer === this.account()) this.changed?.()
            }
            const granted = state === "delivered" && (receipt.repairDay
                ? this.progression?.repairStreak(buyer, receipt.repairDay, entry.at)
                : await this.grant(buyer, structuredClone(receipt), onRejected))
            receipt.state = granted ? "delivered" : "refunded"
            if (!granted) ledger.balance += receipt.cost
        } finally {
            entry.delivering = false
        }
    }

    public async receipt(operationId: string): Promise<WalletSpend> {
        const {ledger} = this.current()
        const spend = ledger.entries.get(operationId)?.receipt
        if (!spend || !("cost" in spend)) throw new WalletRefused("not-found")
        return structuredClone({...spend, balance: ledger.balance})
    }
}
