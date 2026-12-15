import type {ReactNode} from "react"
import {t} from "../../i18n/page.ts"
import {SpendButton} from "../wallet/ShekelAmount.tsx"
import {useWallet} from "../wallet/walletStore.ts"
import FreezeIcon from "./FreezeIcon.tsx"
import {fits, freezeBusyNow, type FreezeStock, useFreezeControls} from "./freezeStore.ts"
import "./FreezeOffer.css"

type Props = {
    stock?: FreezeStock
    retry?: () => void
    children?: ReactNode
}

// One freeze in either currency. Only the shop has coin offers. Guests may open the wallet's sign-in.
export default function FreezeOffer({stock, retry, children}: Props) {
    const linked = useWallet(state => state.linked)
    const {busy, pending, checking, settling} = useFreezeControls()
    const available = fits(stock, 1)
    const canBuy = available ?? !linked
    const label = t("freeze.item")

    return <div className="panel-box halftone freeze-offer">
        <div className="freeze-offer-item">
            <span className="freeze-offer-art" aria-hidden="true"><FreezeIcon size={66}/></span>
            <div className="freeze-offer-copy">
                <strong className="display">{label}</strong>
                <span>{t("freeze.protection")}</span>
                {stock && <span className="freeze-offer-left">{t("streak.freezes.left", {count: stock.freezesHeld})}</span>}
            </div>
        </div>
        <div className="freeze-offer-actions">
            {settling && <span role="status">{t("wallet.processing")}</span>}
            {pending && <button type="button" className="button button-mini button-secondary"
                                disabled={checking} onClick={() => useWallet.getState().retry()}>
                {t("collection.checkStatus")}
            </button>}
            {available === false && <span role="status">{t("freeze.full")}</span>}
            {retry && <button type="button" className="button button-mini button-secondary" onClick={retry}>
                {t("common.retry")}
            </button>}
            <div className="freeze-offer-prices" onClickCapture={event => {
                if (freezeBusyNow()) event.stopPropagation()
            }}>
                {children}
                <SpendButton sku="freeze" label={label} disabled={busy || !canBuy}/>
            </div>
        </div>
    </div>
}
