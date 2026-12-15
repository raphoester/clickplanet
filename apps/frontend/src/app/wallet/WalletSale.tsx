import {useRef} from "react"
import type {ShekelSale} from "../../domain/wallet.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import {useSteadyWidth} from "../battle/steadyWidth.ts"
import {useNow} from "../season/useNow.ts"
import {saleLeftOf, savingLine} from "../shop/prices.ts"
import {saleTitle} from "./walletLabels.ts"

export default function WalletSale({sale}: {sale: ShekelSale}) {
    const now = useNow()
    const clock = useRef<HTMLSpanElement>(null)
    const left = t("nudge.sale.endsIn", {time: saleLeftOf(sale, now)})
    useSteadyWidth(clock, left)
    return <div className="wallet-sale">
        <p className="wallet-sale-line">
            {rich("wallet.sale", {
                sale: <strong className="wallet-sale-name">{saleTitle(sale.name)}</strong>,
                percent: <bdi className="wallet-sale-cut">{savingLine(sale.percentOff)}</bdi>,
            })}
        </p>
        <p className="wallet-sale-clock" role="timer"><span ref={clock}>{left}</span></p>
    </div>
}
