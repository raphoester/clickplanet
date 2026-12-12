import {create} from "zustand"
import {PlayerLine} from "../../backends/player.ts"

type PlayerCardStore = {
    player?: PlayerLine
    entry?: "tag" | "profile"
    open: (player: PlayerLine, entry?: "tag" | "profile") => void
    close: () => void
}

export const usePlayerCard = create<PlayerCardStore>()((set) => ({
    open: (player, entry = "profile") => set({player, entry}),
    close: () => set({player: undefined, entry: undefined}),
}))
