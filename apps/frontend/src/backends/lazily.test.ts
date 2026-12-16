import {describe, expect, it, vi} from "vitest"
import {lazily} from "./lazily.ts"

describe("lazily", () => {
    it("starts nothing until it is read", () => {
        const start = vi.fn(async () => 1)
        lazily(start)
        expect(start).not.toHaveBeenCalled()
    })

    it("starts once however often it is read", async () => {
        const start = vi.fn(async () => 1)
        const value = lazily(start)
        expect(await value).toBe(1)
        expect(await value).toBe(1)
        expect(start).toHaveBeenCalledTimes(1)
    })
})
