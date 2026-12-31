import {describe, expect, it, vi} from "vitest"
import {Code, ConnectError} from "@connectrpc/connect"
import {
    BuyFlagTimeResponse,
    BuyResponse,
    GetBalanceResponse,
    GetOffersResponse,
    MissionRate as MissionRatePb,
} from "../gen/grpc/coins/v1/coins_pb.ts"
import {FlagTimeOffer, FlagTimeSale, Offer as OfferPb} from "../gen/grpc/coins/v1/rules_pb.ts"
import {TimePeriod} from "../gen/grpc/flags/v1/time_pb.ts"
import {MissionKind as MissionKindPb} from "../gen/grpc/missions/v1/kind_pb.ts"
import {BonusKind} from "../gen/grpc/planet/v1/planet_pb.ts"
import {Offer, PurchaseRefusedError} from "./coins.ts"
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

const chargesPb = (kind: BonusKind, quantity: number, price: bigint) =>
    new OfferPb({item: {case: "charges", value: {kind, quantity}}, price})

const BOMB: Offer = {item: {kind: "charges", charge: "bomb", quantity: 1}, price: {coins: 50}}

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
            daysPlayed: 0,
        })
        expect(getBalance).toHaveBeenCalledTimes(1)
        expect(headersOf(getBalance).headers.get(SESSION_HEADER)).toBe("token-1")
        expect(session.token).not.toHaveBeenCalled()
    })

    it("reads an account that never earned any as 0", async () => {
        const getBalance = vi.fn(async () => new GetBalanceResponse({}))

        expect(await backendWith({getBalance}, holding("token-1")).readBalance()).toEqual({balance: 0, missionRates: {}, daysPlayed: 0})
    })

    it("reads nothing, and makes no session, while none is held", async () => {
        const getBalance = vi.fn()
        const session = holding(undefined)

        expect(await backendWith({getBalance}, session).readBalance()).toBeUndefined()
        expect(getBalance).not.toHaveBeenCalled()
        expect(session.token).not.toHaveBeenCalled()
    })

    it("reads the offers in their order, with no token, and leaves out a kind or an item it does not know", async () => {
        const getOffers = vi.fn(async () => new GetOffersResponse({
            offers: [
                chargesPb(BonusKind.REFILL, 1, 25n),
                chargesPb(99 as BonusKind, 1, 5n),
                new OfferPb({price: 5n}),
                chargesPb(BonusKind.SHIELDS, 20, 25n),
                new OfferPb({item: {case: "streakFreezes", value: {quantity: 1}}, price: 100n}),
            ],
        }))
        const session = holding(undefined)

        expect(await backendWith({getOffers}, session).readOffers()).toEqual([
            {item: {kind: "charges", charge: "refill", quantity: 1}, price: {coins: 25}},
            {item: {kind: "charges", charge: "shields", quantity: 20}, price: {coins: 25}},
            {item: {kind: "streakFreezes", quantity: 1}, price: {coins: 100}},
        ])
        expect(session.token).not.toHaveBeenCalled()
    })

    it("buys with the token held, the request's id, and the offer as shown", async () => {
        const buy = vi.fn(async () => new BuyResponse({balance: 75n}))
        const session = holding("token-1")

        const balance = await backendWith({buy}, session).buy({
            requestId: "request-1",
            offer: {item: {kind: "charges", charge: "encloseClicks", quantity: 3}, price: {coins: 50}},
        })

        expect(balance).toBe(75)
        expect((buy.mock.calls[0] as unknown[])[0]).toEqual(
            {requestId: "request-1", offer: chargesPb(BonusKind.ENCLOSE_CLICKS, 3, 50n)})
        expect(headersOf(buy).headers.get(SESSION_HEADER)).toBe("token-1")
        expect(session.token).not.toHaveBeenCalled()
    })

    it.each([
        [BonusKind.SPREAD_CLICKS, "spreadClicks"], [BonusKind.SHIELDS, "shields"],
        [BonusKind.ENCLOSE_CLICKS, "encloseClicks"], [BonusKind.REFILL, "refill"],
        [BonusKind.VIRUS, "virus"], [BonusKind.TRAP, "trap"], [BonusKind.BOMB, "bomb"], [BonusKind.MINE, "mine"],
        [BonusKind.RALLY, "rally"],
    ] as const)("round trips a storage upgrade for %s separately from charges and ignores unsupported kinds", async (kind, charge) => {
        const upgrade = new OfferPb({item: {case: "capacity", value: {kind, level: 2}}, price: 600n})
        const unknown = new OfferPb({item: {case: "capacity", value: {kind: 99 as BonusKind, level: 2}}, price: 300n})
        const getOffers = async () => new GetOffersResponse({offers: [upgrade, unknown]})
        const buy = vi.fn(async () => new BuyResponse({balance: 0n}))
        const backend = backendWith({getOffers, buy}, holding("token-1"))
        const listed = await backend.readOffers()
        expect(listed).toEqual([{item: {kind: "capacity", charge, level: 2}, price: {coins: 600}}])
        await backend.buy({requestId: "storage", offer: listed[0]})
        expect((buy.mock.calls[0] as unknown[])[0]).toEqual({requestId: "storage", offer: upgrade})
    })

    it("buys streak freezes", async () => {
        const buy = vi.fn(async () => new BuyResponse({balance: 0n}))

        await backendWith({buy}, holding("token-1")).buy({
            requestId: "request-1",
            offer: {item: {kind: "streakFreezes", quantity: 1}, price: {coins: 100}},
        })

        expect((buy.mock.calls[0] as unknown[])[0]).toEqual({
            requestId: "request-1",
            offer: new OfferPb({item: {case: "streakFreezes", value: {quantity: 1}}, price: 100n}),
        })
    })

    it("reads a refusal as a purchase refused, and lets any other error through", async () => {
        const refusing = vi.fn(async () => {
            throw new ConnectError("too few coins", Code.FailedPrecondition)
        })
        const denying = vi.fn(async () => {
            throw new ConnectError("a guest", Code.PermissionDenied)
        })
        const purchase = {requestId: "request-1", offer: BOMB}

        await expect(backendWith({buy: refusing}, holding("token-1")).buy(purchase))
            .rejects.toBeInstanceOf(PurchaseRefusedError)
        await expect(backendWith({buy: denying}, holding("token-1")).buy(purchase))
            .rejects.toSatisfy((e) => e instanceof ConnectError && e.code === Code.PermissionDenied)
    })

    it("buys nothing while no session is held", async () => {
        const buy = vi.fn()

        await expect(backendWith({buy}, holding(undefined)).buy({requestId: "request-1", offer: BOMB})).rejects.toThrow()
        expect(buy).not.toHaveBeenCalled()
    })

    it("reads the flag time on sale and the days it needs, leaving out a period it does not know", async () => {
        const getOffers = vi.fn(async () => new GetOffersResponse({flagTime: new FlagTimeSale({
            daysPlayed: 7,
            offers: [
                new FlagTimeOffer({period: TimePeriod.MONTH, price: 960n}),
                new FlagTimeOffer({period: 9 as TimePeriod, price: 1n}),
            ],
        })}))

        expect(await backendWith({getOffers}, holding(undefined)).readFlagTime())
            .toEqual({daysPlayed: 7, offers: [{period: "month", price: 960}]})
        expect(await backendWith({getOffers: vi.fn(async () => new GetOffersResponse({}))}, holding(undefined)).readFlagTime())
            .toEqual({daysPlayed: 0, offers: []})
    })

    it("buys flag time with the token held, and reads a refusal as a purchase refused", async () => {
        const buyFlagTime = vi.fn(async () => new BuyFlagTimeResponse({balance: 40n}))
        const backend = backendWith({buyFlagTime}, holding("token-1"))

        expect(await backend.buyFlagTime({requestId: "request-1", period: "month", price: 960})).toBe(40)
        expect((buyFlagTime.mock.calls[0] as unknown[])[0]).toEqual({requestId: "request-1", period: TimePeriod.MONTH, price: 960n})
        expect(headersOf(buyFlagTime).headers.get(SESSION_HEADER)).toBe("token-1")

        buyFlagTime.mockRejectedValueOnce(new ConnectError("too new", Code.FailedPrecondition))
        await expect(backend.buyFlagTime({requestId: "request-2", period: "month", price: 960}))
            .rejects.toBeInstanceOf(PurchaseRefusedError)
    })
})
