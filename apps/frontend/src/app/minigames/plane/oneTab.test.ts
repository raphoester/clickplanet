import {describe, expect, it, vi} from "vitest"
import {claimMatch, supersedes} from "./oneTab.ts"

describe("supersedes", () => {
    const mine = {matchId: "m", at: 1_000, tab: "b"}

    it("gives the match to the later claim", () => {
        expect(supersedes({matchId: "m", at: 1_001, tab: "a"}, mine)).toBe(true)
        expect(supersedes({matchId: "m", at: 999, tab: "z"}, mine)).toBe(false)
    })

    it("breaks a tie by the tabs' ids, the same way in both tabs", () => {
        const theirs = {matchId: "m", at: 1_000, tab: "c"}
        expect(supersedes(theirs, mine)).toBe(true)
        expect(supersedes(mine, theirs)).toBe(false)
    })

    it("leaves another match alone", () => {
        expect(supersedes({matchId: "other", at: 2_000, tab: "z"}, mine)).toBe(false)
    })
})

function pageOf(visibilityState: DocumentVisibilityState) {
    const target = new EventTarget()
    const page = {
        visibilityState,
        addEventListener: target.addEventListener.bind(target),
        removeEventListener: target.removeEventListener.bind(target),
        show() {
            page.visibilityState = "visible"
            target.dispatchEvent(new Event("visibilitychange"))
        },
    }
    return page
}

const heard = () => new Promise((resolve) => setTimeout(resolve, 20))

describe("claimMatch", () => {
    it("leaves the match to the tab on screen when a hidden tab opens it, until that tab is shown", async () => {
        const onScreen = pageOf("visible"), behind = pageOf("hidden")
        const flyingLost = vi.fn(), behindLost = vi.fn(), behindShown = vi.fn()
        const flying = claimMatch("m", flyingLost, () => undefined, onScreen as unknown as Document)
        await heard()
        const other = claimMatch("m", behindLost, behindShown, behind as unknown as Document)
        await heard()

        expect(flyingLost).not.toHaveBeenCalled()
        expect(behindLost).toHaveBeenCalledTimes(1)

        behind.show()
        await heard()
        expect(behindShown).toHaveBeenCalledTimes(1)
        expect(flyingLost).toHaveBeenCalledTimes(1)
        flying.close()
        other.close()
    })
})
