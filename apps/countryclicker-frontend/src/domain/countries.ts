import countriesData from "../../static/countries/countries.json";

const names: ReadonlyMap<string, string> = new Map(Object.entries(countriesData as Record<string, string>))

// A flag's country's name, in English, as ClickPlanet's countries.json writes it; the code for a flag it lacks.
export function countryName(code: string): string {
    return names.get(code) ?? code.toUpperCase()
}
