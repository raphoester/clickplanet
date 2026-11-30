export const LANGUAGES = [
    "en", "fr", "de", "tr", "pt-BR", "pl", "id", "es", "cs",
    "ru", "bg", "sv", "hu", "ar", "hi", "vi", "ms", "zh-Hans", "ja",
] as const

export type Language = typeof LANGUAGES[number]

export const SOURCE_LANGUAGE: Language = "en"

// Slovak players read Czech; every Portuguese, Spanish and Chinese reads the one we have.
const BY_PRIMARY: Readonly<Record<string, Language>> = {
    en: "en",
    fr: "fr",
    de: "de",
    tr: "tr",
    pt: "pt-BR",
    pl: "pl",
    id: "id",
    es: "es",
    cs: "cs",
    sk: "cs",
    ru: "ru",
    bg: "bg",
    sv: "sv",
    hu: "hu",
    ar: "ar",
    hi: "hi",
    vi: "vi",
    ms: "ms",
    zh: "zh-Hans",
    ja: "ja",
}

const RIGHT_TO_LEFT: ReadonlySet<Language> = new Set(["ar"])

export function directionOf(language: Language): "ltr" | "rtl" {
    return RIGHT_TO_LEFT.has(language) ? "rtl" : "ltr"
}

export function languageOf(tag: string | null | undefined): Language | undefined {
    if (!tag) return undefined
    let primary: string
    try {
        primary = new Intl.Locale(tag).language
    } catch {
        return undefined
    }
    return BY_PRIMARY[primary]
}

export function isLanguage(value: string | null): value is Language {
    return (LANGUAGES as readonly (string | null)[]).includes(value)
}

export type LanguageHints = {
    // The player's own pick in the settings.
    picked: string | null
    // navigator.languages, the player's order.
    browser: readonly string[]
}

export function chooseLanguage({picked, browser}: LanguageHints): Language {
    if (isLanguage(picked)) return picked
    for (const tag of browser) {
        const language = languageOf(tag)
        if (language) return language
    }
    return SOURCE_LANGUAGE
}

export type ChosenLanguage = {
    language: Language
    picked: boolean
}

// The language chosen, not the one that loaded: a file that failed to load does not change the player's choice.
export function chosenLanguage(hints: LanguageHints): ChosenLanguage {
    return {language: chooseLanguage(hints), picked: isLanguage(hints.picked)}
}

// The server keeps a pick over the browser's language, so the page never tells it the browser's over a pick.
export function languageToTell(
    page: ChosenLanguage,
    kept: {readonly language: string, readonly picked: boolean} | undefined,
): ChosenLanguage | undefined {
    if (kept === undefined) return page
    if (kept.picked && !page.picked) return undefined
    if (kept.language === page.language && kept.picked === page.picked) return undefined
    return page
}

// A language's own name, as its speakers write it: "Deutsch", "Čeština".
export function nativeNameOf(language: Language): string {
    const name = new Intl.DisplayNames([language], {type: "language"}).of(language) ?? language
    return name.charAt(0).toLocaleUpperCase(language) + name.slice(1)
}
