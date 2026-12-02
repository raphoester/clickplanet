import {useEffect, useState} from "react"
import {v4 as UUIDv4} from "uuid"
import {FlagTimeOffer, FlagTimeSale, PurchaseRefusedError} from "../../backends/coins.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {FlagIcon, LockIcon} from "../components/icons.tsx"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {CoinAmount} from "./Coins.tsx"
import {BOUGHT_MS, CoinsBackend, COINS_READ_AGAIN_MS, Refusal, useCoins} from "./coinsStore.ts"

const REFUSALS: Record<Refusal, Key> = {
    tooFew: "coinShop.tooFew",
    locked: "coinShop.locked",
    priceChanged: "coinShop.priceChanged",
    failed: "coinShop.failed",
}

type FlagTimeSectionProps = {
    backend: CoinsBackend
    // The shop closes as Your flags opens: the time held is used on a flag's own page.
    onUse: () => void
}

// Flag time for coins, from a number of days played: held by the flags module once bought, and used on a flag.
export default function FlagTimeSection({backend, onUse}: FlagTimeSectionProps) {
    const balance = useCoins((coins) => coins.balance)
    const daysPlayed = useCoins((coins) => coins.daysPlayed ?? 0)
    const credits = useFlagSubmissions((store) => store.credits)
    const openShop = useFlagForm((form) => form.openShop)
    const [sale, setSale] = useState<FlagTimeSale>()
    const [buying, setBuying] = useState<FlagTimeOffer>()
    const [bought, setBought] = useState<FlagTimeOffer>()
    const [refused, setRefused] = useState<{offer: FlagTimeOffer, why: Refusal}>()

    useEffect(() => {
        backend.readFlagTime().then(setSale, (e: unknown) => console.error("Could not read the flag time on sale", e))
    }, [backend])

    useEffect(() => {
        if (!bought) return
        const timer = setTimeout(() => setBought(undefined), BOUGHT_MS)
        return () => clearTimeout(timer)
    }, [bought])

    if (!sale || sale.offers.length === 0) return null
    const locked = daysPlayed < sale.daysPlayed

    const press = async (offer: FlagTimeOffer) => {
        setBought(undefined)
        setRefused(undefined)
        setBuying(offer)
        try {
            useCoins.getState().settle(await backend.buyFlagTime({...offer, requestId: UUIDv4()}))
            setBought(offer)
            setTimeout(() => useFlagSubmissions.getState().refresh(), COINS_READ_AGAIN_MS)
        } catch (e) {
            if (!(e instanceof PurchaseRefusedError)) console.error("Could not buy flag time", e)
            setRefused({offer, why: e instanceof PurchaseRefusedError ? await whyRefused(backend, offer) : "failed"})
        } finally {
            setBuying(undefined)
        }
    }

    const use = () => {
        onUse()
        openShop()
    }

    return <section className="coin-shop-section">
        <h3 className="coin-shop-heading">{t("coinShop.flagTime")}</h3>
        <ul className="coin-shop-offers">
            {sale.offers.map((offer) => {
                const time = t(`shop.plan.${offer.period}`)
                return <li key={offer.period}
                           className={locked ? "panel-box coin-shop-offer coin-shop-offer--locked" : "panel-box coin-shop-offer"}>
                    <span className="coin-shop-what"><FlagIcon size={18}/>{time}</span>
                    <CoinAmount count={offer.price} className="coin-shop-price"/>
                    {locked
                        ? <span className="level-chip coin-shop-unlock"
                                role="img"
                                aria-label={t("coinShop.daysLocked", {count: sale.daysPlayed})}>
                            <LockIcon size={10}/>{translator().number(sale.daysPlayed)}
                        </span>
                        : <button type="button"
                                  className="button button-mini button-action coin-shop-buy"
                                  aria-label={t("coinShop.buyFlagTime", {time, price: t("coin.count", {count: offer.price})})}
                                  disabled={balance === undefined || balance < offer.price || buying !== undefined}
                                  onClick={() => void press(offer)}>
                            {bought?.period === offer.period ? t("coinShop.bought") : t("coinShop.buy")}
                        </button>}
                    {refused?.offer.period === offer.period
                        && <p className="coin-shop-refusal" role="alert">{t(REFUSALS[refused.why])}</p>}
                </li>
            })}
        </ul>
        {creditsByPeriod(credits).map(({period, count}) => <p key={period} className="coin-shop-held">
            <span>{t("credit.held", {count, time: t(`shop.plan.${period}`)})}</span>
            <button type="button" className="button button-mini button-secondary" aria-haspopup="dialog" onClick={use}>
                {t("coinShop.useFlagTime")}
            </button>
        </p>)}
    </section>
}

async function whyRefused(backend: CoinsBackend, offer: FlagTimeOffer): Promise<Refusal> {
    const [sale, read] = await Promise.all([
        backend.readFlagTime().catch(() => undefined),
        backend.readBalance().catch(() => undefined),
    ])
    if (sale && !sale.offers.some((other) => other.period === offer.period && other.price === offer.price)) return "priceChanged"
    if (read && read.balance < offer.price) return "tooFew"
    return "locked"
}
