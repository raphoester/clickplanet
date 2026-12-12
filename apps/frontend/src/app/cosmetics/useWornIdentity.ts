import {knownItem} from "./collection/catalog.ts"
import {useWorn, useWornCosmetics} from "./wornStore.ts"

export function refreshWornIdentity(accountId: string) {
    useWorn.getState().expire(accountId)
}

export function useWornIdentity(accountId?: string) {
    const {nameplate, frame, badge} = useWornCosmetics(accountId)
    return {
        nameplate: nameplate?.startsWith("nameplate.") && knownItem(nameplate) ? nameplate : undefined,
        frame: frame?.startsWith("frame.") && knownItem(frame) ? frame : undefined,
        badge: badge?.startsWith("badge.") && knownItem(badge) ? badge : undefined,
    }
}
