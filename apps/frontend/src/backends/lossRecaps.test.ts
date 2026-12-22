import {Code, ConnectError} from "@connectrpc/connect"
import {describe, expect, it, vi} from "vitest"
import {GetLossRecapResponse} from "../gen/grpc/planet/v1/planet_pb.ts"
import {ConnectLossRecaps} from "./lossRecaps.ts"
import {SESSION_HEADER} from "./session.ts"

const signedIn = {identity: async () => "session"}

describe("ConnectLossRecaps", () => {
    it.each([Code.DeadlineExceeded, Code.Unavailable])("does not repeat the replay on a failed read (%s)", async (code) => {
        const error = new ConnectError("missed", code)
        const getLossRecap = vi.fn().mockRejectedValueOnce(error).mockResolvedValue(new GetLossRecapResponse())
        const source = new ConnectLossRecaps({getLossRecap}, signedIn)

        await expect(source.recap(1000, "fr")).rejects.toBe(error)
        expect(getLossRecap).toHaveBeenCalledTimes(1)
    })

    it("still asks on the next return and shows the losses for that visit", async () => {
        const getLossRecap = vi.fn()
            .mockRejectedValueOnce(new ConnectError("late", Code.DeadlineExceeded))
            .mockResolvedValue(new GetLossRecapResponse({
                recap: {board: "earth-1", tiles: 40, takers: [{countryId: "de", tiles: 40, tileId: 7}]},
            }))
        const source = new ConnectLossRecaps({getLossRecap}, signedIn)

        await expect(source.recap(1000, "fr")).rejects.toThrow("late")
        await expect(source.recap(1_200_000, "fr")).resolves.toEqual({
            board: "earth-1", tiles: 40, takers: [{flag: "de", tiles: 40, tile: 7}],
        })
        expect(getLossRecap).toHaveBeenCalledTimes(2)
        expect(getLossRecap).toHaveBeenLastCalledWith(
            {sinceUnixMs: 1_200_000n, countryId: "fr"}, {headers: new Headers({[SESSION_HEADER]: "session"})})
    })

    it("skips the read without an identity", async () => {
        const getLossRecap = vi.fn()
        const source = new ConnectLossRecaps({getLossRecap}, {identity: async () => undefined})

        await expect(source.recap(1000, "fr")).resolves.toBeUndefined()
        expect(getLossRecap).not.toHaveBeenCalled()
    })
})
