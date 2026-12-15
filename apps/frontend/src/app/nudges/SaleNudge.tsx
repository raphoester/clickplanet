import {CSSProperties, useEffect, useId} from "react"
import {Sale, salePriceOf, saleRuns} from "../../domain/shop.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import type {WalletPack} from "../../domain/wallet.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import EuroPrice from "../components/EuroPrice.tsx"
import Moment from "../moment/Moment.tsx"
import {useNow} from "../season/useNow.ts"
import Money from "../shop/Money.tsx"
import {planName, saleLeftOf, savingLine} from "../shop/prices.ts"
import {useShekelSale} from "../shop/flagOffers.ts"
import {ShekelAmount} from "../wallet/ShekelAmount.tsx"
import {ShekelPile} from "../wallet/ShekelArt.tsx"
import WasEuros from "../wallet/WasEuros.tsx"
import {euros, eurosAlone, saleTitle} from "../wallet/walletLabels.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {useShop} from "../shop/shopStore.ts"
import {useShopDisplay} from "../shop/useShopDisplay.ts"
import "../shop/Shop.css"
import "./SaleNudge.css"

export type SaleNudgeProps = {
    sale: Sale
    // To the region's flag's flow, or to the Shekel packs.
    onOpen: () => void
    onClose: () => void
}

// The packs the poster shows: the small, the middle and the big one a player fills up with.
const POSTER_PACKS = [125, 350, 1000]

// The shop's sale, full screen: its cut on a pink tag, a few offers at their sale price, and the time it has left. In
// direct mode the offers are the flag's plans; in wallet mode the Shekel packs.
export default function SaleNudge({sale, onOpen, onClose}: SaleNudgeProps) {
    const headId = useId()
    const now = useNow()
    const mode = useWallet((state) => state.mode)
    const shekelSale = useShekelSale()
    const packs = useWallet((state) => state.catalog?.packs)
    const shekels = mode === "shekels" && shekelSale !== undefined
    const runs = (mode === "direct" || shekels) && saleRuns(sale, now)
    const dialog = useShopDisplay<HTMLDivElement>("exposure", {entry: "flag", product: "flag", promo: true}, runs && !shekels)

    useModalDialog(dialog, onClose)

    useEffect(() => {
        if (!runs) onClose()
    }, [runs, onClose])

    // A queued nudge can outlive a store mode change or the sale's end.
    if (!runs) return null

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`} as CSSProperties
    const posters = shekels ? (packs ?? []).flatMap((pack, tier) =>
        POSTER_PACKS.includes(pack.quantity) && pack.listCents !== undefined ? [{pack, tier}] : []) : []
    // The longest price sizes them all, so the three cards' rows share their lines.
    const priceChars = Math.max(...posters.map(({pack}) => eurosAlone(pack.cents).text.length))

    return <Moment dialog={dialog}
                   headId={headId}
                   head={shekels ? saleTitle(shekelSale.name) : t("nudge.sale.head")}
                   labelledBy={headId}
                   className={shekels ? "sale-nudge sale-nudge--shekels" : "sale-nudge"}
                   style={timing}
                   actions={<button type="button" className="button button-action" onClick={onOpen}>
                       {t(shekels ? "wallet.open" : "shop.flag.pitch")}
                   </button>}
                   over={<button type="button" className="icon-button sale-nudge-close" aria-label={t("common.close")} onClick={onClose}>
                       <CloseIcon/>
                   </button>}>
        {shekels ? <div className="sale-nudge-poster">
            <CutTag percentOff={sale.percentOff}/>
            <p className="sale-nudge-line">{t("nudge.shekelSale.line")}</p>
            <ul className="sale-nudge-plans sale-nudge-packs" style={{"--price-chars": priceChars} as CSSProperties}>
                {posters.map(({pack, tier}) => <ShekelPoster key={pack.quantity} pack={pack} tier={tier}/>)}
            </ul>
            <SaleClock sale={sale} now={now}/>
        </div> : <>
            <CutTag percentOff={sale.percentOff}/>
            <p className="sale-nudge-line">{t("nudge.sale.line")}</p>
            <FlagPlans sale={sale}/>
            <SaleClock sale={sale} now={now}/>
            <p className="sale-nudge-fine">{t("nudge.sale.firstPayment")}</p>
        </>}
    </Moment>
}

function CutTag({percentOff}: {percentOff: number}) {
    return <div className="sale-nudge-burst" aria-hidden="true">
        <div className="moment-rays sale-nudge-rays"/>
        <div className="sale-nudge-tag">
            <span className="sale-nudge-cut">{savingLine(percentOff)}</span>
        </div>
    </div>
}

function SaleClock({sale, now}: {sale: Sale, now: number}) {
    return <p className="sale-nudge-clock" role="timer">
        {rich("nudge.sale.endsIn", {time: <span className="shop-sale-left">{saleLeftOf(sale, now)}</span>})}
    </p>
}

function FlagPlans({sale}: {sale: Sale}) {
    const plans = useShop((store) => store.plans)
    return <ul className="sale-nudge-plans">
        {plans.map((price) => <li key={price.plan} className="sale-nudge-plan">
            <span className="sale-nudge-plan-name">{planName(price.plan)}</span>
            <Money price={price} className="sale-nudge-was" struck/>
            <Money price={salePriceOf(price, sale)} className="sale-nudge-now"/>
        </li>)}
    </ul>
}

function ShekelPoster({pack, tier}: {pack: WalletPack, tier: number}) {
    const price = eurosAlone(pack.cents)
    return <li className="sale-nudge-plan sale-nudge-pack halftone"
               aria-label={t("wallet.add", {amount: t("wallet.count", {count: pack.quantity}), price: euros(pack.cents)})}>
        <ShekelPile tier={tier}/>
        <span className="sale-nudge-pack-count" aria-hidden="true"><ShekelAmount amount={pack.quantity}/></span>
        {pack.listCents !== undefined && <WasEuros cents={pack.listCents} className="sale-nudge-was"/>}
        <bdi className="sale-nudge-now" aria-hidden="true" dir={price.dir}>
            <EuroPrice text={price.text}/>
        </bdi>
    </li>
}
