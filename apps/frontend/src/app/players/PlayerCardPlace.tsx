import {PlayerInfoBackend} from "../../backends/player.ts"
import {PlayerReporter} from "../../backends/support.ts"
import PlayerCard from "./PlayerCard.tsx"
import {usePlayerCard} from "./playerCardStore.ts"

export type PlayerCardPlaceProps = {
    backend: PlayerInfoBackend
    accountId?: string
    reporter: PlayerReporter
    // Given while the viewer plays as a guest.
    onSignIn?: () => void
}

export default function PlayerCardPlace({backend, accountId, reporter, onSignIn}: PlayerCardPlaceProps) {
    const player = usePlayerCard((card) => card.player)
    const entry = usePlayerCard((card) => card.entry)
    const close = usePlayerCard((card) => card.close)
    const ownByOpener = usePlayerCard((card) => card.own === true)

    if (!player) return null
    const own = ownByOpener || player.accountId === accountId
    return <PlayerCard key={player.accountId}
                       player={player}
                       entry={entry}
                       backend={backend}
                       reporter={own ? undefined : reporter}
                       onSignIn={own && onSignIn ? () => {
                           close()
                           onSignIn()
                       } : undefined}
                       onClose={close}/>
}
