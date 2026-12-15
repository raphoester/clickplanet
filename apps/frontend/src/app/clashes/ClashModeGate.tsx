import {type ComponentType, lazy, Suspense} from "react"
import {useShallow} from "zustand/react/shallow"
import {type ModeDoor, useClashDoor} from "./clashDoor.ts"
import type {ClashModeCardProps} from "./ClashModeCard.tsx"

export default function ClashModeGate({door}: {door: ModeDoor}) {
    const [game, games] = useClashDoor(useShallow((state) => state.modeCard?.door === door ? [state.modeCard.game, state.modeCard.games] : []))
    if (!game) return null
    const close = useClashDoor.getState().closeModeCard
    return <Suspense fallback={null}><ClashModeCard game={game} games={games} onClose={() => close(false)} onGotIt={() => close(true)}/></Suspense>
}

const ClashModeCard = lazy<ComponentType<ClashModeCardProps>>(() => import("./ClashModeCard.tsx").catch((e: unknown) => {
    console.error("could not load the clash's mode card", e)
    return {default: () => null}
}))
