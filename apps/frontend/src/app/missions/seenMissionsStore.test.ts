import {afterEach, describe, expect, it, vi} from "vitest"
import {Mission} from "../../backends/missions.ts"
import {NO_MARKS, withMarks} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useSeenMissions} from "./seenMissionsStore.ts"

const bank: Mission = {
    id: "bank",
    order: {kind: "takeFor", country: "fr", goal: 60, taken: 60},
    done: true,
    paid: false,
}

afterEach(() => useGuides.setState({known: false, marks: NO_MARKS, unsent: []}))

describe("the seen missions", () => {
    it("are none before the account's marks are known, and marks nothing", () => {
        useSeenMissions.getState().markSeen([bank])

        expect(useSeenMissions.getState().seen).toBeUndefined()
        expect(useGuides.getState().unsent).toEqual([])
    })

    it("start from the account's marks, at the furthest stage seen", () => {
        useGuides.setState({known: true, marks: withMarks(NO_MARKS, [
            {guide: "mission", key: "bank:new", at: 1},
            {guide: "mission", key: "bank:done", at: 2},
        ])})

        expect(useSeenMissions.getState().seen).toEqual({bank: "done"})
    })

    it("mark what was shown on the account", () => {
        useGuides.setState({known: true})

        useSeenMissions.getState().markSeen([bank])

        expect(useSeenMissions.getState().seen).toEqual({bank: "done"})
        expect(useGuides.getState().unsent).toEqual([expect.objectContaining({guide: "mission", key: "bank:done"})])
    })

    it("mark nothing when what was shown did not change", () => {
        useGuides.setState({known: true})
        useSeenMissions.getState().markSeen([bank])
        const told = vi.fn()
        const stop = useGuides.subscribe(told)

        useSeenMissions.getState().markSeen([bank])

        expect(told).not.toHaveBeenCalled()
        stop()
    })
})
