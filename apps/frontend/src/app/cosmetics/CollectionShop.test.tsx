// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {FakeCosmetics} from "../../backends/fakeCosmetics.ts"
import type {ShopReport} from "../../backends/journeyBackend.ts"
import type {AccountState, AccountStore} from "../account/accountStore.ts"
import type {CoinsBackend} from "../coins/coinsStore.ts"
import {reportShopTo} from "../shop/journey.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import CollectionShop from "./CollectionShop.tsx"
import {cosmeticReturnOf, type CosmeticVisit, visitFromCosmetics} from "./cosmeticReturn.ts"
import {useCosmetics} from "./cosmeticsStore.ts"
import {discover} from "./discover.ts"
import {journeyProduct, ordersOf} from "./offers.ts"

const origin = "https://game.test"
const store = useCosmetics.getState
const button = (name: string) => screen.getByRole("button", {name})
const click = (name: string) => fireEvent.click(button(name))
const settle = (ms = 0) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })
let stop: () => void

async function setup(id?: string, visit?: CosmeticVisit) {
    let identity = id
    let current: AccountState
    const listeners = new Set<() => void>()
    const change = (next?: string) => {
        identity = next
        current = {kind: "ready", offered: ["google"], accountId: next, me: {linked: next ? ["google"] : []}, username: next}
        listeners.forEach(fn => fn())
    }
    const account = {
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
    stop = store().serve(fake, account, navigate, visit)
    render(<CollectionShop backend={{} as CoinsBackend} account={account} country="pl"/>)
    await settle()
    return {change, reports, fake, checkout, navigate}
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
        expect(button("Buy for €4.99")).toBeTruthy()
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

    it("resumes a cancellation once, grants only after confirmation and inventory, and clears account-specific art", async () => {
        const {fake, checkout, change, reports} = await setup("Mira")
        fake.respond("cancelled")
        act(() => { discover("nameplate.pl", "tag") })
        click("Buy for €4.99")
        fireEvent.click(screen.getByRole("checkbox"))
        click("Pay €4.99")
        await settle()
        expect(screen.queryByText("Equip Map nameplate")).toBeNull()
        click("Return to checkout")
        expect(screen.getByRole("checkbox")).toHaveProperty("checked", false)
        fireEvent.click(screen.getByRole("checkbox"))
        click("Pay €4.99")
        await settle()
        expect(screen.queryByText("Return to checkout")).toBeNull()
        expect(checkout).toHaveBeenCalledTimes(2)
        expect(fake.sources).toHaveLength(1)
        await settle(2_000)
        click("Equip Map nameplate")
        await settle()
        expect(store().worn.nameplate).toBe("nameplate.pl")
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
        expect(journeyProduct("supporter.26")).toBe("supporter.26")
        expect(journeyProduct("supporter.4294967296")).toBeUndefined()
        expect(journeyProduct("Alice")).toBeUndefined()
    })
})
