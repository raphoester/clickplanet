import {ReactNode, useEffect, useId, useMemo, useState} from "react"
import {Offer, Price, sameItem, ShopItem} from "../../backends/coins.ts"
import {ladderLockedAt, Ladder, NO_LEVEL} from "../../domain/bonus.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {kindName} from "../bonus/kindName.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {buy, CoinsBackend, readOffers, Refusal, useCoins} from "../coins/coinsStore.ts"
import Modal from "../components/Modal.tsx"
import {LockIcon} from "../components/icons.tsx"
import BonusName from "../level/BonusName.tsx"
import {useLevel} from "../level/levelStore.ts"
import FreezeIcon from "../streak/FreezeIcon.tsx"
import "../level/Level.css"
import "./ShopPanel.css"

// How long a row says "Bought!".
export const BOUGHT_MS = 2_000

const REFUSALS: Record<Refusal, Key> = {
    tooFew: "shop.refusal.tooFew",
    locked: "shop.refusal.locked",
    priceChanged: "shop.refusal.priceChanged",
    failed: "shop.refusal.notBought",
}

type Section = "bonuses" | "streakFreezes"

// The shop's sections, in the order they are shown, and the kind of item each one holds.
const SECTIONS: readonly {section: Section, title: Key}[] = [
    {section: "bonuses", title: "shop.section.bonuses"},
    {section: "streakFreezes", title: "shop.section.streakFreezes"},
]

function sectionOf(item: ShopItem): Section {
    switch (item.kind) {
        case "charges":
            return "bonuses"
        case "streakFreezes":
            return "streakFreezes"
    }
}

type ShopPanelProps = {
    backend: CoinsBackend
    onClose: () => void
}

// The shop: one section per kind of item, each offer a row in the server's order. A section with no offer is not shown.
export default function ShopPanel({backend, onClose}: ShopPanelProps) {
    const balance = useCoins((coins) => coins.balance)
    const offers = useCoins((coins) => coins.offers)
    const buying = useCoins((coins) => coins.buying)
    const refused = useCoins((coins) => coins.refused)
    const level = useLevel((store) => store.own?.level ?? NO_LEVEL)
    const unlocks = useLevel((store) => store.unlocks)
    const ladder = useMemo(() => ({level, unlocks}), [level, unlocks])
    const [bought, setBought] = useState<Offer | undefined>()

    useEffect(() => {
        void readOffers(backend)
        return () => useCoins.setState({refused: undefined})
    }, [backend])

    useEffect(() => {
        if (!bought) return
        const timer = setTimeout(() => setBought(undefined), BOUGHT_MS)
        return () => clearTimeout(timer)
    }, [bought])

    const press = async (offer: Offer) => {
        setBought(undefined)
        if (await buy(backend, offer)) setBought(offer)
    }

    const row = (offer: Offer) => <OfferRow key={itemKey(offer.item)}
                                            offer={offer}
                                            lockedAt={lockedAt(offer.item, ladder)}
                                            affordable={affords(balance, offer.price)}
                                            busy={buying !== undefined}
                                            bought={bought !== undefined && sameItem(bought.item, offer.item)}
                                            refusal={refused && sameItem(refused.offer.item, offer.item) ? refused.why : undefined}
                                            onBuy={() => void press(offer)}/>

    return <Modal title={t("shop.title")} className="shop-panel" onClose={onClose}>
        {balance !== undefined && <CoinAmount count={balance} className="chip shop-panel-balance"/>}
        {offers === undefined
            ? <p className="shop-panel-loading">{t("common.loading")}</p>
            : SECTIONS.map(({section, title}) => {
                const shown = offers.filter((offer) => sectionOf(offer.item) === section)
                return shown.length > 0 && <ShopSection key={section} title={t(title)}>{shown.map(row)}</ShopSection>
            })}
    </Modal>
}

function ShopSection({title, children}: {title: string, children: ReactNode}) {
    const titleId = useId()
    return <section className="shop-panel-section" aria-labelledby={titleId}>
        <h3 className="menu-section-title shop-panel-section-title" id={titleId}>{title}</h3>
        <ul className="shop-panel-offers">{children}</ul>
    </section>
}

function itemKey(item: ShopItem): string {
    return item.kind === "charges" ? `charges:${item.charge}:${item.quantity}` : `${item.kind}:${item.quantity}`
}

// The ladder locks charges alone: a streak freeze needs no level.
function lockedAt(item: ShopItem, ladder: Ladder): number | undefined {
    return item.kind === "charges" ? ladderLockedAt(item.charge, ladder) : undefined
}

function affords(balance: number | undefined, price: Price): boolean {
    return balance !== undefined && balance >= price.coins
}

function itemName(item: ShopItem): string {
    switch (item.kind) {
        case "charges":
            return kindName(item.charge)
        case "streakFreezes":
            return t("shop.item.streakFreeze")
    }
}

function ItemPicture({item}: {item: ShopItem}) {
    switch (item.kind) {
        case "charges":
            return <BonusName kind={item.charge}/>
        case "streakFreezes":
            return <span className="shop-panel-freeze" role="img" aria-label={t("shop.item.streakFreeze")}><FreezeIcon/></span>
    }
}

function PriceTag({price}: {price: Price}) {
    return <CoinAmount count={price.coins} className="shop-panel-price"/>
}

function priceText(price: Price): string {
    return t("coin.count", {count: price.coins})
}

type OfferRowProps = {
    offer: Offer
    lockedAt?: number
    affordable: boolean
    busy: boolean
    bought: boolean
    refusal?: Refusal
    onBuy: () => void
}

function OfferRow({offer, lockedAt, affordable, busy, bought, refusal, onBuy}: OfferRowProps) {
    const quantity = t("shop.quantity", {count: offer.item.quantity})
    const name = itemName(offer.item)

    return <li className={lockedAt === undefined ? "panel-box shop-panel-offer" : "panel-box shop-panel-offer shop-panel-offer--locked"}>
        <span className="shop-panel-what">
            <ItemPicture item={offer.item}/>
            <span className="shop-panel-quantity">{quantity}</span>
        </span>
        <PriceTag price={offer.price}/>
        {lockedAt === undefined
            ? <button type="button"
                      className="button button-mini button-action shop-panel-buy"
                      aria-label={t("shop.buyOffer", {name, quantity, price: priceText(offer.price)})}
                      disabled={!affordable || busy}
                      onClick={onBuy}>
                {bought ? t("shop.bought") : t("shop.buy")}
            </button>
            : <span className="level-chip shop-panel-unlock"
                    role="img"
                    aria-label={t("inventory.locked", {level: lockedAt})}>
                <LockIcon size={10}/>{translator().number(lockedAt)}
            </span>}
        {refusal && <p className="shop-panel-refusal" role="alert">{t(REFUSALS[refusal])}</p>}
    </li>
}
