// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {CheckoutInProgressError, CheckoutPage, Shop, ShopRefusedError} from "../../backends/shop.ts"
import type {PlanPrice} from "../../domain/shop.ts"
import {MAIL_KEY} from "../flags/mailVisit.ts"
import PlanOffer from "./PlanOffer.tsx"
import {visitFromShop} from "./shopReturn.ts"
import {useShop} from "./shopStore.ts"

const PLANS: PlanPrice[] = [
    {plan: "week", amount: 400, currency: "eur", renews: false},
    {plan: "month", amount: 1000, currency: "eur", renews: true},
    {plan: "year", amount: 6050, currency: "eur", renews: true},
]

const shopOf = (checkout: Shop["checkout"] = vi.fn(async () => ({url: "https://checkout.stripe.com/c/pay/cs_1"}))): Shop => ({
    catalog: vi.fn(async () => ({plans: PLANS})),
    checkout,
    myCheckout: vi.fn(),
    myRenewals: vi.fn(async () => []),
    stopRenewal: vi.fn(),
})

afterEach(() => {
    cleanup()
    sessionStorage.clear()
    vi.restoreAllMocks()
    useShop.setState(useShop.getInitialState(), true)
})

const plan = (name: RegExp) => screen.getByRole("radio", {name})

describe("PlanOffer", () => {
    it("offers a status check instead of a second payment for a pending target only", async () => {
        const check = vi.fn()
        const shop = shopOf()
        useShop.setState({awaiting: {id: "check-1", target: {kind: "submission", id: "s-1"}, state: "pending", check}})
        const {rerender} = render(<PlanOffer shop={shop} plans={PLANS} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)
        expect(screen.getByRole("status").textContent).toContain("Payment pending")
        expect(screen.queryByRole("checkbox")).toBeNull()
        await userEvent.setup().click(screen.getByRole("button", {name: "Check payment"}))
        expect(check).toHaveBeenCalledTimes(1)
        expect(shop.checkout).not.toHaveBeenCalled()

        rerender(<PlanOffer shop={shop} plans={PLANS} target={{kind: "flag", flag: "s-1"}} starts="paid" toCheckout={vi.fn()}/>)
        expect(screen.getByRole("checkbox")).toBeTruthy()
    })

    it.each(["dismiss", "account", "target"])("ignores a late checkout after a change of %s", async (change) => {
        let finish!: (page: CheckoutPage) => void
        const checkout = vi.fn(() => new Promise<CheckoutPage>((resolve) => { finish = resolve }))
        const shop = shopOf(checkout)
        const toCheckout = vi.fn()
        const offer = (id: string) => <PlanOffer shop={shop} plans={PLANS} target={{kind: "submission", id}} starts="approved" toCheckout={toCheckout}/>
        const {unmount, rerender} = render(offer("s-1"))
        const user = userEvent.setup()
        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))
        if (change === "dismiss") unmount()
        if (change === "account") act(() => useShop.getState().serve(undefined))
        if (change === "target") rerender(offer("s-2"))
        await act(async () => finish({url: "https://checkout.stripe.com/c/pay/cs_1", checkoutId: "04c5a650-d54f-4f84-9640-5d4fb63f91b2"}))
        expect(toCheckout).not.toHaveBeenCalled()
        expect(visitFromShop(new URL("http://localhost/play"))).toBeUndefined()
    })

    it("never releases the next buyer's request when the old one fails for the same target", async () => {
        let reject!: (e: Error) => void
        let finish!: (page: CheckoutPage) => void
        const checkout = vi.fn<Shop["checkout"]>()
            .mockImplementationOnce(() => new Promise((_, fail) => { reject = fail }))
            .mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
        const target = {kind: "flag", flag: "xb"} as const
        const toCheckout = vi.fn()
        render(<PlanOffer shop={shopOf(checkout)} plans={PLANS} target={target} starts="added" toCheckout={toCheckout}/>)
        const pay = () => {
            fireEvent.click(screen.getByRole("checkbox"))
            fireEvent.click(screen.getByRole("button", {name: "Pay €4"}))
        }
        pay()
        act(() => useShop.getState().serve(undefined))
        pay()
        const current = useShop.getState().opening
        expect(current).toEqual(target)
        await act(async () => reject(new ShopRefusedError("unavailable")))
        expect(useShop.getState().opening).toBe(current)
        expect(screen.queryByRole("alert")).toBeNull()
        await act(async () => finish({url: "https://checkout.invalid/b", checkoutId: "check-b"}))
        expect(toCheckout).toHaveBeenCalledOnce()
        expect(useShop.getState().awaiting).toMatchObject({target, state: "checking"})
    })

    it.each(["week", "month"] as const)("reopens or replaces only the named checkout, with fresh consent for %s", async (chosen) => {
        const id = "04c5a650-d54f-4f84-9640-5d4fb63f91b2"
        const checkout = vi.fn(async () => ({url: "https://checkout.stripe.com/c/pay/cs_1", checkoutId: id}))
        const target = {kind: "submission", id: "s-1"} as const
        const toCheckout = vi.fn()
        useShop.setState({awaiting: {id, target, state: "pending", resume: {plan: "month", id}}})
        render(<PlanOffer shop={shopOf(checkout)} plans={PLANS} target={target} starts="approved" toCheckout={toCheckout}/>)
        const user = userEvent.setup()
        const consent = screen.getByRole("checkbox") as HTMLInputElement
        expect(consent.checked).toBe(false)
        expect(plan(/1 month/).getAttribute("aria-checked")).toBe("true")
        if (chosen === "week") {
            await user.click(consent)
            await user.click(plan(/1 week/))
            expect(consent.checked).toBe(false)
        }
        await user.click(consent)
        await user.click(screen.getByRole("button", {name: chosen === "month" ? "Return to checkout" : "Switch to this plan"}))
        expect(checkout).toHaveBeenCalledWith({plan: chosen, startsNow: true, target, previousCheckoutId: id})
        expect(visitFromShop(new URL("http://localhost/play"))).toMatchObject({route: "cancelled", checkout: id})
        expect(toCheckout).toHaveBeenCalledOnce()
    })

    it("reviews an earlier checkout reported by the server, without retrying", async () => {
        const checkout = vi.fn().mockRejectedValue(new CheckoutInProgressError("check-1"))
        const review = vi.fn()
        const target = {kind: "submission", id: "s-1"} as const
        const toCheckout = vi.fn()
        useShop.setState({review})
        render(<PlanOffer shop={shopOf(checkout)} plans={PLANS} target={target} starts="approved" toCheckout={toCheckout}/>)
        const user = userEvent.setup()
        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))
        expect(review).toHaveBeenCalledWith("check-1", target)
        expect(checkout).toHaveBeenCalledOnce()
        expect(toCheckout).not.toHaveBeenCalled()
        expect((screen.getByRole("checkbox") as HTMLInputElement).checked).toBe(false)
    })

    it("shows nothing with no plans", () => {
        const {container} = render(<PlanOffer shop={shopOf()} plans={[]} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)

        expect(container.textContent).toBe("")
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("compares ordinary daily rates without sale badges and selects the one-time week", () => {
        render(<PlanOffer shop={shopOf()} plans={PLANS} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)

        expect(screen.getAllByRole("radio").map((card) => card.textContent)).toEqual([
            "1 week€4Paid once€0.58 / day",
            "1 month€10Every month€0.33 / day",
            "Best value1 year€60.50Every year€0.17 / day",
        ])
        expect(screen.queryByRole("timer")).toBeNull()
        expect(document.querySelector(".shop-plan-saving, .shop-plan-was")).toBeNull()
        expect(plan(/1 week/).getAttribute("aria-checked")).toBe("true")
        expect(screen.getByRole("button", {name: "Pay €4"})).not.toBeNull()
        expect(screen.getByText("Secure payment by Stripe")).not.toBeNull()
    })

    it("crosses out each price during a sale, shows the sale's under it with its cut and its clock, and Pays that", () => {
        const sold: PlanPrice[] = [PLANS[0], PLANS[1], {...PLANS[2], amount: 6000}]
        useShop.setState({sale: {percentOff: 50, endsAt: Date.now() + (2 * 24 * 3600 + 4 * 3600 + 12 * 60 + 9) * 1000}})
        render(<PlanOffer shop={shopOf()} plans={sold} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)

        expect(screen.getAllByRole("radio").map((card) => card.textContent)).toEqual([
            "1 week€4€2Paid once-50%€0.29 / day",
            "1 month€10€5Then €10 a month-50%€0.17 / day",
            "Best value1 year€60€30Then €60 a year-50%€0.09 / day",
        ])
        expect(screen.getByRole("timer").textContent).toMatch(/^Black Friday · ends in 2d 04h 1[12]m \d\ds$/)
        expect(screen.getByRole("button", {name: "Pay €2"})).not.toBeNull()
        fireEvent.click(plan(/1 year/))
        expect(screen.getByRole("button", {name: "Pay €30"})).not.toBeNull()
        const struck = [...document.querySelectorAll(".shop-plan-was s")].map((line) => line.textContent)
        expect(struck, "the line crosses the digits, never the euro's bars").toEqual(["4", "10", "60"])

        act(() => useShop.setState({sale: undefined}))
        expect(screen.queryByRole("timer")).toBeNull()
        expect(screen.getByRole("radiogroup").textContent).not.toContain("%")
        expect(plan(/1 year/).getAttribute("aria-checked")).toBe("true")
        expect(screen.getByRole("button", {name: "Pay €60"})).not.toBeNull()
    })

    it("compares the actual first charges after rounding a sale, even without a weekly offer", () => {
        const plans = [{...PLANS[2], amount: 12009}, {...PLANS[1], amount: 1001}]
        useShop.setState({sale: {percentOff: 75, endsAt: Date.now() + 60_000}})
        render(<PlanOffer shop={shopOf()} plans={plans} target={{kind: "flag", flag: "xb"}} starts="added" toCheckout={vi.fn()}/>)

        // €2.50 for a month beats €30.02 for a year by the day, even though twelve full-price months cost more.
        expect(plan(/1 month/).textContent).toBe("Best value1 month€10.01€2.50Then €10.01 a month-75%€0.09 / day")
        expect(plan(/1 month/).getAttribute("aria-checked")).toBe("true")
        expect(screen.getByRole("button", {name: "Pay €2.50"})).not.toBeNull()
    })

    it("asks for the consent before Pay, then sends the plan picked and the target and goes to Stripe's page", async () => {
        const checkout = vi.fn(async () => ({url: "https://checkout.stripe.com/c/pay/cs_1"}))
        const toCheckout = vi.fn()
        render(<PlanOffer shop={shopOf(checkout)} plans={PLANS} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={toCheckout}/>)
        const user = userEvent.setup()

        await user.click(plan(/1 month/))
        const consent = screen.getByRole("checkbox", {name: "I want my flag to go live as soon as it’s approved and paid for. I know I can’t cancel once it goes live."})
        const pay = screen.getByRole("button", {name: "Pay €10"})
        expect(plan(/1 month/).getAttribute("aria-checked")).toBe("true")
        expect((consent as HTMLInputElement).checked).toBe(false)
        expect((pay as HTMLButtonElement).disabled).toBe(true)
        expect(screen.getByRole("link", {name: "Terms of sale"}).getAttribute("href")).toBe("/sale")
        expect(screen.getByRole("link", {name: "Refunds"}).getAttribute("target")).toBe("_blank")

        await user.click(consent)
        await user.click(pay)

        expect(checkout).toHaveBeenCalledWith({plan: "month", target: {kind: "submission", id: "s-1"}, startsNow: true})
        expect(toCheckout).toHaveBeenCalledWith("https://checkout.stripe.com/c/pay/cs_1")
    })

    it("tags the checkout with the mail the tab's visit came from", async () => {
        const mail = "e1856fcf-a624-4763-b17c-ee36620bafc7"
        sessionStorage.setItem(MAIL_KEY, mail)
        const checkout = vi.fn(async () => ({url: "https://checkout.stripe.com/c/pay/cs_1"}))
        render(<PlanOffer shop={shopOf(checkout)} plans={PLANS} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)
        const user = userEvent.setup()

        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))

        expect(checkout).toHaveBeenCalledWith({plan: "week", target: {kind: "submission", id: "s-1"}, startsNow: true, source: `mail:${mail}`})
    })

    it("keeps the plan picked for the next offer", async () => {
        const {unmount} = render(<PlanOffer shop={shopOf()} plans={PLANS} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)
        await userEvent.setup().click(plan(/1 year/))
        unmount()

        render(<PlanOffer shop={shopOf()} plans={PLANS} target={{kind: "flag", flag: "r-k3p9x2ma0b"}} starts="added" toCheckout={vi.fn()}/>)
        expect(plan(/1 year/).getAttribute("aria-checked")).toBe("true")
        expect(screen.getByRole("button", {name: "Pay €60.50"})).not.toBeNull()
        expect(screen.getByText("Secure payment by Stripe · Stop anytime")).not.toBeNull()
    })

    it("says a refusal in one line, and keeps the plan and the consent", async () => {
        const checkout = vi.fn(async (): Promise<never> => {
            throw new ShopRefusedError("unavailable")
        })
        const toCheckout = vi.fn()
        render(<PlanOffer shop={shopOf(checkout)} plans={PLANS} target={{kind: "flag", flag: "r-k3p9x2ma0b"}} starts="added" toCheckout={toCheckout}/>)
        const user = userEvent.setup()

        await user.click(plan(/1 week/))
        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))

        expect(screen.getByRole("alert").textContent).toBe("You can't pay for this flag now.")
        expect(toCheckout).not.toHaveBeenCalled()
        expect(plan(/1 week/).getAttribute("aria-checked")).toBe("true")
        expect((screen.getByRole("checkbox") as HTMLInputElement).checked).toBe(true)
        expect((screen.getByRole("button", {name: "Pay €4"}) as HTMLButtonElement).disabled).toBe(false)
    })

    it("says any other failure as the payment page that did not open", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        render(<PlanOffer shop={shopOf(vi.fn(async (): Promise<never> => {
            throw new Error("offline")
        }))} plans={PLANS} target={{kind: "submission", id: "s-1"}} starts="approved" toCheckout={vi.fn()}/>)
        const user = userEvent.setup()

        await user.click(screen.getByRole("checkbox"))
        await user.click(screen.getByRole("button", {name: "Pay €4"}))

        expect(screen.getByRole("alert").textContent).toBe("The payment page did not open. Try again.")
    })

    it("goes back to what was there", async () => {
        const onBack = vi.fn()
        render(<PlanOffer shop={shopOf()} plans={PLANS} target={{kind: "flag", flag: "r-k3p9x2ma0b"}} starts="added" toCheckout={vi.fn()} onBack={onBack}/>)

        await userEvent.setup().click(screen.getByRole("button", {name: "Back"}))
        expect(onBack).toHaveBeenCalledTimes(1)
    })
})
