import {describe, expect, it} from "vitest"
import {isValidName} from "./names.ts"

describe("isValidName", () => {
    it("takes 3 to 15 letters of any script, digits, underscores and spaces", () => {
        for (const name of ["ana", "Ana_2024", "x".repeat(15), "é".repeat(15), "Ana Bo", "Émile Zola", "Жанна", "東京タワー", "محمد", "नमस्ते", "Ken太郎"]) {
            expect(isValidName(name), name).toBe(true)
        }
    })

    it("counts code points, not UTF-16 units", () => {
        expect(isValidName("𠀋𠀋𠀋")).toBe(true)
        expect(isValidName("𠀋".repeat(16))).toBe(false)
    })

    it("refuses a name too short or too long", () => {
        expect(isValidName("ab")).toBe(false)
        expect(isValidName("x".repeat(16))).toBe(false)
    })

    it("refuses emojis, punctuation, symbols, controls and invisible characters", () => {
        for (const name of ["🌍🌍🌍", "ana🌍", "ana-bo", "ana.bo", "ana!", "ana™", "ana\n", "ana\u200bbo", "\u202eana", "ana\u3164", "ana\ufe0f", "ana\u00a0bo"]) {
            expect(isValidName(name), JSON.stringify(name)).toBe(false)
        }
    })

    it("refuses two spaces in a row and a space at either end", () => {
        expect(isValidName("ana  bo")).toBe(false)
        expect(isValidName(" ana")).toBe(false)
        expect(isValidName("ana ")).toBe(false)
    })

    it("refuses a mark with no letter before it, or four in a row", () => {
        expect(isValidName("\u0301ana")).toBe(false)
        expect(isValidName("anx" + "\u0301".repeat(4))).toBe(false)
    })

    it("refuses Latin, Greek and Cyrillic letters mixed", () => {
        expect(isValidName("Adа")).toBe(false)
        expect(isValidName("guеst_ana")).toBe(false)
    })

    it("refuses a name that starts like a guest's, in any case or width", () => {
        expect(isValidName("guest_ana")).toBe(false)
        expect(isValidName("GUEST_ana")).toBe(false)
        expect(isValidName("ＧＵＥＳＴ_ana")).toBe(false)
        expect(isValidName("guestana")).toBe(true)
        expect(isValidName("guest ana")).toBe(true)
    })
})

describe("a generated name", () => {
    it("is one the guest could pick", () => {
        expect(isValidName("Guest 4821")).toBe(true)
    })
})
