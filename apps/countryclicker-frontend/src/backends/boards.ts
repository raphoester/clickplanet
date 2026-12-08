// Which board the page draws, and the reload when a room plays another (docs/board.md). A copy of ClickPlanet's
// BoardChanges (apps/frontend/src/backends/boards.ts), cut to a stream: a match's state is never the browser's copy.
//
// A page draws one board for its life: the one the tab last played, kept in sessionStorage. A match's state that names
// another reloads the page, as a restart does (restarts.ts), never a rebuild in place.

import {FIRST_BOARD} from "../domain/board.ts"

const STORAGE_KEY = "countryclicker-board"

export type BoardMemory = {
    read(): string | undefined
    write(board: string): void
}

// The tab's own: a reload keeps it, another tab does not see it, and a page with no storage draws the first board.
export function sessionMemory(storage: () => Storage = () => window.sessionStorage): BoardMemory {
    return {
        read: () => {
            try {
                return storage().getItem(STORAGE_KEY) ?? undefined
            } catch {
                return undefined
            }
        },
        write: (board) => {
            try {
                storage().setItem(STORAGE_KEY, board)
            } catch {
                // No storage: the reload draws the first board, and its match reloads it no more.
            }
        },
    }
}

// A board this build does not carry, after the reload that would have fetched a newer build.
export class StaleBundleError extends Error {
    constructor(readonly board: string) {
        super(`the room plays board "${board}", which this page does not carry, even after a reload`)
        this.name = "StaleBundleError"
    }
}

export type BoardChangesOptions = {
    reload: () => void
    // Whether this build carries the board.
    carries: (board: string) => boolean
    memory?: BoardMemory
}

export class BoardChanges {
    readonly board: string
    private readonly reload: () => void
    private readonly carries: (board: string) => boolean
    private readonly memory: BoardMemory
    private reloading = false

    constructor(options: BoardChangesOptions) {
        this.reload = options.reload
        this.carries = options.carries
        this.memory = options.memory ?? sessionMemory()
        const kept = this.memory.read()
        this.board = kept !== undefined && this.carries(kept) ? kept : FIRST_BOARD
    }

    // A match's state named board. Whether the page reloads: another board than the one drawn reloads it once; a
    // board this build does not carry, already reloaded for, fails.
    named(board: string): boolean {
        if (this.reloading) return true
        if (board === "" || board === this.board) return false
        if (!this.carries(board) && this.memory.read() === board) throw new StaleBundleError(board)
        this.reloading = true
        this.memory.write(board)
        this.reload()
        return true
    }
}
