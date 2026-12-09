// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, renderHook, waitFor} from "@testing-library/react"
import {StrictMode} from "react"
import {useNews} from "../news/newsStore.ts"
import {PushAsks} from "../../backends/pushAsks.ts"
import {usePushAsk} from "./usePushAsk.ts"
import {usePush} from "./pushStore.ts"

const pushed = () => useNews.getState().told.some((news) => news.kind === "push")

beforeEach(() => usePush.getState().set("off"))

afterEach(() => {
    useNews.setState(useNews.getInitialState(), true)
    usePush.setState(usePush.getInitialState(), true)
})

function asking(shown: boolean) {
    const asks: PushAsks = {ask: vi.fn(async () => shown), answer: vi.fn(async () => {}), permit: vi.fn(async () => {})}
    renderHook(() => usePushAsk(asks), {wrapper: StrictMode})
    return asks
}

const attackEnds = () => {
    act(() => useNews.getState().tellAttack())
    const attack = useNews.getState().told.find((news) => news.kind === "attack")!
    act(() => useNews.getState().dismiss(attack))
}

describe("usePushAsk", () => {
    it("never asks where no alert can reach the browser, or it is on already", async () => {
        for (const state of ["unsupported", "blocked", "on"] as const) {
            usePush.getState().set(state)
            const asks = asking(true)

            attackEnds()

            await new Promise((resolve) => setTimeout(resolve, 0))
            expect(asks.ask).not.toHaveBeenCalled()
            useNews.setState(useNews.getInitialState(), true)
        }
    })

    it("asks once the browser is read, when the moment ended before", async () => {
        usePush.getState().set("unknown")
        const asks = asking(true)

        attackEnds()
        expect(asks.ask).not.toHaveBeenCalled()
        act(() => usePush.getState().set("off"))

        await waitFor(() => expect(pushed()).toBe(true))
    })

    it("asks once the moment of the attack ends, and tells the card when the server says so", async () => {
        const asks = asking(true)

        act(() => useNews.getState().tellAttack())
        expect(asks.ask).not.toHaveBeenCalled()
        const attack = useNews.getState().told.find((news) => news.kind === "attack")!
        act(() => useNews.getState().dismiss(attack))

        await waitFor(() => expect(pushed()).toBe(true))
        expect(asks.ask).toHaveBeenCalledTimes(1)
    })

    it("tells nothing when the server does not ask this account", async () => {
        const asks = asking(false)

        attackEnds()

        await waitFor(() => expect(asks.ask).toHaveBeenCalledTimes(1))
        expect(pushed()).toBe(false)
    })

    it("asks once a page", async () => {
        const asks = asking(false)

        attackEnds()
        attackEnds()

        await waitFor(() => expect(asks.ask).toHaveBeenCalledTimes(1))
    })

    it("asks nothing in a page that showed a recap", async () => {
        const asks = asking(true)
        act(() => useNews.getState().tellRecap({tiles: 40, takers: [{flag: "de", tiles: 40, tile: 7}], board: "earth-1"}))

        attackEnds()

        await act(async () => {})
        expect(asks.ask).not.toHaveBeenCalled()
        expect(pushed()).toBe(false)
    })

    it("asks nothing before an attack", () => {
        const asks = asking(true)

        expect(asks.ask).not.toHaveBeenCalled()
    })
})
