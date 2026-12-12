import {afterEach, describe, expect, it, vi} from "vitest"
import {Timestamp} from "@bufbuild/protobuf"
import {Code, ConnectError, PromiseClient} from "@connectrpc/connect"
import type {CosmeticService} from "../gen/grpc/shop/v1/cosmetics_connect.ts"
import {
    CosmeticOffer, CosmeticOrder, CosmeticOrderState, CosmeticSlot, GetMyCosmeticsResponse, GetWornCosmeticsResponse,
} from "../gen/grpc/shop/v1/cosmetics_pb.ts"
import {gameClients} from "./clients.ts"
import {ConnectCosmetics} from "./cosmeticsBackend.ts"
import {NoSession, SESSION_HEADER} from "./session.ts"

const item = {slot: CosmeticSlot.EMOTE_PACK, itemId: "emotes.pl"}
const future = {slot: 91 as CosmeticSlot, itemId: "other"}
const offer = new CosmeticOffer({
    productId: "pack.pl", items: [item], liveMode: true, amount: 490, currency: "eur", country: "pl",
    startsAt: Timestamp.fromDate(new Date(10_000)), endsAt: Timestamp.fromDate(new Date(60_000)),
})
const order = new CosmeticOrder({orderId: "abc", state: CosmeticOrderState.PROCESSING, offer})
const purchase = {productId: "pack.pl", startsNow: true, liveMode: true, amount: 490, currency: "eur"}

function adapter(calls: Record<string, unknown>, identity = vi.fn(async () => "buyer")) {
    const session = new NoSession()
    session.identity = identity
    return new ConnectCosmetics(calls as unknown as PromiseClient<typeof CosmeticService>, session)
}

afterEach(() => vi.unstubAllGlobals())

describe("ConnectCosmetics", () => {
    it("uses anonymous GET for catalog and appearance, POST with identity only for the buyer", async () => {
        const sent: RequestInit[] = []
        vi.stubGlobal("fetch", async (_url: string, init: RequestInit) => {
            sent.push(init)
            return new Response(new Uint8Array(), {headers: {"content-type": "application/proto"}})
        })
        const client = gameClients({baseUrl: "https://api.test"}).cosmetics
        const session = new NoSession()
        session.identity = vi.fn(async () => "identity")
        const backend = new ConnectCosmetics(client, session)
        await backend.listCosmetics()
        await backend.getWornCosmetics(["a"])
        await backend.getMyCosmetics()
        await backend.equipCosmetic("frame")
        expect(sent.map((s) => s.method)).toEqual(["GET", "GET", "POST", "POST"])
        expect(sent.map((s) => new Headers(s.headers).get(SESSION_HEADER))).toEqual([null, null, "identity", "identity"])
        expect(session.identity).toHaveBeenCalledTimes(2)
    })

    it("reads prices, sale windows and public slots, skipping a bundle if any slot is unknown", async () => {
        const backend = adapter({
            listCosmetics: async () => ({offers: [offer, new CosmeticOffer({...offer, items: [item, future]})]}),
            getWornCosmetics: async () => new GetWornCosmeticsResponse({worn: [{accountId: "a", items: [item, future]}]}),
            getMyCosmetics: async () => new GetMyCosmeticsResponse({
                owned: [item, future], worn: [item], pendingOrders: [order, {...order, state: CosmeticOrderState.PAID}],
            }),
        })
        const offers = await backend.listCosmetics()
        expect(offers).toEqual([{
            productId: "pack.pl", liveMode: true, currency: "eur", amount: 490, country: "pl", startsAt: 10_000, endsAt: 60_000,
            items: [{slot: "emotes", itemId: "emotes.pl"}],
        }])
        expect(await backend.getWornCosmetics(["a"])).toEqual(new Map([["a", {emotes: "emotes.pl"}]]))
        expect(await backend.getMyCosmetics()).toEqual({
            owned: offers[0].items, worn: {emotes: "emotes.pl"},
            pendingOrders: [{orderId: "abc", state: "processing", offer: offers[0]}],
        })
    })

    it("round-trips an effect independently in the catalog, buyer reads and public batches", async () => {
        const frame = {slot: CosmeticSlot.FRAME, itemId: "frame.pw"}
        const emotes = {slot: CosmeticSlot.EMOTE_PACK, itemId: "emotes.pw"}
        const effect = {slot: CosmeticSlot.EFFECT, itemId: "effect.pw"}
        const pack = new CosmeticOffer({
            productId: "pack.pw", country: "pw", currency: "eur", amount: 500, items: [frame, emotes, effect],
        })
        const equipCosmetic = vi.fn()
        const getWornCosmetics = vi.fn(async () => new GetWornCosmeticsResponse({worn: [
            {accountId: "a", items: [frame, effect]}, {accountId: "b", items: [effect]},
        ]}))
        const backend = adapter({
            listCosmetics: async () => ({offers: [pack]}),
            getMyCosmetics: async () => new GetMyCosmeticsResponse({owned: pack.items, worn: [emotes, effect]}),
            getMyCosmeticOrder: async () => ({order: {...order, offer: pack}}),
            getWornCosmetics, equipCosmetic,
        })
        const [listed] = await backend.listCosmetics()
        expect(listed.items).toEqual([
            {slot: "frame", itemId: "frame.pw"}, {slot: "emotes", itemId: "emotes.pw"}, {slot: "effect", itemId: "effect.pw"},
        ])
        expect((await backend.getMyCosmeticOrder(order.orderId)).offer).toEqual(listed)
        expect(await backend.getMyCosmetics()).toMatchObject({
            owned: listed.items, worn: {emotes: "emotes.pw", effect: "effect.pw"},
        })
        expect(await backend.getWornCosmetics(["a", "b"])).toEqual(new Map([
            ["a", {frame: "frame.pw", effect: "effect.pw"}], ["b", {effect: "effect.pw"}],
        ]))
        expect(getWornCosmetics).toHaveBeenCalledWith({accountIds: ["a", "b"]})
        await backend.equipCosmetic("effect", "effect.pw")
        await backend.equipCosmetic("effect")
        expect(equipCosmetic.mock.calls.map(([request]) => request)).toEqual([effect, {...effect, itemId: ""}])
    })

    it("treats a missing catalog as off, and a missing identity as a refusal", async () => {
        const client = {
            ...gameClients({baseUrl: "https://api.test"}).cosmetics,
            listCosmetics: vi.fn().mockRejectedValue(new ConnectError("off", Code.Unimplemented)),
            createCosmeticCheckout: vi.fn(),
        }
        const backend = new ConnectCosmetics(client, new NoSession())
        expect(await backend.listCosmetics()).toEqual([])
        await expect(backend.createCosmeticCheckout(purchase)).rejects.toMatchObject({refusal: "not-yours"})
        expect(client.createCosmeticCheckout).not.toHaveBeenCalled()
    })

    it("unifies owned and worn frames while preserving the buyer's original order terms", async () => {
        const plate = {slot: CosmeticSlot.NAMEPLATE, itemId: "nameplate.pl"}
        const frame = {slot: CosmeticSlot.FRAME, itemId: "frame.pl"}
        const sun = {slot: CosmeticSlot.NAMEPLATE, itemId: "nameplate.solar"}
        const old = new CosmeticOrder({...order, offer: {...offer, amount: 499, items: [plate, frame, item]}})
        const equipCosmetic = vi.fn()
        const backend = adapter({
            getMyCosmetics: async () => new GetMyCosmeticsResponse({
                owned: [plate, frame, item, sun], worn: [frame, sun, item], pendingOrders: [old],
            }),
            getWornCosmetics: async () => new GetWornCosmeticsResponse({worn: [
                {accountId: "a", items: [sun, frame]}, {accountId: "b", items: [plate]}, {accountId: "c", items: [sun]},
            ]}),
            getMyCosmeticOrder: async () => ({order: old}),
            equipCosmetic,
        })
        const mine = await backend.getMyCosmetics()
        expect(mine.owned).toEqual([
            {slot: "frame", itemId: "frame.pl"}, {slot: "emotes", itemId: "emotes.pl"}, {slot: "frame", itemId: "nameplate.solar"},
        ])
        expect(mine.worn).toEqual({frame: "frame.pl", emotes: "emotes.pl"})
        expect(await backend.getWornCosmetics(["a", "b", "c"])).toEqual(new Map([
            ["a", {frame: "frame.pl"}], ["b", {frame: "frame.pl"}], ["c", {frame: "nameplate.solar"}],
        ]))
        expect(mine.pendingOrders[0].offer).toMatchObject({amount: 499, items: [
            {slot: "nameplate", itemId: "nameplate.pl"}, {slot: "frame", itemId: "frame.pl"}, {slot: "emotes", itemId: "emotes.pl"},
        ]})
        expect(await backend.getMyCosmeticOrder(old.orderId)).toEqual(mine.pendingOrders[0])
        await backend.equipCosmetic("nameplate", "nameplate.pl")
        await backend.equipCosmetic("frame", "nameplate.solar")
        await backend.equipCosmetic("frame")
        expect(equipCosmetic.mock.calls.map(([request]) => request)).toEqual([
            frame, {...frame, itemId: sun.itemId}, {...frame, itemId: ""},
        ])
    })

    it("sets and clears one slot, sends consent and attribution, and checks an order with no checkout URL", async () => {
        const equipCosmetic = vi.fn()
        const createCosmeticCheckout = vi.fn(async () => ({orderId: "abc", url: ""}))
        const getMyCosmeticOrder = vi.fn(async () => ({order}))
        const backend = adapter({equipCosmetic, createCosmeticCheckout, getMyCosmeticOrder})
        await backend.equipCosmetic("emotes", "emotes.pl")
        await backend.equipCosmetic("emotes")
        const options = expect.objectContaining({headers: new Headers({[SESSION_HEADER]: "buyer"})})
        expect(equipCosmetic).toHaveBeenNthCalledWith(1, item, options)
        expect(equipCosmetic).toHaveBeenNthCalledWith(2, {...item, itemId: ""}, options)
        const request = {...purchase, source: "mail:1"}
        expect(await backend.createCosmeticCheckout(request)).toEqual({orderId: "abc", url: ""})
        expect(createCosmeticCheckout).toHaveBeenCalledWith(request, options)
        expect((await backend.getMyCosmeticOrder("abc")).state).toBe("processing")
        expect(getMyCosmeticOrder).toHaveBeenCalledWith({orderId: "abc"}, options)
    })

    it.each([
        [Code.AlreadyExists, "owned"], [Code.FailedPrecondition, "unavailable"], [Code.PermissionDenied, "not-yours"],
        [Code.NotFound, "not-found"], [Code.InvalidArgument, "invalid"],
    ] as const)("maps refusal %s", async (code, refusal) => {
        const createCosmeticCheckout = vi.fn().mockRejectedValue(new ConnectError("no", code))
        const backend = adapter({createCosmeticCheckout})
        await expect(backend.createCosmeticCheckout(purchase)).rejects.toMatchObject({refusal})
        expect(createCosmeticCheckout).toHaveBeenCalledTimes(1)
    })

    it("never retries a lost checkout and never accepts a missing, mismatched or unknown order", async () => {
        const createCosmeticCheckout = vi.fn().mockRejectedValue(new ConnectError("late", Code.DeadlineExceeded))
        const getMyCosmeticOrder = vi.fn().mockResolvedValueOnce({}).mockResolvedValueOnce({order})
            .mockResolvedValueOnce({order: {...order, state: 42}})
        const backend = adapter({createCosmeticCheckout, getMyCosmeticOrder})
        await expect(backend.createCosmeticCheckout(purchase)).rejects.toThrow()
        expect(createCosmeticCheckout).toHaveBeenCalledTimes(1)
        for (const id of ["abc", "different", "abc"]) await expect(backend.getMyCosmeticOrder(id)).rejects.toThrow()
    })
})
