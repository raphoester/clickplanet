import {describe, expect, it, vi} from "vitest"
import {type BoardMemory, BoardChanges, StaleBundleError} from "./boards.ts"

function memoryOf(kept?: string): BoardMemory & {kept?: string} {
    const memory: BoardMemory & {kept?: string} = {
        kept,
        read: () => memory.kept,
        write: (board) => {
            memory.kept = board
        },
    }
    return memory
}

const carried = new Set(["d100", "d150", "d79"])

function changesOf(memory: BoardMemory) {
    const reload = vi.fn()
    return {reload, changes: new BoardChanges({reload, carries: (board) => carried.has(board), memory})}
}

describe("BoardChanges", () => {
    it("draws the first board when the tab played none", () => {
        expect(changesOf(memoryOf()).changes.board).toBe("d100")
    })

    it("draws the board the tab last played", () => {
        expect(changesOf(memoryOf("d150")).changes.board).toBe("d150")
    })

    it("draws the first board when the kept one is not carried", () => {
        expect(changesOf(memoryOf("d1")).changes.board).toBe("d100")
    })

    it("keeps the page on the board it draws", () => {
        const {reload, changes} = changesOf(memoryOf("d150"))
        expect(changes.named("d150")).toBe(false)
        expect(changes.named("")).toBe(false)
        expect(reload).not.toHaveBeenCalled()
    })

    it("reloads once onto another board, and keeps it for the reload", () => {
        const memory = memoryOf()
        const {reload, changes} = changesOf(memory)
        expect(changes.named("d79")).toBe(true)
        expect(changes.named("d150")).toBe(true)
        expect(reload).toHaveBeenCalledTimes(1)
        expect(memory.kept).toBe("d79")
        expect(changesOf(memory).changes.board).toBe("d79")
    })

    it("reloads for a newer build once, then fails", () => {
        const memory = memoryOf()
        const first = changesOf(memory)
        expect(first.changes.named("d1")).toBe(true)
        expect(first.reload).toHaveBeenCalled()

        const after = changesOf(memory)
        expect(after.changes.board).toBe("d100")
        expect(() => after.changes.named("d1")).toThrow(StaleBundleError)
        expect(after.reload).not.toHaveBeenCalled()
    })
})
