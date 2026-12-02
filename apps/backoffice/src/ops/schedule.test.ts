import {Timestamp} from "@bufbuild/protobuf"
import {describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {RuleSet as AntibotRuleSet} from "../gen/grpc/antibot/v1/admin_pb.ts"
import {GetRulesResponse as BonusesRules, RuleSet as BonusesRuleSet} from "../gen/grpc/bonuses/v1/admin_pb.ts"
import {RuleSet as BoxesRuleSet} from "../gen/grpc/boxes/v1/admin_pb.ts"
import {RuleSet as QuizzesRuleSet} from "../gen/grpc/quizzes/v1/admin_pb.ts"
import {GetRulesResponse as MissionsRules, RuleSet as MissionsRuleSet} from "../gen/grpc/missions/v1/admin_pb.ts"
import {RuleSet} from "../gen/grpc/planet/v1/admin_pb.ts"
import {EntryKind} from "../gen/grpc/gamemaster/v1/gamemaster_pb.ts"
import {changeable, complete, draftOf, ended, kinds, lacking, playable, questionOf, rowsOf, shortOf, timesOf, wordOf} from "./schedule.ts"

describe("the schedule's rows", () => {
    it("come by start", () => {
        expect(rowsOf(new FakeAdmin().schedule).map(row => row.entry.ruleSet)).toEqual(["rush", "calm", "frozen"])
    })

    it("change only while an entry has not started, and end at their end", () => {
        const rows = rowsOf(new FakeAdmin().schedule)
        const now = new Date()

        expect(rows.map(row => changeable(row, now))).toEqual([false, false, true])
        expect(rows.map(row => ended(row, now))).toEqual([true, false, false])
    })
})

// The missions keep a set of each name planet keeps, as their migration made them.
function modulesOf(admin: FakeAdmin) {
    return {
        planet: admin.rules, antibot: admin.antibotRules, boxes: admin.boxRules, bonuses: admin.bonusRules,
        quizzes: admin.quizRules,
        missions: new MissionsRules({sets: admin.rules.sets.map(set => new MissionsRuleSet({name: set.name}))}),
    }
}

describe("the sets", () => {
    it("an entry plays are the ones every module keeps: planet, the antibot, the boxes, the bonuses, the quizzes and the missions", () => {
        const admin = new FakeAdmin()
        const modules = modulesOf(admin)

        expect(playable(modules)).toEqual(["default"])
        expect(lacking("rush", modules)).toEqual(["planet", "the antibot", "the boxes", "the bonuses", "the quizzes", "the missions"])
        expect(lacking("frozen", modules)).toEqual(["planet", "the antibot", "the boxes", "the bonuses", "the quizzes", "the missions"])
        expect(lacking("default", modules)).toEqual([])
    })

    it("are not the ones the bonuses lack", () => {
        const admin = new FakeAdmin()
        admin.rules.sets.push(new RuleSet({name: "rush"}))
        admin.antibotRules.sets.push(new AntibotRuleSet({name: "rush"}))
        admin.boxRules.sets.push(new BoxesRuleSet({name: "rush"}))
        admin.quizRules.sets.push(new QuizzesRuleSet({name: "rush"}))
        const modules = modulesOf(admin)

        expect(playable(modules)).toEqual(["default"])
        expect(lacking("rush", modules)).toEqual(["the bonuses"])

        const kept = {...modules, bonuses: new BonusesRules({sets: [...admin.bonusRules.sets, new BonusesRuleSet({name: "rush"})]})}
        expect(playable(kept)).toEqual(["default", "rush"])
        expect(lacking("rush", kept)).toEqual([])
    })

    it("are not the ones the missions lack", () => {
        const admin = new FakeAdmin()
        const modules = modulesOf(admin)
        admin.rules.sets.push(new RuleSet({name: "rush"}))
        admin.antibotRules.sets.push(new AntibotRuleSet({name: "rush"}))
        admin.boxRules.sets.push(new BoxesRuleSet({name: "rush"}))
        admin.bonusRules.sets.push(new BonusesRuleSet({name: "rush"}))
        admin.quizRules.sets.push(new QuizzesRuleSet({name: "rush"}))

        expect(playable(modules)).toEqual(["default"])
        expect(lacking("rush", modules)).toEqual(["the missions"])
    })

    it("are not the ones the quizzes lack", () => {
        const admin = new FakeAdmin()
        admin.rules.sets.push(new RuleSet({name: "rush"}))
        admin.antibotRules.sets.push(new AntibotRuleSet({name: "rush"}))
        admin.boxRules.sets.push(new BoxesRuleSet({name: "rush"}))
        admin.bonusRules.sets.push(new BonusesRuleSet({name: "rush"}))
        const modules = modulesOf(admin)

        expect(playable(modules)).toEqual(["default"])
        expect(lacking("rush", modules)).toEqual(["the quizzes"])
    })

    it("are not the ones the boxes lack", () => {
        const admin = new FakeAdmin()
        admin.rules.sets.push(new RuleSet({name: "rush"}))
        admin.antibotRules.sets.push(new AntibotRuleSet({name: "rush"}))
        admin.bonusRules.sets.push(new BonusesRuleSet({name: "rush"}))
        admin.quizRules.sets.push(new QuizzesRuleSet({name: "rush"}))
        const modules = modulesOf(admin)

        expect(playable(modules)).toEqual(["default"])
        expect(lacking("rush", modules)).toEqual(["the boxes"])
    })
})

describe("the kinds", () => {
    it("are every kind the proto names but unspecified, each with its word", () => {
        expect(kinds()).toEqual([EntryKind.PLAIN, EntryKind.BATTLE])
        expect(kinds().map(wordOf)).toEqual(["plain", "battle"])
    })
})

describe("an entry's draft", () => {
    it("starts empty on a set other than default, as a battle, and is complete once each time is typed", () => {
        const draft = draftOf(undefined, ["default", "rush"])

        expect(draft).toEqual({set: "rush", kind: EntryKind.BATTLE, description: "", startsAt: "", endsAt: "", priority: "1", times: "3"})
        expect(complete(draft)).toBe(false)
        const typed = {...draft, startsAt: "2099-10-31T20:00", endsAt: "2099-10-31T23:00"}
        expect(complete(typed)).toBe(true)
        expect(complete({...typed, priority: "-1"})).toBe(false)
        expect(complete({...typed, kind: EntryKind.UNSPECIFIED})).toBe(false)
        expect(complete({...typed, description: "é".repeat(300)})).toBe(true)
        expect(complete({...typed, description: "é".repeat(301)})).toBe(false)
    })

    it("of a battle has times from 1 to 10; a plain entry sends none", () => {
        const typed = {...draftOf(undefined, ["rush"]), startsAt: "2099-10-31T20:00", endsAt: "2099-10-31T23:00"}

        expect(complete({...typed, times: "1"})).toBe(true)
        expect(complete({...typed, times: "10"})).toBe(true)
        expect(complete({...typed, times: "0"})).toBe(false)
        expect(complete({...typed, times: "11"})).toBe(false)
        expect(complete({...typed, times: "2.5"})).toBe(false)
        expect(complete({...typed, kind: EntryKind.PLAIN, times: "0"})).toBe(true)
        expect(timesOf(EntryKind.BATTLE, "4")).toBe(4)
        expect(timesOf(EntryKind.PLAIN, "4")).toBe(0)
    })

    it("of a battle kept is its times; of a plain entry kept, 3 if it turns to a battle", () => {
        const entries = new FakeAdmin().schedule.entries

        expect(draftOf(entries[2], []).times).toBe("4")
        expect(draftOf(entries[1], []).times).toBe("3")
    })

    it("of an entry kept is its description, shown short in the list", () => {
        const entry = new FakeAdmin().schedule.entries[0]

        expect(draftOf(entry, []).description).toBe("Triple points. A bonus box every minute.")
        expect(shortOf(entry.description)).toBe("Triple points. A bonus box every minute.")
        expect(shortOf("x".repeat(80))).toBe(`${"x".repeat(59)}…`)
    })

    it("asks with the set and the kind", () => {
        const draft = {...draftOf(undefined, ["rush"]), kind: EntryKind.PLAIN, startsAt: "2099-10-31T20:00", endsAt: "2099-10-31T23:00"}

        expect(questionOf(draft)).toMatch(/^Play rush as a plain entry from /)
        expect(questionOf({...draft, kind: EntryKind.BATTLE, times: "5"})).toMatch(/^Play rush as a battle entry worth 5× points from /)
    })

    it("of an entry kept is its kind", () => {
        expect(draftOf(new FakeAdmin().schedule.entries[2], []).kind).toBe(EntryKind.BATTLE)
    })

    it("of an entry kept is its values in the operator's time", () => {
        const at = new Date(2099, 5, 1, 20, 5)
        const entry = new FakeAdmin().schedule.entries[2]
        entry.startsAt = Timestamp.fromDate(at)

        expect(draftOf(entry, []).startsAt).toBe("2099-06-01T20:05")
    })
})
