import {describe, expect, it} from "vitest"
import {chooseFlag, countryFromTimeZone} from "./flagChoice.ts"

const playable = new Set(["fr", "jp", "br", "de"])
const page = (path: string) => new URL(path, "https://countryclicker.com")

describe("countryFromTimeZone", () => {
    it("maps a well-known zone to its country", () => {
        expect(countryFromTimeZone("Europe/Paris")).toBe("fr")
        expect(countryFromTimeZone("Asia/Tokyo")).toBe("jp")
    })

    it("knows no country for a zone it does not know, or none", () => {
        expect(countryFromTimeZone("Mars/Olympus_Mons")).toBeUndefined()
        expect(countryFromTimeZone(undefined)).toBeUndefined()
    })
})

describe("chooseFlag", () => {
    it("takes the link's flag first", () => {
        expect(chooseFlag(page("/?f=JP"), "Europe/Berlin", playable)).toBe("jp")
    })

    it("takes the time zone's when the link names none", () => {
        expect(chooseFlag(page("/"), "Europe/Berlin", playable)).toBe("de")
    })

    it("passes over a flag that cannot play on the board", () => {
        expect(chooseFlag(page("/?f=va"), "America/Sao_Paulo", playable)).toBe("br")
    })

    it("falls back to France", () => {
        expect(chooseFlag(page("/?f=xx"), "Mars/Olympus_Mons", playable)).toBe("fr")
    })
})
