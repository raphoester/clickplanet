import {useEffect, useState} from "react"
import {outstanding, sameCosmeticOffer, sameCosmeticQuote} from "../../domain/cosmetics.ts"
import {t} from "../../i18n/page.ts"
import type {AccountStore} from "../account/accountStore.ts"
import SignInButtons from "../account/SignInButtons.tsx"
import {useAccount} from "../account/useAccount.ts"
import WornTitle from "../badges/WornTitle.tsx"
import {authorStyle} from "../chat/authorStyle.ts"
import type {CoinsBackend} from "../coins/coinsStore.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {trackShop} from "../shop/journey.ts"
import ShopPlace from "../shop/ShopPlace.tsx"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {Collection} from "./collection/index.ts"
import {type CosmeticsStore, useCosmetics} from "./cosmeticsStore.ts"
import {available, journeyProduct, offerOf, ordersOf} from "./offers.ts"
import {renderArt} from "./renderArt.tsx"

type Identity = {account: AccountStore, country: string}
type ShopProps = Identity & {backend: CoinsBackend, afterSignIn?: boolean}

function hasCollection(state: CosmeticsStore) {
    return !!(state.entry || state.orderId || state.offers.some(available)
        || state.owned.length || state.pendingOrders.length || state.checks.length)
}

// Keep the ordinary shop intact when the server offers no collection. An existing purchase or a return
// still has a door when the sale ends.
export default function CollectionShop({backend, afterSignIn, ...identity}: ShopProps) {
    const visible = useCosmetics(hasCollection)
    const visit = useCosmetics(state => state.entry)
    const accountState = useCosmetics(state => state.collection)
    const order = useCosmetics(state => state.order)
    const [signIn, setSignIn] = useState(false)
    const [back, setBack] = useState(visit?.back)
    const open = useShopPanel(state => state.shown && state.tab === "collection")

    useEffect(() => {
        if (!visit || visit !== useCosmetics.getState().entry) return
        if (accountState === "loading") return
        const guest = accountState === "guest"
        setSignIn(guest)
        setBack(visit.back)
        useShopPanel.getState().show("collection", "collection")
        useCosmetics.getState().consumeEntry()
        if (!guest && !visit.back) trackShop("auth_return", {entry: "collection", product: journeyProduct(visit.productId)})
    }, [visit, accountState])

    useEffect(() => {
        if (!back || order?.orderId !== back.orderId || back.route !== "cancelled") return
        trackShop("cancel", {product: journeyProduct(order.offer.productId), entry: "collection"})
        setBack(undefined)
    }, [order, back])

    useEffect(() => {
        if (open || !signIn) return
        setSignIn(false)
        useCosmetics.getState().forgetIntent()
    }, [open, signIn])

    return <ShopPlace backend={backend} afterSignIn={afterSignIn} collection={visible || open ? {
        label: t("collection.title"),
        content: <CollectionBody {...identity} signIn={signIn} onSignIn={setSignIn}/>,
    } : undefined}/>
}

type BodyProps = Identity & {signIn: boolean, onSignIn: (value: boolean) => void}

function CollectionBody({account, country, signIn, onSignIn}: BodyProps) {
    const state = useCosmetics()
    const {offers, collection, owned, pendingOrders, checks, order, selectedProductId, selectedItemId, refresh} = state
    const user = useAccount(account)
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const walletMode = useWallet(wallet => wallet.mode)
    const activity = useWallet(wallet => wallet.activity)
    const pendingSku = useWallet(wallet => wallet.pendingSku)
    const [action, setAction] = useState<"purchase" | "equip">()

    useEffect(() => useWallet.subscribe(({selection, dialog}, previous) => {
        if (dialog !== "spend" || previous.selection === selection) return
        const product = journeyProduct(selection?.sku)
        if (product) trackShop("intent", {product, entry})
    }), [entry])

    function cancelSignIn() {
        state.forgetIntent()
        onSignIn(false)
    }

    if (signIn && user.kind === "ready" && user.offered.length && collection === "guest") return <div className="account-panel collection-login">
        <h3>{t("collection.signInToSee")}</h3>
        <SignInButtons state={user} store={account}/>
        <button type="button" className="button button-secondary" onClick={cancelSignIn}>{t("common.back")}</button>
    </div>

    // A redirect with an unknown product must not show the first, unrelated offer while the receipt is checked.
    if (state.orderId && !order) return <div className="collection-empty">
        <p role="status">{t(state.orderError ? "news.shop.unconfirmed" : "news.shop.checking")}</p>
        {state.orderError && <button type="button" className="button button-secondary" disabled={state.checking}
                                     onClick={() => state.check(state.orderId!)}>{t("collection.checkStatus")}</button>}
        <button type="button" className="button button-secondary" onClick={state.dismissOrder}>{t("collection.browse")}</button>
    </div>

    const equipped = owned.filter(item => state.worn[item.slot] === item.itemId).map(item => item.itemId)
    const products = offers.filter(available)
    const profile = user.kind === "ready" ? user : undefined
    const buyer = profile?.me.linked.length
    const receipts = checks.flatMap(check => check.order ? [check.order] : [])
    const catalogError = state.catalog === "error" && !owned.length && !pendingOrders.length && !order && !receipts.length
    const read = catalogError || collection === "error" ? "error" : state.catalog === "loading" ? "loading" : collection

    const catalog = products.map(offerOf)
    const orders = ordersOf([...pendingOrders, ...receipts], order, products, checks.map(check => check.orderId))
    // An exact top-up can carry the item's SKU too. Only a spend reserves the item.
    const spending = activity.filter(item => item.cents === 0 && item.delta < 0
        && (item.state === "processing" || item.state === "pending" || item.state === "unknown"))
    if (walletMode === "shekels" && collection === "ready") {
        for (const offer of catalog) {
            const sku = offer.productId
            if (orders.some(o => o.offer.productId === sku) || offer.itemIds.every(id => owned.some(i => i.itemId === id))) continue
            if (state.awaitingItems.includes(sku) || activity.some(item => item.sku === sku && item.state === "delivered")) {
                orders.push({offer, state: "confirmed"})
            } else if (pendingSku === sku || spending.some(item => item.sku === sku)) {
                orders.push({offer, state: "processing"})
            }
        }
    }

    function productFor(itemId: string) {
        const matches = [...catalog, ...orders.map(o => o.offer)].filter(offer => offer.itemIds.includes(itemId))
        return (matches.find(offer => offer.productId === selectedProductId) ?? matches[0])?.productId
    }

    function retry() {
        if (catalogError) return refresh()
        if (collection === "error") return state.retryInventory()
        const id = selectedProductId ?? catalog[0]?.productId ?? orders[0]?.offer.productId
        const known = order?.offer.productId === id ? order : [...receipts, ...pendingOrders].find(o => o.offer.productId === id)
        if (known && (outstanding(known) || known.orderId !== order?.orderId)) return state.check(known.orderId)
        // A paid order must keep blocking checkout while its pieces are still on their way.
        if (known?.state === "paid") return state.retryInventory()
        if (!known && walletMode === "shekels") {
            if (orders.some(o => o.offer.productId === id && o.state === "confirmed")) return state.retryInventory()
            if (id && pendingSku === id) return useWallet.getState().retry()
            const item = spending.find(item => item.sku === id)
            if (item) return useWallet.getState().check(item)
        }
        if (known) state.dismissOrder()
        refresh()
    }

    async function equip(itemId: string, wear: boolean) {
        const item = owned.find(item => item.itemId === itemId)
        if (!item || state.busy || (!wear && state.worn[item.slot] !== itemId)) return
        const product = productFor(itemId)
        setAction("equip")
        const saved = await state.equip(item.slot, wear ? itemId : undefined)
        if (wear && saved) {
            trackShop("equip", {entry, product: journeyProduct(product)})
        }
    }

    return <>
        {state.error && <p role="alert" className="flag-status-line">
            {t(action === "equip" ? "collection.saveError" : "collection.checkoutError")}
        </p>}
        <Collection key={profile?.accountId ?? collection} state={read} player={{
            displayName: profile?.username || t("menu.you"),
            flag: <CountryFlag code={country}/>,
            earnedTitle: profile?.accountId && <WornTitle accountId={profile.accountId} size={14}/>,
            nameStyle: authorStyle({color: profile?.color, guest: !buyer}),
        }} catalog={catalog} renderArt={renderArt} signInUnavailable={!profile?.offered.length}
                    mapBackdrop={<img src="/static/home/globe-close.jpg" alt=""/>}
                    selectedProductId={selectedProductId} initialItemId={selectedItemId}
                    initialInventory={state.inventory}
                    ownedItemIds={owned.map(item => item.itemId)} equippedItemIds={equipped}
                    orders={orders}
                    busy={!!state.busy}
                    onSelect={productId => state.select(productId)}
                    onPreview={itemId => state.select(productFor(itemId), itemId)}
                    onSignIn={productId => {
                        const product = journeyProduct(productId)
                        if (product) trackShop("intent", {product, entry})
                        state.rememberForSignIn(productId)
                        trackShop("auth_required", {product, entry})
                        onSignIn(true)
                    }}
                    onIntent={id => trackShop("intent", {entry, product: journeyProduct(id)})}
                    onDelivered={id => {
                        const current = account.state()
                        if (current.kind === "ready" && current.me === profile?.me) state.walletDelivered(id)
                    }}
                    onBuy={(request, reviewOpen) => {
                        const reviewed = products.find(o => o.productId === request.productId)
                        setAction("purchase")
                        void state.purchase(request, () => {
                            const panel = useShopPanel.getState()
                            const current = useCosmetics.getState()
                            const offer = current.offers.find(o => o.productId === request.productId)
                            if (!reviewOpen() || !panel.shown || panel.tab !== "collection"
                                || current.selectedProductId !== request.productId || !offer || !available(offer)
                                || !reviewed || !sameCosmeticOffer(offer, reviewed) || !sameCosmeticQuote(offer, request)) return false
                            trackShop("checkout", {entry, product: journeyProduct(request.productId)})
                            return true
                        })
                    }}
                    onEquip={id => void equip(id, true)}
                    onUnequip={id => void equip(id, false)}
                    onRetry={retry}/>
    </>
}
