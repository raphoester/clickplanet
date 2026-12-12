import {useEffect, useId, useMemo, useState} from "react"
import {Offer, sameItem, ShopItem} from "../../backends/coins.ts"
import {ladderLockedAt, Ladder, NO_LEVEL} from "../../domain/bonus.ts"
import {t, translator} from "../../i18n/page.ts"
import {kindName} from "../bonus/kindName.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {BOUGHT_MS, buy, CoinsBackend, readOffers, Refusal, useCoins} from "../coins/coinsStore.ts"
import BonusIcon from "@clickplanet/ui/BonusIcon.tsx"
import {LockIcon} from "@clickplanet/ui/icons.tsx"
import {useLevel} from "../level/levelStore.ts"
import FreezeIcon from "../streak/FreezeIcon.tsx"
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

// The items on sale for coins, a card each in the server's order: the bonuses, then the streak freezes under their
// title. A shelf with no offer is not shown.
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

    if (offers === undefined && failed) return <div className="shop-panel-loading" role="alert">
        {t("shop.world.failure")}
        <button type="button" className="button button-mini button-secondary" onClick={() => retry(attempt + 1)}>
            {t("common.retry")}
        </button>
    </div>
    if (offers === undefined) return <p className="shop-panel-loading" role="status">{t("common.loading")}</p>

    const press = async (offer: Offer) => {
        setBought(undefined)
        if (await buy(backend, offer)) setBought(offer)
    }

    const card = (offer: Offer) => <OfferCard key={itemKey(offer.item)}
                                              offer={offer}
                                              lockedAt={lockedAt(offer.item, ladder)}
                                              affordable={balance !== undefined && balance >= offer.price.coins}
                                              busy={buying !== undefined}
                                              bought={bought !== undefined && sameItem(bought.item, offer.item)}
                                              refusal={refused && sameItem(refused.offer.item, offer.item) ? refused.why : undefined}
                                              onBuy={() => void press(offer)}/>
    const bonuses = offers.filter((offer) => shelfOf(offer.item) === "bonuses")
    const freezes = offers.filter((offer) => shelfOf(offer.item) === "streakFreezes")

    return <>
        {bonuses.length > 0 && <section className="shop-panel-shelf" aria-label={t("shop.section.bonuses")}>
            <ul className="shop-panel-grid">{bonuses.map(card)}</ul>
        </section>}
        {freezes.length > 0 && <section className="shop-panel-shelf" aria-labelledby={freezesTitle}>
            <h3 className="menu-section-title shop-panel-shelf-title" id={freezesTitle}>{t("shop.section.streakFreezes")}</h3>
            <ul className="shop-panel-grid">{freezes.map(card)}</ul>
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
    offer: Offer
    lockedAt?: number
    affordable: boolean
    busy: boolean
    bought: boolean
    refusal?: Refusal
    onBuy: () => void
}

function OfferCard({offer, lockedAt, affordable, busy, bought, refusal, onBuy}: OfferCardProps) {
    const quantity = t("shop.quantity", {count: offer.item.quantity})
    const name = itemName(offer.item)
    const classes = ["panel-box", "shop-card", artClass(offer.item), lockedAt !== undefined && "shop-card--locked",
        bought && "shop-card--bought"]

    return <li className={classes.filter(Boolean).join(" ")}>
        <span className="shop-card-art" aria-hidden="true">
            <ItemArt item={offer.item}/>
            <span className="shop-card-quantity">{quantity}</span>
        </span>
        <span className="shop-card-name">{name}</span>
        {lockedAt === undefined
            ? <button type="button"
                      className="button button-mini button-action shop-card-buy"
                      aria-label={t("shop.buyOffer", {name, quantity, price: t("coin.count", {count: offer.price.coins})})}
                      disabled={!affordable || busy}
                      onClick={onBuy}>
                {bought ? t("shop.bought") : <CoinAmount count={offer.price.coins}/>}
            </button>
            : <span className="level-chip shop-card-lock" role="img" aria-label={t("inventory.locked", {level: lockedAt})}>
                <LockIcon size={10}/>{translator().number(lockedAt)}
            </span>}
        {refusal && <p className="shop-panel-refusal" role="alert">{t(REFUSALS[refusal])}</p>}
    </li>
}
