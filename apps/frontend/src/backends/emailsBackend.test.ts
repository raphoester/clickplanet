import {afterEach, describe, expect, it, vi} from "vitest"
import {Code, ConnectError} from "@connectrpc/connect"
import {GetEmailsResponse, SetEmailsResponse} from "../gen/grpc/promo/v1/emails_pb.ts"
import {ConnectEmailKeyBackend, ConnectEmailsBackend} from "./emailsBackend.ts"
import {FakeEmailsBackend} from "./fakeEmailsBackend.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

const sessionWith = (identity: string | undefined): SessionProvider => ({
    token: vi.fn(async () => "click-token"),
    held: vi.fn(() => undefined), identity: vi.fn(async () => identity), heldIdentity: vi.fn(() => identity),
    invalidate: vi.fn(),
})

const headersOf = (call: ReturnType<typeof vi.fn>) => ((call.mock.calls[0] as unknown[])[1] as {headers: Headers}).headers

const KEY = "0123456789abcdef0123456789abcdef"

afterEach(() => vi.restoreAllMocks())

describe("ConnectEmailsBackend", () => {
    it("reads and sets the player's own yes or no with the identity token", async () => {
        const getEmails = vi.fn(async () => new GetEmailsResponse({on: true}))
        const setEmails = vi.fn(async () => new SetEmailsResponse({on: false}))
        const backend = new ConnectEmailsBackend({getEmails, setEmails} as never, sessionWith("identity-1"))

        expect(await backend.emailsOn()).toBe(true)
        expect(await backend.setEmailsOn(false)).toBe(false)

        expect(headersOf(getEmails).get(SESSION_HEADER)).toBe("identity-1")
        expect(setEmails).toHaveBeenCalledWith({on: false}, expect.anything())
        expect(headersOf(setEmails).get(SESSION_HEADER)).toBe("identity-1")
    })

    it("asks nothing without an identity", async () => {
        const setEmails = vi.fn()
        const backend = new ConnectEmailsBackend({setEmails} as never, sessionWith(undefined))

        await expect(backend.setEmailsOn(false)).rejects.toThrow()
        expect(setEmails).not.toHaveBeenCalled()
    })

    it("sends a set again when the call was missed: twice is once", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const setEmails = vi.fn()
            .mockRejectedValueOnce(new ConnectError("down", Code.Unavailable))
            .mockResolvedValueOnce(new SetEmailsResponse({on: false}))
        const backend = new ConnectEmailsBackend({setEmails} as never, sessionWith("identity-1"))

        expect(await backend.setEmailsOn(false)).toBe(false)
        expect(setEmails).toHaveBeenCalledTimes(2)
    })
})

describe("ConnectEmailKeyBackend", () => {
    it("stops and resumes by key, with no token", async () => {
        const stopEmails = vi.fn(async () => ({}))
        const resumeEmails = vi.fn(async () => ({}))
        const backend = new ConnectEmailKeyBackend({stopEmails, resumeEmails} as never)

        expect(await backend.stop(KEY)).toBe("done")
        expect(await backend.resume(KEY)).toBe("done")

        expect(stopEmails).toHaveBeenCalledWith({key: KEY})
        expect(resumeEmails).toHaveBeenCalledWith({key: KEY})
    })

    it("reads a key the server does not know, or not a key, as unknown", async () => {
        for (const code of [Code.NotFound, Code.InvalidArgument]) {
            const stopEmails = vi.fn().mockRejectedValue(new ConnectError("no", code))

            expect(await new ConnectEmailKeyBackend({stopEmails} as never).stop(KEY)).toBe("unknown")
        }
    })

    it("reports any other failure as it is", async () => {
        const stopEmails = vi.fn().mockRejectedValue(new ConnectError("no", Code.Internal))

        await expect(new ConnectEmailKeyBackend({stopEmails} as never).stop(KEY)).rejects.toMatchObject({code: Code.Internal})
    })
})

describe("FakeEmailsBackend", () => {
    it("is on until it is told no, by the switch or by a key", async () => {
        const fake = new FakeEmailsBackend()

        expect(await fake.emailsOn()).toBe(true)
        expect(await fake.stop(KEY)).toBe("done")
        expect(await fake.emailsOn()).toBe(false)
        expect(await fake.resume(KEY)).toBe("done")
        expect(await fake.setEmailsOn(false)).toBe(false)
        expect(await fake.emailsOn()).toBe(false)
    })

    it("knows no key of another shape", async () => {
        const fake = new FakeEmailsBackend()

        expect(await fake.stop("not-a-key")).toBe("unknown")
        expect(await fake.emailsOn()).toBe(true)
    })
})

describe("ConnectEmailKeyBackend's clicks", () => {
    it("tells a mail's click with no token, again when the call was missed", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const mailClicked = vi.fn()
            .mockRejectedValueOnce(new ConnectError("down", Code.Unavailable))
            .mockResolvedValueOnce({})
        const backend = new ConnectEmailKeyBackend({mailClicked} as never)

        await backend.clicked("e1856fcf-a624-4763-b17c-ee36620bafc7")

        expect(mailClicked).toHaveBeenCalledTimes(2)
        expect(mailClicked).toHaveBeenCalledWith({mailId: "e1856fcf-a624-4763-b17c-ee36620bafc7"})
    })
})
