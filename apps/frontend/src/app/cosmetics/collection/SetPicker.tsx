import {t, translator} from "../../../i18n/page.ts"
import CountryFlag from "../../components/CountryFlag.tsx"
import {EmoteArt} from "../art/index.ts"
import {type CosmeticSet, cosmeticSets} from "../cosmeticSets.ts"

type Props = {
    products: readonly string[]
    selected: string
    onChoose: (id: string) => void
}

const sets = new Map<string, CosmeticSet>(Object.values(cosmeticSets).map(set => [set.pack.id, set]))

// Only registered sets reach this shelf. A theme without a country uses its own reaction as a mark.
function choice(id: string) {
    const set = sets.get(id)
    if (!set) return
    return set.country
        ? {id, label: translator().country(set.country), icon: <CountryFlag code={set.country}/>}
        : {id, label: t(set.pack.name), icon: <EmoteArt design={set.emotes.id} reaction={0}/>}
}

export function SetPicker({products, selected, onChoose}: Props) {
    const choices = products.map(choice).filter(choice => choice !== undefined)
    if (choices.length < 2) return null
    const label = t("collection.sets")
    if (choices.length === 2) return <div className="collection-countries segments segments-quiet" role="group" aria-label={label}>
        {choices.map(({id, icon, label}) =>
            <button key={id} type="button" className="segment" aria-pressed={id === selected} onClick={() => onChoose(id)}>
                {icon}{label}
            </button>)}
    </div>
    return <div className="collection-countries segments segments-quiet">
        {choices.find(choice => choice.id === selected)?.icon}
        <select className="field" aria-label={label} value={selected} onChange={event => onChoose(event.target.value)}>
            {choices.map(({id, label}) => <option key={id} value={id}>{label}</option>)}
        </select>
    </div>
}
