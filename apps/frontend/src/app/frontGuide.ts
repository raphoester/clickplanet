import {useEffect, useState} from "react"
import {COUNTRY_STORAGE_KEY} from "./countryPreference.ts"
import {ListenForClicks} from "./clicks/acceptedClicks.ts"
import {TakesReader} from "../backends/progression.ts"

export const FRONT_GUIDE_STORAGE_KEY = "clickplanet-front-guide"

// The tiles a first visit takes before its pages open as any other's.
export const GUIDED_TAKES = 50

// The longest the page waits for the account's takes. Past it the page is not guided: a returning player is never.
export const ACCOUNT_TAKES_WAIT_MS = 4_000

type Store = Pick<Storage, "getItem" | "setItem">

const browserStore = (): Store => window.localStorage

// Whether the page is guided to its front, and shows the tapping hand.
export type FrontGuide = {guided: boolean, tap: boolean}

export const NOT_GUIDED: FrontGuide = {guided: false, tap: false}

// The guided takes this browser counted. Before the country is stored: a browser with none starts its count at 0. A
// browser that played before the guide, or keeps nothing, counts as done.
export function enterFrontGuide(storeOf: () => Store = browserStore): number {
    try {
        const store = storeOf()
        const takes = store.getItem(FRONT_GUIDE_STORAGE_KEY)
        if (takes !== null) return Number.isFinite(Number(takes)) ? Number(takes) : GUIDED_TAKES
        if (store.getItem(COUNTRY_STORAGE_KEY) !== null) return GUIDED_TAKES
        store.setItem(FRONT_GUIDE_STORAGE_KEY, "0")
        return 0
    } catch {
        return GUIDED_TAKES
    }
}

// The more of the browser's count and the account's: an account that played in another browser is no newcomer here.
export function frontGuideOf(browserTakes: number, accountTakes: number | undefined): FrontGuide {
    const takes = Math.max(browserTakes, accountTakes ?? 0)
    return {guided: takes < GUIDED_TAKES, tap: takes === 0}
}

// A page with no account yet is a newcomer's: the account's takes are read only when it holds one. An error or a wait
// past ACCOUNT_TAKES_WAIT_MS guides nothing.
export async function decideFrontGuide(browserTakes: number, takes: TakesReader, waitMs = ACCOUNT_TAKES_WAIT_MS): Promise<FrontGuide> {
    if (browserTakes >= GUIDED_TAKES) return NOT_GUIDED
    let timer: ReturnType<typeof setTimeout> | undefined
    const late = new Promise<never>((_, reject) => {
        timer = setTimeout(() => reject(new Error("the account's takes came too late")), waitMs)
    })
    try {
        return frontGuideOf(browserTakes, await Promise.race([takes.ownTakes(), late]))
    } catch (e) {
        console.error("could not read the account's takes: the page is not guided", e)
        return NOT_GUIDED
    } finally {
        clearTimeout(timer)
    }
}

// A guided browser that has not taken a tile yet.
export function firstTakeAhead(storeOf: () => Store = browserStore): boolean {
    try {
        return storeOf().getItem(FRONT_GUIDE_STORAGE_KEY) === "0"
    } catch {
        return false
    }
}

export function countGuidedTake(storeOf: () => Store = browserStore) {
    try {
        const store = storeOf()
        const takes = Number(store.getItem(FRONT_GUIDE_STORAGE_KEY) ?? GUIDED_TAKES)
        if (takes < GUIDED_TAKES) store.setItem(FRONT_GUIDE_STORAGE_KEY, String(takes + 1))
    } catch (e) {
        console.error("Could not count a guided take", e)
    }
}

// The front guide once known: none while the account's takes are read. A guided page reads them again for each account
// it comes to hold: a player who signs in, with no reload, to an account that played elsewhere is no newcomer.
export function useFrontGuide(front: Promise<FrontGuide>, takes: TakesReader, accountId: string | undefined): FrontGuide | undefined {
    const [known, setKnown] = useState<{front: Promise<FrontGuide>, guide: FrontGuide}>()
    useEffect(() => {
        let live = true
        void front.then((guide) => {
            if (live) setKnown({front, guide})
        })
        return () => {
            live = false
        }
    }, [front])
    const guide = known?.front === front ? known.guide : undefined
    const guided = guide?.guided ?? false
    useEffect(() => {
        if (!guided || accountId === undefined) return
        let live = true
        takes.ownTakes().then(
            (count) => {
                if (!live || count === undefined || count < GUIDED_TAKES) return
                endGuidedTakes()
                setKnown({front, guide: NOT_GUIDED})
            },
            (e: unknown) => console.error("could not read the account's takes", e),
        )
        return () => {
            live = false
        }
    }, [front, takes, guided, accountId])
    return guide
}

// The browser's count is done: its next page reads no takes.
export function endGuidedTakes(storeOf: () => Store = browserStore) {
    try {
        storeOf().setItem(FRONT_GUIDE_STORAGE_KEY, String(GUIDED_TAKES))
    } catch (e) {
        console.error("Could not end the guided takes", e)
    }
}

export function useGuidedTakes(guided: boolean, listenForClicks: ListenForClicks) {
    useEffect(() => {
        if (!guided) return
        return listenForClicks(({took}) => {
            if (took) countGuidedTake()
        })
    }, [guided, listenForClicks])
}
