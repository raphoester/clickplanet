// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, waitFor} from "@testing-library/react"
import type {ClashesBackend, ClashRules} from "../../backends/clashes.ts"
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

    it("hides clashes for a Battle and reopens them on the same connection", async () => {
        const rules: ClashRules = {
            organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 100, mostBet: 100,
            mostTeamSize: 2, mostCountries: 4, freeOrganised: 3, freeJoined: 10, startDelayMs: 5000, games: ["plane"],
        }
        const stop = vi.fn()
        const backend = {...refusing(), rules: vi.fn(async () => rules), follow: vi.fn(() => stop)}
        const props = {backend: Promise.resolve(backend as unknown as ClashesBackend), country: "fr", ground: () => undefined}
        const {rerender} = render(<ClashesRuntime {...props} paused/>)

        await waitFor(() => expect(backend.follow).toHaveBeenCalledTimes(1))
        expect(useClashDoor.getState().on).toBe(false)

        rerender(<ClashesRuntime {...props}/>)
        expect(useClashDoor.getState().on).toBe(true)

        rerender(<ClashesRuntime {...props} paused/>)
        expect(useClashDoor.getState().on).toBe(false)
        expect(backend.rules).toHaveBeenCalledTimes(1)
        expect(stop).not.toHaveBeenCalled()
    })
})
