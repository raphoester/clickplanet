import {afterEach, describe, expect, it} from "vitest"
import {NO_MARKS} from "../domain/guides.ts"
import {useBoardGuide} from "./boardGuideStore.ts"
import {useGuides} from "./guides/guidesStore.ts"

afterEach(() => useGuides.setState({known: false, marks: NO_MARKS, unsent: []}))

describe("the board guide", () => {
    it("is not told before the account's marks are known", () => {
        expect(useBoardGuide.getState().guided).toBe(true)
    })

    it("is told once per account", () => {
        useGuides.setState({known: true})
        expect(useBoardGuide.getState().guided).toBe(false)

        useBoardGuide.getState().markGuided()

        expect(useBoardGuide.getState().guided).toBe(true)
        expect(useGuides.getState().unsent).toEqual([expect.objectContaining({guide: "leaderboard", key: "points"})])
    })
})
