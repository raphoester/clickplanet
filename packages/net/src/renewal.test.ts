import {Code, ConnectError, type StreamResponse, type UnaryRequest, type UnaryResponse} from "@connectrpc/connect"
import {describe, expect, it, vi} from "vitest"
import {renewalInterceptor} from "./renewal.ts"

const ANSWER = {stream: false} as unknown as UnaryResponse

function request(stream = false): UnaryRequest {
    return {stream} as unknown as UnaryRequest
}

function unknownSession(): ConnectError {
    return new ConnectError("no such session", Code.Unauthenticated)
}

type Next = (req: UnaryRequest) => Promise<UnaryResponse | StreamResponse>

describe("renewalInterceptor", () => {
    it("renews the session once and sends the call once more", async () => {
        const renew = vi.fn(async () => {})
        const next = vi.fn<Next>().mockRejectedValueOnce(unknownSession()).mockResolvedValue(ANSWER)

        await expect(renewalInterceptor(renew)(next as never)(request())).resolves.toBe(ANSWER)

        expect(renew).toHaveBeenCalledTimes(1)
        expect(next).toHaveBeenCalledTimes(2)
    })

    it("gives up when the renewed session is refused too", async () => {
        const renew = vi.fn(async () => {})
        const next = vi.fn<Next>().mockRejectedValue(unknownSession())

        await expect(renewalInterceptor(renew)(next as never)(request())).rejects.toMatchObject({code: Code.Unauthenticated})

        expect(renew).toHaveBeenCalledTimes(1)
        expect(next).toHaveBeenCalledTimes(2)
    })

    it("shares one renewal between the calls refused together", async () => {
        let renewed: () => void = () => {}
        const renew = vi.fn(() => new Promise<void>((resolve) => {
            renewed = resolve
        }))
        const next = vi.fn<Next>()
            .mockRejectedValueOnce(unknownSession())
            .mockRejectedValueOnce(unknownSession())
            .mockResolvedValue(ANSWER)
        const call = renewalInterceptor(renew)(next as never)

        const both = Promise.all([call(request()), call(request())])
        await vi.waitFor(() => expect(renew).toHaveBeenCalled())
        renewed()

        await expect(both).resolves.toEqual([ANSWER, ANSWER])
        expect(renew).toHaveBeenCalledTimes(1)
    })

    it("renews again for a session lost later", async () => {
        const renew = vi.fn(async () => {})
        const next = vi.fn<Next>()
            .mockRejectedValueOnce(unknownSession())
            .mockResolvedValueOnce(ANSWER)
            .mockRejectedValueOnce(unknownSession())
            .mockResolvedValue(ANSWER)
        const call = renewalInterceptor(renew)(next as never)

        await call(request())
        await call(request())

        expect(renew).toHaveBeenCalledTimes(2)
    })

    it("leaves any other refusal, and a stream's, as they are", async () => {
        const renew = vi.fn(async () => {})
        const gone = vi.fn<Next>().mockRejectedValue(new ConnectError("no such room", Code.NotFound))
        const stream = vi.fn<Next>().mockRejectedValue(unknownSession())

        await expect(renewalInterceptor(renew)(gone as never)(request())).rejects.toMatchObject({code: Code.NotFound})
        await expect(renewalInterceptor(renew)(stream as never)(request(true))).rejects.toMatchObject({code: Code.Unauthenticated})

        expect(renew).not.toHaveBeenCalled()
        expect(gone).toHaveBeenCalledTimes(1)
        expect(stream).toHaveBeenCalledTimes(1)
    })
})
