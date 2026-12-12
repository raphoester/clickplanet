import {useEffect, useRef} from "react"
import {MailLink, MailOpens, mailOpensOf, mailSourceOf} from "../../domain/mailLink.ts"
import {trackShop} from "../shop/journey.ts"
import {useFlagForm} from "./flagFormStore.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"

// The mail this tab's visit came from: the shop counts the checkouts opened after it, by its source.
export const MAIL_KEY = "clickplanet-mail"
// What the link opens, kept through a sign-in that leaves the page for Google's or Discord's.
export const MAIL_OPENS_KEY = "clickplanet-mail-opens"
const MAIL_SIGN_IN = "clickplanet-mail-sign-in"
const LIFETIME = 15 * 60_000

export type MailClicks = {
    clicked(mail: string): Promise<void>
}

// At the page's boot: tells promo the mail's first click, once, keeps the mail and what its link opens in the tab, and
// answers what to open: the link's, or what a link opened before a sign-in left the page.
export function visitFromMail(
    link: MailLink | undefined, clicks: MailClicks, storage: Storage | null = tabStorage(),
): MailOpens | undefined {
    if (link?.mail) {
        void clicks.clicked(link.mail).catch((e) => console.error("could not tell promo a mail's link was opened", e))
        write(storage, MAIL_KEY, link.mail)
    }
    if (link?.opens) {
        remove(storage, MAIL_SIGN_IN)
        write(storage, MAIL_OPENS_KEY, JSON.stringify(link.opens))
        return link.opens
    }
    return mailOpensOf(read(storage, MAIL_OPENS_KEY))
}

// Opens the flow on what the link opens. Once it lands on a page, or the player closes it, the link has done its work.
export function useMailVisit(opens: MailOpens | undefined, storage: Storage | null = tabStorage(), afterSignIn = false): void {
    const who = useFlagSubmissions((store) => store.who)
    const visited = useRef(false)

    // The link already carries the destination across a provider redirect. Only keep a short-lived sign-in
    // marker for a guest. An email sign-in in this same page is counted by FlagSubmissionPlace instead.
    useEffect(() => {
        if (!opens || who === "nobody" || visited.current) return
        visited.current = true
        if (who === "guest") {
            write(storage, MAIL_SIGN_IN, String(Date.now() + LIFETIME))
            return
        }
        const until = Number(read(storage, MAIL_SIGN_IN))
        remove(storage, MAIL_SIGN_IN)
        const now = Date.now()
        if (afterSignIn && until > now && until <= now + LIFETIME) trackShop("auth_return", {entry: "mail", product: "flag"})
    }, [opens, who, storage, afterSignIn])

    useEffect(() => {
        if (!opens) return
        useFlagForm.getState().openMail(opens)
        const clear = () => {
            remove(storage, MAIL_OPENS_KEY)
            remove(storage, MAIL_SIGN_IN)
        }
        if (useFlagForm.getState().step.kind !== "door") return clear()
        const stop = useFlagForm.subscribe(({shown, step, entry}) => {
            if (shown && step.kind === "door" && entry === "mail") return
            clear()
            stop()
        })
        return stop
    }, [opens, storage])
}

// The source every checkout of this tab's visit carries, from the mail its link came from: none for a visit no mail's
// link started, which counts nothing. The tab keeps it through a sign-in and Stripe's page; another tab starts its own.
export function visitSource(storage: Storage | null = tabStorage()): string | undefined {
    const mail = read(storage, MAIL_KEY)
    return mail === null ? undefined : mailSourceOf(mail)
}

// None where the browser refuses it: the link still opens, a sign-in that leaves the page loses it.
function tabStorage(): Storage | null {
    try {
        return window.sessionStorage
    } catch {
        return null
    }
}

function read(storage: Storage | null, key: string): string | null {
    try {
        return storage?.getItem(key) ?? null
    } catch {
        return null
    }
}

function write(storage: Storage | null, key: string, value: string): void {
    try {
        storage?.setItem(key, value)
    } catch (e) {
        console.error("could not keep a mail's visit in the tab", e)
    }
}

function remove(storage: Storage | null, key: string): void {
    try {
        storage?.removeItem(key)
    } catch (e) {
        console.error("could not forget a mail's visit in the tab", e)
    }
}
