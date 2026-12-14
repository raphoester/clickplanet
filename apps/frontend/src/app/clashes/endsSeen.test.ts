import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {Clash} from "../../backends/clashes.ts"
import {useClashes} from "./clashesStore.ts"
import {markEndsSeen} from "./endsSeen.ts"

const ME = "acc-me"

function over(id: string, phase: Clash["phase"]): Clash {
    return {
        id, version: 9, organiser: ME, board: "earth-2", province: 173, centre: 40, teamSize: 1, phase, openedAt: 1_000, kicked: [],
        players: [{accountId: ME, country: "fr", bet: {epicentre: 0, count: 3}, ready: true, short: false, stake: [1, 2, 3]}],
    }
}

describe("the ends the caller saw", () => {
    let stop: () => void = () => undefined
    beforeEach(() => {
        useClashes.setState(useClashes.getInitialState(), true)
        useClashes.getState().setMe(ME)
    })
    afterEach(() => stop())

    it("are marked once each, when the result card or the called-off card is up", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})
        const {arrive, dismiss} = useClashes.getState()

        arrive([
            {kind: "finished", clash: over("won", "finished"), ranking: ["fr"], outcomes: [], gifts: [], awards: []},
            {kind: "cancelled", clash: over("off", "cancelled"), reason: "operator"},
        ])
        expect(markSeen.mock.calls).toEqual([["won"]])

        useClashes.getState().refuse(undefined)
        expect(markSeen).toHaveBeenCalledTimes(1)

        dismiss()
        expect(markSeen.mock.calls).toEqual([["won"], ["off"]])
    })

    it("are not marked while the caller sits in a clash that goes on", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})

        useClashes.getState().setMine(over("live", "open"))

        expect(markSeen).not.toHaveBeenCalled()
    })

    it("let a failed mark go: the end may show again at the next open", async () => {
        const markSeen = vi.fn().mockRejectedValue(new Error("offline"))
        const info = vi.spyOn(console, "info").mockImplementation(() => undefined)
        stop = markEndsSeen({markSeen})

        useClashes.getState().arrive([{kind: "cancelled", clash: over("off", "cancelled"), reason: "operator"}])
        await Promise.resolve()

        expect(markSeen).toHaveBeenCalledTimes(1)
        expect(info).toHaveBeenCalled()
        info.mockRestore()
    })
})
