import {JsonObject} from "@bufbuild/protobuf"
import {PlanetAdmin} from "../clients.ts"
import {Change} from "../components/Changes.tsx"
import {RuleSet} from "../gen/grpc/planet/v1/admin_pb.ts"
import {ArenaEnd, ClickRules, Rules, TsunamiRules} from "../gen/grpc/planet/v1/rules_pb.ts"
import {overlay} from "./overlay.ts"
import {Field, jsonOf, numbersTyped, put, sameNumber, shownOf, typedOf, valueAt, yesOf} from "./ruleValues.ts"

export const DEFAULT_SET = "default"

export function tempoOf(set: RuleSet): string {
    return `${set.rules?.clicks?.tempo ?? 0}×`
}

// A frozen set takes no play: no click, bomb, shield or refill, and no box or quiz is caught or answered.
export function playOf(set: RuleSet): string {
    return set.rules?.frozen ? "Frozen" : "Open"
}

export function clicksOf(clicks: ClickRules | undefined): string {
    if (clicks === undefined) return "—"

    return `${clicks.burst} in hand, ${clicks.perSecond} a second`
}

export const CHARGE_SWITCHES = [
    {kind: "refill", key: "refillsOff", label: "Refills off", storage: "Refills"},
    {kind: "bomb", key: "bombsOff", label: "Bombs off", storage: "Bombs"},
    {kind: "enclose", key: "enclosuresOff", label: "Enclose off", storage: "Enclosures"},
    {kind: "spread", key: "spreadOff", label: "Spread off", storage: "Spread clicks"},
    {kind: "shield", key: "shieldsOff", label: "Shields off", storage: "Shields"},
    {kind: "virus", key: "virusesOff", label: "Viruses off", storage: "Viruses"},
    {kind: "mine", key: "minesOff", label: "Mines off", storage: "Mines"},
    {kind: "rally", key: "ralliesOff", label: "Rally off"},
    {kind: "trap", key: "trapsOff", label: "Traps off", storage: "Traps"},
] as const

export const STORAGE = CHARGE_SWITCHES.filter(charge => "storage" in charge).map(({kind, key, storage: label}) => ({
    label, kind, key,
    base: `charges.${kind}.${kind === "spread" ? "clicks" : "held"}`,
    fields: ["levelOneBps", "levelTwoBps", "levelThreeBps"].map((key, index): Field => ({
        path: `charges.${kind}.storage.${key}`, label: `${label}, level ${index + 1} (%)`, kind: "bps",
    })),
}))

// Show the effects of whole-slot rounding while editing a battle, including the values it inherits.
export function storagePreview({label, kind, key, base, fields}: typeof STORAGE[number], draft: Draft, defaults?: Draft): string {
    if (draft[key] ?? defaults?.[key]) return `${label} · Disabled`
    if (kind === "spread" && (draft.spreadUnlimited ?? defaults?.spreadUnlimited)) return `${label} · Unlimited`
    if (kind === "enclose" && (draft.enclosuresUnlimited ?? defaults?.enclosuresUnlimited)) return `${label} · Unlimited`
    const valueOf = (path: string) => Number(draft.values[path]?.trim() || defaults?.values[path] || NaN)
    const held = Math.round(valueOf(base))
    const limits = fields.map(field => held + Math.floor(held * Math.round(valueOf(field.path) * 100) / 10000))
    return `${label} · ${[held, ...limits].map(n => Number.isFinite(n) ? n : "—").join(" → ")}`
}

// The values of the set's JSON, by their path. The boxes are the boxes' (boxRules.ts), what they hold the bonuses'
// (bonusRules.ts) and the quizzes the quizzes' (quizRules.ts): planet keeps only what a hand holds and what a charge does
// when it is spent.
export const GROUPS: {title: string, fields: Field[]}[] = [
    {title: "Clicks", fields: [
        {path: "clicks.tempo", label: "Refill, times as fast", kind: "number"},
        {path: "clicks.perSecond", label: "Clicks a second", kind: "number"},
        {path: "clicks.burst", label: "Clicks in hand", kind: "whole"},
        {path: "clicks.newAccountClicks", label: "New account, clicks in hand", kind: "number"},
        {path: "clicks.fastStart", label: "New account, signed-in pace for (s)", kind: "seconds"},
        {path: "clicks.linkedMultiplier", label: "Signed in, times as fast", kind: "number"},
        {path: "clicks.scopeMultiplier", label: "Address, in accounts", kind: "number"},
        {path: "clicks.v6ScopeMultiplier", label: "IPv6 address, in accounts", kind: "number"},
        {path: "clicks.guestScopeMultiplier", label: "Guests of an address, in accounts", kind: "number"},
    ]},
    {title: "Charges", fields: [
        {path: "charges.refill.held", label: "Refills held", kind: "whole"},
        {path: "charges.spread.clicks", label: "Spread clicks held", kind: "whole"},
        {path: "charges.spread.rings", label: "Spread rings, 1 to 3", kind: "whole"},
        {path: "charges.bomb.held", label: "Bombs held", kind: "whole"},
        {path: "charges.bomb.rings", label: "Bomb rings", kind: "number"},
        {path: "charges.enclose.maxTiles", label: "Enclose tiles, at most", kind: "whole"},
        {path: "charges.enclose.held", label: "Enclosures held", kind: "whole"},
        {path: "charges.shield.held", label: "Shields held", kind: "whole"},
        {path: "charges.shield.perTile", label: "Shields on a tile, at most", kind: "whole"},
        {path: "charges.virus.held", label: "Viruses held", kind: "whole"},
        {path: "charges.virus.infections", label: "Virus infections, at most", kind: "whole"},
        {path: "charges.virus.every", label: "Virus spreads every (s)", kind: "seconds"},
        {path: "charges.mine.held", label: "Mines held", kind: "whole"},
        {path: "charges.mine.rings", label: "Mine blast rings, 1 to 3", kind: "whole"},
        {path: "charges.rally.held", label: "Rallies held", kind: "whole"},
        {path: "charges.rally.rings", label: "Rally ring, in tile spacings, 1 to 50", kind: "number"},
        {path: "charges.rally.lasts", label: "Rally lasts (s)", kind: "seconds"},
        {path: "charges.rally.cost", label: "A click inside a rally costs, 0.1 to 1", kind: "number"},
        {path: "charges.trap.held", label: "Traps held", kind: "whole"},
        {path: "charges.trap.clicks", label: "Clicks a trap takes, at least 1", kind: "whole"},
    ]},
    {title: "Storage upgrades", fields: STORAGE.flatMap(kind => kind.fields)},
    {title: "Arena", fields: [
        {path: "arena.freeze", label: "No play after the fresh map and before the end (s)", kind: "seconds"},
        {path: "seed.capitals.shields", label: "Capital seed: shields on each capital", kind: "whole"},
    ]},
]

const FIELDS = GROUPS.flatMap(group => group.fields)

type ChargeSwitches = Partial<Record<typeof CHARGE_SWITCHES[number]["key"], boolean>>

// A toll step as the form edits it: the share in percent.
export type TollStep = {share: string, slowdown: string}

// A set as the form edits it: every value as typed. Outside default, "" and undefined are default's value. `board` is
// the board an arena's fresh map plays, by name: undefined holds none (default's, or in default the world's), "" the
// world's.
export type Draft = ChargeSwitches & {
    name: string, values: Record<string, string>, frozen?: boolean, allegianceLocked?: boolean, arena?: boolean,
    enclosuresUnlimited?: boolean, spreadUnlimited?: boolean, toll?: TollStep[], reach?: boolean, knockOut?: boolean,
    fixedShields?: boolean, cutOff?: boolean, board?: string, lastFlagStanding?: boolean
    // Saving replaces the whole set, including the wave settings the form does not edit.
    tsunami?: TsunamiRules
}

export function draftOf(set: RuleSet): Draft {
    const rules = set.rules ?? new Rules()
    const json = rules.toJson() as JsonObject
    const switches: ChargeSwitches = {}
    for (const {kind, key} of CHARGE_SWITCHES) switches[key] = rules.charges?.[kind]?.off

    return {
        name: set.name,
        values: Object.fromEntries(FIELDS.map(field => [field.path, typedOf(valueAt(json, field.path), field)])),
        enclosuresUnlimited: rules.charges?.enclose?.unlimited,
        spreadUnlimited: rules.charges?.spread?.unlimited,
        tsunami: rules.charges?.bomb?.tsunami,
        ...switches,
        frozen: rules.frozen,
        allegianceLocked: rules.allegianceLocked,
        arena: rules.arena?.on,
        board: rules.arena?.board,
        lastFlagStanding: endsWhenOf(rules.arena?.endsWhen),
        reach: rules.reach,
        knockOut: rules.capitals?.knockOut,
        fixedShields: rules.capitals?.fixedShields,
        cutOff: rules.capitals?.cutOff,
        toll: rules.toll?.steps.map(step => ({
            share: String(Number((step.share * 100).toPrecision(12))), slowdown: String(step.slowdown),
        })),
    }
}

// The rules in force change only through the schedule: a new set starts as a copy of another, with no name. A copy of
// default holds nothing of its own, so it follows default.
export function copyOf(set: RuleSet): Draft {
    return set.name === DEFAULT_SET ? {name: "", values: {}} : {...draftOf(set), name: ""}
}

// Every value the set plays: its own, and default's for the rest. The toll is one value.
export function playedOf(set: RuleSet, defaults: RuleSet | undefined): RuleSet {
    if (defaults === undefined || set.name === DEFAULT_SET) return set
    const base = defaults.rules?.toJson() ?? {}
    return new RuleSet({name: set.name, rules: Rules.fromJson(overlay(base, set.rules?.toJson() ?? {}))})
}

// A name typed, and every value a number; default holds every value. The server holds the rules a set must keep.
export function complete(draft: Draft): boolean {
    const steps = (draft.toll ?? []).flatMap(step => [step.share.trim(), step.slowdown.trim()])
    return draft.name.trim() !== ""
        && numbersTyped(FIELDS, draft.values, draft.name.trim() === DEFAULT_SET)
        && steps.every(value => value !== "" && Number.isFinite(Number(value)))
}

export const SWITCHES = [
    {key: "frozen", label: "Frozen"},
    {key: "allegianceLocked", label: "Flags locked"},
    {key: "arena", label: "Arena"},
    {key: "lastFlagStanding", label: "Ends when one flag stands"},
    {key: "reach", label: "Reach"},
    {key: "knockOut", label: "Knock-out"},
    {key: "fixedShields", label: "No shield on a capital"},
    {key: "cutOff", label: "Cut-off"},
    {key: "enclosuresUnlimited", label: "Enclosures unlimited"},
    {key: "spreadUnlimited", label: "Spread unlimited"},
    ...CHARGE_SWITCHES,
] as const

// Every value the draft holds otherwise than `before`, the set it started from.
export function changesOf(before: Draft, after: Draft): Change[] {
    const changes: Change[] = []
    for (const {key, label} of SWITCHES) {
        if (before[key] !== after[key]) changes.push({label, before: yesOf(before[key]), after: yesOf(after[key])})
    }
    for (const group of GROUPS) {
        for (const field of group.fields) {
            if (sameNumber(before.values[field.path], after.values[field.path])) continue
            changes.push({
                label: `${group.title} · ${field.label}`,
                before: shownOf(field, before.values[field.path]) || "default",
                after: shownOf(field, after.values[field.path]) || "default",
            })
        }
    }
    const inDefault = after.name.trim() === DEFAULT_SET
    if (boardWord(before.board, inDefault) !== boardWord(after.board, inDefault)) {
        changes.push({label: `Arena · ${BOARD_LABEL}`, before: boardWord(before.board, inDefault), after: boardWord(after.board, inDefault)})
    }
    if (tollOf(before.toll) !== tollOf(after.toll)) changes.push({label: "Toll", before: tollOf(before.toll), after: tollOf(after.toll)})
    return changes
}

function endsWhenOf(end: ArenaEnd | undefined): boolean | undefined {
    if (end === undefined || end === ArenaEnd.UNSPECIFIED) return undefined
    return end === ArenaEnd.LAST_FLAG_STANDING
}

export const BOARD_LABEL = "Board its fresh map plays"

// The board an arena plays, in words: by name, the world's, or default's where the set holds none.
export function boardWord(board: string | undefined, inDefault: boolean): string {
    if (board === undefined) return inDefault ? "the world's" : "default"
    return board === "" ? "the world's" : board
}

export function tollOf(steps: TollStep[] | undefined): string {
    if (steps === undefined) return "default"
    return steps.length === 0 ? "none" : steps.map(step => `${step.share}% ×${step.slowdown}`).join(", ")
}

// The values the set holds, and none of default's.
export function ruleSetOf(draft: Draft): RuleSet {
    const json: JsonObject = {}
    const switches: Record<string, boolean | undefined> = {
        "frozen": draft.frozen, "allegianceLocked": draft.allegianceLocked, "arena.on": draft.arena, "reach": draft.reach,
        "capitals.knockOut": draft.knockOut, "capitals.fixedShields": draft.fixedShields, "capitals.cutOff": draft.cutOff,
        "charges.enclose.unlimited": draft.enclosuresUnlimited, "charges.spread.unlimited": draft.spreadUnlimited,
    }
    for (const {kind, key} of CHARGE_SWITCHES) switches[`charges.${kind}.off`] = draft[key]
    for (const [path, on] of Object.entries(switches)) {
        if (on !== undefined) put(json, path, on)
    }
    for (const field of FIELDS) {
        const typed = (draft.values[field.path] ?? "").trim()
        if (typed !== "") put(json, field.path, jsonOf(Number(typed), field))
    }
    if (draft.tsunami !== undefined) put(json, "charges.bomb.tsunami", draft.tsunami.toJson())
    if (draft.board !== undefined) put(json, "arena.board", draft.board)
    if (draft.lastFlagStanding !== undefined) {
        put(json, "arena.endsWhen", draft.lastFlagStanding ? "ARENA_END_LAST_FLAG_STANDING" : "ARENA_END_TIME")
    }
    if (draft.toll !== undefined) {
        json.toll = {steps: draft.toll.map(step => ({share: Number(step.share) / 100, slowdown: Number(step.slowdown)}))}
    }

    return new RuleSet({name: draft.name.trim(), rules: Rules.fromJson(json)})
}

export async function saveRuleSet(planet: PlanetAdmin, draft: Draft): Promise<void> {
    await planet.saveRuleSet({set: ruleSetOf(draft)})
}
