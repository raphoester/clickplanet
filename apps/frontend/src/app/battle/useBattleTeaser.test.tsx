// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, waitFor} from "@testing-library/react"
import {FakePromoBackend} from "../../backends/fakePromoBackend.ts"
import {BattleToCome} from "../../backends/turn.ts"
import {BATTLE_TEASER_EVERY_MS} from "../../domain/battleTeaser.ts"
import {NO_MARKS, withMarks} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {acceptedClicks, AcceptedClicks} from "../clicks/acceptedClicks.ts"
import {useTeaserCards} from "./teaserCardsStore.ts"
import {BattleTeaserState, useBattleTeaser} from "./useBattleTeaser.ts"

const HOUR = 60 * 60 * 1000
const now = Date.UTC(2026, 10, 5, 8)
const battle: BattleToCome = {
    entryId: "tonight", startsAt: Date.UTC(2026, 10, 5, 20), endsAt: Date.UTC(2026, 10, 5, 21),
    description: "", times: 2, endsSeason: false, roundId: "tonight",
}

let latest: BattleTeaserState
let clicks: AcceptedClicks
let promo: FakePromoBackend

function Harness({next = battle, at = now, guided = false}: {next?: BattleToCome, at?: number, guided?: boolean}) {
    latest = useBattleTeaser(next, at, guided, clicks.listenForClicks)
    return null
}

beforeEach(() => {
    vi.useFakeTimers({toFake: ["Date"]})
    vi.setSystemTime(now)
    useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
    clicks = acceptedClicks()
    promo = new FakePromoBackend()
    useTeaserCards.getState().serve(promo)
})

afterEach(() => {
    cleanup()
    useTeaserCards.getState().serve(undefined)
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    vi.useRealTimers()
})

describe("useBattleTeaser", () => {
    it("teases the next battle with promo's cards", async () => {
        render(<Harness/>)

        await waitFor(() => expect(latest.teaser?.cards).toEqual(promo.cards))
        expect(latest.teaser?.battle).toEqual(battle)
        expect(promo.asked).toEqual(["tonight"])
    })

    it("teases nothing for a battle with no cards, and keeps nothing", async () => {
        promo.cards = []
        render(<Harness/>)

        await waitFor(() => expect(promo.asked).toEqual(["tonight"]))
        expect(latest.teaser).toBeUndefined()
        expect(useGuides.getState().unsent).toEqual([])
    })

    it("teases nothing before the account's marks are known, nor what another browser told", () => {
        useGuides.setState({known: false})
        const {rerender} = render(<Harness/>)
        expect(promo.asked).toEqual([])

        act(() => useGuides.setState({known: true, marks: withMarks(NO_MARKS, [{guide: "battleTeaser", key: "tonight", at: now - HOUR}])}))
        rerender(<Harness/>)
        expect(promo.asked).toEqual([])
    })

    it("asks nothing before the day of the battle", () => {
        render(<Harness at={battle.startsAt - 25 * HOUR}/>)

        expect(latest.teaser).toBeUndefined()
        expect(promo.asked).toEqual([])
    })

    it("tells the account again once the hours passed, not before", async () => {
        const {rerender} = render(<Harness/>)
        await waitFor(() => expect(latest.teaser).toBeDefined())

        act(() => latest.dismiss(battle))
        expect(latest.teaser).toBeUndefined()
        expect(useGuides.getState().unsent).toEqual([{guide: "battleTeaser", key: "tonight", at: now}])

        const at = now
        rerender(<Harness at={at + BATTLE_TEASER_EVERY_MS - 1}/>)
        expect(latest.teaser).toBeUndefined()
        rerender(<Harness at={at + BATTLE_TEASER_EVERY_MS}/>)
        await waitFor(() => expect(latest.teaser).toBeDefined())
    })

    it("waits until a newcomer took its clicks", async () => {
        render(<Harness guided/>)
        expect(promo.asked).toEqual([])

        act(() => {
            for (let i = 0; i < 29; i++) clicks.record({country: "fr", took: true})
        })
        expect(promo.asked).toEqual([])

        act(() => clicks.record({country: "fr", took: true}))
        await waitFor(() => expect(latest.teaser).toBeDefined())
    })

    it("keeps no mark for a battle that started, so the next one is still teased", async () => {
        render(<Harness/>)
        await waitFor(() => expect(latest.teaser).toBeDefined())

        act(() => latest.dismiss({...battle, entryId: "playing", startsAt: now - HOUR}))

        expect(useGuides.getState().unsent).toEqual([])
        expect(latest.teaser).toBeDefined()
    })

    it("teases the Final Battle by its round", async () => {
        const finale = {...battle, entryId: "", endsSeason: true, roundId: "season-1/finale"}
        render(<Harness next={finale}/>)

        await waitFor(() => expect(latest.teaser?.battle).toEqual(finale))
        expect(promo.asked).toEqual(["season-1/finale"])
    })
})
