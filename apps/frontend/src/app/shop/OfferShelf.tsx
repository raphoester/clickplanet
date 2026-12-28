import {type ReactNode, useEffect, useId, useMemo, useState} from "react"
import {itemKey, Offer, sameItem, ShopItem} from "../../backends/coins.ts"
import {
    BonusRules, canUpgradeStorage, chargeOff, Charges, ladderLockedAt, NO_LEVEL, storageLevel, storageLimit, storageLimits, storageUnavailable,
} from "../../domain/bonus.ts"
import {useBonus} from "../bonus/bonusStore.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {kindName} from "../bonus/kindName.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {BOUGHT_MS, buy, CoinsBackend, readOffers, useCoins} from "../coins/coinsStore.ts"
import BonusIcon from "@clickplanet/ui/BonusIcon.tsx"
import {CheckIcon, LockIcon, NextIcon} from "@clickplanet/ui/icons.tsx"
import {useLevel} from "../level/levelStore.ts"
import Fold from "../components/Fold.tsx"
import FreezeIcon from "../streak/FreezeIcon.tsx"
import FreezeOffer from "../streak/FreezeOffer.tsx"
import RepairOffer from "../streak/RepairOffer.tsx"
import {buyFreeze, fits, sellsFreeze, useFreezeControls, useShopFreezes} from "../streak/freezeStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {nameFit} from "./nameFit.ts"
import {REFUSALS} from "./refusals.ts"

type Capacity = {before: string, after: string, owned: boolean, paused: boolean, current: number}

// Show one row per kind. Keep the highest purchased level visible when there is no further offer.
function storageOffers(offers: readonly Offer[], charges: Charges, rules: BonusRules): Offer[] {
    return offers.filter(({item}) => {
        if (item.kind !== "capacity") return false
        const {charge, level} = item
        if (canUpgradeStorage(charges, rules, charge, level)) return true
        if (storageUnavailable(charge, rules)) return false
        if (level !== storageLevel(charges, charge) || level > storageLimits(rules, charge).length) return false
        return !offers.some(({item: next}) => next.kind === "capacity" && next.charge === charge
            && canUpgradeStorage(charges, rules, charge, next.level))
    })
}

// The one-freeze offer can have two prices. Larger packs and all gameplay bonuses stay coin-only.
export default function OfferShelf({backend}: {backend: CoinsBackend}) {
    const balance = useCoins((coins) => coins.balance)
    const rules = useBonus((bonus) => bonus.rules)
    const charges = useBonus((bonus) => bonus.charges)
    const offers = useCoins((coins) => coins.offers)
    const buying = useCoins((coins) => coins.buying)
    const pending = useCoins((coins) => coins.pendingCapacity)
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
    const coinButton = (offer: Offer, capacity?: Capacity) => {
        const {item, price} = offer
        if (capacity?.paused) return <span className="shop-capacity-state" role="status">{t("shop.capacity.paused")}</span>
        if (capacity?.owned) return <span className="shop-capacity-state shop-capacity-owned" role="status">
            <CheckIcon/>{t("collection.owned")}
        </span>
        if (capacity && pending.some(other => sameItem(other.item, item))) {
            return <span className="shop-capacity-state" role="status">{t("collection.pending")}</span>
        }
        const blocked = item.kind === "streakFreezes" && walletFreeze && (freezeBusy || !fits(stock, item.quantity))
        const refusal = refused && sameItem(refused.offer.item, item) ? refused.why : undefined
        const cost = {name: itemName(item), price: t("coin.count", {count: price.coins})}
        const label = item.kind === "capacity"
            ? capacity && t("shop.capacity.buy", {...cost, before: capacity.before, after: capacity.after})
            : t("shop.buyOffer", {...cost, quantity: t("shop.quantity", {count: item.quantity})})
        if (!label) return null
        return <>
            <button type="button" className="button button-coins shop-card-buy" aria-label={label}
                    disabled={blocked || buying !== undefined || balance === undefined || balance < price.coins}
                    onClick={() => void press(offer)}>
                {!capacity && wasBought(offer) ? t("shop.bought") : <CoinAmount count={price.coins}/>}
            </button>
            {capacity && !refusal && balance !== undefined && balance < price.coins && <p className="shop-capacity-short">
                {rich("wallet.short", {amount: <CoinAmount count={price.coins - balance}/>})}
            </p>}
            {refusal && <p className="shop-panel-refusal" role="alert">{t(REFUSALS[refusal])}</p>}
        </>
    }
    const card = (offer: Offer) => {
        const {item} = offer
        const locked = item.kind === "streakFreezes" ? undefined : ladderLockedAt(item.charge, ladder)
        let capacity: Capacity | undefined
        if (item.kind === "capacity" && rules) {
            const current = storageLevel(charges, item.charge)
            const after = storageLimit(rules, item.charge, item.level)
            capacity = {
                current, owned: current === item.level, paused: current === item.level && after === storageLimit(rules, item.charge, 0),
                before: translator().number(storageLimit(rules, item.charge, current)),
                after: translator().number(after),
            }
        }
        return <OfferCard key={itemKey(item)} item={item} capacity={capacity}
                          lockedAt={capacity?.owned ? undefined : locked} bought={wasBought(offer)}>
            {coinButton(offer, capacity)}
        </OfferCard>
    }
    const upgrades = rules && offers ? storageOffers(offers, charges, rules) : []
    const bonuses = offers?.filter(({item}) => item.kind === "charges" && !chargeOff(item.charge, rules)) ?? []
    const freezes = offers?.filter(({item}) => item.kind === "streakFreezes") ?? []
    const single = walletFreeze ? freezes.find(({item}) => item.kind === "streakFreezes" && item.quantity === 1) : undefined

    return <>
        <RepairOffer inShop/>
        {offers === undefined && (failed ? <div className="shop-panel-loading" role="alert">
            {t("shop.world.failure")}
            <button type="button" className="button button-mini button-secondary" onClick={() => retry(attempt + 1)}>
                {t("common.retry")}
            </button>
        </div> : <p className="shop-panel-loading" role="status">{t("common.loading")}</p>)}
        {upgrades.length > 0 && <div className="shop-panel-shelf">
            <Fold title={t("shop.capacity.title")} startOpen={bonuses.length === 0 || upgrades.length <= 2 || pending.length > 0}>
                <p className="shop-capacity-detail">{t("shop.capacity.detail")}</p>
                <ul className="shop-panel-grid shop-capacity-grid" style={nameFit(upgrades.map(({item}) => itemName(item)))}>
                    {upgrades.map(card)}
                </ul>
            </Fold>
        </div>}
        {bonuses.length > 0 && <section className="shop-panel-shelf" aria-label={t("shop.section.bonuses")}>
            {upgrades.length > 0 && <h3 className="menu-section-title shop-panel-shelf-title">{t("shop.section.bonuses")}</h3>}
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

function itemName(item: ShopItem): string {
    return item.kind === "streakFreezes" ? t("shop.item.streakFreeze") : kindName(item.charge)
}

// The box's color names the item: a bonus kind's own, or the ice of a streak freeze.
function artClass(item: ShopItem): string {
    return item.kind === "streakFreezes" ? "shop-card--freeze" : `bonus-name--${item.charge}`
}

function ItemArt({item}: {item: ShopItem}) {
    return item.kind === "streakFreezes" ? <FreezeIcon/> : <BonusIcon kind={item.charge}/>
}

type OfferCardProps = {
    item: ShopItem
    capacity?: Capacity
    lockedAt?: number
    bought: boolean
    children: ReactNode
}

function OfferCard({item, capacity, lockedAt, bought, children}: OfferCardProps) {
    const classes = ["panel-box", "shop-card", lockedAt === undefined && "halftone", artClass(item), lockedAt !== undefined && "shop-card--locked",
        bought && "shop-card--bought"]

    return <li className={classes.filter(Boolean).join(" ")}>
        <span className="shop-card-art" aria-hidden="true">
            <ItemArt item={item}/>
            {item.kind !== "capacity" && <span className="shop-card-quantity">{t("shop.quantity", {count: item.quantity})}</span>}
        </span>
        <span className="display shop-card-name name-fit"><span>{itemName(item)}</span></span>
        {capacity && item.kind === "capacity" && <div className="shop-capacity-change">
            <span>
                <bdi>{t("level.short", {level: translator().number(capacity.current)})}</bdi>
                {!capacity.owned && <><NextIcon size={14}/><bdi>{translator().number(item.level)}</bdi></>}
            </span>
            <span>
                {!capacity.owned && <><bdi>{capacity.before}</bdi><NextIcon size={16}/></>}
                <bdi>{capacity.after}</bdi>
            </span>
        </div>}
        {lockedAt === undefined
            ? children
            : <span className="shop-card-lock" role="img" aria-label={t("inventory.locked", {level: lockedAt})}>
                <LockIcon size={18}/>
                <span className="shop-card-lock-level">{t("level.short", {level: translator().number(lockedAt)})}</span>
            </span>}
    </li>
}
