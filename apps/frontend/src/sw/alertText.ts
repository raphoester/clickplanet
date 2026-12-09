import {formatMessage, parseMessage, Speech} from "../i18n/message.ts"
import type {AttackAlert} from "../domain/pushAlert.ts"

// What the service worker needs to write an alert in the page's language, as the page last wrote it: the raw lines,
// and each flag's name and "in" phrase ("au {flag} Brésil") in that language. The worker has no catalogue of its own.
export type PushWords = {
    locale: string
    // "{flag} is under attack"
    title: string
    // "{attacker} took {tiles, plural, …} {where}"
    body: string
    // The same, with no ground named.
    bodyNowhere: string
    flags: Readonly<Record<string, {name: string, in: string}>>
}

export const FLAG_SLOT = "{flag}"

// Where the page leaves the worker its words: a cache both read, which outlives the page and the worker.
export const WORDS_CACHE = "clickplanet-push"
export const WORDS_PATH = "/push-words.json"

// 🇫🇷 for "fr": a flag of two letters is a country's, and its emoji is its two regional indicators. A sold flag has
// none.
export function flagEmoji(code: string): string {
    if (!/^[a-z]{2}$/.test(code)) return ""
    return String.fromCodePoint(...[...code].map((letter) => 0x1f1e6 + letter.charCodeAt(0) - 97))
}

function flagged(emoji: string, words: string): string {
    return emoji === "" ? words : `${emoji} ${words}`
}

export function alertText(alert: AttackAlert, words: PushWords): {title: string, body: string} {
    const numbers = new Intl.NumberFormat(words.locale)
    const cardinals = new Intl.PluralRules(words.locale)
    const speech: Speech = {
        number: (n) => numbers.format(n),
        category: (n) => cardinals.select(n),
    }
    const name = (code: string) => flagged(flagEmoji(code), words.flags[code]?.name ?? code.toUpperCase())
    const where = (code: string) => {
        const phrase = words.flags[code]?.in
        if (phrase === undefined) return name(code)
        return phrase.replace(FLAG_SLOT, flagEmoji(code)).replace(/\s+/g, " ").trim()
    }
    const said = (line: string, values: Record<string, string | number>) =>
        formatMessage<never>(parseMessage(line), values, speech).join("")

    const title = said(words.title, {flag: name(alert.victim)})
    const body = alert.ground === ""
        ? said(words.bodyNowhere, {attacker: name(alert.attacker), tiles: alert.tiles})
        : said(words.body, {attacker: name(alert.attacker), tiles: alert.tiles, where: where(alert.ground)})
    return {title, body}
}
