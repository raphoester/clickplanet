import {describe, expect, it} from "vitest"
import {arrivalOf} from "./landing.ts"

const page = (path: string) => new URL(path, "https://countryclicker.lol")

describe("arrivalOf", () => {
    it("reads the host and the link's source letter", () => {
        expect(arrivalOf(page("/?s=T&f=jp"), "")).toEqual({host: "countryclicker.lol", source: "t", referrer: ""})
    })

    it("keeps only the host of the page before", () => {
        expect(arrivalOf(page("/"), "https://www.Google.com/search?q=country").referrer).toBe("www.google.com")
    })

    it("keeps no referrer for a page of its own, or none at all", () => {
        expect(arrivalOf(page("/"), "https://countryclicker.lol/?f=fr").referrer).toBe("")
        expect(arrivalOf(page("/"), "not a url").referrer).toBe("")
    })
})
