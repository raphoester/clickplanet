import {create} from "zustand"
import {PlayerLine} from "../../backends/player.ts"

type PlayerCardStore = {
    player?: PlayerLine
    entry?: "tag" | "profile"
    // The opener knows it is the viewer's own: a guest's page has no account id to compare with.
    own?: boolean
    open: (player: PlayerLine, entry?: "tag" | "profile", own?: boolean) => void
    close: () => void
}

export const usePlayerCard = create<PlayerCardStore>()((set) => ({
    open: (player, entry = "profile", own = false) => set({player, entry, own}),
    close: () => set({player: undefined, entry: undefined, own: undefined}),
}))
