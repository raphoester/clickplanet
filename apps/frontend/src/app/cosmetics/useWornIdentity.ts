import {canonicalFrameId} from "../../domain/cosmetics.ts"
import {knownItem} from "./collection/catalog.ts"
import {useWorn, useWornCosmetics} from "./wornStore.ts"

export function refreshWornIdentity(accountId: string) {
    useWorn.getState().expire(accountId)
}

export function useWornIdentity(accountId?: string) {
    const {nameplate, frame, badge} = useWornCosmetics(accountId)
    // Older appearances can carry both slots. A current frame always wins, even on the map.
    const item = frame || nameplate
    const design = item && canonicalFrameId(item)
    return {
        frame: design && (design.startsWith("frame.") || design.startsWith("nameplate.")) && knownItem(design)
            ? design : undefined,
        badge: badge?.startsWith("badge.") && knownItem(badge) ? badge : undefined,
    }
}
