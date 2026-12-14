import type {ClashesBackend} from "../../backends/clashes.ts"
import {endShown, useClashes} from "./clashesStore.ts"

// A clash's end is seen once its card is up, the match's end card or the place's: the server keeps the mark, so no
// device shows it again. Each end is marked once; a mark that fails lets the end show again at the next open.
export function markEndsSeen(backend: Pick<ClashesBackend, "markSeen">): () => void {
    const marked = new Set<string>()
    const mark = () => {
        const id = endShown(useClashes.getState())
        if (id === undefined || marked.has(id)) return
        marked.add(id)
        backend.markSeen(id).catch((e: unknown) => console.info("could not mark the clash's end seen", e))
    }
    mark()
    return useClashes.subscribe(mark)
}
