import {type CSSProperties, type ReactNode, useId, useState} from "react"
import {methodsForQuote, samePack, shortfall, type Pack, type WalletCatalog, type WalletPaymentMethod} from "../../domain/wallet.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import RepairOffer from "../streak/RepairOffer.tsx"
import "../shop/Shop.css"
import {ShekelAmount} from "./ShekelAmount.tsx"
import {ShekelPile} from "./ShekelArt.tsx"
import {canFundRepair, useWallet, type WalletStore} from "./walletStore.ts"
import {euros, eurosAlone} from "./walletLabels.ts"
import EuroPrice from "../components/EuroPrice.tsx"
import WasEuros from "./WasEuros.tsx"
import "./WalletReview.css"

type CatalogProps = {catalog: WalletCatalog}

// Compare the cost of the same quantity at the smallest pack's rate. The euro
// total always comes directly from the offer, never from a displayed unit rate.
function packRates({quantity, cents}: Pack, {packs, referenceUnitCents}: WalletCatalog) {
    const price = translator().number(cents / (100 * quantity), {style: "currency", currency: "EUR", maximumFractionDigits: 3})
    const reference = referenceUnitCents * quantity
    const saving = (reference - cents) / reference
    const comparison = saving > 0 ? t("wallet.unitSaving", {
        percent: translator().number(saving, {style: "percent"}), count: translator().number(packs[0].quantity),
    }) : undefined
    return {unitPrice: t("wallet.unitPrice", {price}), comparison, saving}
}

// The packs are fat cards, two across on a phone. The biggest pack is the one hero card of the store: the prism round
// it and the rays behind its pile.
export function WalletPacks({catalog, disabled}: CatalogProps & {disabled: boolean}) {
    const {choose, busy, loading} = useWallet()
    const id = useId()
    const last = catalog.packs.length - 1
    return <div className="wallet-packs">
        {catalog.packs.map((pack, tier) => {
            const {quantity, cents} = pack
            const count = translator().number(quantity)
            const {unitPrice, comparison, saving} = packRates(pack, catalog)
            const cut = catalog.sale ? translator().number(-catalog.sale.percentOff / 100, {style: "percent"})
                : comparison && translator().number(-saving, {style: "percent"})
            const rateId = id + tier
            const comparisonId = rateId + "-comparison"
            const hero = last > 0 && tier === last
            const price = eurosAlone(cents)
            const card = <button type="button" key={quantity}
                                 className={hero ? "prism-in wallet-pack wallet-pack--hero" : "panel-box halftone wallet-pack"}
                                 disabled={disabled || busy || loading}
                                 aria-label={t("wallet.add", {amount: t("wallet.count", {count: quantity}), price: euros(cents)})}
                                 aria-describedby={comparison && !catalog.sale ? `${rateId} ${comparisonId}` : rateId}
                                 onClick={() => choose(pack)}>
                {hero && <span className="wallet-pack-rays" aria-hidden="true"/>}
                <ShekelPile tier={tier}/>
                <span className="wallet-pack-info">
                    <span className="wallet-pack-fit">
                        <bdi className="display display-m wallet-pack-count"
                             style={{"--count-chars": count.length} as CSSProperties}>{count}</bdi>
                    </span>
                    <span className="wallet-pack-rate">
                        <span id={rateId}>{unitPrice}</span>
                        {cut && <bdi className={catalog.sale ? "burst wallet-pack-saving wallet-pack-sale" : "burst wallet-pack-saving"}
                                     aria-hidden="true">{cut}</bdi>}
                        {comparison && !catalog.sale && <span id={comparisonId} className="sr-only">{comparison}</span>}
                    </span>
                    {pack.listCents !== undefined && <WasEuros cents={pack.listCents} className="wallet-pack-was"/>}
                    <bdi className="button button-euros wallet-pack-price" dir={price.dir}
                         style={{"--price-chars": price.text.length} as CSSProperties}>
                        <span><EuroPrice text={price.text}/></span>
                    </bdi>
                </span>
            </button>
            return hero ? <div className="prism wallet-pack-prism" key={quantity}>{card}</div> : card
        })}
    </div>
}

export function WalletReview() {
    const review = useWallet()
    const {catalog, dialog, quote, exact, selection, balance, linked, back, choose, busy, loading} = review
    const {target, sku, label, art, repairDay} = selection ?? {}
    const waiting = useFlagSubmissions(state => target?.kind === "submission"
        && state.submissions.some(item => item.id === target.id && item.state === "waiting"))
    if (!catalog || balance === undefined || !linked) return <p role="status">{t("common.loading")}</p>
    const cost = sku ? catalog.prices[sku] : undefined
    const disabled = busy || loading
    const repair = sku === "repair" ? review.repair : undefined
    if (sku === "repair" && review.repairLoading) return <p role="status">{t("common.loading")}</p>
    if (sku === "repair" && review.repairError) return <RepairOffer/>
    if (sku === "repair" && (!repair || repair.lostOn !== repairDay || repair.expiresAt <= Date.now())) {
        return <p role="alert">{t("streak.repair.expired")}</p>
    }
    if (repair && cost && balance < cost) {
        const funding = review.activity.find(item => item.sku === "repair" && item.cents > 0 && item.state === "processing"
            && new Date(item.at).toISOString().slice(0, 10) === repair.lostOn)
        if (funding) return <>
            <p role="status">{t("news.shop.pending")}</p>
            <button type="button" className="button button-secondary" disabled={disabled} onClick={() => review.check(funding)}>
                {t("collection.checkStatus")}
            </button>
        </>
    }

    if (dialog === "topUp" && quote) {
        if (catalog.topUpsPaused) return <p role="status">{t("wallet.paused")}</p>
        if (!canFundRepair(repairDay)) return <button type="button" className="button button-secondary" onClick={review.open}>
            {t("wallet.packs")}
        </button>
        const current = exact ? cost && samePack(quote, shortfall(catalog, cost, balance))
            : catalog.packs.some(pack => samePack(pack, quote))
        if (!current) return <p role="alert">{t("shop.refusal.priceChanged")}</p>
        const after = balance + quote.quantity
        const tier = catalog.packs.filter(pack => pack.quantity < quote.quantity).length
        const rates = exact ? undefined : packRates(quote, catalog)
        const listCents = exact ? undefined : catalog.packs.find(pack => samePack(pack, quote))?.listCents
        const offered = methodsForQuote(catalog, quote, exact)
        return <>
            <div className="wallet-order">
                <ShekelPile tier={tier}/>
                <strong className="wallet-order-price">
                    <ShekelAmount amount={quote.quantity} signed/>
                    <bdi>{listCents !== undefined && <><WasEuros cents={listCents} className="wallet-order-was"/> </>}{euros(quote.cents)}</bdi>
                    {rates && <span className="wallet-pack-rate">{rates.unitPrice}</span>}
                </strong>
            </div>
            <Balance now={balance} after={after}/>
            {rates?.comparison && !catalog.sale && <p>{rates.comparison}</p>}
            {offered.length > 1 && <fieldset className="wallet-methods">
                <legend>{t("wallet.paymentMethod")}</legend>
                {offered.map(method => <label key={method} className={review.method === method ? "is-selected" : ""}>
                    <input type="radio" name="wallet-method" value={method} checked={review.method === method}
                           disabled={disabled} onChange={() => review.chooseMethod(method)}/>
                    <MethodIcon method={method}/>
                    {t(METHOD_LABELS[method])}
                </label>)}
            </fieldset>}
            {exact && cost !== undefined && label && <p className="wallet-left">
                <span>{t("wallet.left", {item: label})}</span>
                <ShekelAmount amount={after - cost}/>
            </p>}
            <p>{t(repair ? "streak.repair.funding" : "wallet.separate")}</p>
            <Confirm key={JSON.stringify([catalog.liveMode, balance, quote, sku, target, repairDay, exact, cost, review.method])}
                     review={review} pack={quote} disabled={disabled}/>
        </>
    }

    if (!cost || !label) return <p role="alert">{t("collection.unavailable")}</p>
    const missing = cost - balance
    const pack = canFundRepair(repairDay) && shortfall(catalog, cost, balance)
    return <>
        <div className="wallet-order">
            {art && <span className="wallet-product-art halftone" aria-hidden="true">{art}</span>}
            <strong className="wallet-product"><bdi>{repair ?
                t("streak.repair.action", {days: translator().number(repair.days)}) : label}</bdi></strong>
            <strong className="wallet-order-price"><ShekelAmount amount={cost}/></strong>
        </div>
        <Balance now={balance} after={missing <= 0 ? balance - cost : undefined}/>
        {missing > 0 ? <>
            <p className="wallet-short">{rich("wallet.short", {amount: <ShekelAmount amount={missing}/>})}</p>
            {catalog.topUpsPaused ? <p role="status">{t("wallet.paused")}</p> : <>
                {pack && <button type="button" className="button button-euros wallet-top-up" disabled={disabled}
                                 onClick={() => choose(pack, true)}>
                    <span>{t("wallet.topUp")}</span>{" "}
                    <ShekelAmount amount={pack.quantity}/>{" "}
                    <bdi className="wallet-top-up-price"><EuroPrice text={euros(pack.cents)}/></bdi>
                </button>}
                <button type="button" className="wallet-history-button" disabled={disabled} onClick={back}>
                    {t("wallet.packs")}
                </button>
            </>}
        </> : <>
            {!repair && <p>{t(waiting ? "shop.flag.review" : "collection.once")}</p>}
            <Confirm key={JSON.stringify([catalog.liveMode, balance, cost, sku, target, repairDay, waiting])}
                     review={review} cost={cost} disabled={disabled}/>
        </>}
    </>
}

const METHOD_LABELS = {
    card: "wallet.card", paysafecard: "wallet.paysafecard", phoneCredit: "wallet.phoneCredit", epin: "wallet.epin",
} as const satisfies Record<WalletPaymentMethod, string>

const METHOD_ICONS = {
    card: <><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 10h18M7 15h4"/></>,
    paysafecard: <><path d="M5 3h10l4 4v14H5z"/><path d="M14 3v5h5M8 12h8M8 16h8"/></>,
    phoneCredit: <><rect x="7" y="2.5" width="10" height="19" rx="2"/><path d="M10 5h4M11 18.5h2"/></>,
    epin: <><path d="M3 7h18v3a2 2 0 0 0 0 4v3H3v-3a2 2 0 0 0 0-4z"/><path d="M8 12h8"/></>,
} satisfies Record<WalletPaymentMethod, ReactNode>

function MethodIcon({method}: {method: WalletPaymentMethod}) {
    return <svg className={`wallet-method-icon wallet-method-icon--${method}`} viewBox="0 0 24 24" aria-hidden="true">
        {METHOD_ICONS[method]}
    </svg>
}

function Balance({now, after}: {now: number, after?: number}) {
    return <div className="wallet-math">
        <div>{t("wallet.balance")}<ShekelAmount amount={now}/></div>
        {after !== undefined && <div>{t("wallet.after")}<ShekelAmount amount={after}/></div>}
    </div>
}

type Terms = {pack: Pack, cost?: never} | {pack?: never, cost: number}

// Consent belongs to the reviewed terms only. Reopening, a change in price, a different
// target or even a change in when flag time starts remounts this control unchecked.
function Confirm({pack, cost, review, disabled}: Terms & {review: WalletStore, disabled: boolean}) {
    const [agreed, setAgreed] = useState(false)
    const livePayment = pack && review.catalog?.liveMode
    return <>
        {pack && review.method !== "card" && <p>{t("wallet.xsollaSeller")}</p>}
        {livePayment && <p className="shop-legal">
            <a href="/sale#shekels" target="_blank" rel="noopener noreferrer">{t("shop.sale")}</a>
            <a href="/refunds#shekels" target="_blank" rel="noopener noreferrer">{t("shop.refunds")}</a>
        </p>}
        <label className="shop-consent">
            <input type="checkbox" className="check" checked={agreed} disabled={disabled} onChange={event => setAgreed(event.target.checked)}/>
            <span>{livePayment ? rich("wallet.payNow", {
                price: <bdi>{euros(pack.cents)}</bdi>,
                amount: <bdi className="wallet-consent-shekels">{t("wallet.count", {count: pack.quantity})}</bdi>,
            }) : t(pack ? "wallet.addNow" : "wallet.spendNow")}</span>
        </label>
        <button type="button" className={pack ? "button button-euros" : "button button-shekels"} disabled={disabled || !agreed}
                onClick={() => {
                    if (disabled || !agreed) return
                    setAgreed(false)
                    review.confirm(review)
                }}>
            {pack ? rich("shop.payPrice", {price: <bdi><EuroPrice text={euros(pack.cents)}/></bdi>})
                : rich("wallet.spend", {amount: <ShekelAmount amount={cost}/>})}
        </button>
    </>
}
