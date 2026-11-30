import {translator} from "../../i18n/page.ts"

// The first three grounds, by name, in the page's language.
export function groundsNamed(grounds: readonly string[]): string {
    const t = translator()
    return t.list(grounds.slice(0, 3).map((code) => t.country(code)))
}
