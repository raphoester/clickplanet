import {useWornCosmetics} from "../cosmetics/wornStore.ts"
import {emotePacks} from "./emotes.ts"

export function useEmotePack(accountId?: string): string | undefined {
    const {emotes} = useWornCosmetics(accountId)
    return emotePacks.find(pack => pack.id === emotes)?.id
}
