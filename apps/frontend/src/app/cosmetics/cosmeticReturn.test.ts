import {afterEach, describe, expect, it, vi} from "vitest"
import {CosmeticRefusedError} from "../../backends/cosmetics.ts"
import type {CosmeticOrder} from "../../domain/cosmetics.ts"
import {shopReturnOf, withoutShopReturn} from "../../domain/shopReturn.ts"
import {
    CHECK_FOR_MS, cosmeticReturnOf, forgetCosmeticReturn, MAX_COSMETIC_CHECKS, newCosmeticCheck, rememberCosmeticVisit,
    saveCosmeticChecks, savedCosmeticChecks, visitFromCosmetics, watchCosmeticOrder, withoutCosmeticReturn,
} from "./cosmeticReturn.ts"

const id = "e1856fcf-a624-4763-b17c-ee36620bafc7"
const page = (query: string) => new URL(`https://game.test/play?${query}`)
const order: CosmeticOrder = {
    orderId: id, state: "paid",
    offer: {productId: "frame.pl", items: [{slot: "frame", itemId: "frame.pl"}], liveMode: false, currency: "eur", amount: 299},
}

function tabStorage() {
    const tab = new Map<string, string>()
    vi.stubGlobal("window", {sessionStorage: {getItem: tab.get.bind(tab), setItem: tab.set.bind(tab), removeItem: tab.delete.bind(tab)}})
}

afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
})

describe("cosmetic returns", () => {
    it.each(["paid", "cancelled"])("reads the %s route and removes only the return from the address", (route) => {
        const url = page(`x=1&shop=${route}&cosmeticOrder=${id}#map`)
        expect(shopReturnOf(url)).toBeUndefined()
        expect(withoutCosmeticReturn(withoutShopReturn(url)).href).toBe(page("x=1#map").href)
        expect(cosmeticReturnOf(url)).toEqual({route, orderId: id})
    })

    it("ignores flag, mixed, repeated and malformed lookups", () => {
        const flag = page(`shop=paid&checkout=${id}`)
        expect(withoutCosmeticReturn(flag).href).toBe(flag.href)
        expect(shopReturnOf(flag)).toEqual({route: "paid", checkout: id})
        expect(cosmeticReturnOf(flag)).toBeUndefined()
        for (const query of [
            `shop=paid&checkout=${id}&cosmeticOrder=${id}`, `shop=paid&cosmeticOrder=${id}&cosmeticOrder=${id}`,
            `shop=paid&cosmeticOrder=${id}&shekels=paid&order=${id}`,
            `shop=paid&shop=cancelled&cosmeticOrder=${id}`, "shop=paid&cosmeticOrder=no", `cosmeticOrder=${id}`,
        ]) expect(cosmeticReturnOf(page(query))).toBeUndefined()
    })

    it("carries a selection or lookup through sign-in, never injecting it into a flag trip", () => {
        vi.useFakeTimers()
        tabStorage()
        rememberCosmeticVisit({productId: "nameplate.solar"})
        expect(visitFromCosmetics(page(`shekels=paid&order=${id}`))).toBeUndefined()
        expect(visitFromCosmetics(page(""))).toEqual({productId: "nameplate.solar"})
        vi.advanceTimersByTime(15 * 60_000)
        expect(visitFromCosmetics(page(""))).toBeUndefined()
        const visit = visitFromCosmetics(page(`shop=paid&cosmeticOrder=${id}`))
        expect(visitFromCosmetics(page(""))).toEqual(visit)
        expect(visitFromCosmetics(page("shop=paid"))).toBeUndefined()
        rememberCosmeticVisit()
        expect(visitFromCosmetics(page(""))).toBeUndefined()
    })

    it("restores only a matching checkout's selection and keeps the original return deadline", () => {
        vi.useFakeTimers()
        tabStorage()
        const selection = {accountId: "Mira", productId: "pack.pl", itemId: "frame.pl"}
        rememberCosmeticVisit(selection, id)
        expect(visitFromCosmetics(page(""))).toBeUndefined()
        const visit = visitFromCosmetics(page(`shop=paid&cosmeticOrder=${id}`))!
        expect(visit).toEqual({...selection, back: {route: "paid", orderId: id}})
        vi.advanceTimersByTime(14 * 60_000)
        rememberCosmeticVisit(visit)
        expect(visitFromCosmetics(page(""))).toEqual(visit)
        vi.advanceTimersByTime(60_000)
        expect(visitFromCosmetics(page(""))).toBeUndefined()

        const other = "bb9534b2-0d2f-4d02-8231-3512ca4c67f8"
        rememberCosmeticVisit(selection, id)
        const newer = visitFromCosmetics(page(`shop=paid&cosmeticOrder=${other}`))
        expect(newer).toEqual({back: {route: "paid", orderId: other}})
        forgetCosmeticReturn(id)
        expect(visitFromCosmetics(page(""))).toEqual(newer)
    })

    it("restores an old Poland selection as the same frame through sign-in and payment", () => {
        tabStorage()
        const old = {productId: "pack.pl", itemId: "nameplate.pl"}
        const current = {...old, itemId: "frame.pl"}
        rememberCosmeticVisit(old)
        expect(visitFromCosmetics(page(""))).toEqual(current)
        rememberCosmeticVisit(old, id)
        expect(visitFromCosmetics(page(`shop=paid&cosmeticOrder=${id}`))).toEqual({...current, back: {route: "paid", orderId: id}})
    })

    it("bounds buyer-only check references, drops expired entries and never accepts stored proof", () => {
        vi.useFakeTimers()
        tabStorage()
        const checks = Array.from({length: MAX_COSMETIC_CHECKS + 2}, (_, n) =>
            ({...newCosmeticCheck(crypto.randomUUID()), order, n}))
        saveCosmeticChecks("Mira", checks)
        const saved = savedCosmeticChecks("Mira")
        expect(saved).toEqual(checks.slice(2).map(({orderId, until}) => ({orderId, until})))
        expect(savedCosmeticChecks("Noah")).toEqual([])
        const key = "clickplanet-cosmetic-checks"
        expect(window.sessionStorage.getItem(key)).not.toContain("paid")
        window.sessionStorage.setItem(key, JSON.stringify({accountId: "Mira", checks: [
            {...saved[0], order}, {...saved[0], orderId: "invalid"}, null,
            {...saved[1], until: Date.now() + 16 * 60_000},
        ]}))
        expect(savedCosmeticChecks("Mira")).toEqual([saved[0]])
        vi.advanceTimersByTime(15 * 60_000)
        expect(savedCosmeticChecks("Mira")).toEqual([])
    })

    it("checks serially after a network error, stops on a reversal, and gives up on a foreign order", async () => {
        vi.useFakeTimers()
        const getMyCosmeticOrder = vi.fn().mockRejectedValueOnce(new Error("offline"))
            .mockResolvedValueOnce({...order, state: "processing"}).mockResolvedValueOnce({...order, state: "reversed"})
            .mockRejectedValueOnce(new CosmeticRefusedError("not-found"))
        const found = vi.fn()
        const failed = vi.fn()
        watchCosmeticOrder({getMyCosmeticOrder}, id, found, failed)
        await vi.advanceTimersByTimeAsync(CHECK_FOR_MS)
        expect(found.mock.calls.map(([read]) => read.state)).toEqual(["processing", "reversed"])
        expect(failed).toHaveBeenCalledWith("failed")
        watchCosmeticOrder({getMyCosmeticOrder}, id, found, failed)
        await vi.advanceTimersByTimeAsync(CHECK_FOR_MS)
        expect(failed).toHaveBeenLastCalledWith("not-found")
        expect(getMyCosmeticOrder).toHaveBeenCalledTimes(4)
    })

    it("bounds both a stuck read and delayed settlement, ignoring late answers", async () => {
        vi.useFakeTimers()
        let finish!: (order: CosmeticOrder) => void
        const getMyCosmeticOrder = vi.fn().mockResolvedValueOnce({...order, state: "pending"})
            .mockImplementationOnce(() => new Promise((resolve) => { finish = resolve }))
        const found = vi.fn()
        const failed = vi.fn()
        watchCosmeticOrder({getMyCosmeticOrder}, id, found, failed)
        await vi.advanceTimersByTimeAsync(CHECK_FOR_MS)
        expect(failed).toHaveBeenCalledWith("timeout")
        expect(getMyCosmeticOrder.mock.calls[1][1].aborted).toBe(true)
        finish(order)
        await vi.advanceTimersByTimeAsync(10_000)
        expect(found).toHaveBeenCalledTimes(1)
    })
})
