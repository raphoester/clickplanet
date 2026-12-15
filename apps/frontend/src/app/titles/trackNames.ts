import {useSyncExternalStore} from "react"

// Every track on the page draws its names at one size: one that does not fit steps them all down.
let small = false
const listeners = new Set<() => void>()

export function stepTrackNamesDown() {
    if (small) return
    small = true
    listeners.forEach((listener) => listener())
}

export function useSmallTrackNames(): boolean {
    return useSyncExternalStore((listener) => {
        listeners.add(listener)
        return () => listeners.delete(listener)
    }, () => small)
}
