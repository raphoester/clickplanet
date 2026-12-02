import {useEffect, useMemo, useState} from "react"
import {BonusOffer} from "../../backends/coins.ts"
import {ladderLockedAt, NO_LEVEL} from "../../domain/bonus.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {kindName} from "../bonus/kindName.ts"
import Modal from "../components/Modal.tsx"
import {LockIcon} from "../components/icons.tsx"
import BonusName from "../level/BonusName.tsx"
import {useLevel} from "../level/levelStore.ts"
import {CoinAmount} from "./Coins.tsx"
import {BOUGHT_MS, buy, CoinsBackend, readOffers, Refusal, sameOffer, useCoins} from "./coinsStore.ts"
import FlagTimeSection from "./FlagTimeSection.tsx"
import "../level/Level.css"
import "./CoinShop.css"

export {BOUGHT_MS} from "./coinsStore.ts"

const REFUSALS: Record<Refusal, Key> = {
    tooFew: "coinShop.tooFew",
    locked: "coinShop.locked",
    priceChanged: "coinShop.priceChanged",
    failed: "coinShop.failed",
}

type CoinShopProps = {
    backend: CoinsBackend
    onClose: () => void
}

// What a signed-in player buys with its coins: the bonuses, one row per offer in the server's order, then flag time.
export default function CoinShop({backend, onClose}: CoinShopProps) {
    const balance = useCoins((coins) => coins.balance)
    const offers = useCoins((coins) => coins.offers)
    const buying = useCoins((coins) => coins.buying)
    const refused = useCoins((coins) => coins.refused)
    const level = useLevel((store) => store.own?.level ?? NO_LEVEL)
    const unlocks = useLevel((store) => store.unlocks)
    const ladder = useMemo(() => ({level, unlocks}), [level, unlocks])
    const [bought, setBought] = useState<BonusOffer | undefined>()

    useEffect(() => {
        void readOffers(backend)
        return () => useCoins.setState({refused: undefined})
    }, [backend])

    useEffect(() => {
        if (!bought) return
        const timer = setTimeout(() => setBought(undefined), BOUGHT_MS)
        return () => clearTimeout(timer)
    }, [bought])

    const press = async (offer: BonusOffer) => {
        setBought(undefined)
        if (await buy(backend, offer)) setBought(offer)
    }

    return <Modal title={t("coinShop.title")} className="coin-shop" onClose={onClose}>
        {balance !== undefined && <CoinAmount count={balance} className="chip coin-shop-balance"/>}
        {offers === undefined
            ? <p className="coin-shop-loading">{t("common.loading")}</p>
            : <ul className="coin-shop-offers">
                {offers.map((offer) => <OfferRow key={`${offer.kind}:${offer.quantity}`}
                                                 offer={offer}
                                                 lockedAt={ladderLockedAt(offer.kind, ladder)}
                                                 affordable={balance !== undefined && balance >= offer.price}
                                                 busy={buying !== undefined}
                                                 bought={bought !== undefined && sameOffer(bought, offer)}
                                                 refusal={refused && sameOffer(refused.offer, offer) ? refused.why : undefined}
                                                 onBuy={() => void press(offer)}/>)}
            </ul>}
        <FlagTimeSection backend={backend} onUse={onClose}/>
    </Modal>
}

type OfferRowProps = {
    offer: BonusOffer
    lockedAt?: number
    affordable: boolean
    busy: boolean
    bought: boolean
    refusal?: Refusal
    onBuy: () => void
}

function OfferRow({offer, lockedAt, affordable, busy, bought, refusal, onBuy}: OfferRowProps) {
    const quantity = t("coinShop.quantity", {count: offer.quantity})
    const name = kindName(offer.kind)

    return <li className={lockedAt === undefined ? "panel-box coin-shop-offer" : "panel-box coin-shop-offer coin-shop-offer--locked"}>
        <span className="coin-shop-what">
            <BonusName kind={offer.kind}/>
            <span className="coin-shop-quantity">{quantity}</span>
        </span>
        <CoinAmount count={offer.price} className="coin-shop-price"/>
        {lockedAt === undefined
            ? <button type="button"
                      className="button button-mini button-action coin-shop-buy"
                      aria-label={t("coinShop.buyOffer", {name, quantity, price: t("coin.count", {count: offer.price})})}
                      disabled={!affordable || busy}
                      onClick={onBuy}>
                {bought ? t("coinShop.bought") : t("coinShop.buy")}
            </button>
            : <span className="level-chip coin-shop-unlock"
                    role="img"
                    aria-label={t("inventory.locked", {level: lockedAt})}>
                <LockIcon size={10}/>{translator().number(lockedAt)}
            </span>}
        {refusal && <p className="coin-shop-refusal" role="alert">{t(REFUSALS[refusal])}</p>}
    </li>
}
