import {ReactNode} from "react";
import SharedSelectWithSearch from "@clickplanet/ui/SelectWithSearch.tsx";
import type {Value} from "@clickplanet/ui/visibleOptions.ts";
import CountryFlag from "./CountryFlag.tsx";
import {t, translator} from "../../i18n/page.ts";

type SelectWithSearchProps = {
    // None: the list holds only the values.
    selected?: Value,
    values: Value[],
    onChange: (value: Value) => void
    // Under the list, given the search, unless it matches no value: then what the search found none for, under it.
    footer?: (search: string) => ReactNode
    noMatch?: (search: string) => ReactNode
}

const flagOf = (code: string) => <CountryFlag code={code}/>

// The shared picker, in the page's language and with ClickPlanet's sold flags.
export default function SelectWithSearch(props: SelectWithSearchProps) {
    return <SharedSelectWithSearch {...props}
                                   flag={flagOf}
                                   labels={{search: t("picker.search"), country: t("picker.country")}}
                                   locale={translator().locale}/>
}
