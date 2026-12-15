import {useSyncExternalStore} from "react"

// The board's landmass and province names come after the page draws (main.tsx), into the translator, which nothing
// listens to. A line that names a place reads useNamed, so it draws again as they come: a memoized one kept the
// country it read first. Not in page.ts, which the plain home page loads without React.
let times = 0
const readers = new Set<() => void>()

export function named(): void {
    times++
    for (const reader of readers) reader()
}

export function useNamed(): number {
    return useSyncExternalStore(follow, namedTimes)
}

function follow(reader: () => void): () => void {
    readers.add(reader)
    return () => {
        readers.delete(reader)
    }
}

function namedTimes(): number {
    return times
}
