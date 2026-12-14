import {describe, expect, it} from "vitest"
import {groundsListed, groundsNamed} from "./groundsNamed.ts"

describe("groundsListed", () => {
    it("draws each name and keeps the language's commas and words between them", () => {
        const parts = groundsListed(["pt", "ma", "eh", "es"], (name) => ({name}))

        const text = parts.map((part) => typeof part === "string" ? part : part.name).join("")
        expect(text).toBe(groundsNamed(["pt", "ma", "eh", "es"]))
        expect(parts.filter((part) => typeof part !== "string")).toHaveLength(3)
    })

    it("names one ground alone", () => {
        expect(groundsListed(["pt"], (name) => ({name}))).toEqual([{name: groundsNamed(["pt"])}])
    })
})
