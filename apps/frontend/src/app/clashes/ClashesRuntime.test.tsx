// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render} from "@testing-library/react"
import type {ClashesBackend} from "../../backends/clashes.ts"
import ClashesRuntime from "./ClashesRuntime.tsx"
import {useClashDoor} from "./clashDoor.ts"

function refusing() {
    return {
        rules: vi.fn(() => Promise.reject(new Error("permission denied"))),
        follow: vi.fn(() => () => {}),
        list: vi.fn(async () => []),
        mine: vi.fn(async () => undefined),
        ended: vi.fn(async () => []),
        markSeen: vi.fn(async () => {}),
    }
}

describe("ClashesRuntime", () => {
    afterEach(() => {
        cleanup()
        vi.restoreAllMocks()
    })

    it("asks the rules once on a refusal and opens no stream", async () => {
        const backend = refusing()
        const info = vi.spyOn(console, "info").mockImplementation(() => {})
        const error = vi.spyOn(console, "error").mockImplementation(() => {})
        render(<ClashesRuntime backend={Promise.resolve(backend as unknown as ClashesBackend)} accountId="a-1" country="fr" ground={() => undefined}/>)
        await act(async () => {
            await new Promise((resolve) => setTimeout(resolve, 50))
        })
        expect(backend.rules).toHaveBeenCalledTimes(1)
        expect(backend.follow).not.toHaveBeenCalled()
        expect(backend.list).not.toHaveBeenCalled()
        expect(backend.mine).not.toHaveBeenCalled()
        expect(backend.ended).not.toHaveBeenCalled()
        expect(useClashDoor.getState().on).toBe(false)
        expect(info).toHaveBeenCalledTimes(1)
        expect(error).not.toHaveBeenCalled()
    })
})
