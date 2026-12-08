import countriesData from "../../static/countries/countries.json";

const names: ReadonlyMap<string, string> = new Map(Object.entries(countriesData as Record<string, string>))

// A flag's country's name, in English, as ClickPlanet's countries.json writes it; the code for a flag it lacks.
export function countryName(code: string): string {
    return names.get(code) ?? code.toUpperCase()
}

// ClickPlanet's own English names, for the codes CLDR names in a way that reads badly ("Congo - Kinshasa").
const OWN_NAMES: ReadonlyMap<string, string> = new Map([
    ["xk", "Kosovo"], ["cd", "DR Congo"], ["cg", "Congo"], ["sx", "Sint Maarten"], ["va", "Vatican"],
])
// "UK", "St.": a short name that is an abbreviation reads worse than the long one.
const ABBREVIATED = /^[A-Z]{2,3}$|\./u
// "Congo - Kinshasa", "Myanmar (Burma)": one name that says two.
const TWO_PLACES = /\(| [-–] /u
const SHORT = new Intl.DisplayNames(["en"], {type: "region", style: "short", fallback: "none"})
const LONG = new Intl.DisplayNames(["en"], {type: "region", style: "long", fallback: "none"})

// A flag's country's whole name, as ClickPlanet's chat line says it (its translator's `country`), where the catalogue
// cuts a long one ("Liechtenst...").
export function fullCountryName(code: string): string {
    const own = OWN_NAMES.get(code)
    if (own !== undefined) return own
    const region = code.toUpperCase()
    const named = (style: Intl.DisplayNames) => {
        try {
            const name = style.of(region)
            return name === region ? undefined : name
        } catch {
            return undefined
        }
    }
    const short = named(SHORT)
    if (short !== undefined && !ABBREVIATED.test(short) && !TWO_PLACES.test(short)) return short
    const long = named(LONG)
    if (long === undefined) return region
    return TWO_PLACES.test(long) ? long.replace(/\s*\([^)]*\)/g, "") : long
}
