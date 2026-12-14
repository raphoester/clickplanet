import type {CheckoutTarget} from "../../domain/shop.ts"
import {t, translator} from "../../i18n/page.ts"
import {ShekelIcon} from "./ShekelArt.tsx"
import {useWallet} from "./walletStore.ts"
import "./ShekelAmount.css"

export function ShekelAmount({amount, signed = false}: {amount: number, signed?: boolean}) {
    return <span className="shekel-amount" role="img" aria-label={t("wallet.count", {count: amount})}>
        <ShekelIcon/>
        <bdi aria-hidden="true">{translator().number(amount, signed ? {signDisplay: "exceptZero"} : undefined)}</bdi>
    </span>
}

type SpendProps = {
    sku: string
    label: string
    target?: CheckoutTarget
    onDelivered?: () => void
    disabled?: boolean
    className?: string
    // A screen's main action is a full button; a price among others a mini one.
    full?: boolean
}

// This button only stages a choice. The buyer confirms the price and the new balance in WalletLayer.
export function SpendButton({sku, label, target, onDelivered, disabled, className, full = false}: SpendProps) {
    const cost = useWallet(state => state.mode === "shekels" ? state.catalog?.prices[sku] : undefined)
    const busy = useWallet(state => state.busy)
    if (!cost) return null
    return <button type="button" className={`button ${full ? "" : "button-mini "}button-shekels shekel-buy ${className ?? ""}`}
                   aria-label={t("wallet.buy", {item: label, amount: t("wallet.count", {count: cost})})}
                   disabled={disabled || busy}
                   onClick={event => {
                       event.currentTarget.focus({preventScroll: true})
                       useWallet.getState().select({sku, label, target, onDelivered})
                   }}>
        <span className="shekel-buy-label">{t("shop.buy")}</span>
        <ShekelAmount amount={cost}/>
    </button>
}
