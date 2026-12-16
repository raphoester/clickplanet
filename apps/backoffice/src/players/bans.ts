import {Code, ConnectError} from "@connectrpc/connect"
import {AntibotAdmin, PlayerAdmin} from "../clients.ts"
import {BanChange, BanEntry, InspectPlayerResponse, JuryVerdict} from "../gen/grpc/antibot/v1/admin_pb.ts"
import {dateOf, Identities, namesOf} from "./actions.ts"
import {Caller, isAccount} from "./caller.ts"
import {Actor, actorOf} from "./history.ts"

export type Banner = {kind: "jury"} | Actor

export type BanLine = {
    id: string
    on: Caller
    at: Date
    lifted: boolean
    offence: number
    until: Date
    by: Banner
    reason: string
    verdict: JuryVerdict | undefined
    imported: boolean
}

export type Bans = {on: false} | {on: true, lines: BanLine[], names: Identities, unnamed: string | undefined}

// The bans of a player and of its other half, an account's address or an address's account: either can hold the ban.
export async function bansOf(
    antibot: AntibotAdmin, player: PlayerAdmin, caller: Caller, other: Caller | undefined, signal?: AbortSignal,
): Promise<Bans> {
    const keys = [caller, ...(other === undefined ? [] : [other])]
    const accountId = keys.find(isAccount)?.accountId ?? ""
    const scope = keys.map(key => isAccount(key) ? "" : key.scope).find(each => each !== "") ?? ""
    let entries: BanEntry[]
    try {
        entries = (await antibot.listBans({accountId, scope}, {signal})).entries
    } catch (err) {
        if (ConnectError.from(err).code === Code.Unimplemented) return {on: false}
        throw err
    }
    const lines = entries.map(lineOf)
    const accounts = lines.flatMap(line => line.verdict === undefined ? [] : [line.verdict.clickedBy, ...line.verdict.ring])
    const named = await namesOf(player, accounts, signal)
    return {on: true, lines, names: named.identities, unnamed: named.unnamed}
}

function lineOf(entry: BanEntry, index: number): BanLine {
    const on: Caller = entry.caller.case === "accountId" ? {accountId: entry.caller.value} : {scope: entry.caller.value ?? ""}
    const cause = entry.cause?.by
    const base = {
        id: `${index}-${entry.at?.toDate().getTime() ?? 0}`, on, at: dateOf(entry.at),
        lifted: entry.change === BanChange.LIFTED, offence: entry.offence, until: dateOf(entry.until),
        imported: entry.imported,
    }
    if (cause?.case === "jury") return {...base, by: {kind: "jury"}, reason: "", verdict: cause.value}
    if (cause?.case === "operator") {
        return {
            ...base, by: actorOf(cause.value.operatorAccountId, cause.value.client), reason: cause.value.reason,
            verdict: undefined,
        }
    }
    return {...base, by: {kind: "console"}, reason: "", verdict: undefined}
}

// The line that gave the running ban: its end is the ban's end. None for a ban given before reasons were kept.
export function runningOf(lines: BanLine[], reading: InspectPlayerResponse): BanLine | undefined {
    if (reading.banned !== true || reading.bannedUntil === undefined) return undefined
    const until = reading.bannedUntil.toDate().getTime()
    return lines.find(line => !line.lifted && line.until.getTime() === until)
}

// When the running offence began on its key: its first line since the key's last lift.
export function startOf(lines: BanLine[], running: BanLine): Date {
    const same = (line: BanLine) => sameCaller(line.on, running.on)
    const lift = lines.find(line => same(line) && line.lifted && line.at <= running.at)
    const given = lines.filter(line => same(line) && !line.lifted && line.offence === running.offence
        && line.at <= running.at && (lift === undefined || line.at > lift.at))
    return given.length === 0 ? running.at : given[given.length - 1].at
}

export function sameCaller(a: Caller, b: Caller): boolean {
    if (isAccount(a)) return isAccount(b) && a.accountId === b.accountId
    return !isAccount(b) && a.scope === b.scope
}

export function lengthOf(from: Date, to: Date): string {
    const minutes = Math.round((to.getTime() - from.getTime()) / 60_000)
    const days = Math.floor(minutes / 1440)
    if (days >= 360) return plural(Math.round(days / 365.25), "year")
    if (days >= 1 && minutes % 1440 === 0) return plural(days, "day")
    if (days >= 1) return `${plural(days, "day")} ${Math.floor((minutes % 1440) / 60)} h`
    if (minutes >= 60) return minutes % 60 === 0 ? `${minutes / 60} h` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`
    return `${minutes} min`
}

export function leftOf(until: Date, now: Date = new Date()): string {
    if (until <= now) return "ended"
    return lengthOf(now, until)
}

function plural(count: number, unit: string): string {
    return `${count} ${unit}${count === 1 ? "" : "s"}`
}

export function evidenceOf(evidence: string): {rule: string, facts: [string, string][]} {
    const [rule = "", ...rest] = evidence.split(" ").filter(part => part !== "")
    if (rule.includes("=")) return {rule: "", facts: [rule, ...rest].map(factOf)}
    return {rule, facts: rest.map(factOf)}
}

function factOf(part: string): [string, string] {
    const at = part.indexOf("=")
    return at < 0 ? [part, ""] : [part.slice(0, at), part.slice(at + 1)]
}
