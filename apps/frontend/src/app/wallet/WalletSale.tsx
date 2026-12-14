import type {ShekelSale} from "../../domain/wallet.ts"
import {rich} from "../../i18n/rich.tsx"
import {useNow} from "../season/useNow.ts"
import {saleLeftOf, savingLine} from "../shop/prices.ts"
import {saleTitle} from "./walletLabels.ts"

export default function WalletSale({sale}: {sale: ShekelSale}) {
    const now = useNow()
    return <p className="wallet-sale" role="timer">
        {rich("wallet.sale", {
            sale: <strong className="wallet-sale-name">{saleTitle(sale.name)}</strong>,
            percent: <bdi className="wallet-sale-cut">{savingLine(sale.percentOff)}</bdi>,
            time: <span className="shop-sale-left">{saleLeftOf(sale, now)}</span>,
        })}
    </p>
}
