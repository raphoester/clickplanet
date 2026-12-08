import {useEffect, useRef} from "react"
import {PushAsks} from "../../backends/pushAsks.ts"
import {deviceOf} from "../../domain/device.ts"
import {useNews} from "../news/newsStore.ts"

export const PUSH_DEVICE = deviceOf(navigator.userAgent, navigator.maxTouchPoints)

// Once a page, as the moment its flag is under attack ends: the server says whether this account is asked.
export function usePushAsk(asks: PushAsks) {
    const attacked = useNews((news) => news.told.some((told) => told.kind === "attack"))
    const tellPush = useNews((news) => news.tellPush)
    const recapped = useNews((news) => news.recapped)
    const seen = useRef(false)
    const asked = useRef(false)

    useEffect(() => {
        if (attacked) {
            seen.current = true
            return
        }
        if (!seen.current || asked.current || recapped) return
        asked.current = true
        asks.ask(PUSH_DEVICE)
            .then((shown) => shown && tellPush())
            .catch((e: unknown) => console.error("failed to ask for alerts", e))
    }, [attacked, asks, tellPush, recapped])
}
