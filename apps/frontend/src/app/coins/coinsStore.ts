import {useEffect, useState} from "react"
import {v4 as UUIDv4} from "uuid"
import {create} from "zustand"
import type {ChargesRefresher} from "../../backends/backend.ts"
import {CoinRates, CoinsRead, CoinsReader, CoinsShop, FlagTimePurchase, Offer, PurchaseRefusedError, sameItem} from "../../backends/coins.ts"
import {canUpgradeStorage, storageLevel} from "../../domain/bonus.ts"
import {coinsPaid} from "../../domain/coins.ts"
import {newlyPaid} from "../../domain/missions.ts"
import {useBonus} from "../bonus/bonusStore.ts"
import {useMissions} from "../missions/missionsStore.ts"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"

// Why the shop did not sell an offer: the server says only that it refused, the reads after it say why.
export type Refusal = "tooFew" | "locked" | "priceChanged" | "failed"

// What GetBalance answered a signed-in player, for the dock's chip and each mission's coins. None for a guest.
// The shop's offers, the one being bought, and the last one refused.
type CoinsStore = {
    balance?: number
    daysPlayed?: number
    rates: CoinRates
    offers?: readonly Offer[]
    // One spend across both shelves, even if the shop closes or switches tabs before its answer.
    buying?: Offer | FlagTimePurchase
    // The debit comes before the inventory update. Keep each level pending through reconciliation.
    pendingCapacity: readonly Offer[]
    inventory?: ChargesRefresher
    refused?: {offer: Offer, why: Refusal}
    // `since` is the count of changes when the read was sent.
    read: (read: CoinsRead, since: number) => void
    earn: (coins: number) => void
    spend: (offer: Offer) => void
    settle: (balance: number) => void
    putBack: (offer: Offer) => void
    refuse: (offer: Offer, why: Refusal) => void
    forget: () => void
}

const NO_RATES: CoinRates = {}

// How long a row says "Bought!".
export const BOUGHT_MS = 2_000

// Missions paid on the page before the server credits them: the read is put off this long after the last.
export const COINS_READ_AGAIN_MS = 3_000

// Bookkeeping, not state: a read sent before coins were earned or spent on the page would undo them.
let changes = 0

export function changesSoFar(): number {
    return changes
}

export const useCoins = create<CoinsStore>()((set) => ({
    rates: NO_RATES,
    pendingCapacity: [],
    read: (read, since) => set(since === changes
        ? {balance: read.balance, rates: read.missionRates, daysPlayed: read.daysPlayed}
        : {rates: read.missionRates, daysPlayed: read.daysPlayed}),
    earn: (coins) => {
        if (coins <= 0) return
        changes++
        set((state) => state.balance === undefined ? state : {balance: state.balance + coins})
    },
    spend: (offer) => {
        changes++
        set((state) => ({
            buying: offer,
            pendingCapacity: offer.item.kind === "capacity" ? [...state.pendingCapacity, offer] : state.pendingCapacity,
            refused: undefined,
            balance: state.balance === undefined ? undefined : state.balance - offer.price.coins,
        }))
    },
    settle: (balance) => {
        changes++
        set({buying: undefined, balance})
    },
    putBack: (offer) => {
        changes++
        set((state) => ({balance: state.balance === undefined ? undefined : state.balance + offer.price.coins}))
    },
    refuse: (offer, why) => set(state => ({
        buying: undefined, refused: {offer, why}, pendingCapacity: state.pendingCapacity.filter(other => other !== offer),
    })),
    forget: () => {
        changes++
        set({
            balance: undefined, daysPlayed: undefined, rates: NO_RATES, buying: undefined, refused: undefined,
            pendingCapacity: [], inventory: undefined,
        })
    },
}))

export type CoinsBackend = CoinsReader & CoinsShop

// The offers are the same for everyone: read once, when the shop first opens.
export async function readOffers(shop: CoinsShop): Promise<void> {
    if (useCoins.getState().offers) return
    try {
        const offers = await shop.readOffers()
        useCoins.setState({offers})
    } catch (e) {
        console.error("Could not read the coins' offers", e)
    }
}

// The price comes off at once and the server's balance replaces it. Refused, it goes back, and the reads after say
// why. The balance is read again a moment later: what the item's keeper did not keep is paid back then.
export async function buy(backend: CoinsBackend, offer: Offer): Promise<boolean> {
    const store = useCoins.getState()
    if (store.buying || store.pendingCapacity.some(other => sameItem(other.item, offer.item))) return false
    if (offer.item.kind === "capacity") {
        const {charges, rules} = useBonus.getState()
        if (!canUpgradeStorage(charges, rules, offer.item.charge, offer.item.level)) return false
    }
    // The same listing can be used again by a different account while this request is in flight.
    const attempt = {...offer}
    store.spend(attempt)
    try {
        const balance = await backend.buy({offer, requestId: UUIDv4()})
        if (useCoins.getState().buying !== attempt) return false
        useCoins.getState().settle(balance)
        setTimeout(() => void reconcile(backend, attempt), COINS_READ_AGAIN_MS)
        return true
    } catch (e) {
        if (useCoins.getState().buying !== attempt) return false
        useCoins.getState().putBack(offer)
        if (!(e instanceof PurchaseRefusedError)) console.error("Could not buy", e)
        const why = e instanceof PurchaseRefusedError ? await whyRefused(backend, offer) : "failed"
        if (useCoins.getState().buying === attempt) useCoins.getState().refuse(attempt, why)
        return false
    }
}

// A stream gap can hide the grant, and another tab may already have bought the upgrade.
async function checkCapacity({item}: Offer) {
    if (item.kind !== "capacity" || storageLevel(useBonus.getState().charges, item.charge) >= item.level) return
    await useCoins.getState().inventory?.refreshCharges().catch(e => console.error("Could not read the inventory", e))
}

async function reconcile(reader: CoinsReader, attempt: Offer) {
    if (attempt.item.kind !== "capacity") return readBalance(reader)
    if (!useCoins.getState().pendingCapacity.includes(attempt)) return
    await Promise.all([readBalance(reader), checkCapacity(attempt)])
    useCoins.setState(state => ({pendingCapacity: state.pendingCapacity.filter(other => other !== attempt)}))
}

async function readBalance(reader: CoinsReader): Promise<number | undefined> {
    const since = changesSoFar()
    try {
        const read = await reader.readBalance()
        if (read) useCoins.getState().read(read, since)
        return read?.balance
    } catch (e) {
        console.error("Could not read the coins", e)
        return undefined
    }
}

async function whyRefused(backend: CoinsBackend, offer: Offer): Promise<Refusal> {
    const [offers, balance] = await Promise.all([backend.readOffers().catch(() => undefined), readBalance(backend), checkCapacity(offer)])
    if (offers) useCoins.setState({offers})
    if (offers && !offers.some((other) => sameItem(other.item, offer.item) && other.price.coins === offer.price.coins)) {
        return "priceChanged"
    }
    if (balance !== undefined && balance < offer.price.coins) return "tooFew"
    return "locked"
}

export type CoinsCaller = {
    accountId: string | undefined
    linked: boolean
}

// Signed in alone: a GetBalance read at load, on a change of account and when the page comes back. The missions paid
// add their coins at once, and the balance is read again a moment later, for the server's number.
export function useCoinsFeed(reader: CoinsReader, {accountId, linked}: CoinsCaller, inventory?: ChargesRefresher): void {
    const [again, setAgain] = useState(0)
    const visible = usePageVisible()

    useEffect(() => {
        if (!linked || !visible) return
        let stale = false
        const since = changesSoFar()
        reader.readBalance().then(
            (read) => {
                if (!stale && read) useCoins.getState().read(read, since)
            },
            (e) => console.error("Could not read the coins", e),
        )
        return () => {
            stale = true
        }
    }, [reader, accountId, linked, visible, again])

    useEffect(() => {
        if (!linked) return
        let later: ReturnType<typeof setTimeout> | undefined
        const stop = useMissions.subscribe(({state}, before) => {
            if (state.kind !== "ready" || before.state.kind !== "ready") return
            const paid = newlyPaid(before.state.day.missions, state.day.missions)
            if (paid.length === 0) return

            useCoins.getState().earn(coinsPaid(paid, useCoins.getState().rates))
            clearTimeout(later)
            later = setTimeout(() => setAgain((n) => n + 1), COINS_READ_AGAIN_MS)
        })
        return () => {
            stop()
            clearTimeout(later)
        }
    }, [accountId, linked])

    useEffect(() => {
        if (linked) useCoins.setState({inventory})
    }, [accountId, linked, inventory])
    useEffect(() => () => useCoins.getState().forget(), [accountId, linked])
}
