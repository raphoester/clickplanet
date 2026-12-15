import {useEffect, useState} from "react"
import {v4 as UUIDv4} from "uuid"
import {FlagTimeOffer, FlagTimeSale, PurchaseRefusedError} from "../../backends/coins.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {onlyPayTarget, Plan, PlanPrice, salePriceOf} from "../../domain/shop.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {LockIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {CoinAmount} from "../coins/Coins.tsx"
import {BOUGHT_MS, CoinsBackend, COINS_READ_AGAIN_MS, Refusal, useCoins} from "../coins/coinsStore.ts"
import {ShekelAmount} from "../wallet/ShekelAmount.tsx"
import {FLAG_TERMS, useFlagOffers} from "./flagOffers.ts"
import Money from "./Money.tsx"
import {cadenceOf, pricePartsOf, saleCadenceOf} from "./prices.ts"
import {REFUSALS} from "./refusals.ts"
import {useShop} from "./shopStore.ts"
import {makeFlag, useShopPanel} from "./shopPanelStore.ts"
import {useShopDisplay} from "./useShopDisplay.ts"

const DAYS: Record<Plan, number> = {week: 7, month: 30, year: 365}

type FlagTimeTabProps = {
    backend: CoinsBackend
    // The shop closes as a flag's page opens: a purchase or credit needs a specific flag.
    onUse: () => void
    name?: string
    coinOffers?: boolean
}

// Buying a credit with earned coins is independent of the flag offer and its payment method.
export default function FlagTimeTab({backend, onUse, name = "", coinOffers = true}: FlagTimeTabProps) {
    const balance = useCoins((coins) => coins.balance)
    const daysPlayed = useCoins((coins) => coins.daysPlayed ?? 0)
    const who = useFlagSubmissions((store) => store.who)
    const credits = useFlagSubmissions((store) => store.credits)
    const openShop = useFlagForm((form) => form.openShop)
    const {plans, shekels, sale: euroSale, selling} = useFlagOffers()
    const entry = useShopPanel((panel) => panel.entry)
    const list = useShopDisplay<HTMLUListElement>("detail", {entry, product: "flag"}, selling)
    const [sale, setSale] = useState<FlagTimeSale>()
    const [failed, setFailed] = useState(false)
    const [attempt, retry] = useState(0)
    const buying = useCoins((coins) => coins.buying)
    const [bought, setBought] = useState<FlagTimeOffer>()
    const [refused, setRefused] = useState<{offer: FlagTimeOffer, why: Refusal}>()

    useEffect(() => {
        if (!coinOffers) return
        let live = true
        setFailed(false)
        backend.readFlagTime().then(
            (read) => { if (live) setSale(read) },
            () => { if (live) setFailed(true) },
        )
        return () => { live = false }
    }, [backend, coinOffers, attempt])

    useEffect(() => {
        if (!bought) return
        const timer = setTimeout(() => setBought(undefined), BOUGHT_MS)
        return () => clearTimeout(timer)
    }, [bought])

    const offers = coinOffers ? sale?.offers ?? [] : []
    const locked = offers.length > 0 && daysPlayed < (sale?.daysPlayed ?? 0)
    // A coin comparison cannot label an entire row when the other offers may have a different best price.
    const best = selling ? undefined : bestValueOf(offers)
    const held = creditsByPeriod(credits)
    const lengths = FLAG_TERMS.filter((period) =>
        offers.some((offer) => offer.period === period) || plans.some(({plan}) => plan === period)
        || shekels.some(({plan}) => plan === period))

    const press = async (offer: FlagTimeOffer) => {
        if (useCoins.getState().buying) return
        const purchase = {...offer, requestId: UUIDv4()}
        useCoins.setState({buying: purchase})
        setBought(undefined)
        setRefused(undefined)
        try {
            const remaining = await backend.buyFlagTime(purchase)
            if (useCoins.getState().buying !== purchase) return // The account changed during the request.
            useCoins.getState().settle(remaining)
            setBought(offer)
            setTimeout(() => useFlagSubmissions.getState().refresh(), COINS_READ_AGAIN_MS)
        } catch (e) {
            if (!(e instanceof PurchaseRefusedError)) console.error("Could not buy flag time", e)
            if (useCoins.getState().buying !== purchase) return
            const why = e instanceof PurchaseRefusedError ? await whyRefused(backend, offer) : "failed"
            if (useCoins.getState().buying === purchase) setRefused({offer, why})
        } finally {
            if (useCoins.getState().buying === purchase) useCoins.setState({buying: undefined})
        }
    }

    const use = () => {
        onUse()
        openShop(entry)
    }

    // Pick the flag first. Only the resulting review can stage a purchase.
    const chooseTime = (plan: Plan) => {
        onUse()
        if (who === "guest" || name.trim()) {
            makeFlag(name, plan, entry)
            return
        }
        useShop.getState().choose(plan)
        const {submissions, held: flags} = useFlagSubmissions.getState()
        const only = onlyPayTarget(submissions, flags)
        const form = useFlagForm.getState()
        if (only?.kind === "submission") form.showPaywall(only.submission, undefined, entry)
        else if (only?.kind === "flag") form.payFor(only.flag, false, entry)
        else openShop(entry)
    }

    return <div className="shop-panel-flag-time">
        {held.length > 0 && <div className="shop-panel-held">
            {held.map(({period, count}) => <div key={period} className="shop-panel-stub">
                <span className="shop-panel-stub-flag" aria-hidden="true"><Art name="flag" size={22}/></span>
                <span className="shop-panel-stub-name">{t("credit.held", {count, time: t(`shop.plan.${period}`)})}</span>
                <button type="button" className="button button-mini button-gold" aria-haspopup="dialog" onClick={use}>
                    {t("shop.useFlagTime")}
                </button>
            </div>)}
        </div>}
        {coinOffers && !sale && (failed
            ? <div className="shop-panel-loading" role="alert">
                {t("shop.world.failure")}
                <button type="button" className="button button-mini button-secondary" onClick={() => retry(attempt + 1)}>
                    {t("common.retry")}
                </button>
            </div>
            : <p className="shop-panel-loading" role="status">{t("common.loading")}</p>)}
        {sale && locked && <div className="well shop-panel-gate">
            <span className="shop-panel-gate-lock" aria-hidden="true"><LockIcon size={16}/></span>
            <span className="shop-panel-gate-line">{t("shop.daysLocked", {count: sale.daysPlayed})}</span>
            <span className="bar shop-panel-gate-bar" aria-hidden="true">
                <span className="bar-fill" style={{width: `${Math.min(100, 100 * daysPlayed / Math.max(1, sale.daysPlayed))}%`}}/>
            </span>
            <span className="shop-panel-gate-count">
                {`${translator().number(daysPlayed)} / ${translator().number(sale.daysPlayed)}`}
            </span>
        </div>}
        <ul ref={list} className="shop-panel-tickets">
            {lengths.map((period) => {
                const time = t(`shop.plan.${period}`)
                const offer = offers.find((on) => on.period === period)
                const classes = ["shop-ticket", period === best && "shop-ticket--best", offer && locked && "shop-ticket--locked"]
                const tokens = shekels.find(({plan}) => plan === period)
                const euros = plans.find(({plan}) => plan === period)
                const paid = tokens ?? (euros && euroSale ? salePriceOf(euros, euroSale) : euros)
                return <li key={period} className={["panel-box", ...classes].filter(Boolean).join(" ")}>
                    <span className="shop-ticket-flag" aria-hidden="true"><Art name="flag" size={26}/></span>
                    <span className="shop-ticket-name">
                        {time}
                        {period === best && <span className="shop-ticket-best">{t("shop.bestValue")}</span>}
                    </span>
                    {tokens ? <span className="shop-ticket-daily">{t("shop.cadence.once")}</span>
                        : euros ? <span className="shop-ticket-daily">{euroSale ? saleCadenceOf(euros) : cadenceOf(euros)}</span>
                        : offer && <span className="shop-ticket-daily"
                                         role="img"
                                         aria-label={t("shop.price.day", {price: t("coin.count", {count: perDayOf(offer)})})}>
                            <span aria-hidden="true">{rich("shop.price.day", {price: <CoinAmount count={perDayOf(offer)}/>})}</span>
                        </span>}
                    <span className="shop-ticket-buttons">
                        {offer && <button type="button"
                                          className="button button-mini button-coins shop-ticket-coins"
                                          aria-label={t("shop.buyFlagTime", {time, price: t("coin.count", {count: offer.price})})}
                                          disabled={locked || balance === undefined || balance < offer.price || buying !== undefined}
                                          onClick={() => void press(offer)}>
                            {bought?.period === period ? t("shop.bought") : <CoinAmount count={offer.price}/>}
                        </button>}
                        {paid && <button type="button"
                                         className={"cost" in paid ? "button button-mini button-shekels shop-ticket-euros" : "button button-mini button-euros shop-ticket-euros"}
                                         aria-label={t("shop.buyFlagTime", {time, price: "cost" in paid
                                             ? t("wallet.count", {count: paid.cost}) : moneyText(paid)})}
                                         aria-haspopup="dialog"
                                         disabled={who === "nobody" && balance === undefined}
                                         onClick={() => chooseTime(period)}>
                            {"cost" in paid ? <ShekelAmount amount={paid.cost}/> : <Money price={paid} className="shop-ticket-money"/>}
                        </button>}
                    </span>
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
