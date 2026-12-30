import {useEffect, useRef, useState} from "react"
import EuroPrice from "../../components/EuroPrice.tsx"
import Art from "../../art/Art.tsx"
import {t} from "../../../i18n/page.ts"
import {ShekelAmount} from "../../wallet/ShekelAmount.tsx"
import {useWallet} from "../../wallet/walletStore.ts"
import {journeyProduct} from "../offers.ts"
import {categories, categoryOf, kindKey, kindOf, knownItem, nameOf, type Product, productsOf} from "./catalog.ts"
import type {CollectionProps} from "./collectionTypes.ts"
import {DisplayCase, Tray} from "./DisplayCase.tsx"
import {Details, Retry} from "./Details.tsx"
import {SetPicker} from "./SetPicker.tsx"
import {useRowFit} from "./rowFit.ts"
import "./Collection.css"

export function Collection(props: CollectionProps) {
    const mode = useWallet(state => state.mode)
    const prices = useWallet(state => state.catalog?.prices)
    if (props.state === "loading") return <p role="status">{t("common.loading")}</p>
    if (props.state === "error") return <div className="collection-empty">
        <p role="alert">{t("collection.readError")}</p>
        <Retry onRetry={props.onRetry} busy={props.busy}/>
    </div>

    // A guest can try on everything, even while the parent is dropping a previous player's inventory.
    const guest = props.state === "guest"
    const orders = guest ? [] : props.orders ?? []
    const products = productsOf(props.catalog, orders, mode, prices)
    const owned = guest ? [] : props.ownedItemIds.filter(knownItem)
    return <Gallery key={props.state} {...props} products={products} ownedItemIds={owned}/>
}

type GalleryProps = CollectionProps & {products: readonly Product[]}

function Gallery(props: GalleryProps) {
    const {products, selectedProductId, onSelect, player, renderArt, ownedItemIds} = props
    const equippedItemIds = props.equippedItemIds.filter(id => kindKey(id) !== "collection.emotePack")
    const [inventory, setInventory] = useState(props.initialInventory ? {from: selectedProductId} : undefined)
    const [piece, setPiece] = useState(props.initialItemId)
    const product = selectedProductId ? products.find(p => p.offer.productId === selectedProductId) : products[0]
    const mine = (inventory && inventory.from === selectedProductId) || (!products.length && !!ownedItemIds.length)
    const selected = mine ? undefined : product
    const offer = selected?.offer
    const category = offer && categoryOf(offer.productId)
    const shelf = products.filter(p => categoryOf(p.offer.productId) === category)
    const pieces = mine ? ownedItemIds : offer?.itemIds ?? []
    const itemId = piece && pieces.includes(piece) ? piece : pieces[0]
    const owned = ownedItemIds.includes(itemId)
    const equipped = owned && equippedItemIds.includes(itemId)
    const collected = selected?.order === "confirmed" && pieces.every(id => ownedItemIds.includes(id))
    const art = {player, renderArt}
    const row = useRef<HTMLDivElement>(null)
    useRowFit(row)

    // The wallet refreshes its ledger when opening a review. Another tab may already have bought
    // this item. Leave explicit retries of the original operation to the wallet.
    const reviewing = useWallet(wallet => wallet.dialog === "spend" && !wallet.pendingSku
        ? journeyProduct(wallet.selection?.sku) : undefined)
    useEffect(() => {
        if (!reviewing) return
        const current = products.find(p => p.offer.productId === reviewing)
        if (!current?.price || current.order || current.reserved || current.offer.itemIds.some(id => ownedItemIds.includes(id))) {
            useWallet.getState().close()
        }
    }, [reviewing, products, ownedItemIds])

    function select(id: string) {
        setInventory(undefined)
        setPiece(undefined)
        onSelect(id)
    }

    function selectSet(id: string) {
        if (id === offer?.productId) return
        // Compare like pieces, but an older order may have fewer pieces than today's set.
        const next = shelf.find(p => p.offer.productId === id)?.offer
        const match = next?.itemIds.find(piece => kindKey(piece) === kindKey(itemId))
        setPiece(match)
        onSelect(id)
        if (match) props.onPreview?.(match)
    }

    return <div className="collection">
        <div className="collection-categories segments segments-quiet" role="group" aria-label={t("collection.categories")}
             ref={row}>
            {Object.entries(categories).map(([key, label]) => {
                const first = products.find(p => categoryOf(p.offer.productId) === key)
                if (!first) return null
                return <button key={key} type="button" className="segment" aria-pressed={category === key}
                               onClick={() => select(product && categoryOf(product.offer.productId) === key
                                   ? product.offer.productId : first.offer.productId)}>
                    {t(label)}
                </button>
            })}
            <button type="button" className="segment" aria-pressed={mine} onClick={() => {
                setPiece(owned ? itemId : ownedItemIds.find(id => equippedItemIds.includes(id)))
                setInventory({from: selectedProductId})
            }}>
                <Art name="person" size={20}/>{t("collection.mine")}
            </button>
        </div>

        {itemId ? <>
            {offer && category === "pack" && <SetPicker products={shelf.map(p => p.offer.productId)}
                                                       selected={offer.productId} onChoose={selectSet}/>}
            <DisplayCase {...art} mapBackdrop={props.mapBackdrop} productId={offer?.productId}
                         itemId={itemId} label={nameOf(itemId, offer?.season)} celebrate={collected || equipped}>
                {offer && category && category !== "pack" && <Tray {...art} label={t(categories[category])}
                                            selected={offer.productId} onChoose={select}
                                            choices={shelf.map(p => ({
                                                id: p.offer.productId,
                                                itemId: p.offer.itemIds[0],
                                                name: nameOf(p.offer.productId, p.offer.season),
                                                detail: shelfDetail(p, ownedItemIds, equippedItemIds),
                                            }))}/>}
                {!mine && <Tray {...art} selected={itemId} onChoose={id => {
                    setPiece(id)
                    props.onPreview?.(id)
                }} label={t("collection.contents")}
                                choices={pieces.map(id => ({
                                    id, itemId: id, name: kindOf(id),
                                    detail: ownedItemIds.includes(id)
                                        ? t(equippedItemIds.includes(id) ? "collection.equipped" : "collection.owned")
                                        : undefined,
                                }))}/>}
            </DisplayCase>
            <Details key={offer?.productId} {...props} product={selected} itemId={itemId} owned={owned} equipped={equipped}
                     collected={collected} shelf={shelf}/>
            {mine && <Tray {...art} selected={itemId} onChoose={setPiece}
                           label={t("collection.mine")} choices={pieces.map(id => ({
                               id, itemId: id, name: nameOf(id),
                               detail: equippedItemIds.includes(id) ? t("collection.equipped") : undefined,
                           }))}/>}
        </> : <div className="collection-empty">
            <p role="status">{mine ? t(props.state === "guest" ? "collection.signInToSee" : "collection.empty")
                : t(products.length ? "collection.unavailable" : "collection.noOffers")}</p>
            {mine && props.state === "guest" && !props.signInUnavailable &&
                <button type="button" className="button button-action" onClick={() => props.onSignIn()}>
                    {t("common.signIn")}
                </button>}
            {products.length > 0 && <button type="button" className="button button-secondary"
                                            onClick={() => select(product?.offer.productId ?? products[0].offer.productId)}>
                {t("collection.browse")}
            </button>}
        </div>}
    </div>
}

function shelfDetail(product: Product, owned: readonly string[], equipped: readonly string[]) {
    const {order, offer} = product
    if (order === "awaiting-payment" || order === "processing" || product.reserved) return t("collection.pending")
    if (order === "refunded") return t("collection.refunded")
    if (offer.itemIds.every(id => owned.includes(id))) {
        return t(offer.itemIds.every(id => equipped.includes(id)) ? "collection.equipped" : "collection.owned")
    }
    const price = product.price
    if (order || !price) return
    return "cash" in price ? <EuroPrice text={price.cash}/> : <ShekelAmount amount={price.shekels}/>
}
