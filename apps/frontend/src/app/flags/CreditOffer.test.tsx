// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {CreditRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {CheckoutInProgressError, CheckoutPage, Shop, ShopRefusedError} from "../../backends/shop.ts"
import type {MyFlags, Submission} from "../../domain/flagSubmissions.ts"
import type {ListedFlag} from "../../domain/flags.ts"
import PlanOffer from "../shop/PlanOffer.tsx"
import {useShop} from "../shop/shopStore.ts"
import {useFlagForm} from "./flagFormStore.ts"
import {useFlags} from "./flagsStore.ts"
import CreditOffer from "./CreditOffer.tsx"
import {useFlagSubmissions} from "./submissionsStore.ts"

const submitter = (useCredit: FlagSubmitter["useCredit"]): FlagSubmitter => ({
    uploadPicture: vi.fn(), submitFlag: vi.fn(), myFlags: vi.fn(async () => ({submissions: [], held: [], credits: []})),
    appealSubmission: vi.fn(), setAnthem: vi.fn(), useCredit,
})

const TARGET = {kind: "flag", flag: "r-k3p9x2ma0b"} as const

afterEach(() => {
    cleanup()
    vi.useRealTimers()
    vi.restoreAllMocks()
    useFlagForm.getState().close()
    useFlags.getState().serve(undefined)
    useFlagSubmissions.getState().serve(undefined)
    useShop.setState(useShop.getInitialState(), true)
    useFlagSubmissions.setState(useFlagSubmissions.getInitialState(), true)
})

describe("the flag time held", () => {
    it("shows nothing when none is held", () => {
        render(<CreditOffer submitter={submitter(vi.fn())} target={TARGET}/>)
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("offers each length once, and spends the first of it on the flag", async () => {
        useFlagSubmissions.setState({credits: [
            {id: "coins:2", period: "month"}, {id: "coins:1", period: "week"}, {id: "coins:3", period: "month"},
        ]})
        const useCredit = vi.fn(async () => {})
        render(<CreditOffer submitter={submitter(useCredit)} target={TARGET}/>)

        expect(screen.getAllByRole("button").map((button) => button.textContent)).toEqual(["Use 1 week", "Use 1 month"])
        await userEvent.setup().click(screen.getByRole("button", {name: "Use 1 month"}))

        expect(useCredit).toHaveBeenCalledWith("coins:2", TARGET)
        expect(screen.queryByRole("alert")).toBeNull()
    })

    it("blocks a cash checkout and another credit while applying a credit, even after reopening", async () => {
        let finish!: () => void
        const useCredit = vi.fn(() => new Promise<void>(resolve => { finish = resolve }))
        const shop: Shop = {
            catalog: vi.fn(), myCheckout: vi.fn(), myRenewals: vi.fn(), stopRenewal: vi.fn(), checkout: vi.fn(),
        }
        useFlagSubmissions.setState({credits: [{id: "coins:1", period: "week"}]})
        const paywall = () => render(<>
            <CreditOffer submitter={submitter(useCredit)} target={TARGET}/>
            <PlanOffer shop={shop} target={{...TARGET}} starts="added" toCheckout={vi.fn()}
                       plans={[{plan: "week", amount: 400, currency: "eur", renews: false}]}/>
        </>)
        const pay = () => screen.getByRole("button", {name: "Pay €4"})
        const credit = () => screen.getByRole("button", {name: "Use 1 week"})
        const view = paywall()
        fireEvent.click(screen.getByRole("checkbox"))
        expect(pay()).toHaveProperty("disabled", false)
        fireEvent.click(credit())
        expect(pay()).toHaveProperty("disabled", true)
        expect(screen.getByRole("checkbox")).toHaveProperty("checked", false)
        fireEvent.click(pay())
        view.unmount()
        paywall()
        expect(credit()).toHaveProperty("disabled", true)
        expect(screen.getByRole("checkbox")).toHaveProperty("disabled", true)
        fireEvent.click(credit())
        expect(useCredit).toHaveBeenCalledOnce()
        expect(shop.checkout).not.toHaveBeenCalled()
        await act(async () => finish())
        expect(screen.getByRole("checkbox")).toHaveProperty("disabled", false)
        expect(pay()).toHaveProperty("disabled", true)
    })

    it.each(["ready", "timeout", "refused", "pending"])("keeps a cash request across remount until %s", async outcome => {
        let finish!: (page: CheckoutPage) => void
        let fail!: (e: Error) => void
        const checkout = vi.fn(() => new Promise<CheckoutPage>((resolve, reject) => {
            finish = resolve
            fail = reject
        }))
        const shop: Shop = {checkout, catalog: vi.fn(), myCheckout: vi.fn(), myRenewals: vi.fn(), stopRenewal: vi.fn()}
        const useCredit = vi.fn(async () => {})
        const review = vi.fn()
        const toCheckout = vi.fn()
        useShop.setState({review})
        useFlagSubmissions.setState({credits: [{id: "coins:1", period: "week"}]})
        const paywall = () => render(<>
            <CreditOffer submitter={submitter(useCredit)} target={TARGET}/>
            <PlanOffer shop={shop} target={{...TARGET}} starts="added" toCheckout={toCheckout}
                       plans={[{plan: "week", amount: 400, currency: "eur", renews: false}]}/>
        </>)
        const view = paywall()
        fireEvent.click(screen.getByRole("checkbox"))
        fireEvent.click(screen.getByRole("button", {name: "Pay €4"}))
        view.unmount()
        paywall()
        expect(useShop.getState().opening).toEqual(TARGET)
        expect(screen.getByRole("checkbox")).toHaveProperty("disabled", true)
        expect(screen.queryByRole("button", {name: "Use 1 week"})).toBeNull()
        await act(async () => {
            if (outcome === "ready") finish({url: "https://checkout.invalid", checkoutId: "check-1"})
            if (outcome === "pending") fail(new CheckoutInProgressError("check-1"))
            if (outcome === "timeout") fail(new Error("timeout"))
            if (outcome === "refused") fail(new ShopRefusedError("unavailable"))
        })
        expect(checkout).toHaveBeenCalledOnce()
        expect(useShop.getState().opening).toBeUndefined()
        expect(toCheckout).not.toHaveBeenCalled()
        expect(review).not.toHaveBeenCalled()
        if (outcome === "ready" || outcome === "pending") {
            expect(useShop.getState().awaiting?.id).toBe("check-1")
            expect(screen.queryByRole("button", {name: "Use 1 week"})).toBeNull()
            if (outcome === "ready") expect(screen.getByRole("button", {name: "Return to checkout"})).toHaveProperty("disabled", true)
            fireEvent.click(screen.getByRole("button", {name: "Check payment"}))
            expect(review).toHaveBeenCalledWith("check-1", TARGET)
        } else {
            expect(screen.getByRole("checkbox")).toHaveProperty("checked", false)
            expect(screen.getByRole("button", {name: "Use 1 week"})).toHaveProperty("disabled", false)
        }
        expect(useCredit).not.toHaveBeenCalled()
    })

    it("checks a cash session found by a credit request from a different tab, without retrying", async () => {
        const review = vi.fn()
        useShop.setState({review})
        useFlagSubmissions.setState({credits: [{id: "coins:1", period: "week"}]})
        const useCredit = vi.fn().mockRejectedValue(new CheckoutInProgressError("check-1"))
        render(<CreditOffer submitter={submitter(useCredit)} target={TARGET}/>)
        await userEvent.setup().click(screen.getByRole("button", {name: "Use 1 week"}))
        expect(review).toHaveBeenCalledWith("check-1", TARGET)
        expect(useCredit).toHaveBeenCalledOnce()
        expect(useShop.getState().applyingCredit).toBeUndefined()
    })

    it("says a refusal", async () => {
        useFlagSubmissions.setState({credits: [{id: "coins:1", period: "week"}]})
        const useCredit = vi.fn(async () => {
            throw new CreditRefusedError()
        })
        render(<CreditOffer submitter={submitter(useCredit)} target={TARGET}/>)

        await userEvent.setup().click(screen.getByRole("button", {name: "Use 1 week"}))

        expect((await screen.findByRole("alert")).textContent).toBe("You can't use it on this flag now.")
    })
})

const flag = (endsAt: number): ListedFlag => ({
    code: TARGET.flag, name: "Bavaria", closed: false,
    sold: {endsAt, picture: {url: "picture", width: 100, height: 100, stretch: false, focusX: 0.5, focusY: 0.5}},
})
const original = {id: "coins:1", period: "month"} as const
const next = {id: "coins:2", period: "month"} as const
const before: MyFlags = {submissions: [], held: [{code: TARGET.flag}], credits: [original, next]}
const after: MyFlags = {...before, credits: [next]}

async function lostReply(mine = before) {
    vi.useFakeTimers()
    vi.spyOn(console, "error").mockImplementation(() => {})
    const useCredit = vi.fn().mockRejectedValue(new Error("lost reply"))
    const myFlags = vi.fn<FlagSubmitter["myFlags"]>().mockResolvedValue(mine)
    const listFlags = vi.fn(async () => [flag(100)])
    const from = {...submitter(useCredit), myFlags}
    useFlagSubmissions.getState().serve(from)
    useFlags.getState().serve({listFlags})
    await vi.advanceTimersByTimeAsync(0)
    const shop: Shop = {checkout: vi.fn(), catalog: vi.fn(), myCheckout: vi.fn(), myRenewals: vi.fn(), stopRenewal: vi.fn()}
    const offer = () => render(<>
        <CreditOffer submitter={from} target={TARGET}/>
        <PlanOffer shop={shop} target={TARGET} starts="added" toCheckout={vi.fn()}
                   plans={[{plan: "week", amount: 400, currency: "eur", renews: false}]}/>
    </>)
    return {from, offer, useCredit, myFlags, listFlags, shop}
}

const advance = (ms = 0) => act(() => vi.advanceTimersByTimeAsync(ms))

describe("a credit spend with a lost answer", () => {
    it("keeps the original id across remount until both its disappearance and the fresh extension are visible", async () => {
        const {offer, useCredit, myFlags, listFlags, shop} = await lostReply()
        myFlags.mockResolvedValue(after)
        listFlags.mockRejectedValueOnce(new Error("offline"))
        useFlagForm.getState().payFor(TARGET.flag)
        const view = offer()
        fireEvent.click(screen.getByRole("checkbox"))
        fireEvent.click(screen.getByRole("button", {name: "Use 1 month"}))
        await advance()
        expect(useShop.getState().applyingCredit?.creditId).toBe(original.id)
        expect(useFlagSubmissions.getState().credits).toEqual([next])
        expect(listFlags).toHaveBeenLastCalledWith(true)
        expect(screen.queryByText(/Try again/)).toBeNull()
        view.unmount()
        offer()
        const check = () => screen.getByRole("button", {name: "Check status"})
        expect(screen.queryByRole("button", {name: /Use/})).toBeNull()
        expect(screen.getByRole("checkbox")).toHaveProperty("disabled", true)
        fireEvent.click(check())
        await advance()
        expect(check()).toBeTruthy() // The flag still has the old expiry.
        listFlags.mockResolvedValue([flag(200)])
        fireEvent.click(check())
        await advance()
        expect(useShop.getState().applyingCredit).toBeUndefined()
        expect(useFlags.getState().catalog.soldOf(TARGET.flag)?.endsAt).toBe(200)
        expect(useFlagForm.getState().step.kind).toBe("hub")
        await advance(20_000)
        expect(useCredit).toHaveBeenCalledOnce()
        expect(useCredit).toHaveBeenCalledWith(original.id, TARGET)
        expect(shop.checkout).not.toHaveBeenCalled()
    })

    it("does not use a read started before the spend or a failed balance check to offer another choice", async () => {
        const {offer, useCredit, myFlags, listFlags} = await lostReply()
        let finish!: (value: MyFlags) => void
        myFlags.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
            .mockRejectedValueOnce(new Error("offline"))
        void useFlagSubmissions.getState().refresh()
        listFlags.mockResolvedValue([flag(200)])
        offer()
        fireEvent.click(screen.getByRole("button", {name: "Use 1 month"}))
        await advance(12_000)
        expect(myFlags).toHaveBeenCalledTimes(2)
        finish(after)
        await advance()
        expect(myFlags).toHaveBeenCalledTimes(3)
        expect(screen.getByRole("checkbox")).toHaveProperty("disabled", true)
        myFlags.mockResolvedValue(after)
        fireEvent.click(screen.getByRole("button", {name: "Check status"}))
        await advance()
        expect(useShop.getState().applyingCredit).toBeUndefined()
        expect(useCredit).toHaveBeenCalledOnce()
    })

    it("checks after a disconnected request can finish before releasing a still-held original credit", async () => {
        const {offer, useCredit, myFlags} = await lostReply()
        offer()
        fireEvent.click(screen.getByRole("button", {name: "Use 1 month"}))
        await advance(8_000)
        expect(screen.getByRole("checkbox")).toHaveProperty("disabled", true)
        expect(screen.queryByRole("button", {name: /Use/})).toBeNull()
        expect(myFlags).toHaveBeenCalledTimes(2)
        await advance(2_000)
        expect(myFlags).toHaveBeenCalledTimes(3)
        expect(screen.getByRole("checkbox")).toHaveProperty("checked", false)
        expect(screen.getByRole("button", {name: "Use 1 month"})).toHaveProperty("disabled", false)
        expect(useCredit).toHaveBeenCalledOnce()
    })

    it("accepts an opened submission and a consumed original id even when the last credit disappears", async () => {
        const submission: Submission = {id: "s-1", name: "Bavaria", flag: "", state: "approved", submittedAt: 1, decidedAt: 2, paid: false}
        const {from, useCredit, myFlags} = await lostReply({held: [], submissions: [submission], credits: [original]})
        myFlags.mockResolvedValue({held: [], submissions: [submission], credits: []})
        render(<CreditOffer submitter={from} target={{kind: "submission", id: submission.id}}/>)
        fireEvent.click(screen.getByRole("button", {name: "Use 1 month"}))
        await advance()
        expect(useShop.getState().applyingCredit).toBeDefined()
        myFlags.mockResolvedValue({...after, submissions: [{...submission, flag: TARGET.flag, state: "opened"}], credits: []})
        fireEvent.click(screen.getByRole("button", {name: "Check status"}))
        await advance()
        expect(useShop.getState().applyingCredit).toBeUndefined()
        expect(useCredit).toHaveBeenCalledOnce()
    })

    it("drops the former buyer's scheduled checks when the same flag is open for someone else", async () => {
        const {offer, useCredit, myFlags, listFlags} = await lostReply()
        offer()
        fireEvent.click(screen.getByRole("button", {name: "Use 1 month"}))
        await advance()
        act(() => {
            useShop.getState().serve(undefined)
            useShop.setState({applyingCredit: {...TARGET, creditId: "another"}})
        })
        await advance(12_000)
        expect(useShop.getState().applyingCredit?.creditId).toBe("another")
        expect(myFlags).toHaveBeenCalledTimes(2)
        expect(listFlags).toHaveBeenCalledTimes(2)
        expect(useCredit).toHaveBeenCalledOnce()
    })
})
