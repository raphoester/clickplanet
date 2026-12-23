// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, waitFor} from "@testing-library/react"
import type {ClashesBackend, ClashRules} from "../../backends/clashes.ts"
import {PLAIN_TURN} from "../../backends/turn.ts"
import ClashesRuntime from "./ClashesRuntime.tsx"
import {pauseClashes, useClashAccess, useClashDoor} from "./clashDoor.ts"
import {useScreen} from "../hud/screenStore.ts"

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

    it("keeps clashes paused if the map thaws during a visible or hidden Battle", () => {
        expect(pauseClashes({...PLAIN_TURN, kind: "battle", endsAt: 1}, false)).toBe(true)
        expect(pauseClashes({...PLAIN_TURN, battleActive: true}, false)).toBe(true)
    })

    it("disconnects a flag with no stakes and drops the open invitation before restoring access", async () => {
        const stop = vi.fn()
        const backend = {...refusing(), rules: vi.fn(async () => ({} as ClashRules)), follow: vi.fn(() => stop)}
        const loading = Promise.resolve(backend as unknown as ClashesBackend)
        function Page({blocked}: {blocked: boolean}) {
            const allowed = useClashAccess(blocked)
            return allowed && <ClashesRuntime backend={loading} country="fr" ground={() => undefined}/>
        }
        const {rerender} = render(<Page blocked={false}/>)
        await waitFor(() => expect(useClashDoor.getState().on).toBe(true))
        act(() => {
            useClashDoor.getState().watch({clashId: "pending", live: true})
            useClashDoor.getState().show("pending")
            useScreen.getState().openSheet("clashes")
        })
        rerender(<Page blocked/>)
        expect(stop).toHaveBeenCalledOnce()
        expect(useScreen.getState().sheet).not.toBe("clashes")
        expect(useScreen.getState().menuTab).not.toBe("clashes")
        expect(useClashDoor.getState()).toMatchObject({on: false, shown: undefined, watching: undefined})
        rerender(<Page blocked={false}/>)
        await waitFor(() => expect(backend.follow).toHaveBeenCalledTimes(2))
        expect(useClashDoor.getState().shown).toBeUndefined()
        useScreen.setState(useScreen.getInitialState(), true)
    })

    it("stops spectating when the map freezes and reopens clashes on the same connection", async () => {
        const rules: ClashRules = {
            organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 100, mostBet: 100,
            mostTeamSize: 2, mostCountries: 4, freeOrganised: 3, freeJoined: 10, startDelayMs: 5000, games: ["plane"],
        }
        const stop = vi.fn()
        const backend = {...refusing(), rules: vi.fn(async () => rules), follow: vi.fn(() => stop)}
        const props = {backend: Promise.resolve(backend as unknown as ClashesBackend), country: "fr", ground: () => undefined}
        const runtime = (frozen: boolean) => <ClashesRuntime {...props} paused={pauseClashes(PLAIN_TURN, frozen)}/>
        const {rerender} = render(runtime(true))

        await waitFor(() => expect(backend.follow).toHaveBeenCalledTimes(1))
        expect(useClashDoor.getState().on).toBe(false)

        rerender(runtime(false))
        expect(useClashDoor.getState().on).toBe(true)

        act(() => useClashDoor.getState().watch({clashId: "c-1", live: true}))
        rerender(runtime(true))
        expect(useClashDoor.getState().on).toBe(false)
        expect(useClashDoor.getState().watching).toBeUndefined()
        rerender(runtime(false))
        expect(useClashDoor.getState().on).toBe(true)
        expect(useClashDoor.getState().watching).toBeUndefined()
        expect(backend.rules).toHaveBeenCalledTimes(1)
        expect(backend.follow).toHaveBeenCalledTimes(1)
        expect(stop).not.toHaveBeenCalled()
    })
})
