import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FakeCosmetics} from "./fakeCosmetics.ts"

const request = {productId: "pack.pl", liveMode: false, amount: 499, currency: "eur", startsNow: true, source: "mail:test"}
const season = {bookId: "s7", number: 7, startsAt: 10_000, endsAt: 100_000}

function setup() {
    const account = {id: "a" as string | undefined}
    const fake = new FakeCosmetics(() => account.id, "https://game.test", season)
    return {account, fake}
}

beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(10_000)
})
afterEach(() => vi.useRealTimers())

describe("FakeCosmetics", () => {
    it("shows guests the samples, refuses private actions, consent omissions and bad attribution", async () => {
        const {account, fake} = setup()
        account.id = undefined
        expect((await fake.listCosmetics()).map(({productId, amount}) => [productId, amount])).toEqual([
            ["nameplate.solar", 299], ["nameplate.aurora", 299], ["nameplate.tidal", 299],
            ["pack.pl", 499], ["frame.orbit", 299], ["emotes.rivals", 199], ["supporter.7", 599],
        ])
        await expect(fake.getMyCosmetics()).rejects.toMatchObject({refusal: "not-yours"})
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "not-yours"})
        await expect(fake.equipCosmetic("frame")).rejects.toMatchObject({refusal: "not-yours"})
        account.id = "b"
        expect((await fake.listCosmetics()).every(offer => offer.liveMode === false)).toBe(true)
        await expect(fake.createCosmeticCheckout({...request, liveMode: true})).rejects.toMatchObject({refusal: "unavailable"})
        await expect(fake.createCosmeticCheckout({...request, startsNow: false})).rejects.toMatchObject({refusal: "invalid"})
        await expect(fake.createCosmeticCheckout({...request, source: "?"})).rejects.toMatchObject({refusal: "invalid"})
        await expect(fake.getWornCosmetics(Array(101).fill("a"))).rejects.toMatchObject({refusal: "invalid"})
    })

    it("reserves each item once across overlapping attempts, resumes only that product, and checks processing in place", async () => {
        const {fake} = setup()
        fake.offers.push({...fake.offers[3], productId: "other", items: [fake.offers[3].items[1]]})
        const other = {...request, productId: "other"}
        fake.respond("processing")
        const [first, second, overlap] = await Promise.all([
            fake.createCosmeticCheckout(request), fake.createCosmeticCheckout(request),
            fake.createCosmeticCheckout(other).catch((e) => e),
        ])
        expect(first.orderId).toBe(second.orderId)
        expect(overlap).toMatchObject({refusal: "unavailable"})
        expect(fake.sources).toEqual(["mail:test"])
        expect((await fake.getMyCosmetics()).pendingOrders).toHaveLength(1)
        vi.advanceTimersByTime(2_000)
        expect(await fake.createCosmeticCheckout(request)).toEqual({orderId: first.orderId, url: ""})
        fake.settle("paid")
        await expect(fake.createCosmeticCheckout(other)).rejects.toMatchObject({refusal: "owned"})
    })

    it("makes a cancelled page resumable with its original price and releases a failed or expired reservation", async () => {
        const {fake} = setup()
        fake.respond("cancelled")
        const first = await fake.createCosmeticCheckout(request)
        expect(first.url).toContain(`?shop=cancelled&cosmeticOrder=${first.orderId}`)
        fake.offers[3].amount++
        vi.advanceTimersByTime(10_000)
        expect(await fake.getMyCosmeticOrder(first.orderId)).toMatchObject({state: "pending", offer: {amount: 499}})
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        fake.offers[3].amount--
        fake.respond("failed", 10)
        const resumed = await fake.createCosmeticCheckout(request)
        expect(resumed.orderId).toBe(first.orderId)
        vi.advanceTimersByTime(10)
        expect((await fake.getMyCosmeticOrder(first.orderId)).state).toBe("failed")
        const second = await fake.createCosmeticCheckout(request)
        expect(second.orderId).not.toBe(first.orderId)
        fake.settle("expired")
        vi.advanceTimersByTime(10_000)
        expect((await fake.getMyCosmeticOrder(second.orderId)).state).toBe("expired")
        expect((await fake.getMyCosmetics()).pendingOrders).toEqual([])
    })

    it("grants a full set, publishes only worn slots, and reverses only this order's pieces", async () => {
        const {fake, account} = setup()
        const {orderId} = await fake.createCosmeticCheckout(request)
        await fake.createCosmeticCheckout({...request, productId: "frame.orbit", amount: 299})
        await expect(fake.equipCosmetic("frame", "frame.pl")).rejects.toMatchObject({refusal: "unavailable"})
        vi.advanceTimersByTime(2_000)
        expect((await fake.getMyCosmetics()).owned).toHaveLength(4)
        await expect(fake.equipCosmetic("frame", "emotes.pl")).rejects.toMatchObject({refusal: "unavailable"})
        await fake.equipCosmetic("emotes", "emotes.pl")
        await fake.equipCosmetic("nameplate", "nameplate.pl")
        await fake.equipCosmetic("nameplate")
        await fake.equipCosmetic("frame", "frame.orbit")
        account.id = "b"
        expect((await fake.getMyCosmetics()).owned).toEqual([])
        await expect(fake.getMyCosmeticOrder(orderId)).rejects.toMatchObject({refusal: "not-found"})
        expect(await fake.getWornCosmetics(["a", "b"])).toEqual(new Map([["a", {emotes: "emotes.pl", frame: "frame.orbit"}]]))
        fake.settle("reversed", orderId)
        fake.settle("paid", orderId)
        account.id = "a"
        expect(await fake.getMyCosmetics()).toMatchObject({owned: [{itemId: "frame.orbit"}], worn: {frame: "frame.orbit"}})
        expect((await fake.getMyCosmeticOrder(orderId)).state).toBe("reversed")
    })

    it("lets a supporter order finish after the sale closes and keeps it wearable while off", async () => {
        const {fake} = setup()
        vi.setSystemTime(99_999)
        const {orderId} = await fake.createCosmeticCheckout({...request, productId: "supporter.7", amount: 599})
        vi.advanceTimersByTime(1)
        expect(await fake.listCosmetics()).toHaveLength(6)
        fake.on = false
        expect(await fake.listCosmetics()).toEqual([])
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        vi.advanceTimersByTime(2_000)
        expect((await fake.getMyCosmeticOrder(orderId)).state).toBe("paid")
        await fake.equipCosmetic("badge", "badge.7")
        expect((await fake.getMyCosmetics()).worn).toEqual({badge: "badge.7"})
    })
})
