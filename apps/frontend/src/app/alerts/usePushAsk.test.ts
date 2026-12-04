// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, renderHook, waitFor} from "@testing-library/react"
import {StrictMode} from "react"
import {useNews} from "../news/newsStore.ts"
import {PushAsks} from "../../backends/pushAsks.ts"
import {usePushAsk} from "./usePushAsk.ts"

const pushed = () => useNews.getState().told.some((news) => news.kind === "push")

afterEach(() => useNews.setState(useNews.getInitialState(), true))

function asking(shown: boolean) {
    const asks: PushAsks = {ask: vi.fn(async () => shown), answer: vi.fn(async () => {})}
    renderHook(() => usePushAsk(asks), {wrapper: StrictMode})
    return asks
}

const attackEnds = () => {
    act(() => useNews.getState().tellAttack())
    const attack = useNews.getState().told.find((news) => news.kind === "attack")!
    act(() => useNews.getState().dismiss(attack))
}

describe("usePushAsk", () => {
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

    it("asks nothing before an attack", () => {
        const asks = asking(true)

        expect(asks.ask).not.toHaveBeenCalled()
    })
})
