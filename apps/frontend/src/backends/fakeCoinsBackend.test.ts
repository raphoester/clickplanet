import {afterEach, describe, expect, it, vi} from "vitest"
import {Mission, MissionSlate} from "./missions.ts"
import {Offer, PurchaseRefusedError} from "./coins.ts"
import {FAKE_COIN_RATES, FAKE_OFFERS, FAKE_REFUND_MS, FakeCoinsBackend, FakeFreezes, FakeHand} from "./fakeCoinsBackend.ts"

const bank = (paid: boolean): Mission =>
    ({id: "bank", order: {kind: "takeFor", country: "fr", goal: 180, taken: 180}, done: true, paid})
const ground: Mission = {id: "ground", order: {kind: "takeIn", country: "br", goal: 450, taken: 450}, done: true, paid: true}

function following() {
    let tell: (day: MissionSlate) => void = () => {}
    return {
        missions: {follow: (onDay: (day: MissionSlate) => void) => {
            tell = onDay
            return () => {}
        }},
        tell: (...missions: Mission[]) => tell({missions, paused: false}),
    }
}

const keepingAll = (): FakeHand & {grantCharges: ReturnType<typeof vi.fn>} =>
    ({grantCharges: vi.fn((_kind: string, quantity: number) => quantity), expandCapacity: () => true})

const keepingFreezes = (): FakeFreezes & {grantFreezes: ReturnType<typeof vi.fn>} =>
    ({grantFreezes: vi.fn((quantity: number) => quantity)})

const none = following().missions

const offer = (charge: "bomb" | "refill" | "mine", quantity: number, coins: number): Offer =>
    ({item: {kind: "charges", charge, quantity}, price: {coins}})
const FREEZE: Offer = {item: {kind: "streakFreezes", quantity: 1}, price: {coins: 100}}

afterEach(() => {
    vi.useRealTimers()
})

describe("FakeCoinsBackend", () => {
    it("credits each mission paid once, at its kind's rate", async () => {
        const {missions, tell} = following()
        const coins = new FakeCoinsBackend(missions, keepingAll(), keepingFreezes())

        tell(bank(false))
        expect((await coins.readBalance()).balance).toBe(0)
        tell(bank(true), ground)
        tell(bank(true), ground)

        expect(await coins.readBalance()).toEqual({balance: 18, missionRates: FAKE_COIN_RATES, daysPlayed: 10})
    })

    it("sells the default offers, in their order", async () => {
        const offers = await new FakeCoinsBackend(none, keepingAll(), keepingFreezes()).readOffers()

        expect(offers).toEqual(FAKE_OFFERS)
        expect(offers[0]).toEqual(offer("refill", 1, 25))
        expect(offers).toContainEqual(FREEZE)
        const prices = Object.fromEntries(offers.flatMap(({item, price}) => item.kind === "capacity" && item.level === 1
            ? [[item.charge, price.coins]] : []))
        expect(prices).toEqual({
            shields: 150, spreadClicks: 300, encloseClicks: 300, refill: 1500, virus: 1200, trap: 300, bomb: 1200, mine: 300, rally: 300,
        })
    })

    it("buys each level once without adding charges or spending again on a duplicate", async () => {
        const hand = {...keepingAll(), expandCapacity: vi.fn().mockReturnValueOnce(true).mockReturnValue(false)}
        const coins = new FakeCoinsBackend(none, hand, keepingFreezes())
        coins.giveCoins(500)
        const upgrade: Offer = {item: {kind: "capacity", charge: "shields", level: 1}, price: {coins: 150}}
        expect(await coins.buy({requestId: "first", offer: upgrade})).toBe(350)
        expect(await coins.buy({requestId: "first", offer: upgrade})).toBe(350)
        expect(hand.expandCapacity).toHaveBeenCalledOnce()
        expect(hand.expandCapacity).toHaveBeenCalledWith("shields", 1)
        expect(hand.grantCharges).not.toHaveBeenCalled()
        await expect(coins.buy({requestId: "second", offer: upgrade})).rejects.toBeInstanceOf(PurchaseRefusedError)
        expect((await coins.readBalance()).balance).toBe(350)
        const next: Offer = {item: {kind: "capacity", charge: "shields", level: 2}, price: {coins: 300}}
        hand.expandCapacity.mockReturnValueOnce(true)
        expect(await coins.buy({requestId: "third", offer: next})).toBe(50)
        expect(hand.expandCapacity).toHaveBeenLastCalledWith("shields", 2)
    })

    it("spends the price and grants the charges to the hand, once per request", async () => {
        const hand = keepingAll()
        const coins = new FakeCoinsBackend(none, hand, keepingFreezes())
        coins.giveCoins(120)

        expect(await coins.buy({requestId: "r-1", offer: offer("bomb", 1, 50)})).toBe(70)
        expect(await coins.buy({requestId: "r-1", offer: offer("bomb", 1, 50)})).toBe(70)

        expect(hand.grantCharges).toHaveBeenCalledTimes(1)
        expect(hand.grantCharges).toHaveBeenCalledWith("bomb", 1)
    })

    it("refuses too few coins, and a price no offer has", async () => {
        const coins = new FakeCoinsBackend(none, keepingAll(), keepingFreezes())
        coins.giveCoins(30)

        await expect(coins.buy({requestId: "r-1", offer: offer("bomb", 1, 50)})).rejects.toBeInstanceOf(PurchaseRefusedError)
        await expect(coins.buy({requestId: "r-2", offer: offer("refill", 1, 10)})).rejects.toBeInstanceOf(PurchaseRefusedError)
        expect((await coins.readBalance()).balance).toBe(30)
    })

    it("pays back a moment later what the hand did not keep", async () => {
        vi.useFakeTimers()
        const coins = new FakeCoinsBackend(none, {...keepingAll(), grantCharges: () => 1}, keepingFreezes())
        coins.giveCoins(100)

        expect(await coins.buy({requestId: "r-1", offer: offer("mine", 2, 100)})).toBe(0)
        await vi.advanceTimersByTimeAsync(FAKE_REFUND_MS)

        expect((await coins.readBalance()).balance).toBe(50)
    })

    it("grants a streak freeze to progression, and pays it back when progression keeps none", async () => {
        vi.useFakeTimers()
        const freezes = {grantFreezes: vi.fn().mockReturnValueOnce(1).mockReturnValueOnce(0)}
        const coins = new FakeCoinsBackend(none, keepingAll(), freezes)
        coins.giveCoins(200)

        expect(await coins.buy({requestId: "r-1", offer: FREEZE})).toBe(100)
        expect(await coins.buy({requestId: "r-2", offer: FREEZE})).toBe(0)
        await vi.advanceTimersByTimeAsync(FAKE_REFUND_MS)

        expect(freezes.grantFreezes).toHaveBeenCalledWith(1)
        expect((await coins.readBalance()).balance).toBe(100)
    })
})
