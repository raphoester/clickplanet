// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, renderHook} from "@testing-library/react"
import {useFlagForm} from "../flags/flagFormStore.ts"
import type {AccountState} from "../account/accountStore.ts"
import {Shop} from "../../backends/shop.ts"
import type {PlanPrice} from "../../domain/shop.ts"
import {useShop, useShopFeed} from "./shopStore.ts"

const PLANS: PlanPrice[] = [
    {plan: "week", amount: 400, currency: "eur", renews: false},
    {plan: "month", amount: 1000, currency: "eur", renews: true},
    {plan: "year", amount: 6000, currency: "eur", renews: true},
]

const shop = (changes: Partial<Shop> = {}): Shop => ({
    catalog: vi.fn(async () => ({plans: PLANS})),
    checkout: vi.fn(async () => ({url: "https://checkout.stripe.com/c/pay/cs_1"})),
    myCheckout: vi.fn(),
    myRenewals: vi.fn(async () => []),
    stopRenewal: vi.fn(),
    ...changes,
})

afterEach(() => {
    cleanup()
    useFlagForm.getState().close()
    useShop.setState(useShop.getInitialState(), true)
})

describe("useShopFeed", () => {
    function Feed({from, signedIn}: {from: Shop, signedIn: boolean}) {
        const state: AccountState = {kind: "ready", offered: [], me: {linked: signedIn ? ["google"] : []}}
        useShopFeed(from, {state: () => state, subscribe: () => () => {}})
        return null
    }

    it("reads the plans at once for a guest too, and a guest's renewals never", async () => {
        const guest = shop()
        render(<Feed from={guest} signedIn={false}/>)

        await vi.waitFor(() => expect(useShop.getState().plans).toEqual(PLANS))
        act(() => useShop.getState().refresh())
        expect(guest.myRenewals).not.toHaveBeenCalled()
    })

    it("reads a signed-in account's renewals when asked", async () => {
        const player = shop()
        render(<Feed from={player} signedIn={true}/>)

        act(() => useShop.getState().refresh())
        await vi.waitFor(() => expect(player.myRenewals).toHaveBeenCalledTimes(1))
    })

    it("keeps a guest's choice through sign-in and clears it with pending purchases on a buyer switch", () => {
        let state: AccountState = {kind: "ready", offered: [], me: {linked: []}}
        let notify!: () => void
        const account = {state: () => state, subscribe: (listener: () => void) => {
            notify = listener
            return () => {}
        }}
        const from = shop()
        renderHook(() => useShopFeed(from, account))
        useShop.getState().choose("year")
        state = {kind: "ready", offered: [], me: {linked: ["google"]}}
        notify()
        expect(useShop.getState().chosen).toBe("year")
        const generation = useShop.getState().generation
        const opening = {kind: "flag", flag: "xb"} as const
        useFlagForm.getState().payFor("xb")
        useShop.setState({opening, applyingCredit: {creditId: "coins:1", kind: "submission", id: "s-1"},
            chosen: "week", awaiting: {id: "old", target: opening, state: "checking"}})
        state = {...state, accountId: "a"}
        notify()
        expect(useShop.getState().opening).toBe(opening)
        expect(useFlagForm.getState().shown).toBe(true)
        state = {kind: "ready", offered: [], me: {linked: ["google"]}}
        notify()
        expect(useShop.getState().generation).not.toBe(generation)
        expect(useShop.getState().chosen).toBeUndefined()
        expect(useShop.getState().opening).toBeUndefined()
        expect(useShop.getState().applyingCredit).toBeUndefined()
        expect(useShop.getState().chosen).toBeUndefined()
        expect(useShop.getState().awaiting).toBeUndefined()
        expect(useFlagForm.getState()).toMatchObject({shown: false, step: {kind: "door"}})
    })

    it("shows no plan while the shop is off", async () => {
        const off = shop({catalog: vi.fn(async () => ({plans: []}))})
        render(<Feed from={off} signedIn={false}/>)

        await vi.waitFor(() => expect(off.catalog).toHaveBeenCalled())
        expect(useShop.getState().plans).toEqual([])
    })

    it("keeps the sale until its end, and drops it then with no read", async () => {
        vi.useFakeTimers({shouldAdvanceTime: true})
        try {
            const endsAt = Date.now() + 90_000
            const onSale = shop({catalog: vi.fn(async () => ({plans: PLANS, sale: {percentOff: 50, endsAt}}))})
            render(<Feed from={onSale} signedIn={false}/>)
            await vi.waitFor(() => expect(useShop.getState().sale).toEqual({percentOff: 50, endsAt}))

            act(() => vi.advanceTimersByTime(endsAt - Date.now() + 1))

            expect(useShop.getState().sale).toBeUndefined()
            expect(useShop.getState().plans).toEqual(PLANS)
            expect(onSale.catalog).toHaveBeenCalledTimes(1)
        } finally {
            vi.useRealTimers()
        }
    })

    it("drops a sale that ended before it was read", async () => {
        const ended = shop({catalog: vi.fn(async () => ({plans: PLANS, sale: {percentOff: 50, endsAt: Date.now() - 1}}))})
        render(<Feed from={ended} signedIn={false}/>)

        await vi.waitFor(() => expect(useShop.getState().plans).toEqual(PLANS))
        expect(useShop.getState().sale).toBeUndefined()
    })
})
