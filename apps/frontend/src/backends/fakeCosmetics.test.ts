import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FakeCosmetics} from "./fakeCosmetics.ts"

const request = {productId: "pack.pl", liveMode: false, amount: 500, currency: "eur", startsNow: true, source: "mail:test"}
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
    it("lists only wallet goods while preserving earlier supporter orders", async () => {
        const {fake} = setup()
        const {orderId} = await fake.createCosmeticCheckout({...request, productId: "supporter.7", amount: 599})
        fake.directCheckout = false
        const offers = await fake.listCosmetics()
        expect(offers).toHaveLength(8)
        expect(offers.some(offer => offer.productId === "supporter.7")).toBe(false)
        expect((await fake.getMyCosmetics()).pendingOrders.map(order => order.orderId)).toContain(orderId)
    })

    it("shows guests the samples, refuses private actions, consent omissions and bad attribution", async () => {
        const {account, fake} = setup()
        account.id = undefined
        expect((await fake.listCosmetics()).map(({productId, amount}) => [productId, amount])).toEqual([
            ["nameplate.solar", 299], ["nameplate.aurora", 299], ["nameplate.tidal", 299],
            ["pack.pl", 500], ["frame.orbit", 299], ["emotes.rivals", 199], ["supporter.7", 599], ["pack.pw", 500], ["pack.void", 500],
        ])
        for (const offer of fake.offers.filter(o => o.amount === 299)) {
            expect(offer.items).toEqual([{itemId: offer.productId, slot: "frame"}])
        }
        for (const country of ["pl", "pw"]) {
            const productId = `pack.${country}`
            expect(fake.offers.find(offer => offer.productId === productId)).toEqual({
                productId, country, liveMode: false, amount: 500, currency: "eur",
                items: [
                    {itemId: `frame.${country}`, slot: "frame"},
                    {itemId: `emotes.${country}`, slot: "emotes"},
                    {itemId: `effect.${country}`, slot: "effect"},
                ],
            })
        }
        await expect(fake.getMyCosmetics()).rejects.toMatchObject({refusal: "not-yours"})
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "not-yours"})
        await expect(fake.equipCosmetic("frame")).rejects.toMatchObject({refusal: "not-yours"})
        account.id = "b"
        expect((await fake.listCosmetics()).every(offer => offer.liveMode === false)).toBe(true)
        await expect(fake.createCosmeticCheckout({...request, amount: 499})).rejects.toMatchObject({refusal: "unavailable"})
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
        expect(await fake.getMyCosmeticOrder(first.orderId)).toMatchObject({state: "pending", offer: {amount: 500}})
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        await expect(fake.createCosmeticCheckout({...request, amount: fake.offers[3].amount})).rejects.toMatchObject({refusal: "unavailable"})
        fake.offers[3].amount--
        fake.offers[3].items = [...fake.offers[3].items].reverse()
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

    it.each([499, 400])("keeps a %i-cent Poland receipt and reserves, grants and reverses the effect too", async amount => {
        const {fake} = setup()
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const items = pack.items.slice(0, 2)
        if (amount === 499) items.unshift(plate)
        const original = {...pack, amount, items}
        fake.offers[3] = original
        fake.respond("cancelled")
        const {orderId} = await fake.createCosmeticCheckout({...request, amount})
        fake.offers[3] = pack
        fake.offers.push({...pack, productId: "other", items: [pack.items[2]]})
        const other = {...request, productId: "other"}
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        await expect(fake.createCosmeticCheckout(other)).rejects.toMatchObject({refusal: "unavailable"})
        expect((await fake.getMyCosmetics()).pendingOrders[0].offer).toEqual(original)
        fake.settle("processing", orderId)
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        await expect(fake.createCosmeticCheckout(other)).rejects.toMatchObject({refusal: "unavailable"})
        fake.settle("paid", orderId)
        await expect(fake.createCosmeticCheckout(other)).rejects.toMatchObject({refusal: "owned"})
        expect((await fake.getMyCosmetics()).owned).toEqual(pack.items)
        await fake.equipCosmetic("frame", "frame.pl")
        await fake.equipCosmetic("effect", "effect.pl")
        expect((await fake.getMyCosmeticOrder(orderId)).offer).toEqual(original)
        fake.settle("reversed", orderId)
        expect(await fake.getMyCosmetics()).toEqual({owned: [], worn: {}, pendingOrders: []})
        expect(await fake.getWornCosmetics(["a"])).toEqual(new Map())
        expect(fake.sources).toHaveLength(1)
        await expect(fake.createCosmeticCheckout(other)).resolves.toHaveProperty("orderId")
    })

    it("reserves aliases together and refuses to resume a different item at the same price", async () => {
        const {fake} = setup()
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        fake.offers[3] = {...pack, items: [plate]}
        fake.respond("pending")
        const {orderId} = await fake.createCosmeticCheckout(request)
        fake.offers[3] = {...pack, items: [pack.items[0]]}
        fake.offers.push({...fake.offers[3], productId: "other"})
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        const other = {...request, productId: "other"}
        await expect(fake.createCosmeticCheckout(other)).rejects.toMatchObject({refusal: "unavailable"})
        fake.settle("paid", orderId)
        await expect(fake.createCosmeticCheckout(other)).rejects.toMatchObject({refusal: "owned"})
        expect((await fake.getMyCosmetics()).owned).toEqual([pack.items[0]])
        expect(fake.sources).toHaveLength(1)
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
        expect((await fake.getMyCosmetics()).worn).toEqual({frame: "frame.pl", emotes: "emotes.pl"})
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

    it("mixes country sets, clearing only the chosen slot and only the refunded set's worn items", async () => {
        const {fake} = setup()
        const poland = await fake.createCosmeticCheckout(request)
        const palau = await fake.createCosmeticCheckout({...request, productId: "pack.pw"})
        await expect(fake.equipCosmetic("effect", "effect.pw")).rejects.toMatchObject({refusal: "unavailable"})
        vi.advanceTimersByTime(2_000)
        expect((await fake.getMyCosmetics()).worn).toEqual({})
        await expect(fake.equipCosmetic("effect", "frame.pw")).rejects.toMatchObject({refusal: "unavailable"})
        await fake.equipCosmetic("frame", "frame.pl")
        await fake.equipCosmetic("emotes", "emotes.pw")
        await fake.equipCosmetic("effect", "effect.pl")
        await fake.equipCosmetic("effect", "effect.pw")
        const mixed = {frame: "frame.pl", emotes: "emotes.pw", effect: "effect.pw"}
        expect((await fake.getWornCosmetics(["a"])).get("a")).toEqual(mixed)
        await fake.equipCosmetic("effect")
        expect((await fake.getMyCosmetics()).worn).toEqual({frame: "frame.pl", emotes: "emotes.pw"})
        await fake.equipCosmetic("effect", "effect.pw")
        fake.settle("reversed", poland.orderId)
        expect((await fake.getWornCosmetics(["a"])).get("a")).toEqual({emotes: "emotes.pw", effect: "effect.pw"})
        fake.settle("reversed", palau.orderId)
        expect(await fake.getMyCosmetics()).toEqual({owned: [], worn: {}, pendingOrders: []})
    })

    it("lets a supporter order finish after the sale closes and keeps it wearable while off", async () => {
        const {fake} = setup()
        vi.setSystemTime(99_999)
        const {orderId} = await fake.createCosmeticCheckout({...request, productId: "supporter.7", amount: 599})
        vi.advanceTimersByTime(1)
        expect(await fake.listCosmetics()).toHaveLength(8)
        fake.on = false
        expect(await fake.listCosmetics()).toEqual([])
        await expect(fake.createCosmeticCheckout(request)).rejects.toMatchObject({refusal: "unavailable"})
        vi.advanceTimersByTime(2_000)
        expect((await fake.getMyCosmeticOrder(orderId)).state).toBe("paid")
        await fake.equipCosmetic("badge", "badge.7")
        expect((await fake.getMyCosmetics()).worn).toEqual({badge: "badge.7"})
    })
})
