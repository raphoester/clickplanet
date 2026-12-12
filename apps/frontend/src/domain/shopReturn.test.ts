import {describe, expect, it} from "vitest"
import {shopReturnOf, withoutShopReturn} from "./shopReturn.ts"

const ID = "04c5a650-d54f-4f84-9640-5d4fb63f91b2"
const page = (query: string) => new URL(`https://clickplanet.lol/play?${query}`)

describe("the way back from Stripe's page", () => {
    it.each(["paid", "cancelled"])("reads %s only as a route with a lookup reference", (route) => {
        expect(shopReturnOf(page(`shop=${route}&checkout=${ID}`))).toEqual({route, checkout: ID})
    })

    it.each(["", "&checkout=fake", `&checkout=${ID}&checkout=${ID}`])("treats a missing or ambiguous reference as unverified", (query) => {
        expect(shopReturnOf(page("shop=paid" + query))).toEqual({route: "paid"})
    })

    it.each(["", "shop=free", `checkout=${ID}`, `shop=paid&checkout=${ID}&cosmeticOrder=abc`])("leaves other routes alone", (query) => {
        const url = page(query)
        expect(shopReturnOf(url)).toBeUndefined()
        expect(withoutShopReturn(url).href).toBe(url.href)
    })

    it("removes both return parameters and keeps the remaining query and hash", () => {
        const stripped = withoutShopReturn(page(`f=de&shop=paid&s=t&checkout=${ID}#home`))
        expect(stripped.search).toBe("?f=de&s=t")
        expect(stripped.hash).toBe("#home")
        expect(shopReturnOf(stripped)).toBeUndefined()
    })
})
