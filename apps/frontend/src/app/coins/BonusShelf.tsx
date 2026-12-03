import {useEffect, useMemo, useState} from "react"
import {BonusOffer} from "../../backends/coins.ts"
import {ladderLockedAt, NO_LEVEL} from "../../domain/bonus.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {kindName} from "../bonus/kindName.ts"
import BonusIcon from "../components/BonusIcon.tsx"
import {LockIcon} from "../components/icons.tsx"
import {useLevel} from "../level/levelStore.ts"
import {CoinAmount} from "./Coins.tsx"
import {BOUGHT_MS, buy, CoinsBackend, readOffers, Refusal, sameOffer, useCoins} from "./coinsStore.ts"

const REFUSALS: Record<Refusal, Key> = {
    tooFew: "coinShop.tooFew",
    locked: "coinShop.locked",
    priceChanged: "coinShop.priceChanged",
    failed: "coinShop.failed",
}

// The bonuses on sale, a card each in the server's order: the kind's box, its name, how many, and the price to press.
export default function BonusShelf({backend}: {backend: CoinsBackend}) {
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

    if (offers === undefined) return <p className="coin-shop-loading">{t("common.loading")}</p>

    const press = async (offer: BonusOffer) => {
        setBought(undefined)
        if (await buy(backend, offer)) setBought(offer)
    }

    return <ul className="coin-shop-grid">
        {offers.map((offer) => <BonusCard key={`${offer.kind}:${offer.quantity}`}
                                          offer={offer}
                                          lockedAt={ladderLockedAt(offer.kind, ladder)}
                                          affordable={balance !== undefined && balance >= offer.price}
                                          busy={buying !== undefined}
                                          bought={bought !== undefined && sameOffer(bought, offer)}
                                          refusal={refused && sameOffer(refused.offer, offer) ? refused.why : undefined}
                                          onBuy={() => void press(offer)}/>)}
    </ul>
}

type BonusCardProps = {
    offer: BonusOffer
    lockedAt?: number
    affordable: boolean
    busy: boolean
    bought: boolean
    refusal?: Refusal
    onBuy: () => void
}

function BonusCard({offer, lockedAt, affordable, busy, bought, refusal, onBuy}: BonusCardProps) {
    const quantity = t("coinShop.quantity", {count: offer.quantity})
    const name = kindName(offer.kind)
    const classes = ["panel-box", "coin-card", `bonus-name--${offer.kind}`, lockedAt !== undefined && "coin-card--locked",
        bought && "coin-card--bought"]

    return <li className={classes.filter(Boolean).join(" ")}>
        <span className="coin-card-art" aria-hidden="true">
            <BonusIcon kind={offer.kind}/>
            <span className="coin-card-quantity">{quantity}</span>
        </span>
        <span className="coin-card-name">{name}</span>
        {lockedAt === undefined
            ? <button type="button"
                      className="button button-mini button-action coin-card-buy"
                      aria-label={t("coinShop.buyOffer", {name, quantity, price: t("coin.count", {count: offer.price})})}
                      disabled={!affordable || busy}
                      onClick={onBuy}>
                {bought ? t("coinShop.bought") : <CoinAmount count={offer.price}/>}
            </button>
            : <span className="level-chip coin-card-lock" role="img" aria-label={t("inventory.locked", {level: lockedAt})}>
                <LockIcon size={10}/>{translator().number(lockedAt)}
            </span>}
        {refusal && <p className="coin-shop-refusal" role="alert">{t(REFUSALS[refusal])}</p>}
    </li>
}
