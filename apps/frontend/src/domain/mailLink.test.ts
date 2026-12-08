import {describe, expect, it} from "vitest"
import {hasMailLink, mailLinkOf, mailOpensOf, withoutMailLink} from "./mailLink.ts"

const SUBMISSION = "67a7dec1-69c9-440c-a492-f2b28f6c3a86"
const MAIL = "e1856fcf-a624-4763-b17c-ee36620bafc7"

describe("mailLinkOf", () => {
    it("reads a flag's link and its mail", () => {
        const url = new URL(`https://clickplanet.lol/play?submission=${SUBMISSION}&m=${MAIL}`)

        expect(mailLinkOf(url)).toEqual({mail: MAIL, opens: {kind: "submission", id: SUBMISSION}})
    })

    it("reads the link to the account's flags", () => {
        expect(mailLinkOf(new URL(`https://clickplanet.lol/play?flags=mine&m=${MAIL}`)))
            .toEqual({mail: MAIL, opens: {kind: "flags"}})
    })

    it("leaves out what is not an id", () => {
        expect(mailLinkOf(new URL("https://clickplanet.lol/play?submission=1&m=2"))).toBeUndefined()
        expect(mailLinkOf(new URL(`https://clickplanet.lol/play?submission=${SUBMISSION}&m=x`)))
            .toEqual({mail: undefined, opens: {kind: "submission", id: SUBMISSION}})
        expect(mailLinkOf(new URL("https://clickplanet.lol/play?f=fr"))).toBeUndefined()
    })
})

describe("withoutMailLink", () => {
    it("drops the link's params and keeps the rest", () => {
        const url = new URL(`https://clickplanet.lol/play?f=fr&submission=${SUBMISSION}&m=${MAIL}&flags=mine#x`)

        expect(hasMailLink(url)).toBe(true)
        const stripped = withoutMailLink(url)
        expect(stripped.toString()).toBe("https://clickplanet.lol/play?f=fr#x")
        expect(hasMailLink(stripped)).toBe(false)
    })
})

describe("mailOpensOf", () => {
    it("reads back what was kept, and nothing else", () => {
        expect(mailOpensOf(JSON.stringify({kind: "submission", id: SUBMISSION}))).toEqual({kind: "submission", id: SUBMISSION})
        expect(mailOpensOf(JSON.stringify({kind: "flags"}))).toEqual({kind: "flags"})
        expect(mailOpensOf(JSON.stringify({kind: "submission", id: "1"}))).toBeUndefined()
        expect(mailOpensOf("{")).toBeUndefined()
        expect(mailOpensOf(null)).toBeUndefined()
    })
})
