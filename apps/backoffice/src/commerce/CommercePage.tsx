import {useCallback, useState} from "react"
import {ShopAdmin} from "../clients.ts"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {CommerceCurrency, CommerceInputs, GetCommerceReportResponse} from "../gen/grpc/shop/v1/admin_pb.ts"
import {cardFunding, xsollaCurrencies, xsollaPayouts} from "../shop/cardFunding.ts"
import {ShopFunnel, WalletReports} from "../shop/ShopFunnel.tsx"
import {useCall} from "../useCall.ts"
import {breakEven, decimal, digitsOf, lastMonth, total, validCurrency} from "./figures.ts"
import {InputsEditor} from "./InputsEditor.tsx"
import {ReceiptScope} from "./ReceiptScope.tsx"

type Props = {shop: ShopAdmin, item: string, open: (month: string) => void}

export function CommercePage(props: Props) {
    const latest = lastMonth(new Date())
    return <Period key={props.item || latest} {...props} latest={latest}/>
}

function Period({shop, item, open, latest}: Props & {latest: string}) {
    const [funnel, setFunnel] = useState(false)
    const month = item || latest
    const valid = /^\d{4}-(0[1-9]|1[0-2])$/.test(month) && month >= "0001-01" && month <= latest
    const [changing, setChanging] = useState(false)
    return (
        <div className="detail commerce">
            <form className="commerce-picker" onSubmit={event => {
                event.preventDefault()
                open(String(new FormData(event.currentTarget).get("month")))
            }}>
                <label className="field">
                    <span>Complete month (UTC)</span>
                    <input type="month" name="month" required max={latest} defaultValue={valid ? month : latest}
                           onChange={event => setChanging(event.target.value !== month)}
                           placeholder="YYYY-MM" pattern="[0-9]{4}-(0[1-9]|1[0-2])"/>
                </label>
                <button type="submit" className="button">Show month</button>
                <button type="button" className="button" aria-expanded={funnel} onClick={() => setFunnel(!funnel)}>
                    {funnel ? "Hide recent funnel" : "Show recent funnel"}
                </button>
            </form>
            {funnel && <ShopFunnel client={shop}/>}
            {changing && valid && <p className="hint" role="status">Still showing {month}. Choose Show month to
                load the selected month, or restore {month} to continue editing.</p>}
            {valid ? <Month shop={shop} month={month} changing={changing}/> :
                <p role="alert">Choose a complete month through {latest}.</p>}
        </div>
    )
}

type MonthProps = {shop: ShopAdmin, month: string, changing: boolean}

function Month({shop, month, changing}: MonthProps) {
    const [saved, setSaved] = useState("")
    const [call, reload] = useCall(useCallback((signal: AbortSignal) =>
        shop.getCommerceReport({month}, {signal}), [shop, month]))
    return (
        <>
            {saved && <p className="action-said" role="status">Saved {saved.toUpperCase()} figures for {month}.</p>}
            {call.state === "loading" && <p className="muted">Loading {month}…</p>}
            {call.state === "failed" && <FailureNotice failure={call} onRetry={reload}/>}
            {call.state === "done" && <Report shop={shop} month={month} changing={changing} report={call.value} onSaved={code => {
                setSaved(code)
                reload()
            }}/>}
        </>
    )
}

type ReportProps = MonthProps & {report: GetCommerceReportResponse, onSaved: (currency: string) => void}

function Report({shop, month, changing, report, onSaved}: ReportProps) {
    const [editing, setEditing] = useState("")
    const [currency, setCurrency] = useState("")
    if (!report.excluded) return <ReceiptScope/>
    const funding = report.liveWallet?.funding
    const rows = [...report.currencies, ...xsollaCurrencies(funding)
        .filter(code => !report.currencies.some(row => row.currency === code))
        .map(code => new CommerceCurrency({currency: code}))]
    const extra = editing && !rows.some(row => row.currency === editing)
    const exists = rows.some(row => row.currency === currency)
    const valid = validCurrency(currency)
    return (
        <>
            <section className="panel" aria-label="Payers">
                <h2>{month} · UTC</h2>
                <dl className="stats">
                    <div><dt>Unique payers</dt><dd>{report.payers}</dd></div>
                    <div><dt>Repeat buyers</dt><dd>{report.repeatBuyers}</dd></div>
                </dl>
                <ReceiptScope excluded={report.excluded}/>
                {report.payers === 0 && <p className="hint">No verified live charges this month.</p>}
                <details className="commerce-notes">
                    <summary>How counts work</summary>
                    <p className="hint">Each account counts once across flags, cosmetics, Shekel top-ups and currencies. Repeat buyers
                        made an earlier payment, including earlier this month.</p>
                    <p className="hint">Older charges without a recorded Stripe mode also cannot establish repeat
                        purchases or renewals. Break-even uses the net amount entered from Stripe's live statement plus the payouts
                        Xsolla recorded for card-free top-ups paid this month.</p>
                    <p className="hint">Gross includes tax and charges later reversed. For direct flag and cosmetic sales,
                        full refunds and lost disputes count at the original charge value. Direct partial refunds are unknown.
                        Wallet reversals include partial refunds and count when posted. If a refund later fails,
                        its correction counts in the period when the shop records it.</p>
                    <p className="hint">A checkout reference or campaign tag identifies a first invoice. Renewals are
                        inferred from earlier invoices for the same order. Other subscription invoices stay unclassified.</p>
                </details>
            </section>
            <WalletReports report={report} period={month}/>
            {(extra ? [...rows, new CommerceCurrency({currency: editing})] : rows).map(row => {
                const code = row.currency
                return (
                    <section key={code} className="panel" aria-label={code.toUpperCase()}>
                        <div className="panel-head">
                            <h2>{code.toUpperCase()}</h2>
                            {editing === "" && <button type="button" className="button" disabled={changing} onClick={() => setEditing(code)}>
                                Edit costs and net
                            </button>}
                        </div>
                        <Figures row={row} funding={code === "eur" && funding ? cardFunding(funding) : undefined}
                            xsolla={xsollaPayouts(funding, code, digitsOf(code))}/>
                        {editing === code && <InputsEditor shop={shop} month={month} changing={changing} row={row}
                            close={() => setEditing("")} onSaved={() => {
                                setEditing("")
                                setCurrency("")
                                onSaved(code)
                            }}/>}
                    </section>
                )
            })}
            {editing === "" && (
                <form className="commerce-picker" onSubmit={event => {
                    event.preventDefault()
                    if (valid && !exists && !changing) setEditing(currency)
                }}>
                    <label className="field">
                        <span>Another currency</span>
                        <input required placeholder="EUR" value={currency.toUpperCase()} maxLength={3}
                            onChange={event => setCurrency(event.target.value.toLowerCase())}/>
                    </label>
                    <button className="button" type="submit" disabled={!valid || exists || changing}>
                        Add costs or net
                    </button>
                    {exists && <span className="hint">Edit this currency above.</span>}
                    {!valid && currency.length >= 3 && <span className="hint" role="alert">Enter a recognized currency code.</span>}
                </form>
            )}
        </>
    )
}

type FiguresProps = {row: CommerceCurrency, funding?: {topUps: number, grossEurCents: bigint}, xsolla?: bigint}

function Figures({row, funding, xsolla}: FiguresProps) {
    const inputs = row.inputs ?? new CommerceInputs()
    const result = breakEven(inputs, xsolla)
    const places = digitsOf(row.currency)
    const amount = (n: bigint) => decimal(n, places)
    const recorded = inputs.costs.length > 0 && !row.costsFrom
    return (
        <>
            <dl className="commerce-figures">
                <div><dt>Actual net settlement</dt><dd>{inputs.netSettlement === undefined ? "Unknown" : amount(inputs.netSettlement)}</dd></div>
                {xsolla !== undefined && <div><dt>Xsolla payouts</dt><dd>{amount(xsolla)}</dd></div>}
                <div><dt>Recurring costs</dt><dd>{recorded ? amount(total(inputs)) : "Unknown"}
                    {recorded && !inputs.costsComplete && " (incomplete)"}</dd></div>
                {result && <>
                    <div><dt>{result.balance > 0n ? "Surplus" : "Break-even gap"}</dt>
                        <dd className={result.balance < 0n ? "commerce-gap" : "commerce-covered"}>
                            {amount(result.balance < 0n ? -result.balance : result.balance)}
                        </dd></div>
                    <div><dt>Cost coverage</dt><dd>{result.coverage ?? "No costs"}</dd></div>
                </>}
                <div><dt>Gross charged</dt><dd>{amount(row.gross)}</dd></div>
                <div><dt>Reversed direct charges</dt><dd>{amount(row.reversedAmount)}</dd></div>
                {funding && funding.topUps > 0 && <div><dt>Card top-ups in gross</dt><dd>{amount(funding.grossEurCents)}</dd></div>}
                {row.cosmeticOrders > 0 && <div><dt>Cosmetics in gross</dt><dd>{amount(row.cosmeticGross)}</dd></div>}
            </dl>
            {!result && <p className="hint">Break-even needs the actual net settlement and confirmed costs in this currency.</p>}
            <dl className="stats">
                <div><dt>Successful charges</dt><dd>{row.charges}</dd></div>
                <div><dt>One-offs</dt><dd>{row.oneOffs}</dd></div>
                {funding && funding.topUps > 0 && <div><dt>Of which card top-ups</dt><dd>{funding.topUps}</dd></div>}
                {row.cosmeticOrders > 0 && <div><dt>Of which cosmetic orders</dt><dd>{row.cosmeticOrders}</dd></div>}
                <div><dt>First invoices</dt><dd>{row.firstInvoices}</dd></div>
                <div><dt>Renewals by order</dt><dd>{row.renewalsByOrder}</dd></div>
                <div><dt>Unclassified invoices</dt><dd>{row.unclassifiedInvoices}</dd></div>
                <div><dt>Direct reversals</dt><dd>{row.reversals}</dd></div>
                {row.refused > 0 && <div><dt>Refused, awaiting reversal</dt><dd>{row.refused}</dd></div>}
            </dl>
            {row.costsFrom && <p className="hint">Review recurring costs from {row.costsFrom} to use them this month.</p>}
        </>
    )
}
