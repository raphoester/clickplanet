import {t, translator} from "../../../i18n/page.ts"
import CountryFlag from "../../components/CountryFlag.tsx"

type Props = {
    products: readonly string[]
    selected: string
    onChoose: (id: string) => void
}

// Only registered pack.<country> products reach this shelf. Keep both flags one tap away while
// there are two. A larger catalog gets native scrolling and type-ahead without growing the case.
export function SetPicker({products, selected, onChoose}: Props) {
    if (products.length < 2) return null
    const label = t("collection.sets")
    const country = (id: string) => id.slice("pack.".length)
    if (products.length === 2) return <div className="collection-countries segments segments-quiet" role="group" aria-label={label}>
        {products.map(id => <button key={id} type="button" className="segment" aria-pressed={id === selected} onClick={() => onChoose(id)}>
            <CountryFlag code={country(id)}/>{translator().country(country(id))}
        </button>)}
    </div>
    return <div className="collection-countries segments segments-quiet">
        <CountryFlag code={country(selected)}/>
        <select className="field" aria-label={label} value={selected} onChange={event => onChoose(event.target.value)}>
            {products.map(id => <option key={id} value={id}>{translator().country(country(id))}</option>)}
        </select>
    </div>
}
