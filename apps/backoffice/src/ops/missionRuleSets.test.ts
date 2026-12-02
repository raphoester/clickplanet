import {describe, expect, it} from "vitest"
import {RuleSet} from "../gen/grpc/missions/v1/admin_pb.ts"
import {Rules} from "../gen/grpc/missions/v1/rules_pb.ts"
import {BOOK, draftOf, playsOf, ruleSetOf} from "./missionRuleSets.ts"

const defaults = new RuleSet({name: "default", rules: Rules.fromJson({off: false, maxDonePerDay: 5, open: 3})})

describe("the missions' rule sets", () => {
    it("edit every value of a set", () => {
        const paths = BOOK.groups.flatMap(group => [...group.switches, ...group.fields].map(each => each.path)).sort()

        expect(paths).toEqual(Rules.fields.list().map(field => field.jsonName).sort())
    })

    it("send back what they read", () => {
        expect(ruleSetOf(draftOf(defaults)).equals(defaults)).toBe(true)
    })

    it("say what a set plays in a few words", () => {
        expect(playsOf(defaults)).toBe("5 a day, 3 open")
        expect(playsOf(new RuleSet({name: "siege", rules: Rules.fromJson({off: true})}))).toBe("Off")
    })
})
