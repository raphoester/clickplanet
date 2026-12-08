import {useEffect, useRef} from "react"
import {LossRecaps} from "../../backends/lossRecaps.ts"
import {awayFrom, LastSeen, lastSeenOf} from "../../domain/away.ts"
import {useNews} from "./newsStore.ts"

export const LAST_SEEN_KEY = "clickplanet-last-seen"
const KEEP_SEEN_MS = 30_000

function lastSeen(): LastSeen | undefined {
    try {
        return lastSeenOf(window.localStorage.getItem(LAST_SEEN_KEY))
    } catch {
        return undefined
    }
}

function keepSeen(flag: string) {
    try {
        window.localStorage.setItem(LAST_SEEN_KEY, JSON.stringify({at: Date.now(), flag}))
    } catch {
        // storage unavailable: lastSeen() reads nothing either
    }
}

// On a return, once the map is up: what the flag played then lost since, never after the push ask in one page.
export function useLossRecap(source: LossRecaps, ready: boolean, flag: string, board: Promise<{name: string}>) {
    const tellRecap = useNews((news) => news.tellRecap)
    const playing = useRef(flag)
    useEffect(() => {
        playing.current = flag
    }, [flag])

    useEffect(() => {
        if (!ready) return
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
    }, [ready, source, board, tellRecap])
}
