// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {act, cleanup, renderHook, waitFor} from "@testing-library/react"
import {FakeChatBackend} from "../../backends/fakeChatBackend.ts"
import {useRoomLog} from "./useRoomLog.ts"

afterEach(cleanup)

describe("a room's log", () => {
    it("follows the writer's access the stream tells, with no reload", async () => {
        const backend = new FakeChatBackend({chatterIntervalMs: 0})
        const {result} = renderHook(() => useRoomLog({backend, accountId: "a-1"}))
        await waitFor(() => expect(result.current.status).toBe("ready"), {timeout: 4000})

        act(() => backend.tellAccess({mayWrite: false, closed: false}))
        expect(result.current.mayWrite).toBe(false)

        act(() => backend.tellAccess({mayWrite: true, closed: false}))
        expect(result.current.mayWrite).toBe(true)

        act(() => backend.tellAccess({mayWrite: false, closed: true}))
        expect(result.current.mayWrite).toBe(false)
        expect(result.current.closed).toBe(true)
    })
})

describe("a closed room", () => {
    it("never shows the input again, whatever a late writer fact tells", async () => {
        const backend = new FakeChatBackend({chatterIntervalMs: 0})
        const {result} = renderHook(() => useRoomLog({backend, accountId: "a-1"}))
        await waitFor(() => expect(result.current.status).toBe("ready"), {timeout: 4000})

        act(() => backend.tellAccess({mayWrite: false, closed: true}))
        act(() => backend.tellAccess({mayWrite: true, closed: false}))

        expect(result.current.closed).toBe(true)
        expect(result.current.mayWrite).toBe(false)
    })
})

describe("a stream that resumes", () => {
    it("takes the access it missed from the history it reads again", async () => {
        const backend = new FakeChatBackend({chatterIntervalMs: 0})
        const {result} = renderHook(() => useRoomLog({backend, accountId: "a-1"}))
        await waitFor(() => expect(result.current.status).toBe("ready"), {timeout: 4000})
        expect(result.current.mayWrite).toBe(true)

        act(() => backend.resume({mayWrite: false, closed: true}))

        await waitFor(() => expect(result.current.closed).toBe(true))
        expect(result.current.mayWrite).toBe(false)
    })
})
