import {describe, expect, it} from "vitest"
import {shortfall, validSelection, type WalletCatalog} from "./wallet.ts"

const catalog: WalletCatalog = {
    prices: {}, enabled: true, liveMode: false, topUpsPaused: false, referenceUnitCents: 4, smallestTopUp: 15, packs: [
        {quantity: 50, cents: 200}, {quantity: 125, cents: 400}, {quantity: 350, cents: 980},
        {quantity: 1000, cents: 2400}, {quantity: 3000, cents: 6000},
    ],
}

describe("the shortfall for an offer", () => {
    it("uses every tier and rounds the total up once, including odd or negative balances", () => {
        for (const pack of catalog.packs) expect(shortfall(catalog, pack.quantity, 0)).toEqual(pack)
        expect(shortfall(catalog, 5, 0)).toEqual({quantity: 15, cents: 60})
        expect(shortfall(catalog, 75, 74)).toEqual({quantity: 15, cents: 60})
        expect(shortfall(catalog, 75, 22)).toEqual({quantity: 55, cents: 214})
        expect(shortfall(catalog, 75, 0)).toEqual({quantity: 75, cents: 267})
        expect(shortfall(catalog, 125, -1)).toEqual({quantity: 130, cents: 413})
        expect(shortfall(catalog, 350, -3)).toEqual({quantity: 355, cents: 991})
        expect(shortfall(catalog, 3000, 2125)).toEqual({quantity: 875, cents: 2127})
        expect(shortfall(catalog, 3000, 1980)).toEqual({quantity: 1020, cents: 2436})
        expect(shortfall(catalog, 3000, -1)).toBeUndefined()
        expect(shortfall(catalog, 5, 5)).toBeUndefined()
        expect(shortfall(catalog, 0, -5)).toBeUndefined()
        expect(shortfall(catalog, NaN, 0)).toBeUndefined()
    })

    it("requires a target only for flag time and rejects unknown goods", () => {
        const flag = {kind: "flag", flag: "r-ana"} as const
        for (const sku of ["bonus", "coins", "supporter.1", "bomb", "__proto__", "flag.forever"]) {
            expect(validSelection(sku)).toBe(false)
        }
        expect(validSelection("flag.month")).toBe(false)
        expect(validSelection("flag.year", {kind: "submission", id: ""})).toBe(false)
        expect(validSelection("flag.week", flag)).toBe(true)
        expect(validSelection("freeze", flag)).toBe(false)
    })

    it("never quotes a shortfall while funding is paused or disabled", () => {
        expect(shortfall({...catalog, topUpsPaused: true}, 75, 0)).toBeUndefined()
        expect(shortfall({...catalog, enabled: false}, 75, 0)).toBeUndefined()
    })
})
