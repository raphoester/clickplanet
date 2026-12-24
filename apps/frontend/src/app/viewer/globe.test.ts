import {afterEach, describe, expect, it, vi} from "vitest"
import {readMapGaps, reportClaimFailure, reportClickFailure} from "./globe.ts"
import {MapClock} from "../../domain/mapClock.ts"
import {MapTiles, noTileChanges} from "../../domain/mapTiles.ts"
import {WorldVoid} from "../../domain/worldVoid.ts"
import {AllegianceLockedError, BannedError, BonusLostError, FrozenError, OccupationChangedError, OutOfReachError, RateLimitedError, VPNBlockedError} from "../../backends/backend.ts"
import {SessionUnavailableError} from "../../backends/session.ts"

function handlers() {
    return {onRateLimited: vi.fn(), onFrozen: vi.fn(), onVPNBlocked: vi.fn(), onBanned: vi.fn(), onSessionUnavailable: vi.fn(), onAllegianceLocked: vi.fn(), onOutOfReach: vi.fn()}
}

describe("reconciling the frontier after a gap", () => {
    afterEach(() => { vi.useRealTimers() })

    it("repairs only the range that failed after a previously complete load", async () => {
        vi.useFakeTimers()
        const clock = new MapClock()
        const tiles = new MapTiles(8, 4, clock)
        const world = new WorldVoid(clock, 4)
        const opening = {epoch: 1, seq: 10}
        const snapshot = (start: number, seq: number) => {
            const version = {epoch: 1, seq}
            const range = {start, end: start + 3}
            tiles.read({range, version, bindings: new Map(), shields: new Map(), infected: new Map(),
                seats: new Map(), knockedOut: []}, noTileChanges())
            const cells = start === 5 && seq > 10 ? [{
                tileId: 5, hp: 1, born: 2, open: true, source: 0, core: 0, energyCapacity: 0,
                gestation: 0, dying: 0, contracting: false,
            }] : []
            world.read({range, version, worldVoid: {version, opening, area: 1, hearts: 1, origin: 5,
                remainingBeats: 0, paused: false, support: {opening, cost: 4, left: 3}, cells, freed: []}})
        }
        tiles.opened(opening)
        snapshot(1, 10)
        snapshot(5, 10)
        expect(tiles.settled()).toBe(true)
        tiles.opened({epoch: 1, seq: 12})
        const requested: number[][] = []
        const restore = readMapGaps(new AbortController().signal, Promise.resolve(), first => {
            const ranges = tiles.stale(tiles.ranges)
            requested.push(ranges.map(range => range.start))
            return ranges.map(async ({start}) => {
                if (start === 5 && first) throw new Error("offline")
                snapshot(start, 12)
            })
        }, () => !tiles.settled())
        await vi.advanceTimersByTimeAsync(4999)
        expect(world.advanceBlock(6, opening, [5])).toBe("detached")
        await vi.advanceTimersByTimeAsync(1)
        await restore
        expect(requested).toEqual([[1, 5], [5]])
        expect(world.advanceBlock(6, opening, [5])).toBeUndefined()
    })

    it("stops a failed re-read when another connection takes over", async () => {
        vi.useFakeTimers()
        const connection = new AbortController()
        const read = vi.fn(() => [Promise.reject(new Error("offline"))])
        const result = readMapGaps(connection.signal, Promise.resolve(), read, () => true)
        await vi.advanceTimersByTimeAsync(1)
        connection.abort()
        await expect(result).rejects.toMatchObject({name: "AbortError"})
        expect(read).toHaveBeenCalledOnce()
    })
})

describe("reportClickFailure", () => {
    it("gives a stale frontier click normal refusal feedback without logging or opening a dialog", () => {
        const h = handlers()
        const logged = vi.spyOn(console, "error").mockImplementation(() => {})
        expect(reportClickFailure(new OccupationChangedError(), h)).toBe(true)
        expect(logged).not.toHaveBeenCalled()
        expect(h.onRateLimited).not.toHaveBeenCalled()
        expect(h.onOutOfReach).not.toHaveBeenCalled()
        logged.mockRestore()
    })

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

    it.each(["session", "rate-limited", "verification"] as const)("sends the session failure reason %s to its own dialog", reason => {
        const h = handlers()

        expect(reportClickFailure(new SessionUnavailableError({reason}), h)).toBe(true)

        expect(h.onSessionUnavailable).toHaveBeenCalledWith(reason)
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
    it("keeps the browser verification failure when a bonus is refused", () => {
        const h = handlers()

        reportClaimFailure(new SessionUnavailableError({reason: "verification"}), h)

        expect(h.onSessionUnavailable).toHaveBeenCalledWith("verification")
        expect(h.onBanned).not.toHaveBeenCalled()
    })

    it("sends a bomb or a shield refused for a ban to the ban dialog", () => {
        const h = {onSessionUnavailable: vi.fn(), onBanned: vi.fn()}
        const until = Date.now() + 3600_000

        reportClaimFailure(new BannedError(until), h)

        expect(h.onBanned).toHaveBeenCalledWith(until)
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })

    it("says nothing of a bonus that was lost", () => {
        const h = {onSessionUnavailable: vi.fn(), onBanned: vi.fn()}

        reportClaimFailure(new BonusLostError(), h)

        expect(h.onBanned).not.toHaveBeenCalled()
        expect(h.onSessionUnavailable).not.toHaveBeenCalled()
    })
})
