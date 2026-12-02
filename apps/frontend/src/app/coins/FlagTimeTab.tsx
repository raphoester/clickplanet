import {useEffect, useState} from "react"
import {v4 as UUIDv4} from "uuid"
import {FlagTimeOffer, FlagTimeSale, PurchaseRefusedError} from "../../backends/coins.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {Plan} from "../../domain/shop.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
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

const DAYS: Record<Plan, number> = {week: 7, month: 30, year: 365}

type FlagTimeTabProps = {
    backend: CoinsBackend
    // The shop closes as Your flags opens: the time held is used on a flag's own page.
    onUse: () => void
}

// Flag time for coins: the time held on top, then a ticket per length, from a number of days played.
export default function FlagTimeTab({backend, onUse}: FlagTimeTabProps) {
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

    if (!sale) return <p className="coin-shop-loading">{t("common.loading")}</p>
    const locked = daysPlayed < sale.daysPlayed
    const best = bestValueOf(sale.offers)
    const held = creditsByPeriod(credits)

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

    return <div className="coin-shop-flag-time">
        {held.length > 0 && <div className="coin-shop-held">
            {held.map(({period, count}) => <div key={period} className="coin-shop-stub">
                <span className="coin-shop-stub-flag" aria-hidden="true"><FlagIcon size={18}/></span>
                <span className="coin-shop-stub-name">{t("credit.held", {count, time: t(`shop.plan.${period}`)})}</span>
                <button type="button" className="button button-mini button-gold" aria-haspopup="dialog" onClick={use}>
                    {t("coinShop.useFlagTime")}
                </button>
            </div>)}
        </div>}
        {locked && <div className="coin-shop-gate">
            <span className="coin-shop-gate-lock" aria-hidden="true"><LockIcon size={16}/></span>
            <span className="coin-shop-gate-line">{t("coinShop.daysLocked", {count: sale.daysPlayed})}</span>
            <span className="coin-shop-gate-bar" aria-hidden="true">
                <span style={{width: `${Math.min(100, 100 * daysPlayed / Math.max(1, sale.daysPlayed))}%`}}/>
            </span>
            <span className="coin-shop-gate-count">
                {`${translator().number(daysPlayed)} / ${translator().number(sale.daysPlayed)}`}
            </span>
        </div>}
        <ul className="coin-shop-tickets">
            {sale.offers.map((offer) => {
                const time = t(`shop.plan.${offer.period}`)
                const classes = ["coin-ticket", offer.period === best && "coin-ticket--best", locked && "coin-ticket--locked"]
                const perDay = Math.round(offer.price / DAYS[offer.period])
                return <li key={offer.period} className={classes.filter(Boolean).join(" ")}>
                    {offer.period === best && <span className="shop-plan-ribbon">{t("shop.bestValue")}</span>}
                    <span className="coin-ticket-flag" aria-hidden="true"><FlagIcon size={26}/></span>
                    <span className="coin-ticket-name">{time}</span>
                    <CoinAmount count={offer.price} className="coin-ticket-price"/>
                    <span className="coin-ticket-daily"
                          role="img"
                          aria-label={t("shop.price.day", {price: t("coin.count", {count: perDay})})}>
                        <span aria-hidden="true">{rich("shop.price.day", {price: <CoinAmount count={perDay}/>})}</span>
                    </span>
                    <button type="button"
                            className="button button-mini button-action coin-ticket-buy"
                            aria-label={t("coinShop.buyFlagTime", {time, price: t("coin.count", {count: offer.price})})}
                            disabled={locked || balance === undefined || balance < offer.price || buying !== undefined}
                            onClick={() => void press(offer)}>
                        {bought?.period === offer.period ? t("coinShop.bought") : t("coinShop.buy")}
                    </button>
                    {refused?.offer.period === offer.period
                        && <p className="coin-shop-refusal" role="alert">{t(REFUSALS[refused.why])}</p>}
                </li>
            })}
        </ul>
    </div>
}

// The length cheapest by the day, when more than one is sold.
function bestValueOf(offers: readonly FlagTimeOffer[]): Plan | undefined {
    if (offers.length < 2) return undefined
    return offers.reduce((best, offer) => offer.price / DAYS[offer.period] < best.price / DAYS[best.period] ? offer : best).period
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
