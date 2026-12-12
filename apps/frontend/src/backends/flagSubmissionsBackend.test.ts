import {describe, expect, it, vi} from "vitest"
import {Code, ConnectError} from "@connectrpc/connect"
import {Timestamp} from "@bufbuild/protobuf"
import {CheckoutInProgress} from "../gen/grpc/shop/v1/shop_pb.ts"
import {CheckoutInProgressError} from "./shop.ts"
import {
    Appeal,
    AppealSubmissionResponse,
    Closure,
    ListMySubmissionsResponse,
    Picture,
    Pin,
    Rejection,
    RejectionReason,
    Submission,
    SubmissionState,
    SubmitFlagResponse,
} from "../gen/grpc/flags/v1/flags_pb.ts"
import {Credit} from "../gen/grpc/flags/v1/credits_pb.ts"
import {TimePeriod} from "../gen/grpc/flags/v1/time_pb.ts"
import {AppealRefusedError, CreditRefusedError, SubmissionRefusedError} from "./flags.ts"
import {ConnectFlagSubmissions, SubmissionClient, submissionOf} from "./flagSubmissionsBackend.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

const session = (...tokens: string[]): SessionProvider => {
    const token = vi.fn(async () => tokens.length > 1 ? tokens.shift() : tokens[0])
    return {token, held: vi.fn(), identity: vi.fn(async () => tokens[0]), heldIdentity: vi.fn(), invalidate: vi.fn()}
}

const guestPage = (): SessionProvider => ({
    token: vi.fn(), held: vi.fn(), identity: vi.fn(async () => undefined), heldIdentity: vi.fn(), invalidate: vi.fn(),
})

const clientOf = (calls: Record<string, unknown>) => calls as unknown as SubmissionClient

const headersOf = (call: ReturnType<typeof vi.fn>, n = 0) => (call.mock.calls[n][1] as {headers: Headers}).headers

const waiting = () => new Submission({
    id: "s-1", name: "Bavaria", pin: new Pin({latitude: 48.1, longitude: 11.6}), state: SubmissionState.WAITING,
    submittedAt: Timestamp.fromDate(new Date(1_000)), decidedAt: Timestamp.fromDate(new Date(1_000)),
})

describe("submissionOf", () => {
    it("reads a rejection with its reason and the operator's note, and times in milliseconds", () => {
        const rejected = new Submission({
            ...waiting(), state: SubmissionState.REJECTED, decidedAt: Timestamp.fromDate(new Date(2_000)),
            rejection: new Rejection({reason: RejectionReason.HATEFUL, note: "No."}),
        })
        expect(submissionOf(rejected)).toEqual({
            id: "s-1", name: "Bavaria", pin: {latitude: 48.1, longitude: 11.6}, flag: "", state: "rejected",
            submittedAt: 1_000, decidedAt: 2_000, rejection: {reason: "hateful", note: "No."}, paid: false,
        })
    })

    it("reads a rejection the judge made, and an appeal", () => {
        const byJudge = submissionOf(new Submission({
            ...waiting(), state: SubmissionState.REJECTED, rejectedByJudge: true,
            rejection: new Rejection({reason: RejectionReason.NOT_A_PLACE, note: "A cartoon."}),
        }))
        expect(byJudge?.rejectedByJudge).toBe(true)
        expect(byJudge?.appealed).toBeUndefined()

        const appealed = submissionOf(new Submission({
            ...waiting(), appeal: new Appeal({askedAt: Timestamp.fromDate(new Date(3_000))}),
        }))
        expect(appealed?.appealed).toBe(true)
        expect(appealed?.rejectedByJudge).toBeUndefined()
    })

    it("reads a flag paid while it waits", () => {
        expect(submissionOf(new Submission({...waiting(), paid: true}))?.paid).toBe(true)
    })

    it("reads a name another flag took", () => {
        expect(submissionOf(new Submission({...waiting(), nameTaken: true}))?.nameTaken).toBe(true)
        expect(submissionOf(new Submission(waiting()))).not.toHaveProperty("nameTaken")
    })

    it("reads the picture an approval makes public, and the flag an opening made", () => {
        const opened = submissionOf(new Submission({
            ...waiting(), state: SubmissionState.OPENED, flag: "r-k3p9x2ma0b",
            picture: new Picture({url: "https://media.clickplanet.lol/flags/pictures/ab.png", width: 768, height: 512}),
        }))
        expect(opened?.flag).toBe("r-k3p9x2ma0b")
        expect(opened?.picture?.url).toBe("https://media.clickplanet.lol/flags/pictures/ab.png")
    })

    it("drops a state this build does not know", () => {
        expect(submissionOf(new Submission({...waiting(), state: 9 as SubmissionState}))).toBeUndefined()
        expect(submissionOf(new Submission({...waiting(), state: SubmissionState.UNSPECIFIED}))).toBeUndefined()
    })
})

describe("ConnectFlagSubmissions", () => {
    it("uploads a picture: the link for its type and size with the click token, then the file put there", async () => {
        const createSubmissionUpload = vi.fn().mockResolvedValue({uploadId: "u-1", uploadUrl: "https://bucket/u-1"})
        const put = vi.fn(async () => undefined)
        const file = new Blob(["png"], {type: "image/png"})
        const onProgress = vi.fn()

        const id = await new ConnectFlagSubmissions(clientOf({createSubmissionUpload}), session("token-1"), put)
            .uploadPicture(file, {onProgress})

        expect(id).toBe("u-1")
        expect(createSubmissionUpload.mock.calls[0][0]).toEqual({contentType: "image/png", sizeBytes: 3n})
        expect(headersOf(createSubmissionUpload).get(SESSION_HEADER)).toBe("token-1")
        expect(put).toHaveBeenCalledWith("https://bucket/u-1", file, {onProgress})
    })

    it("submits a flag and answers the submission, a new flag with no flag named", async () => {
        const submitFlag = vi.fn().mockResolvedValue(new SubmitFlagResponse({submission: waiting()}))

        const submission = await new ConnectFlagSubmissions(clientOf({submitFlag}), session("token-1"))
            .submitFlag({name: "Bavaria", uploadId: "u-1", pin: {latitude: 48.1, longitude: 11.6}})

        expect(submitFlag.mock.calls[0][0]).toEqual({name: "Bavaria", uploadId: "u-1", pin: {latitude: 48.1, longitude: 11.6}, replaces: ""})
        expect(submission.state).toBe("waiting")
    })

    it("mints again and sends once more when the token is refused, never a third time", async () => {
        const submitFlag = vi.fn()
            .mockRejectedValueOnce(new ConnectError("no token", Code.Unauthenticated))
            .mockResolvedValue(new SubmitFlagResponse({submission: waiting()}))
        const provider = session("stale", "fresh")

        await new ConnectFlagSubmissions(clientOf({submitFlag}), provider)
            .submitFlag({name: "Bavaria", uploadId: "u-1", pin: {latitude: 0, longitude: 0}})

        expect(provider.invalidate).toHaveBeenCalledTimes(1)
        expect(headersOf(submitFlag, 1).get(SESSION_HEADER)).toBe("fresh")

        const refused = vi.fn().mockRejectedValue(new ConnectError("no token", Code.Unauthenticated))
        await expect(new ConnectFlagSubmissions(clientOf({submitFlag: refused}), session("t"))
            .submitFlag({name: "Bavaria", uploadId: "u-1", pin: {latitude: 0, longitude: 0}}))
            .rejects.toMatchObject({refusal: "no-session"})
        expect(refused).toHaveBeenCalledTimes(2)
    })

    it("says each refusal as its reason: a guest's, one the operator decided while it changed", async () => {
        const refusalOf = async (code: Code, replaces?: string) => {
            const submitFlag = vi.fn().mockRejectedValue(new ConnectError("refused", code))
            const sent = new ConnectFlagSubmissions(clientOf({submitFlag}), session("t"))
                .submitFlag({name: "Bavaria", uploadId: "u-1", pin: {latitude: 0, longitude: 0}, replaces})
            return sent.catch((e: unknown) => e instanceof SubmissionRefusedError ? e.refusal : e)
        }

        expect(await refusalOf(Code.PermissionDenied)).toBe("guest")
        expect(await refusalOf(Code.InvalidArgument)).toBe("invalid")
        expect(await refusalOf(Code.FailedPrecondition)).toBe("off")
        expect(await refusalOf(Code.FailedPrecondition, "s-1")).toBe("decided")
        expect(await refusalOf(Code.ResourceExhausted)).toBe("too-many")
        expect(await refusalOf(Code.Internal)).toBeInstanceOf(ConnectError)
    })

    it("asks a person to look again with the click token, and says each refusal", async () => {
        const appealSubmission = vi.fn().mockResolvedValue(new AppealSubmissionResponse({submission: waiting()}))
        const appealed = await new ConnectFlagSubmissions(clientOf({appealSubmission}), session("token-1"))
            .appealSubmission("s-1")
        expect(appealed.id).toBe("s-1")
        expect(appealSubmission.mock.calls[0][0]).toEqual({submissionId: "s-1"})
        expect(headersOf(appealSubmission).get(SESSION_HEADER)).toBe("token-1")

        const refusalOf = async (code: Code) => {
            const refused = vi.fn().mockRejectedValue(new ConnectError("refused", code))
            return new ConnectFlagSubmissions(clientOf({appealSubmission: refused}), session("t"))
                .appealSubmission("s-1").catch((e: unknown) => e)
        }
        expect(await refusalOf(Code.FailedPrecondition)).toEqual(new AppealRefusedError("refused"))
        expect(await refusalOf(Code.NotFound)).toEqual(new AppealRefusedError("refused"))
        expect(await refusalOf(Code.Internal)).toBeInstanceOf(ConnectError)
    })

    it("reads the account's submissions with the token that names it, and none with no token", async () => {
        const listMySubmissions = vi.fn().mockResolvedValue(new ListMySubmissionsResponse({submissions: [waiting()]}))

        const mine = await new ConnectFlagSubmissions(clientOf({listMySubmissions}), session("token-1")).myFlags()
        expect(mine.submissions.map(({id}) => id)).toEqual(["s-1"])
        expect(headersOf(listMySubmissions).get(SESSION_HEADER)).toBe("token-1")

        const none = vi.fn()
        expect(await new ConnectFlagSubmissions(clientOf({listMySubmissions: none}), guestPage()).myFlags())
            .toEqual({submissions: [], held: [], credits: []})
        expect(none).not.toHaveBeenCalled()
    })

    it("reads the flags the account holds, each removed one with its note", async () => {
        const opened = new Submission({...waiting(), id: "s-1", flag: "r-k3p9x2ma0b", state: SubmissionState.OPENED})
        const listMySubmissions = vi.fn().mockResolvedValue(new ListMySubmissionsResponse({
            submissions: [opened],
            held: ["r-k3p9x2ma0b", "r-0a1b2c3d4e"],
            closures: [new Closure({flag: "r-0a1b2c3d4e", note: "A club's crest."})],
        }))

        const mine = await new ConnectFlagSubmissions(clientOf({listMySubmissions}), session("t")).myFlags()

        expect(mine.held).toEqual([{code: "r-k3p9x2ma0b"}, {code: "r-0a1b2c3d4e", removalNote: "A club's crest."}])
        expect(mine.submissions.map(({id}) => id)).toEqual(["s-1"])
    })

    it("reads the flag time held, dropping a length this build does not know", async () => {
        const listMySubmissions = vi.fn().mockResolvedValue(new ListMySubmissionsResponse({
            credits: [
                new Credit({id: "coins:1", period: TimePeriod.MONTH}),
                new Credit({id: "coins:2", period: 9 as TimePeriod}),
            ],
        }))

        const mine = await new ConnectFlagSubmissions(clientOf({listMySubmissions}), session("t")).myFlags()

        expect(mine.credits).toEqual([{id: "coins:1", period: "month"}])
    })

    it("uses a credit on a flag or a submission with the click token, and says a refusal", async () => {
        const useCredit = vi.fn().mockResolvedValue({})
        const flags = new ConnectFlagSubmissions(clientOf({useCredit}), session("token-1"))

        await flags.useCredit("coins:1", {kind: "flag", flag: "r-k3p9x2ma0b"})
        await flags.useCredit("coins:2", {kind: "submission", id: "s-1"})

        expect(useCredit.mock.calls[0][0]).toEqual({creditId: "coins:1", target: {case: "flag", value: "r-k3p9x2ma0b"}})
        expect(useCredit.mock.calls[1][0]).toEqual({creditId: "coins:2", target: {case: "submissionId", value: "s-1"}})
        expect(headersOf(useCredit).get(SESSION_HEADER)).toBe("token-1")

        useCredit.mockRejectedValueOnce(new ConnectError("pending", Code.AlreadyExists, undefined,
            [new CheckoutInProgress({checkoutId: "check-1"})]))
        await expect(flags.useCredit("coins:1", {kind: "submission", id: "s-1"})).rejects.toEqual(new CheckoutInProgressError("check-1"))
        useCredit.mockRejectedValueOnce(new ConnectError("used", Code.FailedPrecondition))
        await expect(flags.useCredit("coins:1", {kind: "flag", flag: "r-k3p9x2ma0b"})).rejects.toBeInstanceOf(CreditRefusedError)
    })

    it("reads none from a server without submissions", async () => {
        const listMySubmissions = vi.fn().mockRejectedValue(new ConnectError("no", Code.Unimplemented))
        expect(await new ConnectFlagSubmissions(clientOf({listMySubmissions}), session("t")).myFlags())
            .toEqual({submissions: [], held: [], credits: []})
    })
})
