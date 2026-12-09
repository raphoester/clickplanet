// The text cut at so many letters as a reader counts them, in the page's language.
export function truncate(text: string, max: number, locale?: string): string {
    const units = segment(text, locale)
    if (units.length <= max) return text

    return units.slice(0, max).join("").trimEnd() + "…"
}

let segmenter: {locale: string | undefined, graphemes: Intl.Segmenter} | undefined

function segment(text: string, locale: string | undefined): string[] {
    if (typeof Intl === "undefined" || !("Segmenter" in Intl)) return Array.from(text)
    if (segmenter === undefined || segmenter.locale !== locale) {
        segmenter = {locale, graphemes: new Intl.Segmenter(locale, {granularity: "grapheme"})}
    }
    return Array.from(segmenter.graphemes.segment(text), s => s.segment)
}
