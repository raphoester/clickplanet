import {describe, expect, it, vi} from "vitest"
import {GetBalanceResponse, MissionRate as MissionRatePb} from "../gen/grpc/coins/v1/coins_pb.ts"
import {MissionKind as MissionKindPb} from "../gen/grpc/missions/v1/kind_pb.ts"
import {ConnectCoinsBackend} from "./coinsBackend.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

function holding(identity: string | undefined): SessionProvider & {token: ReturnType<typeof vi.fn>} {
    return {
        token: vi.fn(async () => "minted"),
        held: vi.fn(() => undefined), identity: vi.fn(async () => undefined), heldIdentity: vi.fn(() => identity),
        invalidate: vi.fn(),
    }
}

const backendWith = (methods: Record<string, unknown>, session: SessionProvider) =>
    new ConnectCoinsBackend(methods as never, session)

const headersOf = (call: ReturnType<typeof vi.fn>) => (call.mock.calls[0] as unknown[])[1] as {headers: Headers}

describe("ConnectCoinsBackend", () => {
    it("reads the balance and what each kind of mission pays, in one call with the token held", async () => {
        const getBalance = vi.fn(async () => new GetBalanceResponse({
            balance: 1_250n,
            missionRates: [
                new MissionRatePb({kind: MissionKindPb.TAKE_FROM, coins: 1, per: 5}),
                new MissionRatePb({kind: MissionKindPb.TAKE_IN, coins: 0, per: 1}),
                new MissionRatePb({kind: MissionKindPb.BOMB_IN, coins: 25, per: 1}),
                new MissionRatePb({kind: MissionKindPb.UNSPECIFIED, coins: 9, per: 1}),
                new MissionRatePb({kind: 99 as MissionKindPb, coins: 9, per: 1}),
                new MissionRatePb({kind: MissionKindPb.CATCH_BOXES, coins: 10, per: 0}),
            ],
        }))
        const session = holding("token-1")

        expect(await backendWith({getBalance}, session).readBalance()).toEqual({
            balance: 1_250,
            missionRates: {takeFrom: {coins: 1, per: 5}, takeIn: {coins: 0, per: 1}, bombIn: {coins: 25, per: 1}},
        })
        expect(getBalance).toHaveBeenCalledTimes(1)
        expect(headersOf(getBalance).headers.get(SESSION_HEADER)).toBe("token-1")
        expect(session.token).not.toHaveBeenCalled()
    })

    it("reads an account that never earned any as 0", async () => {
        const getBalance = vi.fn(async () => new GetBalanceResponse({}))

        expect(await backendWith({getBalance}, holding("token-1")).readBalance()).toEqual({balance: 0, missionRates: {}})
    })

    it("reads nothing, and makes no session, while none is held", async () => {
        const getBalance = vi.fn()
        const session = holding(undefined)

        expect(await backendWith({getBalance}, session).readBalance()).toBeUndefined()
        expect(getBalance).not.toHaveBeenCalled()
        expect(session.token).not.toHaveBeenCalled()
    })
})
