import {type ReactNode, useEffect, useId, useMemo, useState} from "react"
import {Offer, sameItem, ShopItem} from "../../backends/coins.ts"
import {ladderLockedAt, Ladder, NO_LEVEL} from "../../domain/bonus.ts"
import {t, translator} from "../../i18n/page.ts"
import {kindName} from "../bonus/kindName.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {BOUGHT_MS, buy, CoinsBackend, readOffers, useCoins} from "../coins/coinsStore.ts"
import BonusIcon from "@clickplanet/ui/BonusIcon.tsx"
import {LockIcon} from "@clickplanet/ui/icons.tsx"
import {useLevel} from "../level/levelStore.ts"
import FreezeIcon from "../streak/FreezeIcon.tsx"
import FreezeOffer from "../streak/FreezeOffer.tsx"
import {buyFreeze, fits, sellsFreeze, useFreezeControls, useShopFreezes} from "../streak/freezeStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {nameFit} from "./nameFit.ts"
import {REFUSALS} from "./refusals.ts"

type Shelf = "bonuses" | "streakFreezes"

function shelfOf(item: ShopItem): Shelf {
    switch (item.kind) {
        case "charges":
            return "bonuses"
        case "streakFreezes":
            return "streakFreezes"
    }
}

// The one-freeze offer can have two prices. Larger packs and all gameplay bonuses stay coin-only.
export default function OfferShelf({backend}: {backend: CoinsBackend}) {
    const balance = useCoins((coins) => coins.balance)
    const offers = useCoins((coins) => coins.offers)
    const buying = useCoins((coins) => coins.buying)
    const refused = useCoins((coins) => coins.refused)
    const level = useLevel((store) => store.own?.level ?? NO_LEVEL)
    const unlocks = useLevel((store) => store.unlocks)
    const ladder = useMemo(() => ({level, unlocks}), [level, unlocks])
    const [bought, setBought] = useState<Offer | undefined>()
    const freezesTitle = useId()
    const [failed, setFailed] = useState(false)
    const [attempt, retry] = useState(0)
    const walletFreeze = useWallet(sellsFreeze)
    const {busy: freezeBusy} = useFreezeControls()
    const {source, stock, retry: retryStock} = useShopFreezes()

    useEffect(() => {
        let live = true
        setFailed(false)
        void readOffers(backend).then(() => {
            if (live && !useCoins.getState().offers) setFailed(true)
        })
        return () => {
            live = false
            useCoins.setState({refused: undefined})
        }
    }, [backend, attempt])

    useEffect(() => {
        if (!bought) return
        const timer = setTimeout(() => setBought(undefined), BOUGHT_MS)
        return () => clearTimeout(timer)
    }, [bought])

    const press = async (offer: Offer) => {
        setBought(undefined)
        if (walletFreeze && offer.item.kind === "streakFreezes") {
            if (source && fits(stock, offer.item.quantity)) await buyFreeze(source, backend, offer)
        } else if (await buy(backend, offer)) setBought(offer)
    }

    const wasBought = (offer: Offer) => bought !== undefined && sameItem(bought.item, offer.item)
    const coinButton = (offer: Offer) => {
        const {item, price} = offer
        const blocked = item.kind === "streakFreezes" && walletFreeze && (freezeBusy || !fits(stock, item.quantity))
        const refusal = refused && sameItem(refused.offer.item, item) ? refused.why : undefined
        const label = t("shop.buyOffer", {
            name: itemName(item), quantity: t("shop.quantity", {count: item.quantity}), price: t("coin.count", {count: price.coins}),
        })
        return <>
            <button type="button" className="button button-coins shop-card-buy" aria-label={label}
                    disabled={blocked || buying !== undefined || balance === undefined || balance < price.coins}
                    onClick={() => void press(offer)}>
                {wasBought(offer) ? t("shop.bought") : <CoinAmount count={price.coins}/>}
            </button>
            {refusal && <p className="shop-panel-refusal" role="alert">{t(REFUSALS[refusal])}</p>}
        </>
    }
    const card = (offer: Offer) => <OfferCard key={itemKey(offer.item)} item={offer.item}
                                             lockedAt={lockedAt(offer.item, ladder)} bought={wasBought(offer)}>
        {coinButton(offer)}
    </OfferCard>
    const bonuses = offers?.filter((offer) => shelfOf(offer.item) === "bonuses") ?? []
    const freezes = offers?.filter((offer) => shelfOf(offer.item) === "streakFreezes") ?? []
    const single = walletFreeze ? freezes.find(offer => offer.item.quantity === 1) : undefined

    return <>
        {offers === undefined && (failed ? <div className="shop-panel-loading" role="alert">
            {t("shop.world.failure")}
            <button type="button" className="button button-mini button-secondary" onClick={() => retry(attempt + 1)}>
                {t("common.retry")}
            </button>
        </div> : <p className="shop-panel-loading" role="status">{t("common.loading")}</p>)}
        {bonuses.length > 0 && <section className="shop-panel-shelf" aria-label={t("shop.section.bonuses")}>
            <ul className="shop-panel-grid" style={nameFit(bonuses.map(({item}) => itemName(item)))}>{bonuses.map(card)}</ul>
        </section>}
        {(freezes.length > 0 || walletFreeze) && <section className="shop-panel-shelf" aria-labelledby={freezesTitle}>
            <h3 className="menu-section-title shop-panel-shelf-title" id={freezesTitle}>{t("shop.section.streakFreezes")}</h3>
            <ul className="shop-panel-grid" style={nameFit(freezes.map(({item}) => itemName(item)))}>
                {walletFreeze && <li className="shop-freeze-offer">
                    <FreezeOffer stock={stock} retry={retryStock}>{single && coinButton(single)}</FreezeOffer>
                </li>}
                {freezes.filter(offer => offer !== single).map(card)}
            </ul>
        </section>}
    </>
}

function itemKey(item: ShopItem): string {
    return item.kind === "charges" ? `charges:${item.charge}:${item.quantity}` : `${item.kind}:${item.quantity}`
}

// The ladder locks charges alone: a streak freeze needs no level.
function lockedAt(item: ShopItem, ladder: Ladder): number | undefined {
    return item.kind === "charges" ? ladderLockedAt(item.charge, ladder) : undefined
}

function itemName(item: ShopItem): string {
    switch (item.kind) {
        case "charges":
            return kindName(item.charge)
        case "streakFreezes":
            return t("shop.item.streakFreeze")
    }
}

// The box's color names the item: a bonus kind's own, or the ice of a streak freeze.
function artClass(item: ShopItem): string {
    switch (item.kind) {
        case "charges":
            return `bonus-name--${item.charge}`
        case "streakFreezes":
            return "shop-card--freeze"
    }
}

function ItemArt({item}: {item: ShopItem}) {
    switch (item.kind) {
        case "charges":
            return <BonusIcon kind={item.charge}/>
        case "streakFreezes":
            return <FreezeIcon/>
    }
}

type OfferCardProps = {
    item: ShopItem
    lockedAt?: number
    bought: boolean
    children: ReactNode
}

function OfferCard({item, lockedAt, bought, children}: OfferCardProps) {
    const classes = ["panel-box", "shop-card", lockedAt === undefined && "halftone", artClass(item), lockedAt !== undefined && "shop-card--locked",
        bought && "shop-card--bought"]

    return <li className={classes.filter(Boolean).join(" ")}>
        <span className="shop-card-art" aria-hidden="true">
            <ItemArt item={item}/>
            <span className="shop-card-quantity">{t("shop.quantity", {count: item.quantity})}</span>
        </span>
        <span className="display shop-card-name name-fit"><span>{itemName(item)}</span></span>
        {lockedAt === undefined
            ? children
            : <span className="shop-card-lock" role="img" aria-label={t("inventory.locked", {level: lockedAt})}>
                <LockIcon size={18}/>
                <span className="shop-card-lock-level">{t("level.short", {level: translator().number(lockedAt)})}</span>
            </span>}
    </li>
}
