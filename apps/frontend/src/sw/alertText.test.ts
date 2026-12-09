import {describe, expect, it} from "vitest"
import fr from "../i18n/locales/fr.json"
import frCountries from "../i18n/countries/fr.json"
import {ENGLISH_TRANSLATOR, Translator} from "../i18n/translator.ts"
import {pushWordsOf} from "../app/alerts/pushWords.ts"
import type {AttackAlert} from "../domain/pushAlert.ts"
import {alertText, flagEmoji} from "./alertText.ts"

const ATTACK: AttackAlert = {send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: "us"}

describe("alertText", () => {
    it("writes the alert in English with each flag's emoji", () => {
        expect(alertText(ATTACK, pushWordsOf(ENGLISH_TRANSLATOR, ["ie", "gb", "us"]))).toEqual({
            title: "🇮🇪 Ireland is under attack",
            body: "🇬🇧 United Kingdom took 240 of your tiles in the 🇺🇸 United States",
        })
    })

    it("writes it in the page's language, its numbers and its \"in\" a country", () => {
        const french = new Translator("fr", fr, "fr", frCountries)

        const {title, body} = alertText({...ATTACK, tiles: 1240}, pushWordsOf(french, ["ie", "gb", "us"]))

        expect(title).toContain("🇮🇪 Irlande")
        expect(body).toContain("🇬🇧 Royaume-Uni")
        expect(body).toContain(new Intl.NumberFormat("fr").format(1240))
        expect(body).toContain("aux 🇺🇸 États-Unis")
    })

    it("names no ground when the server names none", () => {
        expect(alertText({...ATTACK, ground: ""}, pushWordsOf(ENGLISH_TRANSLATOR, ["ie", "gb"])).body)
            .toBe("🇬🇧 United Kingdom took 240 of your tiles")
    })

    it("writes a flag the words lack as its code, with no emoji for a sold flag", () => {
        expect(alertText({...ATTACK, attacker: "x-bretagne"}, pushWordsOf(ENGLISH_TRANSLATOR, ["ie", "us"])).body)
            .toBe("X-BRETAGNE took 240 of your tiles in the 🇺🇸 United States")
    })
})

describe("flagEmoji", () => {
    it("is a country's two regional indicators", () => {
        expect(flagEmoji("fr")).toBe("🇫🇷")
        expect(flagEmoji("x-bretagne")).toBe("")
    })
})
