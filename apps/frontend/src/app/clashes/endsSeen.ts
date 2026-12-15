import type {ClashesBackend} from "../../backends/clashes.ts"
import {COMPACT} from "../compact.ts"
import {useScreen} from "../hud/screenStore.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import {lookingAtClashes} from "./clashDoor.ts"
import {endShown, useClashes} from "./clashesStore.ts"

// A clash's end is seen once its card is up where the player looks, the match's end card or the place's: the server
// keeps the mark, so no device shows it again. The check waits for the task to end: the OK of one result shows the
// next end and opens the place, then its payoff closes the place in the same tap, and that next end must wait until
// the place opens on it. Each end is marked once; a mark that fails lets the end show again at the next open.
export function markEndsSeen(backend: Pick<ClashesBackend, "markSeen">): () => void {
    const marked = new Set<string>()
    let check: ReturnType<typeof setTimeout> | undefined
    const mark = () => {
        check = undefined
        const id = endShown(useClashes.getState())
        if (id === undefined || marked.has(id) || !inSight()) return
        marked.add(id)
        backend.markSeen(id).catch((e: unknown) => console.info("could not mark the clash's end seen", e))
    }
    const later = () => {
        if (check === undefined) check = setTimeout(mark)
    }
    later()
    const unlisten = [useClashes.subscribe(later), useScreen.subscribe(later), useMinigames.subscribe(later)]
    return () => {
        clearTimeout(check)
        unlisten.forEach((stop) => stop())
    }
}

function inSight(): boolean {
    if (useMinigames.getState().match !== undefined) return true
    return lookingAtClashes(globalThis.matchMedia?.(COMPACT).matches ?? false)(useScreen.getState())
}
