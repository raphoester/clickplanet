import {createRoot} from "react-dom/client"
import {lineOf} from "../nameplates/nameplate.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import {usePlayerCard} from "../players/playerCardStore.ts"
import {useDisplaySettings} from "../settings/displaySettingsStore.ts"
import type {PlayerTagWriter} from "../viewer/playerTags.ts"
import PlayerTag from "./PlayerTag.tsx"

// The globe's tags, drawn by React: each tag a root of its own in the element the globe hands in, so it reads the
// nameplates and the badges as any name on the page does. The switch is "Player names on the map" in Settings.
export function playerTagWriter(own: () => string | undefined): PlayerTagWriter {
    return {
        write(element, accountId, countryId) {
            const root = createRoot(element)
            let shown = countryId
            root.render(<PlayerTag accountId={accountId} countryId={countryId}/>)
            return {
                flag(countryId) {
                    if (countryId === shown) return
                    shown = countryId
                    root.render(<PlayerTag accountId={accountId} countryId={countryId}/>)
                },
                // The card's flag is the one the tag wears, as the holder card's is its take's.
                open() {
                    const player = lineOf(accountId, shown, useNameplates.getState().nameplates[accountId])
                    if (player) usePlayerCard.getState().open(player, "tag")
                },
                // Not in the frame that asked: React refuses an unmount while it renders.
                erase: () => queueMicrotask(() => root.unmount()),
            }
        },
        own,
        on: () => useDisplaySettings.getState().playerTags,
    }
}
