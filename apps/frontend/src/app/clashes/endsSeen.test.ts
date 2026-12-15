import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {Clash} from "../../backends/clashes.ts"
import {useScreen} from "../hud/screenStore.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import {useClashes} from "./clashesStore.ts"
import {markEndsSeen} from "./endsSeen.ts"

const ME = "acc-me"

function over(id: string, phase: Clash["phase"]): Clash {
    return {
        id, version: 9, organiser: ME, board: "earth-2", province: 173, centre: 40, teamSize: 1, game: "plane", phase, openedAt: 1_000, kicked: [],
        players: [{accountId: ME, country: "fr", bet: {epicentre: 0, count: 3}, ready: true, short: false, stake: [1, 2, 3]}],
    }
}

describe("the ends the caller saw", () => {
    let stop: () => void = () => undefined
    beforeEach(() => {
        useClashes.setState(useClashes.getInitialState(), true)
        useClashes.getState().setMe(ME)
        useMinigames.setState(useMinigames.getInitialState(), true)
        useScreen.setState({menuTab: "clashes", menuOpen: true})
        vi.useFakeTimers()
    })
    afterEach(() => {
        stop()
        vi.useRealTimers()
    })

    it("are marked once each, when the result card or the called-off card is up", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})
        const {arrive, dismiss} = useClashes.getState()

        arrive([
            {kind: "finished", clash: over("won", "finished"), ranking: ["fr"], outcomes: [], gifts: [], awards: []},
            {kind: "cancelled", clash: over("off", "cancelled"), reason: "operator"},
        ])
        vi.runAllTimers()
        expect(markSeen.mock.calls).toEqual([["won"]])

        useClashes.getState().refuse(undefined)
        vi.runAllTimers()
        expect(markSeen).toHaveBeenCalledTimes(1)

        dismiss()
        vi.runAllTimers()
        expect(markSeen.mock.calls).toEqual([["won"], ["off"]])
    })

    it("are not marked while the caller sits in a clash that goes on", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})

        useClashes.getState().setMine(over("live", "open"))
        vi.runAllTimers()

        expect(markSeen).not.toHaveBeenCalled()
    })

    it("wait while the place stepped aside, as it does for a payoff, and are marked once it opens on them", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})
        useScreen.setState({menuOpen: false})

        useClashes.getState().arrive([{kind: "finished", clash: over("won", "finished"), ranking: ["fr"], outcomes: [], gifts: [], awards: []}])
        vi.runAllTimers()
        expect(markSeen).not.toHaveBeenCalled()

        useScreen.setState({menuOpen: true})
        vi.runAllTimers()
        expect(markSeen.mock.calls).toEqual([["won"]])
    })

    it("wait when the place opens on the next end and a payoff closes it in the same tap", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})
        useClashes.getState().arrive([
            {kind: "finished", clash: over("won", "finished"), ranking: ["fr"], outcomes: [], gifts: [], awards: []},
            {kind: "cancelled", clash: over("off", "cancelled"), reason: "operator"},
        ])
        vi.runAllTimers()

        useClashes.getState().dismiss()
        useScreen.setState({menuOpen: false})
        vi.runAllTimers()

        expect(markSeen.mock.calls).toEqual([["won"]])
    })

    it("are marked under the plane match's end card, wherever the place is", () => {
        const markSeen = vi.fn().mockResolvedValue(undefined)
        stop = markEndsSeen({markSeen})
        useScreen.setState({menuOpen: false})
        useMinigames.setState({match: {matchId: "m1"} as never})

        useClashes.getState().arrive([{kind: "finished", clash: over("won", "finished"), ranking: ["fr"], outcomes: [], gifts: [], awards: []}])
        vi.runAllTimers()

        expect(markSeen.mock.calls).toEqual([["won"]])
    })

    it("let a failed mark go: the end may show again at the next open", async () => {
        const markSeen = vi.fn().mockRejectedValue(new Error("offline"))
        const info = vi.spyOn(console, "info").mockImplementation(() => undefined)
        stop = markEndsSeen({markSeen})

        useClashes.getState().arrive([{kind: "cancelled", clash: over("off", "cancelled"), reason: "operator"}])
        vi.runAllTimers()
        await Promise.resolve()

        expect(markSeen).toHaveBeenCalledTimes(1)
        expect(info).toHaveBeenCalled()
        info.mockRestore()
    })
})
