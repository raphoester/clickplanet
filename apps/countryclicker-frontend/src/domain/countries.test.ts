import {describe, expect, it} from "vitest"
import {countryName, fullCountryName} from "./countries.ts"

describe("fullCountryName", () => {
    it("names in full what the catalogue cuts", () => {
        expect(countryName("li")).toBe("Liechtenst...")
        expect(fullCountryName("li")).toBe("Liechtenstein")
        expect(fullCountryName("gs")).toBe("South Georgia & South Sandwich Islands")
    })

    it("takes the short name unless it is an abbreviation", () => {
        expect(fullCountryName("ba")).toBe("Bosnia")
        expect(fullCountryName("gb")).toBe("United Kingdom")
        expect(fullCountryName("us")).toBe("United States")
    })

    it("drops the second place of a name that says two", () => {
        expect(fullCountryName("mm")).toBe("Myanmar")
    })

    it("takes ClickPlanet's own name where CLDR's reads badly", () => {
        expect(fullCountryName("va")).toBe("Vatican")
        expect(fullCountryName("cd")).toBe("DR Congo")
    })

    it("writes the code of a region it cannot name", () => {
        expect(fullCountryName("qq")).toBe("QQ")
    })
})
