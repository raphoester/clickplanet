import {Translator} from "../../i18n/translator.ts"
import {FLAG_SLOT, PushWords} from "../../sw/alertText.ts"

// The words the service worker writes an alert with, in the page's language, for every flag the page knows.
export function pushWordsOf(translator: Translator, codes: readonly string[]): PushWords {
    const flags: Record<string, {name: string, in: string}> = {}
    for (const code of codes) {
        flags[code] = {name: translator.country(code), in: translator.countryIn(code, FLAG_SLOT).join("")}
    }
    return {
        locale: translator.locale,
        title: translator.line("alerts.underAttack"),
        body: translator.line("alerts.pushAlert.body"),
        bodyNowhere: translator.line("alerts.pushAlert.bodyNowhere"),
        flags,
    }
}
