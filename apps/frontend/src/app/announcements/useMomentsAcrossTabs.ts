import {useEffect} from "react"
import {announcementKeyOf, closesInEveryTab} from "../../domain/announcements.ts"
import {useAnnouncements} from "./announcementsStore.ts"

export const MOMENTS_CHANNEL = "clickplanet:moments"

type Closed = {closed: string}

function isClosed(data: unknown): data is Closed {
    return typeof data === "object" && data !== null && typeof (data as Closed).closed === "string"
}

export function useMomentsAcrossTabs() {
    useEffect(() => {
        if (typeof BroadcastChannel === "undefined") return
        const channel = new BroadcastChannel(MOMENTS_CHANNEL)
        channel.onmessage = (event: MessageEvent) => {
            if (isClosed(event.data)) useAnnouncements.getState().closeElsewhere(event.data.closed)
        }
        const stop = useAnnouncements.subscribe((state, previous) => {
            const dismissed = state.dismissed
            if (dismissed === undefined || dismissed === previous.dismissed || !closesInEveryTab(dismissed)) return
            channel.postMessage({closed: announcementKeyOf(dismissed)} satisfies Closed)
        })
        return () => {
            stop()
            channel.close()
        }
    }, [])
}
