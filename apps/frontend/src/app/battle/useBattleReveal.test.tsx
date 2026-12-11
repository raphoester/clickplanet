// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render} from "@testing-library/react"
import {ClosedRound} from "../../backends/standings.ts"
import {Battle} from "../../domain/battle.ts"
import {NO_MARKS, withMarks} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {DAY_BRIEF_WAIT_MS} from "../../domain/battleBrief.ts"
import {BattleRevealState, useBattleReveal} from "./useBattleReveal.ts"

const battle: Battle = {entryId: "entry-1", since: 1, endsAt: 2, description: "", roundId: "entry-1"}
const later: Battle = {entryId: "entry-2", since: 3, endsAt: 4, description: "", roundId: "entry-2"}

const dayEnded = (endedAt: number): ClosedRound => ({
    moment: "day", season: 0, number: 24, roundId: "season-0/day-24", endedAt, finale: false, standings: [], before: [],
    after: [], times: 1, startedAt: 0, entryId: "", takes: [], players: [],
})

const read = dayEnded(3)

let latest: BattleRevealState

function Harness({battle, closed}: {battle?: Battle, closed: ClosedRound | undefined}) {
    latest = useBattleReveal(battle, closed)
    return null
}

beforeEach(() => {
    useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
})

afterEach(() => {
    cleanup()
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    vi.useRealTimers()
})

describe("useBattleReveal", () => {
    it("announces a battle once per account", () => {
        const {rerender} = render(<Harness battle={battle} closed={read}/>)
        expect(latest.battle).toEqual(battle)

        act(() => latest.dismiss())
        expect(latest.battle).toBeUndefined()
        expect(useGuides.getState().unsent).toEqual([expect.objectContaining({guide: "battle", key: "entry-1"})])

        rerender(<Harness battle={later} closed={read}/>)
        expect(latest.battle).toEqual(later)
    })

    it("remembers what another browser of the account announced", () => {
        useGuides.setState({marks: withMarks(NO_MARKS, [{guide: "battle", key: "entry-1", at: 1}])})
        render(<Harness battle={battle} closed={read}/>)
        expect(latest.battle).toBeUndefined()
    })

    it("announces nothing before the account's marks are known", () => {
        useGuides.setState({known: false})
        render(<Harness battle={battle} closed={read}/>)
        expect(latest.battle).toBeUndefined()
    })

    it("announces nothing with no battle", () => {
        render(<Harness closed={read}/>)
        expect(latest.battle).toBeUndefined()
    })

    it("waits for the day the battle ended to be debriefed", () => {
        const {rerender} = render(<Harness battle={later} closed={dayEnded(1)}/>)
        expect(latest.battle).toBeUndefined()

        rerender(<Harness battle={later} closed={read}/>)
        expect(latest.battle).toEqual(later)
    })

    it("waits no longer than the limit when the day's debrief never comes", () => {
        vi.useFakeTimers()
        render(<Harness battle={later} closed={undefined}/>)
        expect(latest.battle).toBeUndefined()

        act(() => vi.advanceTimersByTime(DAY_BRIEF_WAIT_MS))
        expect(latest.battle).toEqual(later)
    })
})
