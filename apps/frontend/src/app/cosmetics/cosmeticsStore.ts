import {useEffect} from "react"
import {create} from "zustand"
import type {Me} from "../../backends/account.ts"
import {cosmeticFailure, CosmeticFailure, CosmeticPurchase, Cosmetics} from "../../backends/cosmetics.ts"
import {
    canonicalFrameId, collectionItems, CosmeticCollection, CosmeticOffer, CosmeticOrder, CosmeticSlot, currentWorn,
    equipSlot, expectedGrants, outstanding, sameCosmeticOffer, sameCosmeticQuote, wearing,
} from "../../domain/cosmetics.ts"
import type {AccountStore} from "../account/accountStore.ts"
import {visitSource} from "../flags/mailVisit.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {
    CosmeticCheck, CosmeticReturn, CosmeticVisit, forgetCosmeticReturn, hasSavedCosmeticChecks, MAX_COSMETIC_CHECKS,
    newCosmeticCheck, OrderFailure, rememberCosmeticVisit, saveCosmeticChecks, savedCosmeticChecks, visitForReturn,
    watchCosmeticOrder,
} from "./cosmeticReturn.ts"
import {available, journeyProduct} from "./offers.ts"
import {useWorn} from "./wornStore.ts"

type Account = Pick<AccountStore, "state" | "subscribe" | "load">
type Navigate = (url: string) => void
type Read = "loading" | "ready" | "error"
type ReturnVisit = CosmeticVisit & {back: CosmeticReturn}
type Check = CosmeticCheck & {order?: CosmeticOrder}

export type CosmeticsStore = CosmeticCollection & {
    offers: readonly CosmeticOffer[]
    catalog: Read
    collection: Read | "guest"
    selectedProductId?: string
    selectedItemId?: string
    inventory?: boolean
    // A one-shot request to open the collection after sign-in or a return. The UI acknowledges it with consumeEntry.
    entry?: CosmeticVisit
    orderId?: string
    order?: CosmeticOrder
    // Independent of the one order being polled. Only buyer reads populate the in-memory snapshots.
    checks: readonly Check[]
    // A verified wallet delivery may arrive before the collection read that contains its pieces.
    awaitingItems: readonly string[]
    checking: boolean
    orderError?: OrderFailure
    busy?: "purchase" | "equip"
    error?: CosmeticFailure

    select: (productId?: string, itemId?: string) => void
    rememberForSignIn: (productId?: string) => void
    forgetIntent: () => void
    consumeEntry: () => void
    retryInventory: () => void
    walletDelivered: (productId: string) => void
    refresh: () => void
    purchase: (request: CosmeticPurchase, beforeRedirect?: () => boolean) => Promise<void>
    equip: (slot: CosmeticSlot, itemId?: string) => Promise<boolean>
    check: (orderId: string) => void
    dismissOrder: () => void
    returnFromCheckout: (back: CosmeticReturn) => void
    serve: (backend: Cosmetics, account: Account, navigate: Navigate, visit?: CosmeticVisit) => () => void
}

const EMPTY = {
    owned: [], worn: {}, pendingOrders: [], orderId: undefined, order: undefined, checking: false,
    orderError: undefined, busy: undefined, error: undefined, inventory: undefined, checks: [], awaitingItems: [],
}

function selectionFor({offer}: CosmeticOrder, {productId, itemId}: CosmeticVisit) {
    const piece = itemId && canonicalFrameId(itemId)
    const matches = offer.productId === productId && expectedGrants(offer).some(item => item.itemId === piece)
    return {selectedProductId: offer.productId, selectedItemId: matches ? piece : undefined}
}

function delivered({offer}: Pick<CosmeticOrder, "offer">, owned: CosmeticCollection["owned"]) {
    return expectedGrants(offer).every(piece => owned.some(item => item.itemId === piece.itemId && item.slot === piece.slot))
}

export const useCosmetics = create<CosmeticsStore>()((set, get, api) => {
    let backend: Cosmetics
    let navigate: Navigate
    let buyer: Me | undefined
    let accountId: string | undefined
    let session: AbortController | undefined
    let intent: CosmeticVisit | undefined
    let returning: ReturnVisit | undefined
    let catalogRead = 0
    let collectionRead = 0
    let stopChecking: (() => void) | undefined
    let saleEnd: ReturnType<typeof setTimeout> | undefined
    let checkEnd: ReturnType<typeof setTimeout> | undefined
    let profileWait: ReturnType<typeof setTimeout> | undefined
    let retryProfile: (() => void) | undefined

    function keepOffers(offers: readonly CosmeticOffer[]) {
        clearTimeout(saleEnd)
        const now = Date.now()
        const current = offers.filter(({endsAt}) => endsAt === undefined || endsAt > now)
        set({offers: current, catalog: "ready"})
        const next = Math.min(...current.map(({endsAt}) => endsAt ?? Infinity))
        if (next < Infinity) saleEnd = setTimeout(() => keepOffers(current), Math.min(next - now, 2 ** 31 - 1))
    }

    async function readCatalog() {
        const read = ++catalogRead
        if (get().catalog === "error") set({catalog: "loading"})
        try {
            const offers = await backend.listCosmetics()
            if (read === catalogRead) keepOffers(offers)
        } catch {
            if (read !== catalogRead) return
            clearTimeout(saleEnd)
            set({catalog: "error", offers: []})
        }
    }

    function publish() {
        const {awaitingItems, offers, owned} = get()
        if (awaitingItems.length) {
            const waiting = awaitingItems.filter(id => {
                const offer = offers.find(value => value.productId === id)
                return !offer || !delivered({offer}, owned)
            })
            if (waiting.length !== awaitingItems.length) set({awaitingItems: waiting})
        }
        if (accountId && get().collection === "ready") useWorn.getState().learn(accountId, get().worn)
    }

    function keepChecks(all: readonly Check[], mine?: CosmeticCollection) {
        clearTimeout(checkEnd)
        const now = Date.now()
        // Never forget a verified payment still awaiting delivery in this session just because a tab hint expired.
        const checks = all.filter(check => check.until > now || check.order?.state === "paid")
            .slice(-MAX_COSMETIC_CHECKS)
        set(mine ? {...mine, checks, collection: "ready"} : {checks})
        if (accountId) saveCosmeticChecks(accountId, checks)
        const next = Math.min(...checks.map(check => check.until).filter(until => until > now))
        if (next < Infinity) checkEnd = setTimeout(() => keepChecks(get().checks), next - now)
    }

    function restoreChecks(id: string) {
        const saved = savedCosmeticChecks(id)
        const active = get().checks
        keepChecks([...saved.filter(check => !active.some(other => other.orderId === check.orderId)), ...active])
        return saved.length > 0
    }

    function protect(orderId: string, order?: CosmeticOrder) {
        const {checks} = get()
        const previous = checks.find(check => check.orderId === orderId)
        if (previous && !order) return
        keepChecks([...checks.filter(check => check !== previous), {...(previous ?? newCosmeticCheck(orderId)), order}])
    }

    // The account can become known after a buyer-only lookup has started.
    function bindReturn(visit: ReturnVisit) {
        if (visit.accountId && accountId && visit.accountId !== accountId) {
            forgetCosmeticReturn(visit.back.orderId)
            returning = undefined
            get().dismissOrder()
            finishReturn(visit.back.orderId)
            set({entry: undefined, selectedProductId: undefined, selectedItemId: undefined})
            return false
        }
        returning = {...visit, accountId: visit.accountId ?? accountId}
        rememberCosmeticVisit(returning)
        return true
    }

    function finishReturn(orderId: string) {
        const {checks} = get()
        if (checks.some(check => check.orderId === orderId)) keepChecks(checks.filter(check => check.orderId !== orderId))
        if (returning?.back.orderId !== orderId) return
        returning = undefined
        forgetCosmeticReturn(orderId)
    }

    function reconcileReturn(order: CosmeticOrder) {
        const guarded = get().checks.some(check => check.orderId === order.orderId)
        if (!delivered(order, get().owned) && (order.state === "paid" || (guarded && outstanding(order)))) {
            protect(order.orderId, order)
            return
        }
        finishReturn(order.orderId)
    }

    // An older paid return may have left the outstanding list while its inventory is still lagging.
    // Rehydrate missing receipts from the buyer RPC before exposing an unrelated catalog after a reload.
    async function readCheck(check: Check, signal: AbortSignal) {
        try {
            const order = await backend.getMyCosmeticOrder(check.orderId, signal)
            if (order.orderId !== check.orderId) throw new Error("another cosmetic order")
            return order
        } catch (error) {
            const failure = cosmeticFailure(error)
            if (failure === "not-found" || failure === "not-yours") return
            if (!check.order) throw error
            return check.order
        }
    }

    async function readMine() {
        if (!session) return
        const {signal} = session
        const read = ++collectionRead
        if (get().collection === "error") set({collection: "loading"})
        try {
            const snapshot = await backend.getMyCosmetics(signal)
            if (read !== collectionRead) return
            const mine = {...snapshot, owned: collectionItems(snapshot.owned), worn: currentWorn(snapshot.worn)}
            const {checks, orderId} = get()
            if (!checks.length) {
                set({...mine, collection: "ready"})
                publish()
                return
            }
            const receipts = new Map<Check, CosmeticOrder | undefined>()
            await Promise.all(checks.map(async check => {
                if (check.orderId === orderId) return
                if (check.order && delivered(check.order, mine.owned)) return
                const pending = mine.pendingOrders.find(order => order.orderId === check.orderId)
                receipts.set(check, pending ? check.order ?? pending : await readCheck(check, signal))
            }))
            if (read !== collectionRead) return
            // A foreground lookup may have replaced a snapshot during the read. Keep its newer result.
            const remaining = get().checks.flatMap(check => {
                const order = receipts.has(check) ? receipts.get(check) : check.order
                if (!order && !receipts.has(check)) return [check]
                if (order && (order.state === "paid" || outstanding(order)) && !delivered(order, mine.owned)) {
                    return [{...check, order}]
                }
                if (returning?.back.orderId === check.orderId) {
                    returning = undefined
                    forgetCosmeticReturn(check.orderId)
                }
                return []
            })
            keepChecks(remaining, mine)
            publish()
        } catch {
            if (read === collectionRead) set({collection: "error"})
        }
    }

    function resetBuyer() {
        clearTimeout(profileWait)
        retryProfile = undefined
        clearTimeout(checkEnd)
        session?.abort()
        session = undefined
        buyer = undefined
        accountId = undefined
        returning = undefined
        collectionRead++
        stopChecking?.()
        stopChecking = undefined
    }

    function enter(visit: CosmeticVisit) {
        const {back, productId, itemId, inventory} = visit
        if (!back) {
            set({entry: visit, selectedProductId: productId, selectedItemId: itemId, inventory, error: undefined})
            return
        }
        if (!bindReturn({...visit, back})) return
        if (back.route === "paid") protect(back.orderId)
        const previous = get().order
        const selection = previous?.orderId === back.orderId ? selectionFor(previous, visit)
            : {selectedProductId: undefined, selectedItemId: undefined}
        set({entry: {back}, ...selection, inventory: undefined, error: undefined})
        get().check(back.orderId)
    }

    // AccountStore announces a linked Me before the profile, and a failed profile read emits no event.
    // Until we can scope saved checks to this buyer, show a bounded loading state with an explicit retry.
    function awaitProfile(account: Account) {
        clearTimeout(profileWait)
        set({collection: "loading"})
        profileWait = setTimeout(() => set({collection: "error"}), 8_000)
        retryProfile = () => {
            awaitProfile(account)
            void account.load()
        }
    }

    function follow(account: Account) {
        const state = account.state()
        const next = state.kind === "ready" && state.me.linked.length ? state.me : undefined
        const id = state.kind === "ready" ? state.accountId : undefined
        if (next && buyer === next && (!accountId || id === accountId)) {
            if (id !== accountId) {
                accountId = id
                if (returning) bindReturn(returning)
                if (id && restoreChecks(id)) void readMine()
                publish()
            }
            return
        }
        if (buyer) {
            if (accountId) saveCosmeticChecks(accountId, [])
            resetBuyer()
            get().forgetIntent()
            set({...EMPTY, selectedProductId: undefined, selectedItemId: undefined, entry: undefined})
        }
        if (next && !id && (hasSavedCosmeticChecks() || intent?.back && intent.accountId)) {
            if (!retryProfile) awaitProfile(account)
            return
        }
        clearTimeout(profileWait)
        retryProfile = undefined
        if (!next) {
            set({collection: state.kind === "loading" ? "loading" : "guest"})
            return
        }
        buyer = next
        accountId = id
        session = new AbortController()
        if (id) restoreChecks(id)
        set({collection: "loading"})
        void readMine()
        if (intent) {
            const visit = intent
            intent = undefined
            if (!visit.back) rememberCosmeticVisit()
            enter(visit)
        }
    }

    return {
        ...EMPTY, offers: [], catalog: "loading", collection: "loading",
        select: (selectedProductId, itemId) => set({
            selectedProductId, selectedItemId: itemId && canonicalFrameId(itemId),
            inventory: !selectedProductId && !!itemId, error: undefined,
        }),
        rememberForSignIn: (productId) => {
            if (!intent?.back) intent = productId ? {productId, itemId: get().selectedItemId} : {inventory: true}
            rememberCosmeticVisit(intent)
            set({selectedProductId: productId, selectedItemId: intent.itemId, inventory: intent.inventory})
        },
        forgetIntent: () => {
            intent = undefined
            rememberCosmeticVisit()
        },
        consumeEntry: () => set({entry: undefined}),
        retryInventory: () => retryProfile ? retryProfile() : void readMine(),
        walletDelivered: productId => {
            if (!session) return
            const {awaitingItems, offers, owned} = get()
            const offer = offers.find(value => value.productId === productId)
            if (awaitingItems.includes(productId) || offer && delivered({offer}, owned)) return
            set({awaitingItems: [...awaitingItems, productId]})
            void readMine()
        },
        refresh: () => {
            void readCatalog()
            void readMine()
            const {orderId, checking, check} = get()
            if (orderId && !checking) check(orderId)
        },
        purchase: async (quote, beforeRedirect) => {
            if (useWallet.getState().mode !== "direct" || get().busy || retryProfile) return
            const {productId, startsNow, liveMode, amount, currency} = quote
            if (!session) {
                get().rememberForSignIn(productId)
                set({error: "not-yours"})
                return
            }
            if (!startsNow) return set({error: "invalid"})
            const {offers, collection, pendingOrders, checks, order} = get()
            if (collection !== "ready") return
            const offer = offers.find(value => value.productId === productId)
            const previous = order?.offer.productId === productId ? order : pendingOrders.find(o => o.offer.productId === productId)
            if (checks.some(check => check.order?.offer.productId === productId || check.orderId === previous?.orderId)) return
            if (!offer || !available(offer) || !sameCosmeticQuote(offer, quote)
                || previous && outstanding(previous) && !sameCosmeticOffer(offer, previous.offer)) {
                return set({error: "unavailable"})
            }
            const {signal} = session
            const itemId = get().selectedItemId
            set({busy: "purchase", error: undefined, selectedProductId: productId})
            try {
                const source = visitSource()
                const request = {productId, startsNow, liveMode, amount, currency, ...(source ? {source} : {})}
                const {orderId, url} = await backend.createCosmeticCheckout(request, signal)
                if (signal.aborted) return
                if (!url) get().check(orderId)
                else if (useWallet.getState().mode === "direct" && (!beforeRedirect || beforeRedirect())) {
                    rememberCosmeticVisit({accountId, productId, itemId}, orderId)
                    navigate(url)
                } else void readMine() // The page closed. Retain the reservation without dragging the buyer away.
            } catch (e) {
                if (signal.aborted) return
                set({error: cosmeticFailure(e)})
                // A lost response can still have reserved the items. Reconcile with reads only.
                void readMine()
                void readCatalog()
            } finally {
                if (!signal.aborted) set({busy: undefined})
            }
        },
        equip: async (slot, itemId) => {
            if (get().busy) return false
            if (!session) {
                set({error: "not-yours"})
                return false
            }
            slot = equipSlot(slot)
            if (itemId) itemId = canonicalFrameId(itemId)
            const {signal} = session
            set({busy: "equip", error: undefined})
            try {
                await backend.equipCosmetic(slot, itemId, signal)
                if (signal.aborted) return false
                collectionRead++
                set(({worn}) => ({worn: wearing(worn, slot, itemId)}))
                publish()
                return true
            } catch (e) {
                if (!signal.aborted) set({error: cosmeticFailure(e)})
                return false
            } finally {
                if (!signal.aborted) {
                    set({busy: undefined})
                    void readMine()
                }
            }
        },
        returnFromCheckout: (back) => {
            if (session) enter(visitForReturn(back))
        },
        dismissOrder: () => {
            stopChecking?.()
            stopChecking = undefined
            set({order: undefined, orderId: undefined, checking: false, orderError: undefined})
        },
        check: (orderId) => {
            if (!session || !orderId) return
            stopChecking?.()
            const previous = get().order
            set({orderId, order: previous?.orderId === orderId ? previous : undefined, checking: true, orderError: undefined})
            const selection = get().selectedProductId
            const hint = returning?.back.orderId === orderId ? returning : {productId: selection, itemId: get().selectedItemId}
            let first = true
            stopChecking = watchCosmeticOrder(backend, orderId, (order) => {
                const changed = get().order?.state !== order.state
                const select = first && previous?.orderId !== orderId && selection === get().selectedProductId
                first = false
                set({
                    order, checking: outstanding(order), orderError: undefined,
                    // This receipt can predate a repurchase. Only a fresh inventory can tell which pieces remain.
                    ...(changed && order.state === "reversed" ? {collection: "loading" as const} : {}),
                    ...(select ? selectionFor(order, hint) : {}),
                })
                reconcileReturn(order)
                if (changed) void readMine()
            }, (orderError) => {
                if (orderError !== "failed" && orderError !== "timeout") finishReturn(orderId)
                set({orderError, checking: orderError === "failed"})
            })
        },
        serve: (from, account, toCheckout, visit) => {
            backend = from
            navigate = toCheckout
            if (visit?.itemId) visit = {...visit, itemId: canonicalFrameId(visit.itemId)}
            intent = visit
            useWorn.getState().serve(from)
            void readCatalog()
            const stop = account.subscribe(() => follow(account))
            // An activity check can complete with the original dialog and its callback long gone.
            const stopWallet = useWallet.subscribe(({spend, activity}, previous) => {
                if (spend !== previous.spend && spend?.state === "delivered" && journeyProduct(spend.sku)) {
                    get().walletDelivered(spend.sku)
                }
                // A spend in another tab can be visible only in the next balance read.
                if (activity === previous.activity || get().collection !== "ready") return
                for (const item of activity) {
                    if (item.state !== "delivered" || !journeyProduct(item.sku)) continue
                    if (!previous.activity.some(old => old.id === item.id && old.state === "delivered")) {
                        get().walletDelivered(item.sku)
                    }
                }
            })
            follow(account)
            if (visit && !buyer) set({entry: visit, selectedProductId: visit.back ? undefined : visit.productId})
            return () => {
                stop()
                stopWallet()
                resetBuyer()
                intent = undefined
                catalogRead++
                clearTimeout(saleEnd)
                useWorn.getState().serve()
                set(api.getInitialState(), true)
            }
        },
    }
})

export function useCosmeticsFeed(backend: Cosmetics, account: Account, navigate: Navigate, visit?: CosmeticVisit): void {
    useEffect(() => {
        const {serve, refresh} = useCosmetics.getState()
        const stop = serve(backend, account, navigate, visit)
        const visible = () => {
            if (document.visibilityState === "visible") refresh()
        }
        document.addEventListener("visibilitychange", visible)
        return () => {
            document.removeEventListener("visibilitychange", visible)
            stop()
        }
    }, [backend, account, navigate, visit])
}
