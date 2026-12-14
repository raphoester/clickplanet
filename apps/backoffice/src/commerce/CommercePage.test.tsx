// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {GetCommerceReportResponse, SaveCommerceInputsRequest} from "../gen/grpc/shop/v1/admin_pb.ts"
import {WalletPaymentMethod} from "../gen/grpc/shop/v1/wallet_pb.ts"
import {CommercePage} from "./CommercePage.tsx"

afterEach(cleanup)

const month = "2024-02"

function setup() {
    const shop = new FakeAdmin()
    const open = vi.fn()
    shop.commerce.set(month, new GetCommerceReportResponse({
        payers: 3, repeatBuyers: 2, excluded: {test: 4, unknown: 2},
        currencies: [
            {currency: "eur", charges: 5, oneOffs: 2, firstInvoices: 1, renewalsByOrder: 1, unclassifiedInvoices: 1,
                reversals: 1, gross: 3700n, cosmeticOrders: 1, cosmeticGross: 299n, reversedAmount: 400n, costsFrom: "2024-01",
                inputs: {costs: [{name: "Host", amount: 2000n}]}},
            {currency: "usd", gross: 8700n, charges: 1, oneOffs: 1, inputs: {revision: 1, netSettlement: 1200n}},
        ],
    }))
    render(<CommercePage shop={shop} item={month} open={open}/>)
    return {shop, open}
}

const edit = async (currency: string) => {
    const panel = within(await screen.findByRole("region", {name: currency}))
    fireEvent.click(panel.getByRole("button", {name: "Edit costs and net"}))
    return panel
}

const type = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), {target: {value}})
const click = (name: string) => fireEvent.click(screen.getByRole("button", {name}))

it("loads recent journeys on demand and keeps the selected month visible", async () => {
    const {shop} = setup()
    await screen.findByRole("region", {name: "EUR"})
    expect(shop.askedFor("getJourneyFunnel")).toEqual([])
    click("Show recent funnel")
    await screen.findByText(/No matching browser reports/)
    expect(shop.askedFor("getJourneyFunnel")).toEqual([expect.objectContaining({days: 7})])
    click("Hide recent funnel")
    expect(screen.queryByRole("region", {name: "Shop funnel"})).toBeNull()
    expect(screen.getByRole("region", {name: "EUR"})).toBeTruthy()
})

it("shows test wallet activity even in a month with no live charges or costs", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({
        excluded: {}, testWallet: {funding: {topUps: 1, funders: 1, creditedShekels: 50n, grossEurCents: 200n}},
    }))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    const panel = within(await screen.findByRole("region", {name: "2024-02 · Test wallet"}))
    expect(panel.getByText("€2.00")).toBeTruthy()
    expect(screen.getByText("No verified live charges this month.")).toBeTruthy()
    expect(screen.queryByRole("region", {name: "EUR"})).toBeNull()
})

it("shows wallet funding within EUR gross and uses only actual settlement for break-even", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({
        excluded: {}, payers: 1, repeatBuyers: 1,
        currencies: [
            {currency: "eur", charges: 2, oneOffs: 2, gross: 1350n, reversedAmount: 400n, reversals: 1,
                inputs: {costs: [{name: "Host", amount: 1000n}], costsComplete: true, netSettlement: 720n}},
            {currency: "usd", gross: 600n, charges: 1, oneOffs: 1},
        ],
        liveWallet: {funding: {topUps: 1, funders: 1, grossEurCents: 950n, reversedEurCents: 190n,
            creditedShekels: 250n, revokedShekels: 50n}, products: [{product: "freeze", spentShekels: 5n, delivered: 1}]},
    }))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    const live = within(await screen.findByRole("region", {name: "2024-02 · Live wallet"}))
    expect(live.getByText("Reversals posted").nextSibling?.textContent).toBe("€1.90")
    expect(live.getByText("Shekels spent").nextSibling?.textContent).toBe("5")
    const eur = within(screen.getByRole("region", {name: "EUR"}))
    expect(eur.getByText("Gross charged").nextSibling?.textContent).toBe("13.50")
    expect(eur.getByText("Successful charges").nextSibling?.textContent).toBe("2")
    expect(eur.getByText("Of which card top-ups").nextSibling?.textContent).toBe("1")
    expect(eur.getByText("Card top-ups in gross").nextSibling?.textContent).toBe("9.50")
    expect(eur.getByText("Reversed direct charges").nextSibling?.textContent).toBe("4.00")
    expect(eur.getByText("Actual net settlement").nextSibling?.textContent).toBe("7.20")
    expect(eur.getByText("Break-even gap").nextSibling?.textContent).toBe("2.80")
    expect(eur.getByText("Cost coverage").nextSibling?.textContent).toBe("72.0%")
    expect(within(screen.getByRole("region", {name: "USD"})).queryByText("Card top-ups in gross")).toBeNull()
})

it("keeps Xsolla's sales out of our EUR charges and shows its payout by method", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({
        excluded: {}, payers: 1,
        currencies: [{currency: "eur", charges: 1, oneOffs: 1, gross: 400n, inputs: {}}],
        liveWallet: {funding: {topUps: 3, funders: 2, grossEurCents: 800n, creditedShekels: 225n, methods: [
            {method: WalletPaymentMethod.CARD, topUps: 1, grossEurCents: 400n},
            {method: WalletPaymentMethod.EPIN, topUps: 2, grossEurCents: 400n, xsolla: [
                {payoutCurrency: "EUR", payout: "2.5400", xsollaFeeCurrency: "TRY", xsollaFee: "11.7400",
                    methodFeeCurrency: "TRY", methodFee: "35.2600", payments: 2, paidMethodId: 3058, paidMethodName: "E-pin"},
                {payoutCurrency: "EUR", payout: "1.2700", xsollaFeeCurrency: "TRY", xsollaFee: "5.8700",
                    methodFeeCurrency: "TRY", methodFee: "17.6300", payments: 1, paidMethodId: 1380, paidMethodName: "Bank card"},
            ]},
        ]}},
    }))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    const eur = within(await screen.findByRole("region", {name: "EUR"}))
    expect(eur.getByText("Of which card top-ups").nextSibling?.textContent).toBe("1")
    expect(eur.getByText("Card top-ups in gross").nextSibling?.textContent).toBe("4.00")
    const table = within(screen.getByRole("table", {name: "Paid top-ups by method"}))
    const epin = within(table.getByRole("row", {name: /E-PIN/}))
    expect(epin.getAllByRole("cell").map(cell => cell.textContent)).toEqual([
        "E-pin #3058 · Bank card #1380", "2", "€4.00", "2.5400 EUR · 1.2700 EUR", "11.7400 TRY · 5.8700 TRY", "35.2600 TRY · 17.6300 TRY",
    ])
    expect(within(table.getByRole("row", {name: /^Card/})).getAllByRole("cell")[0].textContent).toBe("")
    expect(eur.getByText("Xsolla payouts").nextSibling?.textContent).toBe("3.81")
})

it("counts Xsolla's recorded payouts in break-even, in their own currency", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({
        excluded: {}, payers: 1,
        currencies: [{currency: "eur", charges: 1, oneOffs: 1, gross: 400n,
            inputs: {costs: [{name: "Host", amount: 1000n}], costsComplete: true, netSettlement: 720n}}],
        liveWallet: {funding: {topUps: 3, methods: [
            {method: WalletPaymentMethod.PAYSAFECARD, topUps: 2, grossEurCents: 400n, xsolla: [
                {payoutCurrency: "EUR", payout: "1.3650", payments: 1, paidMethodId: 57, paidMethodName: "paysafecard"},
                {payoutCurrency: "EUR", payout: "1.3700", payments: 1, paidMethodId: 57, paidMethodName: "paysafecard"},
                {payoutCurrency: "USD", payout: "1.5000", payments: 1, paidMethodId: 57, paidMethodName: "paysafecard"},
            ]},
        ]}},
    }))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    const eur = within(await screen.findByRole("region", {name: "EUR"}))
    expect(eur.getByText("Actual net settlement").nextSibling?.textContent).toBe("7.20")
    expect(eur.getByText("Xsolla payouts").nextSibling?.textContent).toBe("2.74")
    expect(eur.getByText("Break-even gap").nextSibling?.textContent).toBe("0.06")
    expect(eur.getByText("Cost coverage").nextSibling?.textContent).toBe("99.4%")
    const usd = within(screen.getByRole("region", {name: "USD"}))
    expect(usd.getByText("Xsolla payouts").nextSibling?.textContent).toBe("1.50")
    expect(usd.getByText("Actual net settlement").nextSibling?.textContent).toBe("Unknown")
})

it.each([
    {reversedEurCents: 1n, revokedShekels: 0n, amount: "€0.01"},
    {reversedEurCents: -1n, revokedShekels: 0n, amount: "-€0.01"},
    {reversedEurCents: -90n, revokedShekels: -22n, amount: "-€0.90"},
])("shows a $amount wallet adjustment without creating a charge or settlement", async ({reversedEurCents, revokedShekels, amount}) => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({
        excluded: {}, liveWallet: {funding: {reversedEurCents, revokedShekels}},
    }))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    const panel = within(await screen.findByRole("region", {name: "2024-02 · Live wallet"}))
    expect(panel.getByText("Reversals posted").nextSibling?.textContent).toBe(amount)
    expect(panel.getByText("Shekels revoked").nextSibling?.textContent).toBe(revokedShekels.toString())
    expect(panel.getByText(/euros returned to the shop/)).toBeTruthy()
    expect(panel.getByText("Paid top-ups").nextSibling?.textContent).toBe("0")
    expect(panel.getByText("Top-up gross").nextSibling?.textContent).toBe("€0.00")
    expect(screen.queryByRole("region", {name: "EUR"})).toBeNull()
    expect(screen.queryByText("Cost coverage")).toBeNull()
    expect(screen.queryByText("Actual net settlement")).toBeNull()
})

it("shows charges and limits by currency and never uses gross for coverage", async () => {
    const {shop, open} = setup()
    const eur = within(await screen.findByRole("region", {name: "EUR"}))
    expect(eur.getByText("37.00")).toBeTruthy()
    expect(screen.getByText(/Excluded 4 test and 2 unclassified/)).toBeTruthy()
    expect(screen.getByText("How counts work").closest("details")?.open).toBe(false)
    expect(eur.getByText("Cosmetics in gross").nextSibling?.textContent).toBe("2.99")
    expect(eur.getByText("Of which cosmetic orders").nextSibling?.textContent).toBe("1")
    expect(eur.getByText("4.00")).toBeTruthy()
    expect(eur.queryByText("87.00")).toBeNull()
    expect(eur.getByText("First invoices").nextSibling?.textContent).toBe("1")
    expect(eur.getByText("Successful charges").nextSibling?.textContent).toBe("5")
    expect(screen.getByText(/partial refunds are unknown/)).toBeTruthy()
    expect(screen.getByText("Unique payers").nextSibling?.textContent).toBe("3")
    expect(screen.getByText("Repeat buyers").nextSibling?.textContent).toBe("2")
    expect(screen.queryByText("Cost coverage")).toBeNull()
    expect(screen.queryByText("Break-even gap")).toBeNull()
    expect(shop.askedFor("getCommerceReport")).toEqual([{month}])
    type("Complete month (UTC)", "2024-01")
    click("Show month")
    expect(open).toHaveBeenCalledWith("2024-01")
})

it("requires confirmation for the current figures, reloads the month and compares actual net with complete costs", async () => {
    const {shop} = setup()
    await edit("EUR")
    expect(screen.getByLabelText("Cost 1")).toHaveProperty("value", "Host")
    type("Actual net settlement (EUR)", "18.25")
    click("Save figures")
    expect(shop.askedFor("saveCommerceInputs")).toEqual([])
    click("Cancel")
    fireEvent.click(screen.getByLabelText("All costs included for 2024-02"))
    click("Save figures")
    expect(screen.getByText(/20.00 \(complete\).*18.25/)).toBeTruthy()
    type("Actual net settlement (EUR)", "18.26")
    expect(screen.queryByRole("button", {name: "Yes, save figures"})).toBeNull()
    click("Save figures")
    click("Yes, save figures")
    expect(await screen.findByText("91.3%")).toBeTruthy()
    expect(screen.getByText("Break-even gap").nextSibling?.textContent).toBe("1.74")
    expect(screen.getAllByText("Cost coverage")).toHaveLength(1)
    expect(shop.askedFor("saveCommerceInputs")).toMatchObject([{month, currency: "eur",
        inputs: {costs: [{name: "Host", amount: 2000n}], netSettlement: 1826n, costsComplete: true, revision: 0}}])
    expect(shop.askedFor("getCommerceReport")).toHaveLength(2)
})

it("allows a cost-only currency and keeps unknown settlement distinct from zero", async () => {
    const {shop} = setup()
    await screen.findByText("Another currency")
    type("Another currency", "jpy")
    click("Add costs or net")
    click("Add cost")
    type("Cost 1", "Hosting")
    type("Amount 1 (JPY)", "89")
    fireEvent.click(screen.getByLabelText("All costs included for 2024-02"))
    click("Save figures")
    click("Yes, save figures")
    await screen.findByText("Saved JPY figures for 2024-02.")
    await screen.findByText("89")
    const jpy = within(screen.getByRole("region", {name: "JPY"}))
    expect(jpy.queryByText("Cost coverage")).toBeNull()
    const [saved] = shop.askedFor("saveCommerceInputs") as SaveCommerceInputsRequest[]
    expect(saved.inputs?.netSettlement).toBeUndefined()
    await edit("JPY")
    type("Actual net settlement (JPY)", "0")
    click("Save figures")
    click("Yes, save figures")
    expect(await screen.findByText("0.0%")).toBeTruthy()
})

it("says when clearing an existing net and retains edits on a refused write", async () => {
    const {shop} = setup()
    shop.refuse("saveCommerceInputs", Code.PermissionDenied)
    await edit("USD")
    type("Actual net settlement (USD)", "")
    click("Save figures")
    expect(screen.getByText(/will be cleared/)).toBeTruthy()
    click("Yes, save figures")
    expect((await screen.findByRole("alert")).textContent).toMatch(/not an operator/)
    expect(screen.getByLabelText("Actual net settlement (USD)")).toHaveProperty("value", "")
    expect(shop.askedFor("getCommerceReport")).toHaveLength(1)
})

it("discards the previous month and refuses an incomplete one", async () => {
    const shop = new FakeAdmin()
    const open = vi.fn()
    const view = render(<CommercePage shop={shop} item={month} open={open}/>)
    await screen.findByText("No verified live charges this month.")
    view.rerender(<CommercePage shop={shop} item="9999-12" open={open}/>)
    expect(screen.getByRole("alert").textContent).toContain("complete month")
    expect(screen.queryByText("No verified live charges this month.")).toBeNull()
    expect(shop.askedFor("getCommerceReport")).toEqual([{month}])
})

it("cancels the old confirmation while the chosen month differs and keeps the editor scoped to its month", async () => {
    const {shop} = setup()
    await edit("USD")
    type("Actual net settlement (USD)", "42")
    click("Save figures")
    type("Complete month (UTC)", "2024-01")
    expect(screen.queryByRole("button", {name: "Yes, save figures"})).toBeNull()
    expect(screen.getByText(/Still showing 2024-02/)).toBeTruthy()
    type("Complete month (UTC)", month)
    expect(screen.getByLabelText("Actual net settlement (USD)")).toHaveProperty("value", "42")
    expect(shop.askedFor("saveCommerceInputs")).toEqual([])
})

it("rejects an invented or duplicate currency before creating an editor", async () => {
    setup()
    await screen.findByText("Another currency")
    type("Another currency", "ZZZ")
    expect(screen.getByRole("alert").textContent).toContain("recognized currency")
    expect(screen.getByRole("button", {name: "Add costs or net"})).toHaveProperty("disabled", true)
    type("Another currency", "eUr")
    expect(screen.getByText("Edit this currency above.")).toBeTruthy()
    expect(screen.getByRole("button", {name: "Add costs or net"})).toHaveProperty("disabled", true)
})

it("offers only saved costs for review in a later month and reports revision conflicts", async () => {
    const shop = new FakeAdmin()
    const inputs = {revision: 0, netSettlement: 1234n, costsComplete: true, costs: [{name: "Hosting", amount: 3000n}]}
    await shop.saveCommerceInputs({month: "2024-01", currency: "eur", inputs})
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    const panel = await edit("EUR")
    expect(panel.getByText(/Review recurring costs from 2024-01/)).toBeTruthy()
    expect(panel.getByLabelText("Cost 1")).toHaveProperty("value", "Hosting")
    expect(panel.getByLabelText("All costs included for 2024-02")).toHaveProperty("checked", false)
    expect(panel.getByLabelText("Actual net settlement (EUR)")).toHaveProperty("value", "")
    type("Actual net settlement (EUR)", "99")
    click("Save figures")
    await shop.saveCommerceInputs({month, currency: "eur", inputs})
    click("Yes, save figures")
    expect((await screen.findByRole("alert")).textContent).toContain("Another edit changed EUR for 2024-02")
    expect(panel.getByLabelText("Actual net settlement (EUR)")).toHaveProperty("value", "99")
    expect((await shop.getCommerceReport({month})).currencies[0].inputs?.netSettlement).toBe(1234n)
})

it("ignores an old month's late write error after navigation", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({excluded: {}, currencies: [{currency: "eur"}]}))
    shop.refuse("saveCommerceInputs", Code.PermissionDenied)
    const finish = shop.hold("saveCommerceInputs")
    const view = render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    await edit("EUR")
    type("Actual net settlement (EUR)", "99")
    click("Save figures")
    click("Yes, save figures")
    view.rerender(<CommercePage shop={shop} item="2024-01" open={vi.fn()}/>)
    finish()
    await screen.findByText("No verified live charges this month.")
    expect(screen.queryByRole("alert")).toBeNull()
    expect(screen.queryByText("EUR")).toBeNull()
    expect(shop.askedFor("saveCommerceInputs")).toMatchObject([{month, currency: "eur"}])
})

it("withholds unsegmented totals from older servers", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({payers: 9, currencies: [{currency: "eur", gross: 900n}]}))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    expect((await screen.findByRole("alert")).textContent).toContain("cannot separate live")
    expect(screen.queryByText("Unique payers")).toBeNull()
    expect(screen.queryByRole("region", {name: "EUR"})).toBeNull()
})

it("keeps historical receipt counts visible without claiming no one paid", async () => {
    const shop = new FakeAdmin()
    shop.commerce.set(month, new GetCommerceReportResponse({excluded: {test: 2, unknown: 5}}))
    render(<CommercePage shop={shop} item={month} open={vi.fn()}/>)
    expect(await screen.findByText(/Excluded 2 test and 5 unclassified/)).toBeTruthy()
    expect(screen.getByText(/may omit real purchases/)).toBeTruthy()
    expect(screen.getByText("No verified live charges this month.")).toBeTruthy()
    expect(screen.getByText("Another currency")).toBeTruthy()
})
