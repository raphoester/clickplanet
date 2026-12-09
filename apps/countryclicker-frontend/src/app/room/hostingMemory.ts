// The room whose Settings tab the owner had open, kept for the tab: a pick of another map reloads the page onto its
// board, and the owner is still setting the room up.
const STORAGE_KEY = "countryclicker-hosting"

export function hostingKept(): string | undefined {
    try {
        return window.sessionStorage.getItem(STORAGE_KEY) ?? undefined
    } catch {
        return undefined
    }
}

export function keepHosting(room: string | undefined): void {
    try {
        if (room === undefined) window.sessionStorage.removeItem(STORAGE_KEY)
        else window.sessionStorage.setItem(STORAGE_KEY, room)
    } catch {
        // No storage: a reload opens the sheet on Players.
    }
}
