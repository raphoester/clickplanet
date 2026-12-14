import {translator} from "../../i18n/page.ts"

const SHOWN = 3

// The first three grounds, by name, in the page's language.
export function groundsNamed(grounds: readonly string[]): string {
    const t = translator()
    return t.list(grounds.slice(0, SHOWN).map((code) => t.country(code)))
}

// The same list with each name drawn by name(): the language's own commas and "and" stay plain text between them.
export function groundsListed<T>(grounds: readonly string[], name: (country: string) => T): (string | T)[] {
    const t = translator()
    const shown = grounds.slice(0, SHOWN)
    const marks = shown.map((_, i) => String.fromCharCode(0xE000 + i))
    return t.list(marks).split(/([-])/).filter((part) => part !== "").map((part) => {
        const at = marks.indexOf(part)
        return at === -1 ? part : name(t.country(shown[at]))
    })
}
