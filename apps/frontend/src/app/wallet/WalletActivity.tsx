import {CheckIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import type {TopUp, WalletActivity, WalletState} from "../../domain/wallet.ts"
import {t, translator} from "../../i18n/page.ts"
import type {Key} from "../../i18n/translator.ts"
import RepairOffer from "../streak/RepairOffer.tsx"
import {ShekelAmount} from "./ShekelAmount.tsx"
import {euros, productName} from "./walletLabels.ts"
import {useWallet} from "./walletStore.ts"

const status = {
    pending: "collection.pending",
    processing: "wallet.processing",
    paid: "wallet.paid",
    expired: "wallet.expired",
    failed: "wallet.failed",
    reversed: "collection.refunded",
    delivered: "wallet.delivered",
    refunded: "wallet.refunded",
    unknown: "wallet.unknown",
} as const satisfies Record<WalletState, Key>

function unresolved(state: WalletState) {
    return state === "pending" || state === "processing" || state === "unknown"
}

function Refund({order}: {order: TopUp | WalletActivity}) {
    if (!order.refundedCents) return null
    return <p className="wallet-refund">
        <span>{t("shop.refunds")}</span>
        <ShekelAmount amount={order.revokedShekels ? -order.revokedShekels : 0}/>
        <bdi>{euros(order.refundedCents)}</bdi>
    </p>
}

// The activity feed is already net. A top-up receipt carries the original quote for
// matching the checkout, plus the exact reversal amounts calculated by the server.
function TopUpAmounts({order}: {order: TopUp}) {
    const refunded = order.refundedCents ?? 0
    const revoked = order.revokedShekels ?? 0
    return <>
        {refunded > 0 && <span className="wallet-net">{t("wallet.net")}</span>}
        <ShekelAmount amount={order.quantity - revoked} signed={order.state === "paid"}/>
        <bdi className="shop-currency">{euros(order.cents - refunded)}</bdi>
    </>
}

export function WalletHistory() {
    const {activity, check, loading, busy} = useWallet()
    if (!activity.length) return <p role="status">{t(loading ? "common.loading" : "wallet.empty")}</p>
    return <ul className="wallet-log">
        {activity.map(item => {
            const {id, sku, at, cents, delta, state} = item
            const gift = sku === "wallet.gift"
            // An exact top-up also carries the item's SKU. A fully reversed payment can net to zero.
            const topUp = cents > 0 || !sku || state === "reversed"
            return <li key={id} className="panel-box">
                <div>
                    <strong>{gift ? t("wallet.gift") : topUp ? t("wallet.topUp") : productName(sku)}</strong>
                    <span>{t(gift ? "wallet.paid" : status[state])}</span>
                    {at > 0 && <time>{translator().dateTime(at, {dateStyle: "medium", timeStyle: "short"})}</time>}
                </div>
                <div className="wallet-log-amount">
                    {topUp && !!item.refundedCents && <span className="wallet-net">{t("wallet.net")}</span>}
                    {state === "refunded"
                        ? !!item.returnedShekels && <ShekelAmount amount={item.returnedShekels}/>
                        : <ShekelAmount amount={delta} signed/>}
                    {topUp && <bdi>{euros(cents)}</bdi>}
                </div>
                {topUp && <Refund order={item}/>}
                {unresolved(state) && <button className="button button-mini button-secondary" type="button"
                                              disabled={busy} onClick={() => check(item)}>
                    {t("collection.checkStatus")}
                </button>}
            </li>
        })}
    </ul>
}

// A return URL can only explain why the player is back. Only the buyer's verified order
// can say whether they paid, received the item or got their Shekels back.
export function WalletResult() {
    const {topUp, spend, selection, busy, error, cancelled, canRetry, retry, close, mode, select, catalog} = useWallet()
    const receipt = topUp ?? spend
    const state = receipt?.state ?? "unknown"
    const granted = state === "paid" || state === "delivered"
    const cost = selection && catalog?.prices[selection.sku]
    if (busy && !receipt) return <p role="status">{t("common.loading")}</p>
    return <>
        {error ? <p role="alert">{t(error === "unconfirmed" ? "wallet.unconfirmed" : "collection.unavailable")}</p> :
            <h3 className="wallet-status" role="status">
                {granted && <CheckIcon size={28}/>}
                {unresolved(state) && <Art name="clock" size={28}/>}
                {t(spend?.sku === "repair" && state === "delivered" ? "streak.moment.frozen" : status[state])}
            </h3>}
        {receipt && <>
            <div className="wallet-order">
                {topUp && <TopUpAmounts order={topUp}/>}
                {spend && <>
                    <strong className="wallet-product">{productName(spend.sku)}</strong>
                    <ShekelAmount amount={spend.cost}/>
                </>}
            </div>
            {topUp && <Refund order={topUp}/>}
            <div className="wallet-math">
                <div>{t("wallet.balance")}<ShekelAmount amount={receipt.balance}/></div>
            </div>
            <bdi className="wallet-receipt-id">{receipt.id}</bdi>
        </>}
        {unresolved(state) && !error && topUp && <p>
            {t(cancelled ? "wallet.cancelled" : state === "unknown" ? "wallet.unconfirmed" : "news.shop.pending")}
        </p>}
        {canRetry && <button type="button" className="button button-secondary" disabled={busy} onClick={retry}>
            {t("collection.checkStatus")}
        </button>}
        {mode === "shekels" && !error && state === "paid" && topUp && topUp.liveMode === catalog?.liveMode &&
            (!topUp.sku || topUp.sku === "repair"
                ? <RepairOffer receipt={topUp}/>
                : selection && selection.sku === topUp.sku && !!cost &&
                    <button type="button" className="button button-shekels wallet-review-item" onClick={() => select(selection)}>
                        <bdi>{selection.label}</bdi> <ShekelAmount amount={cost}/>
                    </button>)}
        <button type="button" className="button button-action" onClick={close}>{t("common.ok")}</button>
    </>
}
