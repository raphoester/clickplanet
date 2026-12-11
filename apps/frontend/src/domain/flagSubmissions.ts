import type {FlagCatalog, Pin} from "./flags.ts"
import type {FlagPicture} from "@clickplanet/globe/domain/flagPicture.ts"
import type {Plan} from "./shop.ts"
import type {Marks} from "./guides.ts"

export type SubmissionState = "waiting" | "approved" | "rejected" | "opened"

export type RejectionReason = "not-a-place" | "exists" | "unreadable" | "hateful" | "other"

export type Rejection = {reason: RejectionReason, note: string}

// A flag the player submitted, as its player reads it; times in milliseconds since the epoch.
export type Submission = {
    id: string
    name: string
    pin?: Pin
    // The flag opened from it; empty until then.
    flag: string
    state: SubmissionState
    submittedAt: number
    decidedAt: number
    rejection?: Rejection
    picture?: FlagPicture
    // Its time is paid and held until its flag opens, at its approval; a paid one is not changed.
    paid: boolean
    // A rejection the judge made, not a person: its player may ask a person to look again, once.
    rejectedByJudge?: boolean
    // Its player asked a person to look again: it waits for the operator, and is not changed.
    appealed?: boolean
    // The code of the recording its flag takes as its anthem when it opens.
    anthem?: string
    // It waits or is approved, and another flag holds its name now: it can never open, and no time is sold for it. The
    // first to pay takes a name; an approval reserves none.
    nameTaken?: boolean
}

// The server's: flags.v1.SubmitFlagRequest and CreateSubmissionUploadRequest.
export const MAX_FLAG_NAME_LENGTH = 40
export const MAX_PICTURE_BYTES = 5 * 1024 * 1024
export const PICTURE_TYPES: readonly string[] = ["image/png", "image/jpeg", "image/webp"]
const MIN_PICTURE_WIDTH = 100

// What is sent: the server cuts the spaces at the ends too.
export function flagNameOf(typed: string): string {
    return typed.trim()
}

export function flagNameLength(typed: string): number {
    return [...flagNameOf(typed)].length
}

export function isValidFlagName(typed: string): boolean {
    const length = flagNameLength(typed)
    return length > 0 && length <= MAX_FLAG_NAME_LENGTH
}

export type PictureRefusal = "type" | "size" | "narrow" | "wide" | "small"

export function pictureFileRefusal(file: {type: string, size: number}): PictureRefusal | undefined {
    if (!PICTURE_TYPES.includes(file.type) || file.size === 0) return "type"
    if (file.size > MAX_PICTURE_BYTES) return "size"
    return undefined
}

// Between square and 2 wide by 1 high, at least 100 pixels wide: the shapes a tile and a far view can draw.
export function pictureShapeRefusal(width: number, height: number): PictureRefusal | undefined {
    if (width < MIN_PICTURE_WIDTH) return "small"
    if (width < height) return "narrow"
    if (width > 2 * height) return "wide"
    return undefined
}

// As the tile positions: y is the north pole, and longitude 0 is on -x.
export function pinAt(point: {x: number, y: number, z: number}): Pin {
    const length = Math.hypot(point.x, point.y, point.z) || 1
    const latitude = Math.asin(Math.max(-1, Math.min(1, point.y / length))) * 180 / Math.PI
    const longitude = Math.atan2(point.z, -point.x) * 180 / Math.PI
    return {latitude, longitude}
}

// The point on the unit sphere a pin is at, as pinAt reads one.
export function pointOfPin({latitude, longitude}: Pin): {x: number, y: number, z: number} {
    const phi = latitude * Math.PI / 180
    const lambda = longitude * Math.PI / 180
    return {x: -Math.cos(phi) * Math.cos(lambda), y: Math.sin(phi), z: Math.cos(phi) * Math.sin(lambda)}
}

// A flag the account holds now: its payment opened it or claimed it last. A removed one has the operator's note.
export type Held = {code: string, removalNote?: string}

// What an account reads of its flags: its submissions, the newest first, and the flags it holds.
// Flag time the account holds, to use later on a flag it may pay for.
export type HeldCredit = {id: string, period: Plan}

export type MyFlags = {submissions: Submission[], held: Held[], credits: HeldCredit[]}

export const NO_FLAGS: MyFlags = {submissions: [], held: [], credits: []}

export type HeldCredits = {period: Plan, count: number, first: string}

// The credits held, one entry per length, the shortest first: the first of each is the one spent.
export function creditsByPeriod(credits: readonly HeldCredit[]): HeldCredits[] {
    return (["week", "month", "year"] as const).flatMap((period) => {
        const of = credits.filter((credit) => credit.period === period)
        return of.length === 0 ? [] : [{period, count: of.length, first: of[0].id}]
    })
}

// A credit goes where a payment's time would start now: an approved flag of its own not paid for, never one that waits.
export function creditable(submission: Submission): boolean {
    return submission.state === "approved" && !submission.paid && !submission.nameTaken
}

// A row of the account's flags: a flag it holds, or a flag it sent that did not open. Its key names it in what the player
// dismissed.
export type FlagRow = {kind: "held", held: Held, key: string} | {kind: "sent", submission: Submission, key: string}

// The account's flags as rows: each flag held, then each flag sent whose flag did not open, the newest of a name, and
// none of a name the account holds now. A row the player dismissed goes while it stays done.
export function flagRowsOf(
    {submissions, held}: {submissions: readonly Submission[], held: readonly Held[]},
    catalog: FlagCatalog,
    dismissed: ReadonlySet<string>,
): FlagRow[] {
    const shown = (row: FlagRow) => !(dismissable(row, catalog) && dismissed.has(row.key))
    const rows: FlagRow[] = held.map((flag) => ({kind: "held" as const, held: flag, key: `flag:${flag.code}`})).filter(shown)
    const seen = new Set(held.flatMap(({code}) => catalog.openedName(code)?.toLowerCase() ?? []))
    for (const submission of submissions) {
        const name = submission.name.toLowerCase()
        if (submission.state === "opened" || seen.has(name)) continue
        seen.add(name)
        const row: FlagRow = {kind: "sent", submission, key: submission.id}
        if (shown(row)) rows.push(row)
    }
    return rows
}

// Done, so the player may put it away: a flag removed, a flag rejected, an approved one left unpaid.
export function dismissable(row: FlagRow, catalog: FlagCatalog): boolean {
    if (row.kind === "held") return catalog.soldOf(row.held.code)?.removed === true
    const {state, paid} = row.submission
    return state === "rejected" || (state === "approved" && !paid)
}

// Its player may change it while it waits and is not paid, never once paid, appealed or decided.
export function changeable({state, paid, appealed}: Submission): boolean {
    return state === "waiting" && !paid && !appealed
}

// Another flag took its name before it was paid for: its player sends it again under another name, a new flag, or a
// change of it while it waits. One paid for waits on the team, whose rejection refunds it; one appealed, on a person.
export function renamable({state, paid, appealed, nameTaken}: Submission): boolean {
    return nameTaken === true && (state === "waiting" || state === "approved") && !paid && !appealed
}

// Its player may ask a person to look again at a rejection the judge made, once.
export function appealable({state, rejectedByJudge}: Submission): boolean {
    return state === "rejected" && rejectedByJudge === true
}

// What its player reads: once a submission opened its flag, the flag's state now.
export type ShownState = SubmissionState | "closed"

export type Shown = Omit<Submission, "state"> & {state: ShownState}

export function shownOf(submission: Submission, catalog: FlagCatalog): Shown {
    if (submission.state !== "opened" || !catalog.closedFlag(submission.flag)) return submission
    return {...submission, state: "closed"}
}

export type Decided = Shown & {state: Exclude<ShownState, "waiting">}

function decided(shown: Shown): shown is Decided {
    return shown.state !== "waiting"
}

// The state each submission was last told in, by id, and by id and "/appeal" once a person was asked to look again.
export type Told = Readonly<Record<string, ShownState>>

// A verdict after an appeal is told again: the operator's rejection is the final one.
function toldKeyOf({id, appealed}: Shown): string {
    return appealed ? `${id}/appeal` : id
}

// The decisions not told yet, the newest first: a submission approved, opened, then its flag closed, is told thrice. A
// flag another player claimed since is theirs: nothing of it is told.
export function untold(submissions: readonly Submission[], told: Told, catalog: FlagCatalog, held: readonly Held[]): Decided[] {
    const holds = new Set(held.map(({code}) => code))
    return submissions
        .filter(({state, flag}) => state !== "opened" || holds.has(flag))
        .map((submission) => shownOf(submission, catalog))
        .filter(decided)
        .filter((shown) => told[toldKeyOf(shown)] !== shown.state)
}

const SHOWN_STATES: readonly ShownState[] = ["waiting", "approved", "rejected", "opened", "closed"]

// A decision told is marked by its key and the state told: the state marked last is the one told last.
export function toldMarkOf(key: string, state: string): string {
    return `${key}=${state}`
}

export function toldMarksOf(fresh: readonly Decided[]): string[] {
    return fresh.map((shown) => toldMarkOf(toldKeyOf(shown), shown.state))
}

export function toldOf(marks: Marks): Told {
    const told: Record<string, ShownState> = {}
    const oldestFirst = [...(marks.get("flagSubmission") ?? [])].sort(([, a], [, b]) => a - b)
    for (const [mark] of oldestFirst) {
        const at = mark.lastIndexOf("=")
        const state = mark.slice(at + 1) as ShownState
        if (at > 0 && SHOWN_STATES.includes(state)) told[mark.slice(0, at)] = state
    }
    return told
}
