import {
    matchesSearch as sharedMatchesSearch,
    type Value,
    visibleOptions as sharedVisibleOptions,
} from "@clickplanet/ui/visibleOptions.ts"
import {translator} from "../../i18n/page.ts"

export {foldForSearch, type Value} from "@clickplanet/ui/visibleOptions.ts"

// The shared search, in the page's language.
export function matchesSearch(value: Value, search: string): boolean {
    return sharedMatchesSearch(value, search, translator().locale)
}

export function visibleOptions(values: Value[], selected: Value | undefined, search: string): Value[] {
    return sharedVisibleOptions(values, selected, search, translator().locale)
}
