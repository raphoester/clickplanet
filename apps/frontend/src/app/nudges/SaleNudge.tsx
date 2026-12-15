import {CSSProperties, useEffect, useId} from "react"
import {Sale, salePriceOf, saleRuns} from "../../domain/shop.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import Moment from "../moment/Moment.tsx"
import {useNow} from "../season/useNow.ts"
import Money from "../shop/Money.tsx"
import {planName, saleLeftOf, savingLine} from "../shop/prices.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {useShop} from "../shop/shopStore.ts"
import {useShopDisplay} from "../shop/useShopDisplay.ts"
import "../shop/Shop.css"
import "./SaleNudge.css"

export type SaleNudgeProps = {
    sale: Sale
    // To the region's flag's flow.
    onOpen: () => void
    onClose: () => void
}

// The shop's sale, full screen: its cut on a gold tag, the three plans at their sale price, and the time it has left.
export default function SaleNudge({sale, onOpen, onClose}: SaleNudgeProps) {
    const headId = useId()
    const plans = useShop((store) => store.plans)
    const now = useNow()
    const direct = useWallet((state) => state.mode === "direct")
    const runs = direct && saleRuns(sale, now)
    const dialog = useShopDisplay<HTMLDivElement>("exposure", {entry: "flag", product: "flag", promo: true}, runs)

    useModalDialog(dialog, onClose)

    useEffect(() => {
        if (!runs) onClose()
    }, [runs, onClose])

    // A queued nudge can outlive a store mode change.
    if (!direct) return null

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`} as CSSProperties

    return <Moment dialog={dialog}
                   headId={headId}
                   head={t("nudge.sale.head")}
                   labelledBy={headId}
                   className="sale-nudge"
                   style={timing}
                   actions={<button type="button" className="button button-action" onClick={onOpen}>{t("shop.flag.pitch")}</button>}
                   over={<button type="button" className="icon-button sale-nudge-close" aria-label={t("common.close")} onClick={onClose}>
                       <CloseIcon/>
                   </button>}>
        <div className="sale-nudge-burst" aria-hidden="true">
            <div className="moment-rays sale-nudge-rays"/>
            <div className="sale-nudge-tag">
                <span className="sale-nudge-cut">{savingLine(sale.percentOff)}</span>
            </div>
        </div>
        <p className="sale-nudge-line">{t("nudge.sale.line")}</p>
        <ul className="sale-nudge-plans">
            {plans.map((price) => <li key={price.plan} className="sale-nudge-plan">
                <span className="sale-nudge-plan-name">{planName(price.plan)}</span>
                <Money price={price} className="sale-nudge-was" struck/>
                <Money price={salePriceOf(price, sale)} className="sale-nudge-now"/>
            </li>)}
        </ul>
        <p className="sale-nudge-clock" role="timer">
            {rich("nudge.sale.endsIn", {time: <span className="shop-sale-left">{saleLeftOf(sale, now)}</span>})}
        </p>
        <p className="sale-nudge-fine">{t("nudge.sale.firstPayment")}</p>
    </Moment>
}
