import {describe, expect, it} from "vitest"
import {chosenLanguage, languageToTell} from "./languages.ts"

describe("the language chosen", () => {
    it("is picked when the pick is a language the page speaks", () => {
        expect(chosenLanguage({picked: "de", browser: ["pl"]})).toEqual({language: "de", picked: true})
        expect(chosenLanguage({picked: "xx", browser: ["pl"]})).toEqual({language: "pl", picked: false})
        expect(chosenLanguage({picked: null, browser: ["ko"]})).toEqual({language: "en", picked: false})
    })
})

describe("the language told to the server", () => {
    it("is the page's when the server keeps none", () => {
        expect(languageToTell({language: "fr", picked: false}, undefined)).toEqual({language: "fr", picked: false})
    })

    it("is nothing when the server keeps the same", () => {
        expect(languageToTell({language: "fr", picked: true}, {language: "fr", picked: true})).toBeUndefined()
        expect(languageToTell({language: "de", picked: false}, {language: "de", picked: false})).toBeUndefined()
    })

    it("is the page's when it differs, or when the player picked what the server keeps as the browser's", () => {
        expect(languageToTell({language: "de", picked: false}, {language: "en", picked: false}))
            .toEqual({language: "de", picked: false})
        expect(languageToTell({language: "fr", picked: true}, {language: "fr", picked: false}))
            .toEqual({language: "fr", picked: true})
        expect(languageToTell({language: "ja", picked: true}, {language: "fr", picked: true}))
            .toEqual({language: "ja", picked: true})
    })

    it("is never the browser's over a pick the server keeps", () => {
        expect(languageToTell({language: "en", picked: false}, {language: "fr", picked: true})).toBeUndefined()
    })
})
