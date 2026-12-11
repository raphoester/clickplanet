// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, renderHook} from "@testing-library/react"
import {ClosedRound} from "../../backends/standings.ts"
import {REVEAL_WITHIN_MS} from "../../domain/roundReveal.ts"
import {NO_MARKS} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useRoundReveal} from "./useRoundReveal.ts"

const NOW = Date.UTC(2026, 9, 16, 22)

const closedAt = (endedAt: number): ClosedRound => ({
    season: 0, number: 5, endedAt, finale: false, standings: [], before: [], after: [],
    moment: "day", roundId: "season-0/day-5", times: 1, startedAt: 0, entryId: "", takes: [], players: [],
})
const finalBattleAt = (endedAt: number): ClosedRound => ({
    ...closedAt(endedAt), number: 1, finale: true, moment: "battle", times: 3, startedAt: endedAt - 7_200_000, entryId: "entry-final", roundId: "entry-final",
    standings: [{rank: 1, countryCode: "de", share: 0.3, points: 75}],
})

beforeEach(() => {
    vi.useFakeTimers({now: NOW})
    useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
})

afterEach(() => {
    vi.useRealTimers()
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
})

describe("useRoundReveal", () => {
    it("plays a round closed a little before the page opened", () => {
        const closed = closedAt(NOW - 60 * 60 * 1000)

        const {result} = renderHook(() => useRoundReveal(closed, undefined))

        expect(result.current.due).toEqual([{kind: "round", closed}])
    })

    it("plays a round that closes while the page is open", () => {
        const {result, rerender} = renderHook(({race}) => useRoundReveal(race, undefined), {initialProps: {race: undefined as ClosedRound | undefined}})
        expect(result.current.due).toEqual([])

        vi.setSystemTime(NOW + 2 * REVEAL_WITHIN_MS)
        const closed = closedAt(NOW + 2 * REVEAL_WITHIN_MS)
        rerender({race: closed})

        expect(result.current.due).toEqual([{kind: "round", closed}])
    })

    it("plays nothing before the account's marks are known", () => {
        useGuides.setState({known: false})

        expect(renderHook(() => useRoundReveal(closedAt(NOW - 60_000), undefined)).result.current.due).toEqual([])
    })

    it("plays a round once per account", () => {
        const closed = closedAt(NOW - 60_000)
        const {result} = renderHook(() => useRoundReveal(closed, undefined))

        act(() => result.current.dismiss({kind: "round", closed}))

        expect(result.current.due).toEqual([])
        expect(renderHook(() => useRoundReveal(closed, undefined)).result.current.due).toEqual([])
    })

    it("plays the Final Battle's debrief, then the season's results, each once", () => {
        const closed = finalBattleAt(NOW - 60_000)
        const {result} = renderHook(() => useRoundReveal(closed, undefined))
        expect(result.current.due).toEqual([{kind: "over", closed}, {kind: "points", closed}, {kind: "results", closed}])

        act(() => result.current.dismiss({kind: "points", closed}))
        expect(result.current.due).toEqual([{kind: "results", closed}])
        expect(renderHook(() => useRoundReveal(closed, undefined)).result.current.due).toEqual([{kind: "results", closed}])

        act(() => result.current.dismiss({kind: "results", closed}))
        expect(result.current.due).toEqual([])
    })

    it("plays the debrief of the battle the page saw by its round, and not another battle's", () => {
        const closed = finalBattleAt(NOW - 60_000)
        const battle = {entryId: "entry-final", since: closed.startedAt, endsAt: closed.endedAt, description: "", roundId: "entry-final"}

        expect(renderHook(() => useRoundReveal(closed, battle)).result.current.due.map(({kind}) => kind))
            .toEqual(["over", "points", "results"])
        expect(renderHook(() => useRoundReveal(closed, {...battle, entryId: "entry-before", roundId: "entry-before"})).result.current.due)
            .toEqual([{kind: "results", closed}])
    })
})
