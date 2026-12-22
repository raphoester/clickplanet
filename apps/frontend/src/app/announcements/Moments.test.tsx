// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {FakeClipsBackend} from "../../backends/fakeClipsBackend.ts"
import {FakePromoBackend} from "../../backends/fakePromoBackend.ts"
import {FlagMission} from "../../backends/missions.ts"
import {PlayerTitle} from "../../backends/progression.ts"
import {marked, NO_MARKS, newestOf} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {NUDGE_SETTLE_MS, NUDGES_STORAGE_KEY, SALE_SEEN_STORAGE_KEY} from "../../domain/nudges.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {NO_SCHEDULE, useSchedule} from "../battle/scheduleStore.ts"
import {useTeaserCards} from "../battle/teaserCardsStore.ts"
import {acceptedClicks} from "../clicks/acceptedClicks.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {useShop} from "../shop/shopStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {useAnnouncements} from "./announcementsStore.ts"
import Moments from "./Moments.tsx"
import {MOMENTS_CHANNEL} from "./useMomentsAcrossTabs.ts"
import {boardOf} from "../viewer/boards.ts"

const raider: PlayerTitle = {id: "raider", name: "Raider", rank: {trackId: "conquest", trackName: "Conquest", number: 2, count: 5}}
const mission: FlagMission = {
    id: "flag-22",
    order: {kind: "breakShields", country: "pw", goal: 450, reached: 450},
    points: 2,
    done: true,
}

const clicks = acceptedClicks()
const onEarth1 = Promise.resolve(boardOf("earth-1"))
const onEarth2 = Promise.resolve(boardOf("earth-2"))
const moments = (shown: boolean) => <Moments shown={shown}
                                             board={onEarth1}
                                             guided={false}
                                             clips={new FakeClipsBackend()}
                                             onWear={vi.fn()}
                                             listenForClicks={clicks.listenForClicks}
                                             play={vi.fn()}/>

function queueTwo() {
    const {announce} = useAnnouncements.getState()
    announce({kind: "title", title: raider})
    announce({kind: "flagMission", mission, country: "fr"})
}

beforeEach(() => {
    vi.useFakeTimers({shouldAdvanceTime: true})
    window.localStorage.clear()
    useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
})

afterEach(() => {
    cleanup()
    useAnnouncements.setState({queue: [], dismissed: undefined, closedElsewhere: new Set(), holds: new Set()})
    useSchedule.setState(NO_SCHEDULE)
    useTeaserCards.getState().serve(undefined)
    useShop.setState(useShop.getInitialState(), true)
    useWallet.setState(useWallet.getInitialState(), true)
    useShopPanel.setState(useShopPanel.getInitialState(), true)
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    vi.useRealTimers()
})

const PLANS = [
    {plan: "week" as const, amount: 400, currency: "eur", renews: false},
    {plan: "month" as const, amount: 1000, currency: "eur", renews: true},
    {plan: "year" as const, amount: 6000, currency: "eur", renews: true},
]

function onSale(): number {
    const endsAt = Date.now() + 2 * 24 * 60 * 60 * 1000
    useShop.setState({plans: PLANS, sale: {percentOff: 50, endsAt}})
    return endsAt
}

describe("Moments", () => {
    it("waits for the receipt to close before revealing the new streak", () => {
        useWallet.setState({dialog: "result"})
        useAnnouncements.getState().announce({kind: "streak", moment: {kind: "extended", accountId: "ana", from: 0, to: 10}})
        render(moments(true))
        expect(screen.queryByRole("dialog")).toBeNull()
        act(() => useWallet.getState().close())
        expect(screen.getByRole("dialog", {name: "Streak extended! 10 days in a row"})).toBeDefined()
    })

    it("shows nothing before the map is loaded, then the first moment queued", () => {
        queueTwo()
        const {rerender} = render(moments(false))
        expect(screen.queryByRole("dialog")).toBeNull()

        rerender(moments(true))

        expect(screen.getByRole("dialog", {name: "New title! Raider"})).toBeDefined()
    })

    it("holds every moment while a clash's payoff plays, and shows it once the payoff ends", () => {
        queueTwo()
        useAnnouncements.getState().hold("clash-payoff")
        render(moments(true))
        expect(screen.queryByRole("dialog")).toBeNull()

        act(() => useAnnouncements.getState().release("clash-payoff"))

        expect(screen.getByRole("dialog", {name: "New title! Raider"})).toBeDefined()
    })

    it("shows the next moment once the player closes the first", async () => {
        queueTwo()
        render(moments(true))

        act(() => vi.advanceTimersByTime(TITLE_REVEAL.ready * 1000))
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "Close"}))

        expect(screen.getByRole("dialog", {name: "Congratulations! France"})).toBeDefined()
        expect(useAnnouncements.getState().queue).toHaveLength(1)
    })

    it("closes a title another tab of the page closed, and keeps it closed", async () => {
        useAnnouncements.getState().announce({kind: "title", title: raider})
        render(moments(true))
        expect(screen.getByRole("dialog", {name: "New title! Raider"})).toBeDefined()
        const otherTab = new BroadcastChannel(MOMENTS_CHANNEL)

        otherTab.postMessage({closed: "title:raider"})

        await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull())
        act(() => useAnnouncements.getState().announce({kind: "title", title: raider}))
        expect(screen.queryByRole("dialog")).toBeNull()
        otherTab.close()
    })

    it("tells the other tabs of the page when the player closes a title", async () => {
        useAnnouncements.getState().announce({kind: "title", title: raider})
        render(moments(true))
        const otherTab = new BroadcastChannel(MOMENTS_CHANNEL)
        const told = new Promise((resolve) => {
            otherTab.onmessage = (event: MessageEvent) => resolve(event.data)
        })

        act(() => vi.advanceTimersByTime(TITLE_REVEAL.ready * 1000))
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "Close"}))

        expect(await told).toEqual({closed: "title:raider"})
        otherTab.close()
    })

    it("teases the next battle with its cards once the map settled, before any ask, and keeps that it did once closed", async () => {
        const startsAt = Date.now() + 3 * 60 * 60 * 1000
        const next = {entryId: "tonight", startsAt, endsAt: startsAt + 60 * 60 * 1000, description: "", times: 2, endsSeason: false, roundId: "tonight"}
        useSchedule.setState({battles: [next]})
        useTeaserCards.getState().serve(new FakePromoBackend())
        render(moments(true))
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS - 1))
        expect(screen.queryByRole("dialog")).toBeNull()

        await act(async () => vi.advanceTimersByTime(1))
        expect(await screen.findByRole("dialog", {name: "Battle"})).toBeDefined()
        act(() => vi.advanceTimersByTime(TITLE_REVEAL.ready * 1000))
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "To the globe"}))

        expect(screen.queryByRole("dialog")).toBeNull()
        expect(newestOf(useGuides.getState().marks, "battleTeaser")).toMatchObject({key: "tonight"})
    })

    it("asks for a follow after the moments queued at the start, and keeps that it asked", async () => {
        useAnnouncements.getState().announce({kind: "title", title: raider})
        render(moments(true))
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS + TITLE_REVEAL.ready * 1000))
        const user = userEvent.setup({advanceTimers: vi.advanceTimersByTime})

        await user.click(screen.getByRole("button", {name: "Close"}))
        expect(screen.getByRole("dialog", {name: "ClickPlanet on TikTok"})).toBeDefined()

        await user.click(screen.getByRole("button", {name: "Close"}))
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(JSON.parse(window.localStorage.getItem(NUDGES_STORAGE_KEY) ?? "")).toMatchObject({shown: {tiktok: expect.any(Number)}})
    })

    it("asks for the next follow in turn, and keeps that its link was opened", async () => {
        window.localStorage.setItem(NUDGES_STORAGE_KEY, JSON.stringify({shown: {tiktok: Date.now() - 13 * 60 * 60 * 1000}, opened: {}}))
        render(moments(true))
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS))

        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("link", {name: "Subscribe"}))

        expect(screen.queryByRole("dialog")).toBeNull()
        expect(JSON.parse(window.localStorage.getItem(NUDGES_STORAGE_KEY) ?? "")).toMatchObject({opened: {youtube: expect.any(Number)}})
    })

    it("shows the sale in place of any ask, its plans at half price, and its button opens the flag preview", async () => {
        const endsAt = onSale()
        render(moments(true))
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS))

        const shown = screen.getByRole("dialog", {name: "Black Friday"})
        expect(shown.textContent).toContain("-50%")
        expect(screen.getAllByRole("listitem").map((plan) => plan.textContent)).toEqual(["1 week€4€2", "1 month€10€5", "1 year€60€30"])
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "Put your region on the map"}))

        expect(screen.queryByRole("dialog")).toBeNull()
        expect(useShopPanel.getState()).toMatchObject({shown: true, tab: "flagTime", entry: "flag"})
        expect(JSON.parse(window.localStorage.getItem(SALE_SEEN_STORAGE_KEY) ?? "")).toMatchObject({key: String(endsAt)})
        expect(window.localStorage.getItem(NUDGES_STORAGE_KEY), "no ask while the sale runs").toBeNull()
    })

    it("shows the battle's teaser before the sale, then the sale", async () => {
        onSale()
        const startsAt = Date.now() + 3 * 60 * 60 * 1000
        const next = {entryId: "tonight", startsAt, endsAt: startsAt + 60 * 60 * 1000, description: "", times: 2, endsSeason: false, roundId: "tonight"}
        useSchedule.setState({battles: [next]})
        useTeaserCards.getState().serve(new FakePromoBackend())
        render(moments(true))
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS))

        expect(await screen.findByRole("dialog", {name: "Battle"})).toBeDefined()
        act(() => vi.advanceTimersByTime(TITLE_REVEAL.ready * 1000))
        const user = userEvent.setup({advanceTimers: vi.advanceTimersByTime})
        await user.click(screen.getByRole("button", {name: "To the globe"}))

        expect(await screen.findByRole("dialog", {name: "Black Friday"})).toBeDefined()
        await user.click(screen.getByRole("button", {name: "Close"}))
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(window.localStorage.getItem(SALE_SEEN_STORAGE_KEY), "close counts as seen").not.toBeNull()
    })

    it("shows no sale on a first visit", async () => {
        onSale()
        render(<Moments shown board={onEarth1} guided clips={new FakeClipsBackend()} listenForClicks={clicks.listenForClicks}
                        play={vi.fn()} onWear={vi.fn()}/>)
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS))

        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("asks nothing on a first visit", async () => {
        render(<Moments shown board={onEarth1} guided clips={new FakeClipsBackend()} listenForClicks={clicks.listenForClicks}
                        play={vi.fn()} onWear={vi.fn()}/>)
        await act(async () => vi.advanceTimersByTime(NUDGE_SETTLE_MS))

        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("shows a teaser the player asked for at once, with no wait to close it, and keeps that it was told", async () => {
        const play = vi.fn()
        const startsAt = Date.now() + 3 * 24 * 60 * 60 * 1000
        const next = {entryId: "friday", startsAt, endsAt: startsAt + 60 * 60 * 1000, description: "", times: 2, endsSeason: false, roundId: "friday"}
        useAnnouncements.getState().announce({kind: "teaser", battle: next, cards: new FakePromoBackend().cards, asked: true})
        render(<Moments shown board={onEarth1} guided={false} clips={new FakeClipsBackend()} listenForClicks={clicks.listenForClicks}
                        play={play} onWear={vi.fn()}/>)

        expect(screen.getByRole("dialog", {name: "Battle"})).toBeDefined()
        expect(play).not.toHaveBeenCalledWith("title")
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "To the globe"}))

        expect(screen.queryByRole("dialog")).toBeNull()
        expect(newestOf(useGuides.getState().marks, "battleTeaser")).toMatchObject({key: "friday"})
    })

    it("tells an account that saw the world before that it grew, once, on the world's new board", async () => {
        const play = vi.fn()
        const {unmount} = render(<Moments shown board={onEarth2} guided={false} clips={new FakeClipsBackend()}
                                          listenForClicks={clicks.listenForClicks} play={play} onWear={vi.fn()}/>)

        expect(await screen.findByRole("dialog", {name: "The world grew 4× more ground"})).toBeDefined()
        await act(async () => vi.advanceTimersByTime(TITLE_REVEAL.ready * 1000))
        await userEvent.setup({advanceTimers: vi.advanceTimersByTime}).click(screen.getByRole("button", {name: "Close"}))
        expect(marked(useGuides.getState().marks, "worldGrew", "earth-2")).toBe(true)
        unmount()
        useAnnouncements.setState({queue: []})

        render(<Moments shown board={onEarth2} guided={false} clips={new FakeClipsBackend()}
                        listenForClicks={clicks.listenForClicks} play={play} onWear={vi.fn()}/>)
        await act(async () => {})
        expect(screen.queryByRole("dialog", {name: "The world grew 4× more ground"})).toBeNull()
    })

    it("tells nothing while the first visit is not known, nor before the account's marks are", async () => {
        useGuides.setState({known: false})
        const {unmount} = render(<Moments shown board={onEarth2} guided={false} clips={new FakeClipsBackend()}
                                          listenForClicks={clicks.listenForClicks} play={vi.fn()} onWear={vi.fn()}/>)
        await act(async () => {})
        expect(screen.queryByRole("dialog")).toBeNull()
        unmount()

        useGuides.setState({known: true})
        render(<Moments shown board={onEarth2} guided={undefined} clips={new FakeClipsBackend()}
                        listenForClicks={clicks.listenForClicks} play={vi.fn()} onWear={vi.fn()}/>)
        await act(async () => {})
        expect(screen.queryByRole("dialog")).toBeNull()
        expect(useGuides.getState().unsent).toEqual([])
    })

    it("tells a first visit to the new board nothing, and never later", async () => {
        render(<Moments shown board={onEarth2} guided clips={new FakeClipsBackend()}
                        listenForClicks={clicks.listenForClicks} play={vi.fn()} onWear={vi.fn()}/>)
        await act(async () => {})

        expect(screen.queryByRole("dialog")).toBeNull()
        expect(marked(useGuides.getState().marks, "worldGrew", "earth-2")).toBe(true)
    })
})
