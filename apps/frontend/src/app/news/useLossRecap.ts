import {useEffect, useRef} from "react"
import {LossRecaps} from "../../backends/lossRecaps.ts"
import {awayFrom, LastSeen} from "../../domain/away.ts"
import {newestOf} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useNews} from "./newsStore.ts"

// Each mark goes to the account: a page marks while visible at this pace, and as it is hidden or closed.
export const KEEP_SEEN_MS = 5 * 60_000

// The flag the account played last, in any browser, and when.
function lastSeen(): LastSeen | undefined {
    const newest = newestOf(useGuides.getState().marks, "flagPlayed")
    return newest && {at: newest.at, flag: newest.key}
}

function keepSeen(flag: string) {
    if (flag !== "") useGuides.getState().mark("flagPlayed", flag)
}

// On a return, once the map is up and the account's marks are known: what the flag played then lost since, never
// after the push ask in one page.
export function useLossRecap(source: LossRecaps, ready: boolean, flag: string, board: Promise<{name: string}>) {
    const tellRecap = useNews((news) => news.tellRecap)
    const known = useGuides((guides) => guides.known)
    const playing = useRef(flag)
    useEffect(() => {
        playing.current = flag
    }, [flag])

    useEffect(() => {
        if (!ready || !known) return
        const check = () => {
            const away = awayFrom(lastSeen(), Date.now())
            keepSeen(playing.current)
            if (!away || useNews.getState().pushAsked) return
            Promise.all([source.recap(away.at, away.flag), board])
                .then(([recap, shown]) => {
                    if (recap && recap.board === shown.name && !useNews.getState().pushAsked) tellRecap(recap)
                })
                .catch((e: unknown) => console.error("failed to read what the flag lost", e))
        }
        const keep = () => {
            if (document.visibilityState === "visible") keepSeen(playing.current)
        }
        const turned = () => {
            if (document.visibilityState === "visible") check()
            else keepSeen(playing.current)
        }
        const left = () => keepSeen(playing.current)

        check()
        const timer = setInterval(keep, KEEP_SEEN_MS)
        document.addEventListener("visibilitychange", turned)
        window.addEventListener("pagehide", left)
        return () => {
            clearInterval(timer)
            document.removeEventListener("visibilitychange", turned)
            window.removeEventListener("pagehide", left)
        }
    }, [ready, known, source, board, tellRecap])
}
