// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, renderHook, waitFor} from "@testing-library/react"
import {FrontGuide, GUIDED_TAKES, NOT_GUIDED, useFrontGuide} from "./frontGuide.ts"

const GUIDED: FrontGuide = {guided: true, tap: true}

afterEach(cleanup)

describe("useFrontGuide", () => {
    it("ends the guide when the page signs in to an account that took enough tiles", async () => {
        const front = Promise.resolve(GUIDED)
        const takes = {ownTakes: vi.fn(async () => GUIDED_TAKES)}
        const {result, rerender} = renderHook(
            ({accountId}: {accountId: string | undefined}) => useFrontGuide(front, takes, accountId),
            {initialProps: {accountId: undefined as string | undefined}},
        )
        await waitFor(() => expect(result.current).toEqual(GUIDED))

        rerender({accountId: "player"})

        await waitFor(() => expect(result.current).toEqual(NOT_GUIDED))
    })

    it("keeps guiding an account still new", async () => {
        const front = Promise.resolve(GUIDED)
        const takes = {ownTakes: vi.fn(async () => GUIDED_TAKES - 1)}
        const {result} = renderHook(() => useFrontGuide(front, takes, "newcomer"))

        await waitFor(() => expect(takes.ownTakes).toHaveBeenCalled())

        expect(result.current).toEqual(GUIDED)
    })

    it("reads no takes for a page not guided", async () => {
        const front = Promise.resolve(NOT_GUIDED)
        const takes = {ownTakes: vi.fn(async () => 0)}
        const {result} = renderHook(() => useFrontGuide(front, takes, "player"))

        await waitFor(() => expect(result.current).toEqual(NOT_GUIDED))

        expect(takes.ownTakes).not.toHaveBeenCalled()
    })
})
