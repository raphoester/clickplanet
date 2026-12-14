import {CurrencySign} from "../components/EuroPrice.tsx"
import {euros} from "./walletLabels.ts"
import "../shop/Shop.css"

// A list price no longer asked. The line crosses the digits alone: through the euro's bars it reads as a "£".
export default function WasEuros({cents, className}: {cents: number, className?: string}) {
    return <bdi className={className}>{euros(cents).split(/(\p{Sc})/u).map((part, i) => {
        if (/^\p{Sc}$/u.test(part)) return <CurrencySign key={i} sign={part}/>
        return part.trim() ? <s key={i} className="shop-struck">{part}</s> : part
    })}</bdi>
}
