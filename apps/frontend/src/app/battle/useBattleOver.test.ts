// @vitest-environment jsdom
import {describe, expect, it} from "vitest"
import {act, renderHook} from "@testing-library/react"
import {Debrief} from "../../backends/turn.ts"
import {Battle} from "../../domain/battle.ts"
import {useBattleOver} from "./useBattleOver.ts"

const now = Date.UTC(2026, 11, 7, 19, 54)
const battle: Battle = {entryId: "entry-siege", since: now - 54 * 60_000, endsAt: now + 66 * 60_000, description: "", roundId: "entry-siege"}
const moved: Battle = {...battle, endsAt: now + 30_000}

type Props = {battle?: Battle, debrief?: Debrief, finished?: string}

function follow(initial: Props) {
    return renderHook((props: Props) => useBattleOver(props.battle, props.debrief, props.finished), {initialProps: initial})
}

describe("useBattleOver", () => {
    it("says the battle is over at once when its arena finished, and waits for the results", () => {
        const {result, rerender} = follow({battle})
        expect(result.current.over).toBeUndefined()

        rerender({battle, finished: "entry-siege"})
        expect(result.current.over?.entryId).toBe("entry-siege")
        expect(result.current.awaiting).toBe(true)

        rerender({battle: moved, finished: "entry-siege"})
        rerender({finished: "entry-siege"})
        expect(result.current.over?.entryId).toBe("entry-siege")
    })

    it("says it once: the turn that ends after the finish shows nothing again", () => {
        const {result, rerender} = follow({battle})
        rerender({battle, finished: "entry-siege"})
        act(() => result.current.dismiss())

        rerender({battle: moved, finished: "entry-siege"})
        rerender({finished: "entry-siege"})
        expect(result.current.over).toBeUndefined()
    })

    it("ignores another arena's finish", () => {
        const {result, rerender} = follow({battle})
        rerender({battle, finished: "entry-other"})
        expect(result.current.over).toBeUndefined()
    })

    it("on a page opened after the finish, says it as the moved end ends the turn", () => {
        const {result, rerender} = follow({battle: moved})
        expect(result.current.over).toBeUndefined()

        rerender({})
        expect(result.current.over?.entryId).toBe("entry-siege")
        expect(result.current.awaiting).toBe(true)
    })

    it("an earlier arena's finish says nothing of the next battle", () => {
        const next: Battle = {...battle, entryId: "entry-next", roundId: "entry-next"}
        const {result, rerender} = follow({finished: "entry-siege"})
        rerender({battle: next, finished: "entry-siege"})
        expect(result.current.over).toBeUndefined()
    })
})
