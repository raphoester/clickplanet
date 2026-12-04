import {useEffect, useState} from "react"
import {v4 as UUIDv4} from "uuid"
import {FlagTimeOffer, FlagTimeSale, PurchaseRefusedError} from "../../backends/coins.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {onlyPayTarget, Plan, PlanPrice, salePriceOf} from "../../domain/shop.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {FlagIcon, LockIcon} from "../components/icons.tsx"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {BOUGHT_MS, CoinsBackend, COINS_READ_AGAIN_MS, Refusal, useCoins} from "../coins/coinsStore.ts"
import Money from "./Money.tsx"
import {perDayLine, pricePartsOf} from "./prices.ts"
import {REFUSALS} from "./refusals.ts"
import {useShop} from "./shopStore.ts"

const DAYS: Record<Plan, number> = {week: 7, month: 30, year: 365}
const PERIODS: readonly Plan[] = ["week", "month", "year"]

type FlagTimeTabProps = {
    backend: CoinsBackend
    // The shop closes as a flag's page opens: the time held is used there, and a payment in euros is made there.
    onUse: () => void
}

// Flag time: the time held on top, then a ticket per length, paid in coins from a number of days played, or in euros.
export default function FlagTimeTab({backend, onUse}: FlagTimeTabProps) {
    const balance = useCoins((coins) => coins.balance)
    const daysPlayed = useCoins((coins) => coins.daysPlayed ?? 0)
    const credits = useFlagSubmissions((store) => store.credits)
    const openShop = useFlagForm((form) => form.openShop)
    const plans = useShop((shop) => shop.plans)
    const euroSale = useShop((shop) => shop.sale)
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

    if (!sale) return <p className="shop-panel-loading">{t("common.loading")}</p>
    const locked = daysPlayed < sale.daysPlayed
    const best = bestValueOf(sale.offers)
    const held = creditsByPeriod(credits)
    const lengths = PERIODS.filter((period) =>
        sale.offers.some((offer) => offer.period === period) || plans.some(({plan}) => plan === period))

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

    // A payment in euros needs a flag: the account's only one to pay for, with the plan picked, else its flags to pick.
    const payInEuros = (plan: Plan) => {
        useShop.getState().choose(plan)
        onUse()
        const {submissions, held: flags} = useFlagSubmissions.getState()
        const only = onlyPayTarget(submissions, flags)
        const form = useFlagForm.getState()
        if (only?.kind === "submission") form.showPaywall(only.submission)
        else if (only?.kind === "flag") form.payFor(only.flag)
        else openShop()
    }

    return <div className="shop-panel-flag-time">
        {held.length > 0 && <div className="shop-panel-held">
            {held.map(({period, count}) => <div key={period} className="shop-panel-stub">
                <span className="shop-panel-stub-flag" aria-hidden="true"><FlagIcon size={18}/></span>
                <span className="shop-panel-stub-name">{t("credit.held", {count, time: t(`shop.plan.${period}`)})}</span>
                <button type="button" className="button button-mini button-gold" aria-haspopup="dialog" onClick={use}>
                    {t("shop.useFlagTime")}
                </button>
            </div>)}
        </div>}
        {locked && <div className="shop-panel-gate">
            <span className="shop-panel-gate-lock" aria-hidden="true"><LockIcon size={16}/></span>
            <span className="shop-panel-gate-line">{t("shop.daysLocked", {count: sale.daysPlayed})}</span>
            <span className="shop-panel-gate-bar" aria-hidden="true">
                <span style={{width: `${Math.min(100, 100 * daysPlayed / Math.max(1, sale.daysPlayed))}%`}}/>
            </span>
            <span className="shop-panel-gate-count">
                {`${translator().number(daysPlayed)} / ${translator().number(sale.daysPlayed)}`}
            </span>
        </div>}
        <ul className="shop-panel-tickets">
            {lengths.map((period) => {
                const time = t(`shop.plan.${period}`)
                const offer = sale.offers.find((on) => on.period === period)
                const classes = ["shop-ticket", period === best && "shop-ticket--best", offer && locked && "shop-ticket--locked"]
                const euros = plans.find(({plan}) => plan === period)
                const paid = euros && (euroSale ? salePriceOf(euros, euroSale) : euros)
                return <li key={period} className={classes.filter(Boolean).join(" ")}>
                    {period === best && <span className="shop-plan-ribbon">{t("shop.bestValue")}</span>}
                    <span className="shop-ticket-flag" aria-hidden="true"><FlagIcon size={26}/></span>
                    <span className="shop-ticket-name">{time}</span>
                    {offer && <>
                        <CoinAmount count={offer.price} className="shop-ticket-price"/>
                        <span className="shop-ticket-daily"
                              role="img"
                              aria-label={t("shop.price.day", {price: t("coin.count", {count: perDayOf(offer)})})}>
                            <span aria-hidden="true">{rich("shop.price.day", {price: <CoinAmount count={perDayOf(offer)}/>})}</span>
                        </span>
                        <button type="button"
                                className="button button-mini button-action shop-ticket-buy"
                                aria-label={t("shop.buyFlagTime", {time, price: t("coin.count", {count: offer.price})})}
                                disabled={locked || balance === undefined || balance < offer.price || buying !== undefined}
                                onClick={() => void press(offer)}>
                            {bought?.period === period ? t("shop.bought") : t("shop.buy")}
                        </button>
                    </>}
                    {!offer && paid && <>
                        <Money price={paid} className="shop-ticket-price shop-ticket-money"/>
                        <span className="shop-ticket-daily">{perDayLine(paid)}</span>
                    </>}
                    {paid && <button type="button"
                                     className={offer
                                         ? "button button-mini button-secondary shop-ticket-euros"
                                         : "button button-mini button-action shop-ticket-buy"}
                                     aria-label={t("shop.buyFlagTime", {time, price: moneyText(paid)})}
                                     aria-haspopup="dialog"
                                     onClick={() => payInEuros(period)}>
                        {offer ? <Money price={paid} className="shop-ticket-money"/> : t("shop.buy")}
                    </button>}
                    {refused?.offer.period === period
                        && <p className="shop-panel-refusal" role="alert">{t(REFUSALS[refused.why])}</p>}
                </li>
            })}
        </ul>
    </div>
}

function perDayOf(offer: FlagTimeOffer): number {
    return Math.round(offer.price / DAYS[offer.period])
}

function moneyText(price: PlanPrice): string {
    return pricePartsOf(price).map(({text}) => text).join("")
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
