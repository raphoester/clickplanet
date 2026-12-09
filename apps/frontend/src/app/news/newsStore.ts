import {create} from "zustand"
import {newest, tell as told, without} from "@clickplanet/ui/told.ts"
import {BombDrop} from "../../backends/backend.ts"
import {Fortified} from "../../domain/fortify.ts"
import {Decided} from "../../domain/flagSubmissions.ts"
import type {ShopReturn} from "../../domain/shopReturn.ts"
import type {LossRecap} from "../../backends/lossRecaps.ts"

export type News =
    | {kind: "bomb", drop: BombDrop, land: string | undefined, grounds: string[], id: number}
    | {kind: "fortify", fortified: Fortified, id: number}
    | {kind: "attack", id: number}
    // Whether the player wants an alert when its land is attacked: up until it answers or closes it.
    | {kind: "push", id: number}
    | {kind: "welcome", recruiter: string, flagName: string, id: number}
    // A decision on a flag the player submitted.
    | {kind: "submission", submission: Decided, id: number}
    // Back from Stripe's page.
    | {kind: "shop", back: ShopReturn, id: number}
    // What the player's flag lost while it was away.
    | {kind: "recap", recap: LossRecap, id: number}

type NewsStore = {
    // The last news of each kind, the newest last.
    told: readonly News[]
    // This page showed a recap, or the push ask: never both.
    recapped: boolean
    pushAsked: boolean
    tellBomb: (drop: BombDrop, land: string | undefined, grounds: string[]) => void
    tellFortified: (fortified: Fortified) => void
    tellAttack: () => void
    tellPush: () => void
    tellWelcome: (recruiter: string, flagName: string) => void
    tellSubmission: (submission: Decided) => void
    tellShop: (back: ShopReturn) => void
    tellRecap: (recap: LossRecap) => void
    dismiss: (news: News) => void
}

export const newestNews = (news: NewsStore): News | undefined => newest(news.told)

export const lastFortified = (news: NewsStore) => news.told.find((told) => told.kind === "fortify")

export const useNews = create<NewsStore>()((set) => {
    let tellings = 0
    const tell = (news: News) => set((store) => ({told: told(store.told, news, (was) => was.kind === news.kind)}))

    return {
        told: [],
        recapped: false,
        pushAsked: false,
        tellBomb: (drop, land, grounds) => tell({kind: "bomb", drop, land, grounds, id: ++tellings}),
        tellFortified: (fortified) => {
            if (fortified.news) tell({kind: "fortify", fortified, id: ++tellings})
        },
        tellAttack: () => tell({kind: "attack", id: ++tellings}),
        tellPush: () => {
            set({pushAsked: true})
            tell({kind: "push", id: ++tellings})
        },
        tellWelcome: (recruiter, flagName) => tell({kind: "welcome", recruiter, flagName, id: ++tellings}),
        tellSubmission: (submission) => tell({kind: "submission", submission, id: ++tellings}),
        tellShop: (back) => tell({kind: "shop", back, id: ++tellings}),
        tellRecap: (recap) => {
            set({recapped: true})
            tell({kind: "recap", recap, id: ++tellings})
        },
        dismiss: (news) => set((store) => ({told: without(store.told, news)})),
    }
})
