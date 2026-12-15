import type {ClashesBackend} from "../../backends/clashes.ts"
import {COMPACT} from "../compact.ts"
import {useScreen} from "../hud/screenStore.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import {lookingAtClashes} from "./clashDoor.ts"
import {endShown, useClashes} from "./clashesStore.ts"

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
        // After the task: one tap can open the place on the next end and close it again.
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
