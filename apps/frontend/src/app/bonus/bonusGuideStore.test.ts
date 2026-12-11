import {afterEach, describe, expect, it} from "vitest"
import {LEARNED_GUIDE} from "../../domain/bonusGuide.ts"
import {NO_MARKS, withMarks} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useBonusGuide} from "./bonusGuideStore.ts"

afterEach(() => useGuides.setState({known: false, marks: NO_MARKS, unsent: []}))

describe("the bonus guide", () => {
    it("calls nothing new before the account's marks are known", () => {
        expect(useBonusGuide.getState().guide).toEqual(LEARNED_GUIDE)
    })

    it("starts from the account's marks", () => {
        useGuides.setState({known: true, marks: withMarks(NO_MARKS, [
            {guide: "bonusWon", key: "bomb", at: 1},
            {guide: "bonusUsed", key: "bomb:1", at: 1},
            {guide: "bonusUsed", key: "bomb:2", at: 2},
        ])})

        expect(useBonusGuide.getState().guide).toEqual({won: ["bomb"], uses: {bomb: 2}})
    })

    it("marks each use and win on the account", () => {
        useGuides.setState({known: true})

        useBonusGuide.getState().markUsed("refill")
        useBonusGuide.getState().markUsed("refill")
        useBonusGuide.getState().markWon("refill")

        expect(useBonusGuide.getState().guide).toEqual({won: ["refill"], uses: {refill: 2}})
        expect(useGuides.getState().unsent.map(({guide, key}) => `${guide} ${key}`))
            .toEqual(["bonusUsed refill:1", "bonusUsed refill:2", "bonusWon refill"])
    })
})
