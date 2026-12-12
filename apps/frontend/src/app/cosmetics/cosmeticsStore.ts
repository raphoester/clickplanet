import {useEffect} from "react"
import {create} from "zustand"
import type {Me} from "../../backends/account.ts"
import {cosmeticFailure, CosmeticFailure, CosmeticPurchase, Cosmetics} from "../../backends/cosmetics.ts"
import {CosmeticCollection, CosmeticOffer, CosmeticOrder, CosmeticSlot, outstanding, wearing} from "../../domain/cosmetics.ts"
import type {AccountStore} from "../account/accountStore.ts"
import {visitSource} from "../flags/mailVisit.ts"
import {CosmeticReturn, CosmeticVisit, OrderFailure, rememberCosmeticVisit, watchCosmeticOrder} from "./cosmeticReturn.ts"
import {useWorn} from "./wornStore.ts"

type Account = Pick<AccountStore, "state" | "subscribe">
type Navigate = (url: string) => void
type Read = "loading" | "ready" | "error"

export type CosmeticsStore = CosmeticCollection & {
    offers: readonly CosmeticOffer[]
    catalog: Read
    collection: Read | "guest"
    selectedProductId?: string
    selectedItemId?: string
    // A one-shot request to open the collection after sign-in or a return. The UI acknowledges it with consumeEntry.
    entry?: CosmeticVisit
    orderId?: string
    order?: CosmeticOrder
    checking: boolean
    orderError?: OrderFailure
    busy?: "purchase" | "equip"
    error?: CosmeticFailure

    select: (productId?: string, itemId?: string) => void
    rememberForSignIn: (productId?: string) => void
    forgetIntent: () => void
    consumeEntry: () => void
    refresh: () => void
    purchase: (request: CosmeticPurchase, beforeRedirect?: () => boolean) => Promise<void>
    equip: (slot: CosmeticSlot, itemId?: string) => Promise<void>
    check: (orderId: string) => void
    dismissOrder: () => void
    returnFromCheckout: (back: CosmeticReturn) => void
    serve: (backend: Cosmetics, account: Account, navigate: Navigate, visit?: CosmeticVisit) => () => void
}

const EMPTY = {
    owned: [], worn: {}, pendingOrders: [], orderId: undefined, order: undefined, checking: false,
    orderError: undefined, busy: undefined, error: undefined,
}

export const useCosmetics = create<CosmeticsStore>()((set, get, api) => {
    let backend: Cosmetics
    let navigate: Navigate
    let buyer: Me | undefined
    let accountId: string | undefined
    let session: AbortController | undefined
    let intent: CosmeticVisit | undefined
    let catalogRead = 0
    let collectionRead = 0
    let stopChecking: (() => void) | undefined
    let saleEnd: ReturnType<typeof setTimeout> | undefined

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
        if (accountId && get().collection === "ready") useWorn.getState().learn(accountId, get().worn)
    }

    async function readMine() {
        if (!session) return
        const read = ++collectionRead
        if (get().collection === "error") set({collection: "loading"})
        try {
            const mine = await backend.getMyCosmetics(session.signal)
            if (read !== collectionRead) return
            set({...mine, collection: "ready"})
            publish()
        } catch {
            if (read === collectionRead) set({collection: "error"})
        }
    }

    function resetBuyer() {
        session?.abort()
        session = undefined
        buyer = undefined
        accountId = undefined
        collectionRead++
        stopChecking?.()
        stopChecking = undefined
    }

    function enter(visit: CosmeticVisit) {
        const order = get().order
        const selectedProductId = order && visit.back?.orderId === order.orderId ? order.offer.productId : visit.productId
        set({entry: visit, selectedProductId, selectedItemId: visit.itemId, error: undefined})
        if (visit.back) get().check(visit.back.orderId)
    }

    // Follow the same Me object as the account store. The profile's id can arrive later or fail to load.
    function follow(account: Account) {
        const state = account.state()
        const next = state.kind === "ready" && state.me.linked.length ? state.me : undefined
        const id = state.kind === "ready" ? state.accountId : undefined
        if (next && buyer === next && (!accountId || id === accountId)) {
            if (id !== accountId) {
                accountId = id
                publish()
            }
            return
        }
        if (buyer) {
            resetBuyer()
            get().forgetIntent()
            set({...EMPTY, selectedProductId: undefined, selectedItemId: undefined, entry: undefined})
        }
        if (!next) {
            set({collection: state.kind === "loading" ? "loading" : "guest"})
            return
        }
        buyer = next
        accountId = id
        session = new AbortController()
        set({collection: "loading"})
        void readMine()
        if (intent) {
            const visit = intent
            get().forgetIntent()
            enter(visit)
        }
    }

    return {
        ...EMPTY, offers: [], catalog: "loading", collection: "loading",
        select: (selectedProductId, selectedItemId) => set({selectedProductId, selectedItemId, error: undefined}),
        rememberForSignIn: (productId) => {
            intent = intent?.back ? intent : {productId, itemId: get().selectedItemId}
            rememberCosmeticVisit(intent)
            set({selectedProductId: productId})
        },
        forgetIntent: () => {
            intent = undefined
            rememberCosmeticVisit()
        },
        consumeEntry: () => set({entry: undefined}),
        refresh: () => {
            void readCatalog()
            void readMine()
            const {orderId, checking, check} = get()
            if (orderId && !checking) check(orderId)
        },
        purchase: async ({productId, startsNow}, beforeRedirect) => {
            if (get().busy) return
            if (!session) {
                get().rememberForSignIn(productId)
                set({error: "not-yours"})
                return
            }
            if (!startsNow) return set({error: "invalid"})
            const {signal} = session
            set({busy: "purchase", error: undefined, selectedProductId: productId})
            try {
                const source = visitSource()
                const request = {productId, startsNow, ...(source ? {source} : {})}
                const {orderId, url} = await backend.createCosmeticCheckout(request, signal)
                if (signal.aborted) return
                if (!url) get().check(orderId)
                else if (!beforeRedirect || beforeRedirect()) navigate(url)
                else void readMine() // The page closed. Retain the reservation without dragging the buyer away.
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
            if (get().busy) return
            if (!session) return set({error: "not-yours"})
            const {signal} = session
            set({busy: "equip", error: undefined})
            try {
                await backend.equipCosmetic(slot, itemId, signal)
                if (signal.aborted) return
                collectionRead++
                set(({worn}) => ({worn: wearing(worn, slot, itemId)}))
                publish()
            } catch (e) {
                if (signal.aborted) return
                set({error: cosmeticFailure(e)})
            } finally {
                if (!signal.aborted) {
                    set({busy: undefined})
                    void readMine()
                }
            }
        },
        returnFromCheckout: (back) => {
            if (session) enter({back})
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
            let first = true
            stopChecking = watchCosmeticOrder(backend, orderId, (order) => {
                const changed = get().order?.state !== order.state
                const select = first && previous?.orderId !== orderId && selection === get().selectedProductId
                first = false
                set({
                    order, checking: outstanding(order), orderError: undefined,
                    ...(select ? {selectedProductId: order.offer.productId, selectedItemId: undefined} : {}),
                })
                if (changed) void readMine()
            }, (orderError) => set({orderError, checking: orderError === "failed"}))
        },
        serve: (from, account, toCheckout, visit) => {
            backend = from
            navigate = toCheckout
            intent = visit
            useWorn.getState().serve(from)
            void readCatalog()
            const stop = account.subscribe(() => follow(account))
            follow(account)
            if (visit && !buyer) set({entry: visit, selectedProductId: visit.productId})
            return () => {
                stop()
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
