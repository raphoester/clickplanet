import {useWornCosmetics} from "../cosmetics/wornStore.ts"

export function useEmotePack(accountId?: string): string | undefined {
    const worn = useWornCosmetics(accountId)
    return worn.emotes
}
