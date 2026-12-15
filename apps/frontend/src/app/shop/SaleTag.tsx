import {savingLine} from "./prices.ts"
import {useShopSale} from "./flagOffers.ts"
import "./Shop.css"

// The sale's cut on a door to the shop, while one runs: "-50%".
export default function SaleTag() {
    const sale = useShopSale()
    if (sale === undefined) return null
    return <span className="chip shop-sale-tag" aria-hidden="true">{savingLine(sale.percentOff)}</span>
}
