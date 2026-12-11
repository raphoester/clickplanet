import {describe, expect, it, vi} from "vitest"
import {COUNTRY_STORAGE_KEY} from "./countryPreference.ts"
import {
    countGuidedTake,
    decideFrontGuide,
    enterFrontGuide,
    firstTakeAhead,
    FRONT_GUIDE_STORAGE_KEY,
    frontGuideOf,
    GUIDED_TAKES,
    NOT_GUIDED,
} from "./frontGuide.ts"

function storeOf(entries: Record<string, string> = {}) {
    const values = new Map(Object.entries(entries))
    return {
        getItem: (key: string) => values.get(key) ?? null,
        setItem: (key: string, value: string) => void values.set(key, value),
        values,
    }
}

describe("enterFrontGuide", () => {
    it("guides a first visit, and remembers it", () => {
        const store = storeOf()

        expect(enterFrontGuide(() => store)).toBe(0)
        expect(store.values.get(FRONT_GUIDE_STORAGE_KEY)).toBe("0")
    })

    it("leaves alone a browser that played before the guide", () => {
        const store = storeOf({[COUNTRY_STORAGE_KEY]: JSON.stringify({code: "fr", name: "France"})})

        expect(enterFrontGuide(() => store)).toBe(GUIDED_TAKES)
        expect(store.values.has(FRONT_GUIDE_STORAGE_KEY)).toBe(false)
    })

    it("reads the takes the browser counted", () => {
        const country = {[COUNTRY_STORAGE_KEY]: JSON.stringify({code: "fr", name: "France"})}

        const guiding = storeOf({...country, [FRONT_GUIDE_STORAGE_KEY]: String(GUIDED_TAKES - 1)})
        const done = storeOf({...country, [FRONT_GUIDE_STORAGE_KEY]: String(GUIDED_TAKES)})

        expect(enterFrontGuide(() => guiding)).toBe(GUIDED_TAKES - 1)
        expect(enterFrontGuide(() => done)).toBe(GUIDED_TAKES)
    })

    it("counts as done when the storage refuses", () => {
        expect(enterFrontGuide(() => {
            throw new Error("denied")
        })).toBe(GUIDED_TAKES)
    })
})

describe("frontGuideOf", () => {
    it("guides until the browser or the account made the guided takes", () => {
        expect(frontGuideOf(0, undefined)).toEqual({guided: true, tap: true})
        expect(frontGuideOf(3, 0)).toEqual({guided: true, tap: false})
        expect(frontGuideOf(0, 3)).toEqual({guided: true, tap: false})
        expect(frontGuideOf(0, GUIDED_TAKES)).toEqual(NOT_GUIDED)
        expect(frontGuideOf(GUIDED_TAKES, 0)).toEqual(NOT_GUIDED)
    })
})

describe("decideFrontGuide", () => {
    it("guides a fresh browser of an account that took nothing, or of no account", async () => {
        await expect(decideFrontGuide(0, {ownTakes: async () => undefined})).resolves.toEqual({guided: true, tap: true})
        await expect(decideFrontGuide(0, {ownTakes: async () => 0})).resolves.toEqual({guided: true, tap: true})
    })

    it("leaves alone a fresh browser of an account that played elsewhere", async () => {
        await expect(decideFrontGuide(0, {ownTakes: async () => 120})).resolves.toEqual(NOT_GUIDED)
    })

    it("reads nothing for a browser done with the guide", async () => {
        const ownTakes = vi.fn(async () => 0)

        await expect(decideFrontGuide(GUIDED_TAKES, {ownTakes})).resolves.toEqual(NOT_GUIDED)
        expect(ownTakes).not.toHaveBeenCalled()
    })

    it("guides nothing when the takes cannot be read, or come too late", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        await expect(decideFrontGuide(0, {ownTakes: async () => Promise.reject(new Error("down"))})).resolves.toEqual(NOT_GUIDED)
        await expect(decideFrontGuide(0, {ownTakes: () => new Promise(() => {})}, 10)).resolves.toEqual(NOT_GUIDED)
        vi.restoreAllMocks()
    })
})

describe("firstTakeAhead", () => {
    it("is true on a guided browser until its first take", () => {
        const store = storeOf()
        enterFrontGuide(() => store)

        expect(firstTakeAhead(() => store)).toBe(true)

        countGuidedTake(() => store)

        expect(firstTakeAhead(() => store)).toBe(false)
    })

    it("is false on a browser never guided, and when the storage refuses", () => {
        expect(firstTakeAhead(() => storeOf())).toBe(false)
        expect(firstTakeAhead(() => {
            throw new Error("denied")
        })).toBe(false)
    })
})

describe("countGuidedTake", () => {
    it("counts up to the guided takes and no further", () => {
        const store = storeOf({[FRONT_GUIDE_STORAGE_KEY]: String(GUIDED_TAKES - 1)})

        countGuidedTake(() => store)
        countGuidedTake(() => store)

        expect(store.values.get(FRONT_GUIDE_STORAGE_KEY)).toBe(String(GUIDED_TAKES))
    })

    it("counts nothing for a browser that was never guided", () => {
        const store = storeOf()

        countGuidedTake(() => store)

        expect(store.values.has(FRONT_GUIDE_STORAGE_KEY)).toBe(false)
    })
})
