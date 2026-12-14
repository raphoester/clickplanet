import "./EuroPrice.css"

// A price in the display face with its currency's sign in the text face: the display face's euro reads as a "c". The
// price comes formatted for the reader's language, so the sign may stand before or after the digits.
export default function EuroPrice({text}: {text: string}) {
    return <>{text.split(/(\p{Sc})/u).map((part, i) =>
        /^\p{Sc}$/u.test(part) ? <CurrencySign key={i} sign={part}/> : part)}</>
}

export function CurrencySign({sign}: {sign: string}) {
    return <span className="shop-currency">{sign}</span>
}
