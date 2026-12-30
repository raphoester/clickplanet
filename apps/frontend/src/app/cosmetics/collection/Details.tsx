import {CheckIcon} from "@clickplanet/ui/icons.tsx"
import {t, translator} from "../../../i18n/page.ts"
import {rich} from "../../../i18n/rich.tsx"
import type {Key} from "../../../i18n/translator.ts"
import {useShopPanel} from "../../shop/shopPanelStore.ts"
import {useShopDisplay} from "../../shop/useShopDisplay.ts"
import {ShekelAmount, SpendButton} from "../../wallet/ShekelAmount.tsx"
import {useWallet} from "../../wallet/walletStore.ts"
import {journeyProduct} from "../offers.ts"
import {categoryOf, kindKey, kindOf, nameOf, type Product} from "./catalog.ts"
import type {CollectionProps} from "./collectionTypes.ts"
import {Purchase} from "./Purchase.tsx"

type DetailsProps = Pick<CollectionProps, "state" | "busy" | "ownedItemIds" | "onSignIn" | "onBuy" |
    "onEquip" | "onUnequip" | "onRetry" | "onIntent" | "onDelivered" | "signInUnavailable" | "renderArt" | "player"> & {
    product?: Product
    shelf: readonly Product[]
    itemId: string
    owned: boolean
    equipped: boolean
    collected: boolean
}

export function Details(props: DetailsProps) {
    const {itemId, product, collected, equipped} = props
    const offer = product?.offer
    const name = offer ? nameOf(offer.productId, offer.season) : nameOf(itemId)
    const set = offer && offer.itemIds.length > 1
    const limited = offer && categoryOf(offer.productId) === "supporter" && (offer.endsAt !== undefined || !!offer.season)
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const id = journeyProduct(offer?.productId)
    const detail = useShopDisplay<HTMLDivElement>("detail", {entry, product: id}, !!id)

    return <div ref={detail} className="collection-details">
        <div className="collection-caption" aria-live="polite" aria-atomic="true">
            <h3>{name}</h3>
            {props.shelf.filter(p => p !== product).map(({offer}) =>
                <h3 key={offer.productId} aria-hidden="true">{nameOf(offer.productId, offer.season)}</h3>)}
            {set ? <p className={props.owned ? "sr-only" : undefined}>
                {t("collection.includes", {pieces: translator().list(offer.itemIds.map(kindOf))})}
            </p> : <p>{categoryOf(itemId) === "frame" ? t("collection.frameUse") : kindOf(itemId)}</p>}
            {equipped || collected ? <p className="collection-reward" key={equipped ? "equipped" : "collected"}>
                <CheckIcon/>{equipped ? t("collection.nowWearing", {item: nameOf(itemId)}) : t("collection.collected")}
            </p> : !product?.order && (!limited || props.owned) && <p>{t("collection.keep")}</p>}
        </div>
        <div className="collection-action" aria-busy={props.busy}>
            <Action {...props}/>
        </div>
    </div>
}

const orderMessage = {
    "awaiting-payment": "collection.awaiting",
    processing: "wallet.processing",
    confirmed: "collection.syncing",
    refunded: "collection.reversed",
    failed: "collection.failed",
    expired: "collection.expired",
} as const satisfies Record<string, Key>

function Action(props: DetailsProps) {
    const {itemId, product, collected, owned, equipped, busy, onRetry} = props
    const mode = useWallet(state => state.mode)
    if (product?.order && !collected) return <>
        <p role="status">{t(orderMessage[product.order])}</p>
        <Retry onRetry={onRetry} busy={busy} order/>
        {product.resumable && product.order === "awaiting-payment" && product.price && "cash" in product.price &&
            <Purchase offer={product.offer} price={product.price.cash}
                      busy={busy} onBuy={props.onBuy} onIntent={props.onIntent} resume/>}
    </>
    if (owned && kindKey(itemId) === "collection.emotePack") return null
    if (owned) return <button type="button" className={equipped ? "button button-secondary" : "button button-gold"}
                              disabled={busy} onClick={() => equipped ? props.onUnequip(itemId) : props.onEquip(itemId)}>
        {product && product.offer.itemIds.length > 1
            ? t(equipped ? "collection.unequipItem" : "collection.equipItem", {item: kindOf(itemId)})
            : t(equipped ? "collection.unequip" : "collection.equip")}
    </button>
    if (!product) return null
    if (product.reserved) return <>
        <p role="status">{t("collection.reserved")}</p>
        <Retry onRetry={onRetry} busy={busy} order/>
    </>
    const {offer, price} = product
    if (offer.itemIds.some(id => props.ownedItemIds.includes(id))) {
        return <p role="status">{t("collection.partial")}</p>
    }
    if (mode === "loading") return <p role="status">{t("common.loading")}</p>
    if (!price) return <>
        <p role="status">{t(mode === "error" ? "wallet.loadError" : "collection.unavailable")}</p>
        <Retry onRetry={mode === "direct" ? onRetry : () => useWallet.getState().refresh()} busy={busy}/>
    </>
    return <>
        {categoryOf(offer.productId) === "supporter" && (offer.endsAt !== undefined ? <p className="collection-limited">
            {t("collection.ends", {date: translator().dateTime(offer.endsAt, {dateStyle: "medium", timeStyle: "short"})})}
        </p> : offer.season && <p className="collection-limited">{t("collection.seasonOnly")}</p>)}
        {props.state === "guest" ? <>
            {props.signInUnavailable ? <p>{t("auth.notOffered")}</p> :
                <button type="button" className="button button-action" disabled={busy}
                        onClick={() => props.onSignIn(offer.productId)}>{t("collection.signInToBuy")}</button>}
            <p>{rich("collection.priceOnce", {price: "cash" in price
                ? <bdi>{price.cash}</bdi> : <ShekelAmount amount={price.shekels}/>})}</p>
        </> : <>
            {"shekels" in price
                ? <SpendButton sku={offer.productId} label={nameOf(offer.productId, offer.season)} disabled={busy} full
                               art={props.renderArt({player: props.player, itemId: offer.itemIds[0], size: "thumbnail"})}
                               onDelivered={() => props.onDelivered?.(offer.productId)}/>
                : <Purchase offer={offer} price={price.cash} busy={busy} onBuy={props.onBuy} onIntent={props.onIntent}/>}
            <p>{t("collection.once")}</p>
        </>}
    </>
}

export function Retry({onRetry, busy, order}: Pick<CollectionProps, "onRetry" | "busy"> & {order?: boolean}) {
    return <button type="button" className="button button-secondary" disabled={busy} onClick={onRetry}>
        {t(order ? "collection.checkStatus" : "common.retry")}
    </button>
}
