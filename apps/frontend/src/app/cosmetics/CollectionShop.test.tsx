// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FakeCosmetics} from "../../backends/fakeCosmetics.ts"
import type {ShopReport} from "../../backends/journeyBackend.ts"
import type {CosmeticCollection} from "../../domain/cosmetics.ts"
import type {AccountState, AccountStore} from "../account/accountStore.ts"
import type {CoinsBackend} from "../coins/coinsStore.ts"
import {reportShopTo} from "../shop/journey.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import CollectionShop from "./CollectionShop.tsx"
import {CHECK_FOR_MS, cosmeticReturnOf, type CosmeticVisit, visitFromCosmetics} from "./cosmeticReturn.ts"
import {useCosmetics} from "./cosmeticsStore.ts"
import {discover} from "./discover.ts"
import {journeyProduct, ordersOf} from "./offers.ts"

const origin = "https://game.test"
const store = useCosmetics.getState
const button = (name: string | RegExp) => screen.getByRole("button", {name})
const click = (name: string | RegExp) => fireEvent.click(button(name))
const settle = (ms = 0) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })
const equipFrame = /^Equip .*frame$/i
const empty: CosmeticCollection = {owned: [], pendingOrders: [], worn: {}}
let stop: () => void

async function pay(price: string) {
    click(`Buy for ${price}`)
    fireEvent.click(screen.getByRole("checkbox"))
    click(`Pay ${price}`)
    await settle()
}

async function setup(id?: string, visit?: CosmeticVisit) {
    let identity = id
    let current: AccountState
    const listeners = new Set<() => void>()
    const change = (next?: string) => {
        identity = next
        current = {kind: "ready", offered: ["google"], accountId: next, me: {linked: next ? ["google"] : []}, username: next}
        listeners.forEach(fn => fn())
    }
    const profile = () => {
        if (current.kind === "ready") current = {...current, accountId: identity, username: identity}
        listeners.forEach(fn => fn())
    }
    const load = vi.fn(async () => profile())
    const account = {
        load: () => load(),
        state: () => current,
        subscribe: (fn: () => void) => {
            listeners.add(fn)
            return () => { listeners.delete(fn) }
        },
    } as AccountStore
    const reports: ShopReport[] = []
    reportShopTo(async report => { reports.push(report) })
    change(id)
    const fake = new FakeCosmetics(() => identity, origin, {
        number: 2, bookId: "s2", startsAt: Date.now() - 10_000, endsAt: Date.now() + 60_000,
    })
    const checkout = vi.spyOn(fake, "createCosmeticCheckout")
    const navigate = vi.fn((url: string) => store().returnFromCheckout(cosmeticReturnOf(new URL(url))!))
    async function start(visit?: CosmeticVisit) {
        stop = store().serve(fake, account, navigate, visit)
        render(<CollectionShop backend={{} as CoinsBackend} account={account} country="pl"/>)
        await settle()
    }
    async function reload(page = new URL(origin), delayProfile = false) {
        cleanup()
        stop()
        useShopPanel.setState(useShopPanel.getInitialState(), true)
        if (delayProfile && current.kind === "ready") current = {...current, accountId: undefined, username: undefined}
        await start(visitFromCosmetics(page))
    }
    await start(visit)
    return {change, reports, fake, checkout, navigate, reload, profile, load}
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => {
    cleanup()
    stop?.()
    useShopPanel.setState(useShopPanel.getInitialState(), true)
    sessionStorage.clear()
    reportShopTo(undefined)
    vi.restoreAllMocks()
    vi.useRealTimers()
})

describe("the live collection", () => {
    it("returns a guest to My items without recording purchase intent or a product", async () => {
        const {change, reports, checkout, reload} = await setup()
        act(() => { discover("frame.pl", "profile") })
        click("My items")
        click("Sign in")
        expect(button("Sign in with Google")).toBeTruthy()
        await reload()
        act(() => change("Mira"))
        await settle()
        expect(button("My items").getAttribute("aria-pressed")).toBe("true")
        expect(screen.getByText(/Your collection is empty/)).toBeTruthy()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        expect(reports.filter(r => r.event === "intent")).toHaveLength(0)
        expect(reports.filter(r => r.event.startsWith("auth_")).map(r => [r.event, r.product]))
            .toEqual([["auth_required", undefined], ["auth_return", undefined]])
        expect(checkout).not.toHaveBeenCalled()
    })

    it("keeps a confirmed order while inventory is delayed, including across a status check", async () => {
        const {fake, checkout} = await setup("Mira")
        const mine = vi.spyOn(fake, "getMyCosmetics").mockResolvedValue(empty)
        act(() => { discover("frame.pl", "profile") })
        await pay("€5.00")
        await settle(2_000)
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        const check = vi.spyOn(fake, "getMyCosmeticOrder")
        let deliver!: (collection: CosmeticCollection) => void
        mine.mockImplementationOnce(() => new Promise(resolve => { deliver = resolve }))
        click("Check status")
        await settle()
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        expect(screen.queryByText(/Equip /)).toBeNull()
        expect(check).not.toHaveBeenCalled()
        deliver({...empty, owned: store().order!.offer.items})
        await settle()
        expect(button(equipFrame)).toBeTruthy()
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("blocks new and resumed sales of an old map-only frame until the server updates", async () => {
        const {fake, checkout, navigate} = await setup("Mira")
        const frame = fake.offers[0]
        const old = {...frame, items: [{itemId: frame.productId, slot: "nameplate" as const}]}
        fake.offers[0] = old
        act(() => store().refresh())
        await settle()
        expect(discover(frame.productId, "tag")).toBe(false)
        const pending = {orderId: "old", state: "pending" as const, offer: old}
        expect(ordersOf([pending], undefined, [old])[0]).toMatchObject({
            state: "awaiting-payment", resumable: false, offer: {itemIds: [frame.productId]},
        })
        await act(async () => store().purchase({...old, startsNow: true}))
        expect(checkout).not.toHaveBeenCalled()
        expect(navigate).not.toHaveBeenCalled()
        fake.offers[0] = frame
        act(() => store().refresh())
        await settle()
        act(() => { expect(discover(frame.productId, "tag")).toBe(true) })
    })

    it.each([true, false])("blocks old Poland sales even at the reviewed price (separate nameplate: %s)", async separate => {
        const {fake, checkout, navigate} = await setup("Mira")
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const items = pack.items.slice(0, 2)
        if (separate) items.unshift(plate)
        fake.offers[3] = {...pack, items}
        act(() => store().refresh())
        await settle()
        expect(discover("frame.pl", "profile")).toBe(false)
        expect(discover("nameplate.pl", "tag")).toBe(false)
        expect(discover("effect.pl", "profile")).toBe(false)
        act(() => { expect(discover("effect.pw", "profile")).toBe(true) })
        expect(store().selectedProductId).toBe("pack.pw")
        await act(async () => store().purchase({...pack, startsNow: true}))
        expect(checkout).not.toHaveBeenCalled()
        expect(navigate).not.toHaveBeenCalled()
    })

    it.each([499, 400])("checks a %i-cent Poland order on both catalogs, then waits for the extra effect", async amount => {
        const {fake, checkout, reload, reports} = await setup("Mira")
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const items = pack.items.slice(0, 2)
        const original = {...pack, amount, items: amount === 499 ? [plate, ...items] : items}
        fake.offers[3] = original
        fake.respond("cancelled")
        const {orderId, url} = await fake.createCosmeticCheckout({...fake.offers[3], startsNow: true})
        await reload(new URL(url))
        expect(store().order?.offer).toEqual(original)
        expect(button("Check status")).toBeTruthy()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        expect(screen.queryByText("Map nameplate")).toBeNull()
        fake.offers[3] = pack
        act(() => store().refresh())
        await settle()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        await act(async () => store().purchase({...pack, startsNow: true}))
        expect(checkout).toHaveBeenCalledOnce()
        fake.settle("paid", orderId)
        const mine = vi.spyOn(fake, "getMyCosmetics").mockResolvedValueOnce({...empty, owned: items})
        click("Check status")
        await settle()
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        expect(screen.queryByText(/Equip /)).toBeNull()
        expect(store().owned).toEqual(items)
        click("Check status")
        await settle()
        expect(mine).toHaveBeenCalledTimes(2)
        expect(store().order?.offer).toEqual(original)
        expect(store().owned).toEqual(pack.items)
        fake.on = false
        act(() => store().refresh())
        await settle()
        const equip = vi.spyOn(fake, "equipCosmetic")
        click(equipFrame)
        await settle()
        expect(equip).toHaveBeenCalledOnce()
        expect(store().worn).toEqual({frame: "frame.pl"})
        click(/Capture effect *Owned$/i)
        click(/^Equip capture effect$/i)
        await settle()
        expect(store().worn).toEqual({frame: "frame.pl", effect: "effect.pl"})
        expect(reports.filter(r => r.event === "equip").map(r => r.product)).toEqual(["pack.pl", "pack.pl"])
        fake.settle("reversed", orderId)
        act(() => store().refresh())
        await settle()
        expect(screen.getByText(/This payment was reversed/)).toBeTruthy()
        expect(store().worn).toEqual({})
        expect(discover("effect.pl", "profile")).toBe(false)
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("keeps a replacement set wearable when a buyer revisits the refunded order", async () => {
        const {fake, reload} = await setup("Mira")
        const quote = {...fake.offers[3], startsNow: true}
        const original = await fake.createCosmeticCheckout(quote)
        fake.settle("paid", original.orderId)
        fake.settle("reversed", original.orderId)
        const replacement = await fake.createCosmeticCheckout(quote)
        fake.settle("paid", replacement.orderId)
        await reload(new URL(original.url))
        expect(screen.getByText(/This payment was reversed/)).toBeTruthy()
        click("My items")
        click("Polish eagle")
        click("Equip")
        await settle()
        expect(store().worn.effect).toBe("effect.pl")
    })

    it("restores the Palau effect after checkout and reports the set only on a successful equip", async () => {
        const {fake, checkout, navigate, reload, reports} = await setup("Mira")
        act(() => { expect(discover("effect.pw", "profile")).toBe(true) })
        navigate.mockImplementationOnce(() => {})
        await pay("€5.00")
        expect(checkout.mock.calls[0][0]).toEqual({
            productId: "pack.pw", amount: 500, currency: "eur", liveMode: false, startsNow: true,
        })
        await reload(new URL(navigate.mock.calls[0][0]))
        expect(store()).toMatchObject({selectedProductId: "pack.pw", selectedItemId: "effect.pw"})
        expect(screen.queryByText("Return to checkout")).toBeNull()
        await settle(2_000)
        const equip = vi.spyOn(fake, "equipCosmetic").mockRejectedValueOnce(new Error("offline"))
        click(/^Equip capture effect$/i)
        await settle()
        expect(reports.some(r => r.event === "equip")).toBe(false)
        click(/^Equip capture effect$/i)
        await settle()
        expect(store().worn).toEqual({effect: "effect.pw"})
        click(/^Unequip capture effect$/i)
        await settle()
        expect(store().worn).toEqual({})
        expect(equip.mock.calls.map(([slot, itemId]) => [slot, itemId])).toEqual([
            ["effect", "effect.pw"], ["effect", "effect.pw"], ["effect", undefined],
        ])
        expect(reports.filter(r => r.event === "equip" || r.event === "checkout").map(r => [r.event, r.product]))
            .toEqual([["checkout", "pack.pw"], ["equip", "pack.pw"]])
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("keeps the original single product id through purchase and one frame equip", async () => {
        const {fake, checkout, reports} = await setup("Mira")
        const equip = vi.spyOn(fake, "equipCosmetic")
        act(() => { expect(discover("nameplate.solar", "tag")).toBe(true) })
        await pay("€2.99")
        await settle(2_000)
        click("Equip")
        await settle()
        expect(checkout.mock.calls[0][0]).toMatchObject({productId: "nameplate.solar", amount: 299})
        expect(equip).toHaveBeenCalledOnce()
        expect(equip.mock.calls[0].slice(0, 2)).toEqual(["frame", "nameplate.solar"])
        expect(store().worn).toEqual({frame: "nameplate.solar"})
        expect(reports.filter(r => r.event === "equip").map(r => r.product)).toEqual(["nameplate.solar"])
        click("Unequip")
        await settle()
        expect(store().worn).toEqual({})
    })

    it("keeps A's paid receipt when checking B while delivery lags, including after reload", async () => {
        const {fake, checkout, reload, profile} = await setup("Mira")
        const read = fake.getMyCosmetics.bind(fake)
        const mine = vi.spyOn(fake, "getMyCosmetics").mockImplementation(async () => ({...await read(), owned: []}))
        act(() => { discover("frame.pl", "profile") })
        await pay("€5.00")
        await settle(2_000)
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        fake.respond("cancelled")
        act(() => { discover("frame.orbit", "profile") })
        await pay("€2.99")
        click("Check status")
        await settle()
        expect(button("Return to checkout")).toBeTruthy()
        act(() => { discover("frame.pl", "profile") })
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        await reload(undefined, true)
        act(() => { discover("frame.pl", "profile") })
        expect(screen.queryByText(/Buy for/)).toBeNull()
        expect(screen.queryByText(/Payment confirmed/)).toBeNull()
        let deliver!: (collection: CosmeticCollection) => void
        mine.mockImplementationOnce(() => new Promise(resolve => { deliver = resolve }))
        act(profile)
        await settle()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        deliver(empty)
        await settle()
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        expect(screen.queryByText(/Equip /)).toBeNull()
        mine.mockRestore()
        click("Check status")
        await settle()
        expect(button(equipFrame)).toBeTruthy()
        expect(checkout).toHaveBeenCalledTimes(2)
    })

    it("does not resume pending paid return A after a cancellation for B and reload", async () => {
        const {fake, checkout, reload, profile} = await setup("Mira")
        fake.respond("pending")
        act(() => { discover("frame.pl", "profile") })
        await pay("€5.00")
        fake.respond("cancelled")
        act(() => { discover("frame.orbit", "profile") })
        await pay("€2.99")
        expect(button("Return to checkout")).toBeTruthy()
        await reload(undefined, true)
        act(() => { discover("frame.pl", "profile") })
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        expect(store().pendingOrders).toEqual([])
        act(profile)
        await settle()
        expect(button("Check status")).toBeTruthy()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        act(() => { discover("frame.orbit", "profile") })
        expect(button("Return to checkout")).toBeTruthy()
        expect(checkout).toHaveBeenCalledTimes(2)
    })

    it("retries a missing profile without reading saved orders or paying before identification", async () => {
        const {fake, checkout, reload, load} = await setup("Mira")
        fake.respond("pending")
        act(() => { discover("frame.pl", "profile") })
        await pay("€5.00")
        const check = vi.spyOn(fake, "getMyCosmeticOrder")
        await reload(undefined, true)
        act(() => { discover("frame.pl", "profile") })
        await settle(10_000)
        expect(check).not.toHaveBeenCalled()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        await store().purchase({productId: "pack.pl", startsNow: true, liveMode: false, amount: 500, currency: "eur"})
        expect(checkout).toHaveBeenCalledOnce()
        click("Try again")
        await settle()
        expect(load).toHaveBeenCalledOnce()
        expect(check).toHaveBeenCalledOnce()
        expect(button("Check status")).toBeTruthy()
        expect(screen.queryByText("Return to checkout")).toBeNull()
    })

    it("releases a profile wait to guests and never reads the former buyer's order under a different profile", async () => {
        const {fake, checkout, reload, change} = await setup("Mira")
        fake.respond("pending")
        act(() => { discover("frame.pl", "profile") })
        await pay("€5.00")
        const check = vi.spyOn(fake, "getMyCosmeticOrder")
        await reload(undefined, true)
        act(() => change())
        await settle(10_000)
        expect(store().collection).toBe("guest")
        expect(store().checks).toEqual([])
        act(() => change("Ana"))
        await settle()
        act(() => { discover("frame.pl", "profile") })
        expect(button("Buy for €5.00")).toBeTruthy()
        expect(check).not.toHaveBeenCalled()
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("retries a failed inventory read even when the payment is still pending", async () => {
        const {fake, checkout} = await setup("Mira")
        fake.respond("pending")
        const mine = vi.spyOn(fake, "getMyCosmetics").mockRejectedValueOnce(new Error("offline"))
        act(() => { discover("frame.orbit", "profile") })
        await pay("€2.99")
        await settle(CHECK_FOR_MS)
        expect(store().order?.state).toBe("pending")
        const check = vi.spyOn(fake, "getMyCosmeticOrder")
        click("Try again")
        await settle()
        expect(mine).toHaveBeenCalledTimes(2)
        expect(check).not.toHaveBeenCalled()
        expect(screen.getByText(/Waiting for payment confirmation/)).toBeTruthy()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("keeps the original piece and blocks payment after the paid URL is removed and the page reloads", async () => {
        const {fake, checkout, navigate, reload} = await setup("Mira")
        fake.respond("pending")
        navigate.mockImplementationOnce(() => {})
        act(() => { discover("frame.pl", "profile") })
        await pay("€5.00")
        await reload(new URL(navigate.mock.calls[0][0]))
        await reload()
        expect(screen.getByRole("img", {name: "Poland frame on Mira"})).toBeTruthy()
        expect(button("Check status")).toBeTruthy()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(screen.queryByRole("checkbox")).toBeNull()
        const mine = vi.spyOn(fake, "getMyCosmetics").mockResolvedValue(empty)
        fake.settle("paid")
        await settle(2_000)
        await reload()
        expect(screen.getByText(/Payment confirmed/)).toBeTruthy()
        mine.mockRestore()
        click("Check status")
        await settle()
        expect(button(equipFrame)).toBeTruthy()
        expect(visitFromCosmetics(new URL(origin))).toBeUndefined()
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("previews and equips a verified seasonal frame after the set leaves the catalog", async () => {
        const {checkout, reports} = await setup("Mira")
        act(() => { discover("badge.2", "season") })
        await pay("€5.99")
        await settle(60_000)
        expect(store().offers.some(o => o.productId === "supporter.2")).toBe(false)
        click(/frame *Owned$/i)
        expect(screen.getByRole("img", {name: "Season 2 frame on Mira"})).toBeTruthy()
        click(equipFrame)
        await settle()
        expect(store().worn.frame).toBe("frame.2")
        expect(reports.find(r => r.event === "equip")?.product).toBe("supporter.2")
        expect(checkout).toHaveBeenCalledOnce()
    })

    it("finds the exact item inside a set, carries it through sign-in, and never starts checkout on return", async () => {
        const {change, checkout, reports} = await setup()
        act(() => { expect(discover("frame.pl", "profile")).toBe(true) })
        expect(screen.getByRole("img", {name: "Poland frame on You"})).toBeTruthy()
        click("Sign in to buy")
        expect(button("Sign in with Google")).toBeTruthy()
        expect(visitFromCosmetics(new URL(origin))).toEqual({productId: "pack.pl", itemId: "frame.pl"})
        act(() => change("Mira"))
        await settle()
        expect(screen.getByRole("img", {name: "Poland frame on Mira"})).toBeTruthy()
        expect(button("Buy for €5.00")).toBeTruthy()
        expect(screen.queryByRole("checkbox")).toBeNull()
        expect(checkout).not.toHaveBeenCalled()
        expect(reports.map(r => r.event)).toEqual(expect.arrayContaining(["intent", "auth_required", "auth_return"]))
    })

    it("cancels the sign-in prompt and ignores an unknown, expired, or inaccessible piece", async () => {
        const {fake} = await setup()
        expect(discover("frame.9", "profile")).toBe(false)
        expect(discover("constructor", "chat")).toBe(false)
        act(() => { discover("emotes.rivals", "chat") })
        click("Sign in to buy")
        click("Back")
        expect(visitFromCosmetics(new URL(origin))).toBeUndefined()
        fake.on = false
        act(() => store().refresh())
        await settle()
        expect(discover("emotes.rivals", "chat")).toBe(false)
    })

    it("prevents a delayed redirect after the shop has closed", async () => {
        const {checkout, navigate} = await setup("Mira")
        let finish!: () => void
        checkout.mockImplementationOnce(() => new Promise(resolve => {
            finish = () => resolve({orderId: "late", url: "https://example.test/late"})
        }))
        act(() => { discover("frame.orbit", "profile") })
        click("Buy for €2.99")
        fireEvent.click(screen.getByRole("checkbox"))
        click("Pay €2.99")
        act(() => useShopPanel.getState().close())
        finish()
        await settle()
        expect(navigate).not.toHaveBeenCalled()
    })

    it.each(["My items", "Palau"])("leaves a late checkout in the shop after visiting %s", async destination => {
        const {checkout, navigate, reports} = await setup("Mira")
        act(() => { discover("frame.pl", "profile") })
        let finish!: () => void
        checkout.mockImplementationOnce(() => new Promise(resolve => {
            finish = () => resolve({orderId: "late", url: "https://example.test/late"})
        }))
        await pay("€5.00")
        click(destination)
        if (destination === "Palau") click("Poland")
        expect(screen.queryByRole("checkbox")).toBeNull()
        finish()
        await settle()
        expect(navigate).not.toHaveBeenCalled()
        expect(reports.some(report => report.event === "checkout")).toBe(false)
    })

    it("sends the reviewed live quote and drops a late redirect when the catalog switches to test", async () => {
        const {fake, checkout, navigate} = await setup("Mira")
        const pack = fake.offers.find(o => o.productId === "pack.pl")!
        const live = {...pack, liveMode: true, amount: 523, currency: "eur"}
        vi.spyOn(fake, "listCosmetics").mockResolvedValueOnce([live])
        act(() => store().refresh())
        await settle()
        act(() => { discover("frame.pl", "profile") })
        let finish!: () => void
        checkout.mockImplementationOnce(() => new Promise(resolve => {
            finish = () => resolve({orderId: "late", url: "https://example.test/late"})
        }))
        click("Buy for €5.23")
        const box = screen.getByRole("checkbox", {name: /one-time purchase/})
        expect(box).toHaveProperty("checked", false)
        expect(checkout).not.toHaveBeenCalled()
        fireEvent.click(box)
        click("Pay €5.23")
        expect(checkout).toHaveBeenCalledOnce()
        expect(checkout.mock.calls[0][0]).toEqual({
            productId: "pack.pl", liveMode: true, amount: 523, currency: "eur", startsNow: true,
        })
        act(() => store().refresh())
        await settle()
        finish()
        await settle()
        expect(navigate).not.toHaveBeenCalled()
        click("Buy for €5.00")
        expect(screen.getByRole("checkbox", {name: /No real money/})).toHaveProperty("checked", false)
    })

    it("resumes a cancellation once, grants only after confirmation and inventory, and clears account-specific art", async () => {
        const {fake, checkout, change, reports} = await setup("Mira")
        fake.respond("cancelled")
        act(() => { discover("nameplate.pl", "tag") })
        click("Buy for €5.00")
        fireEvent.click(screen.getByRole("checkbox"))
        click("Pay €5.00")
        await settle()
        expect(screen.queryByRole("button", {name: equipFrame})).toBeNull()
        click("Return to checkout")
        expect(screen.getByRole("checkbox")).toHaveProperty("checked", false)
        fireEvent.click(screen.getByRole("checkbox"))
        click("Pay €5.00")
        await settle()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(checkout).toHaveBeenCalledTimes(2)
        expect(fake.sources).toHaveLength(1)
        await settle(2_000)
        click(equipFrame)
        await settle()
        expect(store().worn).toEqual({frame: "frame.pl"})
        expect(reports.map(r => r.event)).toEqual(expect.arrayContaining(["checkout", "cancel", "equip"]))
        fake.on = false
        act(() => store().refresh())
        await settle()
        act(() => { expect(discover("nameplate.pl", "tag")).toBe(true) })
        act(() => change("SomeoneElse"))
        await settle()
        expect(discover("nameplate.pl", "tag")).toBe(false)
        expect(screen.queryByText(/Wearing/)).toBeNull()
    })

    it("does not offer a resume for processing or changed terms and only reports known identifiers", async () => {
        const {fake} = await setup("Mira")
        const offer = fake.offers[0]
        const order = {orderId: "pending", offer, state: "pending"} as const
        expect(ordersOf([order], undefined, [offer])[0].resumable).toBe(true)
        expect(ordersOf([order], {...order, state: "processing"}, [offer])[0].resumable).toBe(false)
        expect(ordersOf([order], undefined, [{...offer, amount: 10}])[0].resumable).toBe(false)
        expect(ordersOf([order], undefined, [{...offer, liveMode: true}])[0].resumable).toBe(false)
        const legacy = {...offer, items: [{itemId: offer.productId, slot: "nameplate"} as const]}
        expect(ordersOf([order], {...order, offer: legacy}, [offer])[0]).toMatchObject({
            resumable: false, offer: {itemIds: [offer.productId]},
        })
        const pack = fake.offers[3]
        const plate = {itemId: "nameplate.pl", slot: "nameplate"} as const
        const original = {...pack, amount: 499, items: [plate, ...pack.items.slice(0, 2)]}
        const pending = {...order, offer: original}
        expect(ordersOf([pending], undefined, [{...pack, amount: 499}])[0]).toMatchObject({
            resumable: false, offer: {amount: 499, itemIds: ["frame.pl", "emotes.pl", "effect.pl"]},
        })
        expect(ordersOf([pending], undefined, [original])[0].resumable).toBe(false)
        const duplicate = {...pack, items: [pack.items[0], pack.items[0]]}
        expect(ordersOf([{...order, offer: pack}], undefined, [duplicate])[0].resumable).toBe(false)
        expect(journeyProduct("supporter.26")).toBe("supporter.26")
        expect(journeyProduct("pack.pw")).toBe("pack.pw")
        expect(journeyProduct("effect.pw")).toBeUndefined()
        expect(journeyProduct("pack.unknown")).toBeUndefined()
        expect(journeyProduct("supporter.4294967296")).toBeUndefined()
        expect(journeyProduct("Alice")).toBeUndefined()
    })
})
