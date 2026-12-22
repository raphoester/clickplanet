// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook} from "@testing-library/react"
import {FakeCosmetics} from "../../backends/fakeCosmetics.ts"
import type {CosmeticCollection, CosmeticOrder} from "../../domain/cosmetics.ts"
import type {AccountState} from "../account/accountStore.ts"
import {MAIL_KEY} from "../flags/mailVisit.ts"
import {CHECK_FOR_MS, cosmeticReturnOf, CosmeticVisit, savedCosmeticChecks, visitFromCosmetics} from "./cosmeticReturn.ts"
import {useCosmetics, useCosmeticsFeed} from "./cosmeticsStore.ts"
import {useWorn, useWornCosmetics} from "./wornStore.ts"

const store = useCosmetics.getState
const buy = {productId: "pack.pl", startsNow: true, liveMode: false, amount: 500, currency: "eur"}
const mail = "e1856fcf-a624-4763-b17c-ee36620bafc7"
const settle = () => vi.advanceTimersByTimeAsync(0)
const origin = "https://game.test"
const empty: CosmeticCollection = {owned: [], worn: {}, pendingOrders: []}
let stop: (() => void) | undefined

function setup(id?: string) {
    let accountId = id
    let current: AccountState = {kind: "loading"}
    const listeners = new Set<() => void>()
    const account = {
        load: async () => profile(),
        state: () => current,
        subscribe: (fn: () => void) => {
            listeners.add(fn)
            return () => listeners.delete(fn)
        },
    }
    function change(next?: string, profile = true) {
        accountId = next
        current = {kind: "ready", me: {linked: next ? ["google"] : []}, accountId: profile ? next : undefined, offered: []}
        listeners.forEach((fn) => fn())
    }
    change(id)
    const fake = new FakeCosmetics(() => accountId, origin, {
        number: 2, bookId: "s2", startsAt: Date.now() - 10_000, endsAt: Date.now() + 60_000,
    })
    const navigate = vi.fn((url: string) => store().returnFromCheckout(cosmeticReturnOf(new URL(url))!))
    const serve = (visit?: CosmeticVisit) => { stop = store().serve(fake, account, navigate, visit) }
    const profile = () => {
        if (current.kind === "ready") current = {...current, accountId}
        listeners.forEach((fn) => fn())
    }
    return {account, change, profile, fake, navigate, serve}
}

beforeEach(() => {
    vi.useFakeTimers()
})
afterEach(() => {
    cleanup()
    stop?.()
    stop = undefined
    window.sessionStorage.clear()
    vi.useRealTimers()
})

describe("the collection feed", () => {
    it("browses as a guest, restores only the selection after login and never purchases without fresh consent", async () => {
        const {serve, fake, change} = setup()
        const mine = vi.spyOn(fake, "getMyCosmetics")
        const checkout = vi.spyOn(fake, "createCosmeticCheckout")
        serve()
        await settle()
        expect(store().collection).toBe("guest")
        expect(store().offers).toHaveLength(9)
        expect(mine).not.toHaveBeenCalled()
        await store().purchase(buy)
        expect(visitFromCosmetics(new URL(origin))).toEqual({productId: buy.productId})
        change("a")
        await settle()
        expect(store()).toMatchObject({selectedProductId: buy.productId, entry: {productId: buy.productId}, collection: "ready"})
        expect(visitFromCosmetics(new URL(origin))).toBeUndefined()
        store().consumeEntry()
        expect(store().entry).toBeUndefined()
        await store().purchase({...buy, startsNow: false})
        expect(store().error).toBe("invalid")
        expect(checkout).not.toHaveBeenCalled()
    })

    it("follows a single attributed payment through confirmation, equip, unequip, and a refund", async () => {
        const {serve, fake, navigate} = setup("a")
        window.sessionStorage.setItem(MAIL_KEY, mail)
        serve()
        await settle()
        await Promise.all([store().purchase(buy), store().purchase(buy)])
        await settle()
        expect(navigate).toHaveBeenCalledTimes(1)
        expect(fake.sources).toEqual([`mail:${mail}`])
        expect(store().order?.state).toBe("pending")
        expect(store().pendingOrders).toHaveLength(1)
        expect(store().owned).toEqual([])
        await vi.advanceTimersByTimeAsync(2_000)
        expect(store().order?.state).toBe("paid")
        expect(store().owned).toEqual(fake.offers[3].items)
        expect(store().pendingOrders).toHaveLength(0)
        const equip = vi.spyOn(fake, "equipCosmetic")
        await store().equip("frame", "frame.pl")
        expect(useWorn.getState().byAccount.get("a")).toEqual({frame: "frame.pl"})
        await store().equip("frame")
        expect(store().worn).toEqual({})
        await store().equip("nameplate", "nameplate.pl")
        expect(equip.mock.calls.map(([slot, itemId]) => [slot, itemId])).toEqual([
            ["frame", "frame.pl"], ["frame", undefined], ["frame", "frame.pl"],
        ])
        await store().equip("effect", "effect.pl")
        expect(useWorn.getState().byAccount.get("a")).toEqual({frame: "frame.pl", effect: "effect.pl"})
        await store().equip("effect")
        expect(useWorn.getState().byAccount.get("a")).toEqual({frame: "frame.pl"})
        await store().equip("effect", "effect.pl")
        fake.settle("reversed")
        store().refresh()
        await settle()
        expect(store().order?.state).toBe("reversed")
        expect(store().owned).toEqual([])
        expect(useWorn.getState().byAccount.get("a")).toEqual({})
        store().dismissOrder()
        expect(store().orderId).toBeUndefined()
    })

    it.each([499, 400])("keeps a %i-cent Poland receipt protected until the added effect arrives", async amount => {
        const {serve, fake} = setup("a")
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const items = pack.items.slice(0, 2)
        const legacy = {...pack, amount, items: amount === 499 ? [plate, ...items] : items}
        const order: CosmeticOrder = {orderId: mail, state: "paid", offer: legacy}
        vi.spyOn(fake, "getMyCosmeticOrder").mockResolvedValue(order)
        const mine = vi.spyOn(fake, "getMyCosmetics").mockResolvedValue({...empty, owned: [plate], worn: {nameplate: plate.itemId}})
        const checkout = vi.spyOn(fake, "createCosmeticCheckout")
        serve({back: {route: "paid", orderId: mail}, productId: "pack.pl", itemId: "nameplate.pl"})
        await settle()
        expect(store().selectedItemId).toBe("frame.pl")
        expect(store().owned).toEqual([pack.items[0]])
        expect(store().worn).toEqual({frame: "frame.pl"})
        expect(store().checks[0].order).toEqual(order)
        mine.mockResolvedValue({...empty, owned: items})
        store().retryInventory()
        await settle()
        expect(store().owned).toEqual(items)
        expect(store().checks[0].order).toEqual(order)
        expect(savedCosmeticChecks("a").map(check => check.orderId)).toEqual([mail])
        await store().purchase(buy)
        expect(checkout).not.toHaveBeenCalled()
        mine.mockResolvedValue({...empty, owned: pack.items})
        store().retryInventory()
        await settle()
        expect(store().checks).toEqual([])
        expect(savedCosmeticChecks("a")).toEqual([])
        expect(store().order?.offer).toEqual(legacy)
        expect(visitFromCosmetics(new URL(origin))).toBeUndefined()
    })

    it.each([499, 400])("keeps the free effect selected when checking a %i-cent Poland order", async amount => {
        const {serve, fake} = setup("a")
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const items = pack.items.slice(0, 2)
        const offer = {...pack, amount, items: amount === 499 ? [plate, ...items] : items}
        vi.spyOn(fake, "getMyCosmeticOrder").mockResolvedValue({orderId: mail, state: "paid", offer})
        serve()
        await settle()
        store().select("pack.pl", "effect.pl")
        store().check(mail)
        await settle()
        expect(store().selectedItemId).toBe("effect.pl")
        expect(store().order?.offer).toEqual(offer)
    })

    it("blocks both an obsolete quote and a new quote for an old reservation before requesting checkout", async () => {
        const {serve, fake, navigate} = setup("a")
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const legacy = {...pack, amount: 499, items: [plate, ...pack.items.slice(0, 2)]}
        vi.spyOn(fake, "getMyCosmetics").mockResolvedValue({...empty, pendingOrders: [{orderId: mail, state: "pending", offer: legacy}]})
        const checkout = vi.spyOn(fake, "createCosmeticCheckout")
        serve()
        await store().purchase(buy)
        await settle()
        await store().purchase({...buy, amount: 499})
        await store().purchase(buy)
        expect(store().error).toBe("unavailable")
        expect(checkout).not.toHaveBeenCalled()
        expect(navigate).not.toHaveBeenCalled()
    })

    it("lets a cancellation remain pending, then checks a processing order with no second navigation", async () => {
        const {fake, serve, navigate} = setup("a")
        serve()
        await settle()
        fake.respond("cancelled")
        await store().purchase(buy)
        await settle()
        expect(store().entry?.back?.route).toBe("cancelled")
        expect(store().order?.state).toBe("pending")
        fake.settle("processing")
        await store().purchase(buy)
        await settle()
        expect(navigate).toHaveBeenCalledTimes(1)
        expect(store().order?.state).toBe("processing")
        await vi.advanceTimersByTimeAsync(CHECK_FOR_MS)
        expect(store()).toMatchObject({checking: false, orderError: "timeout"})
        fake.settle("paid")
        store().check(store().orderId!)
        await settle()
        expect(store().order?.state).toBe("paid")
        expect(store().owned).toEqual(fake.offers[3].items)
        expect(fake.sources).toHaveLength(1)
    })

    it("keeps a second payment independent and drops only the older reversed receipt", async () => {
        const {fake, serve, change} = setup("a")
        serve()
        await settle()
        const read = fake.getMyCosmetics.bind(fake)
        vi.spyOn(fake, "getMyCosmetics").mockImplementation(async () => ({...await read(), owned: []}))
        await store().purchase(buy)
        await vi.advanceTimersByTimeAsync(2_000)
        const first = store().orderId!
        fake.respond("pending")
        await store().purchase({...buy, productId: "frame.orbit", amount: 299})
        await settle()
        const second = store().orderId!
        expect(store().checks.map(c => c.order?.state).sort()).toEqual(["paid", "pending"])
        await store().purchase(buy)
        expect(fake.sources).toHaveLength(2)
        fake.settle("reversed", first)
        store().refresh()
        await settle()
        expect(store().checks.map(check => check.orderId)).toEqual([second])
        expect(savedCosmeticChecks("a").map(check => check.orderId)).toEqual([second])
        change("b")
        await settle()
        expect(store().checks).toEqual([])
        expect(savedCosmeticChecks("a")).toEqual([])
        expect(store().order).toBeUndefined()
    })

    it("expires each pending guard on its original deadline across other checkouts and reloads", async () => {
        const {serve, fake} = setup("a")
        serve()
        await settle()
        fake.respond("pending")
        await store().purchase(buy)
        await vi.advanceTimersByTimeAsync(14 * 60_000)
        fake.respond("pending")
        await store().purchase({...buy, productId: "frame.orbit", amount: 299})
        await settle()
        const second = store().orderId!
        stop!()
        serve(visitFromCosmetics(new URL(origin)))
        await settle()
        expect(store().checks).toHaveLength(2)
        await vi.advanceTimersByTimeAsync(60_000)
        expect(store().checks.map(check => check.orderId)).toEqual([second])
        await vi.advanceTimersByTimeAsync(14 * 60_000)
        expect(store().checks).toEqual([])
        expect(savedCosmeticChecks("a")).toEqual([])
    })

    it("waits for sign-in before checking a return, and treats a paid URL for someone else's order as unconfirmed", async () => {
        const {fake, serve, change} = setup()
        const check = vi.spyOn(fake, "getMyCosmeticOrder")
        const checkout = vi.spyOn(fake, "createCosmeticCheckout")
        serve({back: {route: "paid", orderId: mail}})
        await settle()
        expect(check).not.toHaveBeenCalled()
        store().consumeEntry()
        store().rememberForSignIn()
        change("a")
        await settle()
        expect(store().orderError).toBe("not-found")
        expect(store().order).toBeUndefined()
        expect(visitFromCosmetics(new URL(origin))).toBeUndefined()
        expect(check).toHaveBeenCalledOnce()
        expect(checkout).not.toHaveBeenCalled()
    })

    it("does not restore a saved lookup under another account or leave it behind after sign-out", async () => {
        const {fake, serve, change} = setup("a")
        const check = vi.spyOn(fake, "getMyCosmeticOrder")
        fake.respond("pending")
        serve()
        await settle()
        await store().purchase(buy)
        await settle()
        const saved = visitFromCosmetics(new URL(origin))
        expect(saved).toMatchObject({accountId: "a", back: {route: "paid"}})
        change()
        expect(visitFromCosmetics(new URL(origin))).toBeUndefined()
        expect(store().checks).toEqual([])
        stop!()
        change("b")
        check.mockClear()
        serve(saved)
        await settle()
        expect(store().entry).toBeUndefined()
        expect(store().orderId).toBeUndefined()
        expect(store().selectedItemId).toBeUndefined()
        expect(check).not.toHaveBeenCalled()
    })

    it.each([
        ["pack.pl", "frame.orbit"],
        ["frame.orbit", "frame.pl"],
    ])("discards a stored %s / %s selection that disagrees with the verified offer", async (productId, itemId) => {
        const {fake, serve} = setup("a")
        fake.respond("pending")
        const {orderId} = await fake.createCosmeticCheckout(buy)
        const checkout = vi.spyOn(fake, "createCosmeticCheckout")
        serve({back: {route: "paid", orderId}, productId, itemId})
        expect(store().selectedProductId).toBeUndefined()
        expect(store().selectedItemId).toBeUndefined()
        await settle()
        expect(store().selectedProductId).toBe("pack.pl")
        expect(store().selectedItemId).toBeUndefined()
        expect(store().checks.map(check => check.orderId)).toEqual([orderId])
        expect(checkout).not.toHaveBeenCalled()
    })

    it("ignores a prior buyer's late inventory, lookup and checkout even on a direct account switch", async () => {
        const {serve, change, fake, navigate} = setup("a")
        let mine!: (value: CosmeticCollection) => void
        let checked!: (value: CosmeticOrder) => void
        let checkout!: (value: {orderId: string, url: string}) => void
        serve()
        await settle()
        vi.spyOn(fake, "getMyCosmetics").mockImplementationOnce(() => new Promise((resolve) => { mine = resolve }))
        vi.spyOn(fake, "getMyCosmeticOrder").mockImplementationOnce(() => new Promise((resolve) => { checked = resolve }))
        vi.spyOn(fake, "createCosmeticCheckout").mockImplementationOnce(() => new Promise((resolve) => { checkout = resolve }))
        store().refresh()
        const paying = store().purchase(buy)
        store().returnFromCheckout({route: "paid", orderId: mail})
        change("b")
        mine({...empty, owned: fake.offers[0].items})
        checked({orderId: mail, state: "paid", offer: fake.offers[0]})
        checkout({orderId: mail, url: origin})
        await paying
        await settle()
        expect(navigate).not.toHaveBeenCalled()
        expect(store()).toMatchObject({...empty, collection: "ready", checking: false})
        expect(store().entry).toBeUndefined()
        expect(store().order).toBeUndefined()
        expect(store().selectedProductId).toBeUndefined()
    })

    it("publishes after the profile arrives, and drops late equips and errors on sign-out", async () => {
        const {serve, change, fake, profile} = setup("a")
        change("a", false)
        vi.spyOn(fake, "getMyCosmetics").mockResolvedValue({...empty, worn: {frame: "frame.pl"}})
        serve()
        await settle()
        profile()
        expect(useWorn.getState().byAccount.get("a")).toEqual({frame: "frame.pl"})
        let done!: () => void
        vi.spyOn(fake, "equipCosmetic").mockImplementationOnce(() => new Promise((resolve) => { done = resolve }))
        const equip = store().equip("frame")
        change()
        done()
        expect(await equip).toBe(false)
        expect(store()).toMatchObject({...empty, collection: "guest"})
        expect(store().busy).toBeUndefined()
        expect(useWorn.getState().byAccount.get("a")).toEqual({frame: "frame.pl"})
    })

    it("reconciles an ambiguous checkout failure only with reads, and rejects an unowned equip", async () => {
        const {serve, fake} = setup("a")
        const checkout = vi.spyOn(fake, "createCosmeticCheckout").mockRejectedValueOnce(new Error("offline"))
        serve()
        await settle()
        await store().purchase(buy)
        await vi.advanceTimersByTimeAsync(CHECK_FOR_MS)
        expect(store().error).toBe("failed")
        expect(checkout).toHaveBeenCalledOnce()
        expect(store().offers.some(({season}) => season)).toBe(false)
        expect(await store().equip("frame", "frame.pl")).toBe(false)
        expect(store().error).toBe("unavailable")
        expect(store().worn).toEqual({})
    })

    it("keeps the collection available with sales off, retries read errors and stops the feed on unmount", async () => {
        const {fake, navigate, account} = setup("a")
        vi.spyOn(fake, "listCosmetics").mockRejectedValueOnce(new Error("offline"))
        vi.spyOn(fake, "getMyCosmetics").mockRejectedValueOnce(new Error("offline"))
        const {unmount, result} = renderHook(() => {
            useCosmeticsFeed(fake, account, navigate)
            return useWornCosmetics("a")
        })
        await act(async () => { await settle() })
        expect(store()).toMatchObject({catalog: "error", collection: "error"})
        fake.on = false
        await act(async () => {
            store().refresh()
            await settle()
        })
        expect(store()).toMatchObject({catalog: "ready", collection: "ready", offers: []})
        expect(result.current).toEqual({})
        unmount()
        expect(useWorn.getState().byAccount.size).toBe(0)
        expect(store()).toEqual(useCosmetics.getInitialState())
    })
})
