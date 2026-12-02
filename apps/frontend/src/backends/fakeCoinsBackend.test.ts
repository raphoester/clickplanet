import {afterEach, describe, expect, it, vi} from "vitest"
import {Mission, MissionSlate} from "./missions.ts"
import {PurchaseRefusedError} from "./coins.ts"
import {FAKE_COIN_RATES, FAKE_OFFERS, FAKE_REFUND_MS, FakeCoinsBackend, FakeHand} from "./fakeCoinsBackend.ts"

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
    ({grantCharges: vi.fn((_kind: string, quantity: number) => quantity)})

const none = following().missions

afterEach(() => {
    vi.useRealTimers()
})

describe("FakeCoinsBackend", () => {
    it("credits each mission paid once, at its kind's rate", async () => {
        const {missions, tell} = following()
        const coins = new FakeCoinsBackend(missions, keepingAll())

        tell(bank(false))
        expect((await coins.readBalance()).balance).toBe(0)
        tell(bank(true), ground)
        tell(bank(true), ground)

        expect(await coins.readBalance()).toEqual({balance: 18, missionRates: FAKE_COIN_RATES, daysPlayed: 10})
    })

    it("sells the default offers, in their order", async () => {
        const offers = await new FakeCoinsBackend(none, keepingAll()).readOffers()

        expect(offers).toEqual(FAKE_OFFERS)
        expect(offers[0]).toEqual({kind: "refill", quantity: 1, price: 25})
    })

    it("spends the price and grants the charges to the hand, once per request", async () => {
        const hand = keepingAll()
        const coins = new FakeCoinsBackend(none, hand)
        coins.giveCoins(120)

        expect(await coins.buy({requestId: "r-1", kind: "bomb", quantity: 1, price: 50})).toBe(70)
        expect(await coins.buy({requestId: "r-1", kind: "bomb", quantity: 1, price: 50})).toBe(70)

        expect(hand.grantCharges).toHaveBeenCalledTimes(1)
        expect(hand.grantCharges).toHaveBeenCalledWith("bomb", 1)
    })

    it("refuses too few coins, and a price no offer has", async () => {
        const coins = new FakeCoinsBackend(none, keepingAll())
        coins.giveCoins(30)

        await expect(coins.buy({requestId: "r-1", kind: "bomb", quantity: 1, price: 50})).rejects.toBeInstanceOf(PurchaseRefusedError)
        await expect(coins.buy({requestId: "r-2", kind: "refill", quantity: 1, price: 10})).rejects.toBeInstanceOf(PurchaseRefusedError)
        expect((await coins.readBalance()).balance).toBe(30)
    })

    it("pays back a moment later what the hand did not keep", async () => {
        vi.useFakeTimers()
        const coins = new FakeCoinsBackend(none, {grantCharges: () => 1})
        coins.giveCoins(100)

        expect(await coins.buy({requestId: "r-1", kind: "mine", quantity: 2, price: 100})).toBe(0)
        await vi.advanceTimersByTimeAsync(FAKE_REFUND_MS)

        expect((await coins.readBalance()).balance).toBe(50)
    })
})
