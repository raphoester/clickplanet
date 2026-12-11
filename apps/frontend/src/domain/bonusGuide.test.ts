import {describe, expect, it} from "vitest"
import {Mark} from "../backends/guides.ts"
import {
    bonusGuideOf,
    FRESH_GUIDE,
    isFirstWin,
    isLearning,
    isNew,
    LEARNING_USES,
    parseBonusGuide,
    usesOf,
} from "./bonusGuide.ts"
import {NO_MARKS, withMarks} from "./guides.ts"

const guideOf = (...marks: [Mark["guide"], string][]) =>
    bonusGuideOf(withMarks(NO_MARKS, marks.map(([guide, key], at) => ({guide, key, at}))))

describe("parseBonusGuide", () => {
    it("starts fresh with nothing stored", () => {
        expect(parseBonusGuide(null)).toEqual(FRESH_GUIDE)
    })

    it("starts fresh from what is not a guide", () => {
        for (const raw of ["", "not json", "null", "3", "[]"]) expect(parseBonusGuide(raw)).toEqual(FRESH_GUIDE)
    })

    it("reads what a browser kept", () => {
        const guide = {won: ["encloseClicks"], uses: {bomb: 1, shields: 1}}

        expect(parseBonusGuide(JSON.stringify(guide))).toEqual(guide)
    })

    it("keeps only the kinds it knows and the counts that make sense", () => {
        const raw = JSON.stringify({
            won: ["bomb", "tripleClicks", 4],
            uses: {spreadClicks: 2, shields: -1, refill: 1.5, encloseClicks: 99, tripleClicks: 1},
        })

        expect(parseBonusGuide(raw)).toEqual({won: ["bomb"], uses: {spreadClicks: 2, encloseClicks: LEARNING_USES}})
    })
})

describe("the guide", () => {
    it("calls a kind new until its first use", () => {
        const guide = guideOf(["bonusUsed", "bomb:1"])

        expect(isNew(FRESH_GUIDE, "bomb")).toBe(true)
        expect(isNew(guide, "bomb")).toBe(false)
        expect(isNew(guide, "shields")).toBe(true)
    })

    it("explains a kind for its first uses, then stops", () => {
        expect(isLearning(guideOf(["bonusUsed", "encloseClicks:1"], ["bonusUsed", "encloseClicks:2"]), "encloseClicks")).toBe(true)

        const learned = guideOf(["bonusUsed", "encloseClicks:1"], ["bonusUsed", "encloseClicks:2"], ["bonusUsed", "encloseClicks:3"])

        expect(isLearning(learned, "encloseClicks")).toBe(false)
        expect(usesOf(learned, "encloseClicks")).toBe(LEARNING_USES)
    })

    it("counts the uses one by one, so a gap stops the count", () => {
        expect(usesOf(guideOf(["bonusUsed", "bomb:1"], ["bonusUsed", "bomb:3"]), "bomb")).toBe(1)
    })

    it("knows the first win of each kind", () => {
        const guide = guideOf(["bonusWon", "shields"])

        expect(isFirstWin(FRESH_GUIDE, "shields")).toBe(true)
        expect(isFirstWin(guide, "shields")).toBe(false)
        expect(isFirstWin(guide, "bomb")).toBe(true)
    })
})
