// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {CreditRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {CheckoutInProgressError, CheckoutPage, Shop, ShopRefusedError} from "../../backends/shop.ts"
import PlanOffer from "../shop/PlanOffer.tsx"
import {useShop} from "../shop/shopStore.ts"
import CreditOffer from "./CreditOffer.tsx"
import {useFlagSubmissions} from "./submissionsStore.ts"

const submitter = (useCredit: FlagSubmitter["useCredit"]): FlagSubmitter => ({
    uploadPicture: vi.fn(), submitFlag: vi.fn(), myFlags: vi.fn(async () => ({submissions: [], held: [], credits: []})),
    appealSubmission: vi.fn(), setAnthem: vi.fn(), useCredit,
})

const TARGET = {kind: "flag", flag: "r-k3p9x2ma0b"} as const

afterEach(() => {
    cleanup()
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
