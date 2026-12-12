import {create} from "zustand"
import type {Pin} from "../../domain/flags.ts"
import type {MailOpens} from "../../domain/mailLink.ts"
import {flagRowsOf, renamable, Submission} from "../../domain/flagSubmissions.ts"
import type {ShopEntry} from "../shop/journey.ts"
import {useDismissedFlagRows} from "./dismissedFlagRows.ts"
import {useFlags} from "./flagsStore.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"

// A pin, and the place the page names there: a province or a landmass; none at sea, or for a pin the page was given.
export type PinnedPlace = {pin: Pin, place?: string}

// What the player typed, kept while the form is put aside to aim the pin, and on the paywall for Back and Fix it.
export type Draft = {
    name: string
    file?: File
    pinned?: PinnedPlace
    // The code of the recording of the game's library its flag plays as its anthem; none for none.
    anthem?: string
    // The account's submission that waits, which this change of it takes the place of. A new flag replaces none: it
    // waits beside the others.
    replaces?: string
    // The name another flag took from the flag this one sends again: the form does not send it under that name.
    taken?: string
}

// The shop's door opens the account's flags once they are read, or a new one when it has none; the picker's doors a
// new flag. A flag is made, then paid; a flag held gets its time, and one whose time ended is claimed, on its own page.
export type Step =
    | {kind: "door", to: Door}
    | {kind: "hub"}
    | {kind: "make"}
    // As sent, and what was typed for it: a read may come back before the server lists it, and the page keeps its
    // picture alone.
    | {kind: "pay", submission: Submission, typed?: Draft}
    // Add time to a flag held, or claim one whose time ended. fromHub: Back goes to the account's flags.
    | {kind: "flag", flag: string, fromHub: boolean}

// Where a door lands once the submissions are read: the account's flags, a new flag, or one submission's page, which a
// mail's link opens.
type Door = "hub" | "make" | {submission: string}

const EMPTY: Draft = {name: ""}

type FlagFormStore = {
    entry?: ShopEntry
    shown: boolean
    step: Step
    aiming: boolean
    draft: Draft
    // A new flag: the picker's row, and the picker's search that found no country, as typed.
    open: (typed?: string, entry?: ShopEntry) => void
    // The shop's door: the account's flags, or a new one when it has none.
    openShop: (entry?: ShopEntry) => void
    // A mail's link: that flag's pay page, or the account's flags. A flag the account did not send opens its own.
    openMail: (opens: MailOpens) => void
    // From the account's flags: a new flag, beside the ones that wait.
    addNew: () => void
    // The pay page of a flag: its holder's Add time, or a claim.
    payFor: (flag: string, fromHub?: boolean, entry?: ShopEntry) => void
    // Back to the account's flags.
    toHub: () => void
    // The door's step, once the submissions are read.
    land: () => void
    compose: (draft?: Draft) => void
    edit: (changes: Partial<Draft>) => void
    aim: () => void
    pinned: (pinned: PinnedPlace) => void
    putAway: () => void
    // Step 2 for a flag: the one Next sent, reviewed while it is paid for, or the one a change found reviewed already.
    showPaywall: (submission: Submission, typed?: Draft, entry?: ShopEntry) => void
    // Back to the flag sent: a change of the one that waits, or after a rejection or once another flag took its name a
    // new one, with what was typed.
    back: (submission: Submission) => void
    close: () => void
}

function landed(to: Door, typed: string): Pick<FlagFormStore, "step" | "draft"> {
    const {read, submissions, held, credits} = useFlagSubmissions.getState()
    if (!read) return {step: {kind: "door", to}, draft: {name: typed}}
    if (typeof to === "object") {
        const id = to.submission
        const sent = submissions.find((submission) => submission.id === id)
        if (sent) return {step: {kind: "pay", submission: sent}, draft: EMPTY}
        to = "hub"
    }
    const rows = flagRowsOf({submissions, held}, useFlags.getState().catalog, useDismissedFlagRows.getState().dismissed)
    if (to === "hub" && rows.length + credits.length > 0) return {step: {kind: "hub"}, draft: EMPTY}
    return {step: {kind: "make"}, draft: {name: typed}}
}

// The picture is picked again once the page forgot it: it keeps none.
function againOf(submission: Submission, typed: Draft): Draft {
    if (typed.file) return {...typed, replaces: undefined}
    return {name: submission.name, pinned: submission.pin && {pin: submission.pin}, anthem: submission.anthem}
}

export const useFlagForm = create<FlagFormStore>()((set) => ({
    shown: false,
    step: {kind: "door", to: "make"},
    aiming: false,
    draft: EMPTY,
    open: (typed = "", entry) => set({shown: true, entry, aiming: false, ...landed("make", typed.trim())}),
    openShop: (entry) => set({shown: true, entry, aiming: false, ...landed("hub", "")}),
    openMail: (opens) => set({
        shown: true, entry: "mail", aiming: false, ...landed(opens.kind === "flags" ? "hub" : {submission: opens.id}, ""),
    }),
    addNew: () => set({shown: true, aiming: false, step: {kind: "make"}, draft: EMPTY}),
    payFor: (flag, fromHub = false, entry) => set((state) => ({
        shown: true, entry: entry ?? state.entry, aiming: false, step: {kind: "flag", flag, fromHub}, draft: EMPTY,
    })),
    toHub: () => set({shown: true, aiming: false, step: {kind: "hub"}, draft: EMPTY}),
    land: () => set(({step, draft}) => step.kind === "door" ? landed(step.to, draft.name) : {}),
    compose: (draft = EMPTY) => set({shown: true, step: {kind: "make"}, aiming: false, draft}),
    edit: (changes) => set(({draft}) => ({draft: {...draft, ...changes}})),
    aim: () => set(({shown}) => shown ? {aiming: true} : {}),
    pinned: (pinned) => set(({draft, aiming}) => aiming ? {aiming: false, draft: {...draft, pinned}} : {}),
    putAway: () => set({aiming: false}),
    showPaywall: (submission, typed, entry) => set(({draft, entry: prior}) => ({
        shown: true, entry: entry ?? prior,
        step: {kind: "pay", submission, typed},
        aiming: false,
        draft: {...draft, replaces: undefined},
    })),
    back: (submission) => set(({draft}) => {
        const again = {...againOf(submission, draft), taken: renamable(submission) ? submission.name : undefined}
        return {step: {kind: "make"}, draft: submission.state === "waiting" ? {...again, replaces: submission.id} : again}
    }),
    close: () => set({shown: false, entry: undefined, step: {kind: "door", to: "make"}, aiming: false, draft: EMPTY}),
}))
