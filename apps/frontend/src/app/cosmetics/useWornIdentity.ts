import {knownItem} from "./collection/catalog.ts"
import {useWorn, useWornCosmetics} from "./wornStore.ts"

// Only public slots with art this client can draw. A season stays with its piece after the sale closes.
const edition = /^(?:demo|(?:season[._-]?|s)?\d+)$/

export function refreshWornIdentity(accountId: string) {
    useWorn.getState().expire(accountId)
}

export function useWornIdentity(accountId?: string) {
    const {nameplate: plate, frame, badge} = useWornCosmetics(accountId)
    return {
        nameplate: plate?.startsWith("nameplate.") && knownItem(plate) ? plate : undefined,
        frame: frame === "frame.orbit" || frame === "frame.pl" ||
            (frame?.startsWith("frame.") && edition.test(frame.slice(6))) ? frame : undefined,
        badge: badge?.startsWith("badge.") && edition.test(badge.slice(6)) ? badge : undefined,
    }
}
