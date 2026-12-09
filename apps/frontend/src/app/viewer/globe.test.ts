import {describe, expect, it, vi} from "vitest"
import {reportClaimFailure, reportClickFailure} from "./globe.ts"
import {AllegianceLockedError, BannedError, BonusLostError, FrozenError, MoveOfferWaitsError, OutOfReachError, RateLimitedError, VPNBlockedError} from "../../backends/backend.ts"
import {SessionUnavailableError} from "../../backends/session.ts"

function handlers() {
    return {onRateLimited: vi.fn(), onFrozen: vi.fn(), onVPNBlocked: vi.fn(), onBanned: vi.fn(), onSessionUnavailable: vi.fn(), onAllegianceLocked: vi.fn(), onOutOfReach: vi.fn()}
}

describe("reportClickFailure", () => {
    it("sends the throttle's refusal to the meter, and to no dialog", () => {
        const h = handlers()

        expect(reportClickFailure(new RateLimitedError(), h)).toBe(true)

        expect(h.onRateLimited).toHaveBeenCalledTimes(1)
        expect(h.onVPNBlocked).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })

    it("sends a click on a frozen map to the meter, and to no dialog", () => {
        const h = handlers()

        expect(reportClickFailure(new FrozenError(), h)).toBe(true)

        expect(h.onFrozen).toHaveBeenCalledTimes(1)
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onVPNBlocked).not.toHaveBeenCalled()
    })

    it("sends a click out of the flag's reach to the reach bubble, and to nothing else", () => {
        const h = handlers()

        expect(reportClickFailure(new OutOfReachError(), h)).toBe(true)

        expect(h.onOutOfReach).toHaveBeenCalledTimes(1)
        expect(h.onFrozen).not.toHaveBeenCalled()
        expect(h.onRateLimited).not.toHaveBeenCalled()
    })

    it("sends the VPN refusal to the VPN dialog, and nowhere else", () => {
        const h = handlers()

        expect(reportClickFailure(new VPNBlockedError(), h)).toBe(true)

        expect(h.onVPNBlocked).toHaveBeenCalledTimes(1)
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })

    it("sends a ban to its own dialog with its end, and not to the VPN one", () => {
        const h = handlers()
        const until = Date.now() + 3600_000

        expect(reportClickFailure(new BannedError(until), h)).toBe(true)

        expect(h.onBanned).toHaveBeenCalledWith(until)
        expect(h.onVPNBlocked).not.toHaveBeenCalled()
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })

    it("sends a session that could not be obtained to its own dialog, and nowhere else", () => {
        const h = handlers()

        expect(reportClickFailure(new SessionUnavailableError(), h)).toBe(true)

        expect(h.onSessionUnavailable).toHaveBeenCalledTimes(1)
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onVPNBlocked).not.toHaveBeenCalled()
    })

    it("says which flag a click was refused for and until when, with no dialog and no log", () => {
        const h = handlers()
        const logged = vi.spyOn(console, "error").mockImplementation(() => {})

        expect(reportClickFailure(new AllegianceLockedError({countryId: "de", changeableAt: 1}), h)).toBe(true)

        expect(h.onAllegianceLocked).toHaveBeenCalledWith({countryId: "de", changeableAt: 1})
        expect(logged).not.toHaveBeenCalled()
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onVPNBlocked).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
        logged.mockRestore()
    })

    it("plays the refusal of a click while a move offer waits, and leaves the rest to the offer's window", () => {
        const h = handlers()
        const logged = vi.spyOn(console, "error").mockImplementation(() => {})

        expect(reportClickFailure(new MoveOfferWaitsError("bavaria"), h)).toBe(true)

        expect(logged).not.toHaveBeenCalled()
        Object.values(h).forEach((handler) => expect(handler).not.toHaveBeenCalled())
        logged.mockRestore()
    })

    it("logs anything else and raises no dialog", () => {
        const h = handlers()
        const logged = vi.spyOn(console, "error").mockImplementation(() => {})

        expect(reportClickFailure(new Error("the network fell over"), h)).toBe(false)

        expect(logged).toHaveBeenCalledTimes(1)
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onVPNBlocked).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
        logged.mockRestore()
    })
})

describe("reportClaimFailure", () => {
    it("sends a bomb or a shield refused for a ban to the ban dialog", () => {
        const h = {onSessionUnavailable: vi.fn(), onBanned: vi.fn()}
        const until = Date.now() + 3600_000

        reportClaimFailure(new BannedError(until), h)

        expect(h.onBanned).toHaveBeenCalledWith(until)
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })

    it("says nothing of a charge refused while a move offer waits", () => {
        const h = {onSessionUnavailable: vi.fn(), onBanned: vi.fn()}
        const logged = vi.spyOn(console, "error").mockImplementation(() => {})

        reportClaimFailure(new MoveOfferWaitsError("bavaria"), h)

        expect(logged).not.toHaveBeenCalled()
        expect(h.onBanned).not.toHaveBeenCalled()
        logged.mockRestore()
    })

    it("says nothing of a bonus that was lost", () => {
        const h = {onSessionUnavailable: vi.fn(), onBanned: vi.fn()}

        reportClaimFailure(new BonusLostError(), h)

        expect(h.onBanned).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })
})
