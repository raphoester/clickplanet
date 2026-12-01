// A marketing mail's links open the game on what the mail is about: /play?submission=<id>&m=<mail id> that flag's pay
// page, and /play?flags=mine&m=<mail id> (its "and 2 more") the account's flags. m is the mail's id: promo keeps its
// first click, and the shop counts the checkouts of the visit it started, by their source.
export const SUBMISSION_PARAM = "submission"
export const FLAGS_PARAM = "flags"
export const MAIL_PARAM = "m"
const MINE = "mine"

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/

// What the link opens.
export type MailOpens = { kind: "submission", id: string } | { kind: "flags" }

export type MailLink = {
    // The mail's id, none for a link that carried none or not one.
    mail?: string
    opens?: MailOpens
}

export function mailLinkOf(url: URL): MailLink | undefined {
    const mail = url.searchParams.get(MAIL_PARAM)
    const submission = url.searchParams.get(SUBMISSION_PARAM)
    const opens: MailOpens | undefined = submission !== null && UUID.test(submission)
        ? {kind: "submission", id: submission}
        : url.searchParams.get(FLAGS_PARAM) === MINE ? {kind: "flags"} : undefined
    const kept = mail !== null && UUID.test(mail) ? mail : undefined
    if (kept === undefined && opens === undefined) return undefined
    return {mail: kept, opens}
}

export function hasMailLink(url: URL): boolean {
    return url.searchParams.has(MAIL_PARAM) || url.searchParams.has(SUBMISSION_PARAM)
        || url.searchParams.get(FLAGS_PARAM) === MINE
}

export function withoutMailLink(url: URL): URL {
    const stripped = new URL(url)
    stripped.searchParams.delete(MAIL_PARAM)
    stripped.searchParams.delete(SUBMISSION_PARAM)
    if (stripped.searchParams.get(FLAGS_PARAM) === MINE) stripped.searchParams.delete(FLAGS_PARAM)
    return stripped
}

// What a link opened, kept through a sign-in that leaves the page: written and read as JSON.
export function mailOpensOf(kept: string | null): MailOpens | undefined {
    if (kept === null) return undefined
    try {
        const read = JSON.parse(kept) as Partial<{ kind: string, id: string }>
        if (read.kind === "flags") return {kind: "flags"}
        if (read.kind === "submission" && typeof read.id === "string" && UUID.test(read.id)) {
            return {kind: "submission", id: read.id}
        }
    } catch {
        return undefined
    }
    return undefined
}

// The source a checkout opened in the visit a mail's link started carries: the shop counts the pages opened and paid
// by it, and promo reads them back for the mail.
export function mailSourceOf(mail: string): string | undefined {
    return UUID.test(mail) ? `mail:${mail}` : undefined
}
