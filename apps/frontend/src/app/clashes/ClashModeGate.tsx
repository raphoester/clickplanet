import {type ComponentType, lazy, Suspense} from "react"
import {type ModeDoor, useClashDoor} from "./clashDoor.ts"
import type {ClashModeCardProps} from "./ClashModeCard.tsx"

export default function ClashModeGate({door}: {door: ModeDoor}) {
    const game = useClashDoor((state) => state.modeCard?.door === door ? state.modeCard.game : undefined)
    if (!game) return null
    const close = useClashDoor.getState().closeModeCard
    return <Suspense fallback={null}><ClashModeCard game={game} onClose={() => close(false)} onGotIt={() => close(true)}/></Suspense>
}

const ClashModeCard = lazy<ComponentType<ClashModeCardProps>>(() => import("./ClashModeCard.tsx").catch((e: unknown) => {
    console.error("could not load the clash's mode card", e)
    return {default: () => null}
}))
