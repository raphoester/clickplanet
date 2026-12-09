import {useEffect, useRef} from "react"
import {PushAsks} from "../../backends/pushAsks.ts"
import {deviceOf} from "../../domain/device.ts"
import {useNews} from "../news/newsStore.ts"
import {usePush} from "./pushStore.ts"

export const PUSH_DEVICE = deviceOf(navigator.userAgent, navigator.maxTouchPoints)

// Once a page, as the moment its flag is under attack ends: the server says whether this account is asked. Only where an
// alert can reach this browser and is not on yet: never where push cannot work, is not offered, or is blocked.
export function usePushAsk(asks: PushAsks) {
    const attacked = useNews((news) => news.told.some((told) => told.kind === "attack"))
    const tellPush = useNews((news) => news.tellPush)
    const recapped = useNews((news) => news.recapped)
    const askable = usePush((push) => push.state === "off")
    const seen = useRef(false)
    const asked = useRef(false)

    useEffect(() => {
        if (attacked) {
            seen.current = true
            return
        }
        if (!seen.current || asked.current || recapped || !askable) return
        asked.current = true
        asks.ask(PUSH_DEVICE)
            .then((shown) => shown && tellPush())
            .catch((e: unknown) => console.error("failed to ask for alerts", e))
    }, [attacked, asks, tellPush, recapped, askable])
}
