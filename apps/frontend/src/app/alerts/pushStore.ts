import {useEffect} from "react"
import {create} from "zustand"
import {PushState, TurnedOn, WebPush} from "./webPush.ts"

type PushStore = {
    // This browser's attack alerts, as the card and the switch show them.
    state: PushState
    set: (state: PushState) => void
}

export const usePush = create<PushStore>()((set) => ({
    state: "unknown",
    set: (state) => set({state}),
}))

// At load and on each change of account, a subscription this browser holds is sent again, so the server holds the
// account and the language it plays in now. A change of language reloads the page.
export function useWebPush(push: WebPush, accountId: string | undefined) {
    const set = usePush((store) => store.set)
    useEffect(() => {
        let stale = false
        push.refresh().then(
            (state) => {
                if (!stale) set(state)
            },
            (e: unknown) => {
                console.error("could not read the attack alerts of this browser", e)
                if (!stale) push.read().then((state) => !stale && set(state), () => !stale && set("unsupported"))
            },
        )
        return () => {
            stale = true
        }
    }, [push, accountId, set])
}

// The card's Yes, or the switch: the store shows what the browser answered.
export async function turnPushOn(push: WebPush, answered?: Promise<void>): Promise<TurnedOn> {
    const turned = await push.turnOn(answered)
    if (turned !== "dismissed") usePush.getState().set(turned)
    return turned
}

// The switch shows the browser's state after, whether the server heard the off or not.
export async function turnPushOff(push: WebPush): Promise<void> {
    try {
        await push.turnOff()
    } finally {
        usePush.getState().set(await push.read().catch((): PushState => "off"))
    }
}
