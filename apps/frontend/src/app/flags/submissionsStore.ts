import {useEffect} from "react"
import {create} from "zustand"
import {FlagSubmitter} from "../../backends/flags.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import {Held, HeldCredit, MyFlags, Submission, untold} from "../../domain/flagSubmissions.ts"
import type {AccountStore} from "../account/accountStore.ts"
import {buyerOf, sameBuyer} from "../shop/buyer.ts"
import {useNews} from "../news/newsStore.ts"
import {useFlags} from "./flagsStore.ts"
import {keepTold, toldSubmissions} from "./toldSubmissions.ts"
import {useGuides} from "../guides/guidesStore.ts"

// A signed-in account submits; a guest offered sign-in is shown the buttons; nobody else sees the entry.
export type Who = "nobody" | "guest" | "player"

type FlagSubmissionsStore = {
    who: Who
    // The account's, the newest first: none for a guest.
    submissions: readonly Submission[]
    // The flags the account holds now, each removed one with its note.
    held: readonly Held[]
    // The flag time the account holds, to use on a flag.
    credits: readonly HeldCredit[]
    // Whether a read ended since the store was served.
    read: boolean
    setWho: (who: Who) => void
    // None forgets the list.
    serve: (submitter: FlagSubmitter | undefined) => void
    refresh: () => Promise<MyFlags | undefined>
    // The answer of a send, before the next read says it, in the place of the one it replaced.
    submitted: (submission: Submission, replaced?: string) => void
    // The answer of an appeal, before the next read says it, in its place: none once signed out, as none is held.
    changed: (submission: Submission) => void
}

export const useFlagSubmissions = create<FlagSubmissionsStore>()((set, get) => {
    let submitter: FlagSubmitter | undefined
    let served = 0
    let reading: Promise<MyFlags | undefined> | undefined
    let queued: Promise<MyFlags | undefined> | undefined

    // A caller checking a spend needs the answer to a read started after it asked, even if a read is in flight.
    const read = (): Promise<MyFlags | undefined> => {
        const from = submitter
        if (!from) return Promise.resolve(undefined)
        const generation = served
        if (reading) {
            queued ??= reading.then(() => {
                if (generation !== served) return
                queued = undefined
                return read()
            })
            return queued
        }
        reading = from.myFlags().then(
            (flags) => {
                if (generation !== served) return
                set({...flags, read: true})
                return flags
            },
            (e: unknown) => {
                console.error("could not read the flags you submitted", e)
                return undefined
            },
        ).finally(() => {
            if (generation !== served) return
            reading = undefined
            if (!get().read) set({read: true})
        })
        return reading
    }

    return {
        who: "nobody",
        submissions: [],
        held: [],
        credits: [],
        read: false,
        setWho: (who) => set({who}),
        serve: (next) => {
            submitter = next
            served += 1
            reading = undefined
            queued = undefined
            set({submissions: [], held: [], credits: [], read: false})
            read()
        },
        refresh: read,
        submitted: (submission, replaced) => {
            if (submitter === undefined) return
            set(({submissions}) => ({
                submissions: [submission, ...submissions.filter(({id}) => id !== submission.id && id !== replaced)],
            }))
        },
        changed: (submission) => {
            set(({submissions}) => ({submissions: submissions.map((kept) => kept.id === submission.id ? submission : kept)}))
        },
    }
})

export const VERDICT_READ_EVERY_MS = 3_000
export const VERDICT_READ_FOR_MS = 120_000

// The judge reviews a flag within seconds of its send, paid or not: while the paywall shows one that waits, its verdict
// is read again, for a while.
export function useVerdictReads(waiting: boolean, now: () => number = Date.now): void {
    useEffect(() => {
        if (!waiting) return
        const until = now() + VERDICT_READ_FOR_MS
        const timer = setInterval(() => {
            if (now() >= until) {
                clearInterval(timer)
                return
            }
            useFlagSubmissions.getState().refresh()
        }, VERDICT_READ_EVERY_MS)
        return () => clearInterval(timer)
    }, [waiting, now])
}

// A signed-in account's submissions: read at once, each time the flags stream opens, and when the form opens; each
// decision the page sees first is told once on the news line.
export function useFlagSubmissionsFeed(submitter: FlagSubmitter, account: Pick<AccountStore, "state" | "subscribe">): void {
    useEffect(() => {
        const {setWho, serve, refresh} = useFlagSubmissions.getState()
        let current: ReturnType<typeof buyerOf>
        const update = () => {
            const state = account.state()
            const previous = current
            current = buyerOf(state)
            if (!sameBuyer(previous, current)) {
                if (previous) {
                    const {told, dismiss} = useNews.getState()
                    for (const news of told) if (news.kind === "submission" || news.kind === "shop") dismiss(news)
                }
                serve(current ? submitter : undefined)
            }
            const who = current ? "player" : state.kind === "ready" && state.offered.length ? "guest" : "nobody"
            if (who !== useFlagSubmissions.getState().who) setWho(who)
        }
        update()
        const stopAccount = account.subscribe(update)
        const stopOpenings = useFlags.subscribe((flags, was) => {
            if (current && (flags.openings !== was.openings || heldChanged(flags.catalog, was.catalog))) void refresh()
        })
        return () => {
            stopAccount()
            stopOpenings()
            serve(undefined)
            setWho("nobody")
        }
    }, [submitter, account])

    useEffect(() => {
        const stopSubmissions = useFlagSubmissions.subscribe(({submissions, held}, was) => {
            if (submissions !== was.submissions || held !== was.held) tellDecisions()
        })
        const stopFlags = useFlags.subscribe(({catalog, read}, was) => {
            if (catalog !== was.catalog || read !== was.read) tellDecisions()
        })
        const stopGuides = useGuides.subscribe(({known}, was) => {
            if (known && !was.known) tellDecisions()
        })
        return () => {
            stopSubmissions()
            stopFlags()
            stopGuides()
        }
    }, [])
}

// A flag held that closes, comes back or opens for another player: the removal's note and who holds it are read with
// the submissions.
function heldChanged(catalog: FlagCatalog, was: FlagCatalog): boolean {
    if (catalog === was) return false
    return useFlagSubmissions.getState().held
        .some(({code}) => catalog.closedFlag(code) !== was.closedFlag(code))
}

// Not before the list of flags is read: an opened flag would be told open, then closed.
function tellDecisions(): void {
    const {catalog, read} = useFlags.getState()
    if (!read) return
    const told = toldSubmissions()
    if (told === undefined) return
    const {submissions, held} = useFlagSubmissions.getState()
    const fresh = untold(submissions, told, catalog, held)
    if (fresh.length === 0) return
    keepTold(fresh)
    useNews.getState().tellSubmission(fresh[0])
}
