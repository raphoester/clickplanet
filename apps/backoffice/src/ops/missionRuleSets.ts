import {MissionsAdmin} from "../clients.ts"
import {Change} from "../components/Changes.tsx"
import {RuleSet} from "../gen/grpc/missions/v1/admin_pb.ts"
import {Rules} from "../gen/grpc/missions/v1/rules_pb.ts"
import * as ruleBook from "./ruleBook.ts"
import {Book, Draft, Group} from "./ruleBook.ts"

// The missions' rule sets (missions.v1): whether a player's missions run, how many it finishes in a day and how many
// it has open. The gamemaster plays them by name, as planet's.

export type {Draft}

export const GROUPS: Group[] = [
    {
        title: "Player missions",
        switches: [{path: "off", label: "Missions off: nothing counts, nothing is drawn", short: "Off"}],
        fields: [
            {path: "maxDonePerDay", label: "Done in 24 hours, at most", kind: "whole"},
            {path: "open", label: "Open at once", kind: "whole"},
        ],
    },
]

export const BOOK: Book<RuleSet> = {
    groups: GROUPS,
    setOf: (name, json) => new RuleSet({name, rules: Rules.fromJson(json)}),
}

export function draftOf(set: RuleSet): Draft {
    return ruleBook.draftOf(BOOK, set)
}

export function changesOf(before: Draft, after: Draft): Change[] {
    return ruleBook.changesOf(BOOK, before, after)
}

export function ruleSetOf(draft: Draft): RuleSet {
    return ruleBook.ruleSetOf(BOOK, draft)
}

export async function saveRuleSet(missions: MissionsAdmin, draft: Draft): Promise<void> {
    await missions.saveRuleSet({set: ruleSetOf(draft)})
}

// What a set plays, in a few words.
export function playsOf(played: RuleSet): string {
    if (played.rules?.off === true) return "Off"
    return `${played.rules?.maxDonePerDay ?? 0} a day, ${played.rules?.open ?? 0} open`
}
