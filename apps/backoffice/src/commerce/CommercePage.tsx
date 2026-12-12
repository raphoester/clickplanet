import {useCallback, useState} from "react"
import {ShopAdmin} from "../clients.ts"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {CommerceCurrency, CommerceInputs, GetCommerceReportResponse} from "../gen/grpc/shop/v1/admin_pb.ts"
import {ShopFunnel} from "../shop/ShopFunnel.tsx"
import {useCall} from "../useCall.ts"
import {breakEven, decimal, digitsOf, lastMonth, total} from "./figures.ts"
import {InputsEditor} from "./InputsEditor.tsx"

type Props = {shop: ShopAdmin, item: string, open: (month: string) => void}

export function CommercePage({shop, item, open}: Props) {
    const [funnel, setFunnel] = useState(false)
    const latest = lastMonth(new Date())
    const month = item || latest
    const valid = /^\d{4}-(0[1-9]|1[0-2])$/.test(month) && month >= "0001-01" && month <= latest
    return (
        <div className="detail commerce">
            <form className="commerce-picker" onSubmit={event => {
                event.preventDefault()
                open(String(new FormData(event.currentTarget).get("month")))
            }}>
                <label className="field">
                    <span>Complete month (UTC)</span>
                    <input key={month} type="month" name="month" required max={latest} defaultValue={valid ? month : latest}
                           placeholder="YYYY-MM" pattern="[0-9]{4}-(0[1-9]|1[0-2])"/>
                </label>
                <button type="submit" className="button">Show month</button>
                <button type="button" className="button" aria-expanded={funnel} onClick={() => setFunnel(!funnel)}>
                    {funnel ? "Hide recent funnel" : "Show recent funnel"}
                </button>
            </form>
            {funnel && <ShopFunnel client={shop}/>}
            {valid ? <Month key={month} shop={shop} month={month}/> :
                <p role="alert">Choose a complete month through {latest}.</p>}
        </div>
    )
}

type MonthProps = {shop: ShopAdmin, month: string}

function Month({shop, month}: MonthProps) {
    const [saved, setSaved] = useState("")
    const [call, reload] = useCall(useCallback((signal: AbortSignal) =>
        shop.getCommerceReport({month}, {signal}), [shop, month]))
    return (
        <>
            {saved && <p className="action-said" role="status">Saved {saved.toUpperCase()} figures for {month}.</p>}
            {call.state === "loading" && <p className="muted">Loading {month}…</p>}
            {call.state === "failed" && <FailureNotice failure={call} onRetry={reload}/>}
            {call.state === "done" && <Report shop={shop} month={month} report={call.value} onSaved={code => {
                setSaved(code)
                reload()
            }}/>}
        </>
    )
}

type ReportProps = MonthProps & {report: GetCommerceReportResponse, onSaved: (currency: string) => void}

function Report({shop, month, report, onSaved}: ReportProps) {
    const [editing, setEditing] = useState("")
    const [currency, setCurrency] = useState("")
    const rows = report.currencies
    const extra = editing && !rows.some(row => row.currency === editing)
    const exists = rows.some(row => row.currency === currency)
    return (
        <>
            <section className="panel" aria-label="Payers">
                <h2>{month} · UTC</h2>
                <p><strong>This database includes any test payments.</strong> Cosmetic orders are currently test-only.
                    Use the settlement statement to measure actual receipts.</p>
                <dl className="stats">
                    <div><dt>Unique payers</dt><dd>{report.payers}</dd></div>
                    <div><dt>Repeat buyers</dt><dd>{report.repeatBuyers}</dd></div>
                </dl>
                <p className="hint">Each account counts once across flags, cosmetics and currencies. Repeat buyers
                    made an earlier payment, including earlier this month.</p>
                {report.payers === 0 && <p className="hint">No successful charges this month.</p>}
                <p className="hint">Gross includes tax and later reversals. Reversed charge value includes the full
                    original charge for refunds in full and lost disputes. Refund-only totals and partial refunds are unknown.</p>
                <p className="hint">A checkout reference or campaign tag identifies a first invoice. Renewals are
                    inferred from earlier invoices for the same order. Other subscription invoices stay unclassified.</p>
            </section>
            {(extra ? [...rows, new CommerceCurrency({currency: editing})] : rows).map(row => {
                const code = row.currency
                return (
                    <section key={code} className="panel" aria-label={code.toUpperCase()}>
                        <div className="panel-head">
                            <h2>{code.toUpperCase()}</h2>
                            {editing === "" && <button type="button" className="button" onClick={() => setEditing(code)}>
                                Edit costs and net
                            </button>}
                        </div>
                        <Figures row={row}/>
                        {editing === code && <InputsEditor shop={shop} month={month} row={row}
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
                    if (/^[a-z]{3}$/.test(currency) && !exists) setEditing(currency)
                }}>
                    <label className="field">
                        <span>Another currency</span>
                        <input required placeholder="EUR" value={currency.toUpperCase()} maxLength={3}
                            onChange={event => setCurrency(event.target.value.toLowerCase())}/>
                    </label>
                    <button className="button" type="submit" disabled={!/^[a-z]{3}$/.test(currency) || exists}>
                        Add costs or net
                    </button>
                    {exists && <span className="hint">Edit this currency above.</span>}
                </form>
            )}
        </>
    )
}

function Figures({row}: {row: CommerceCurrency}) {
    const inputs = row.inputs ?? new CommerceInputs()
    const result = breakEven(inputs)
    const places = digitsOf(row.currency)
    const amount = (n: bigint) => decimal(n, places)
    const recorded = inputs.costs.length > 0 && !row.costsFrom
    return (
        <>
            <dl className="commerce-figures">
                <div><dt>Gross charged</dt><dd>{amount(row.gross)}</dd></div>
                {row.cosmeticOrders > 0 && <div><dt>Cosmetics in gross (test)</dt><dd>{amount(row.cosmeticGross)}</dd></div>}
                <div><dt>Reversed charge value</dt><dd>{amount(row.reversedAmount)}</dd></div>
                <div><dt>Actual net settlement</dt><dd>{inputs.netSettlement === undefined ? "Unknown" : amount(inputs.netSettlement)}</dd></div>
                <div><dt>Recurring costs</dt><dd>{recorded ? amount(total(inputs)) : "Unknown"}
                    {recorded && !inputs.costsComplete && " (incomplete)"}</dd></div>
                {result && <>
                    <div><dt>Cost coverage</dt><dd>{result.coverage ?? "No costs"}</dd></div>
                    <div><dt>{result.balance > 0n ? "Surplus" : "Break-even gap"}</dt>
                        <dd className={result.balance < 0n ? "commerce-gap" : "commerce-covered"}>
                            {amount(result.balance < 0n ? -result.balance : result.balance)}
                        </dd></div>
                </>}
            </dl>
            {!result && <p className="hint">Break-even needs the actual net settlement and confirmed costs in this currency.</p>}
            <dl className="stats">
                <div><dt>Successful charges</dt><dd>{row.charges}</dd></div>
                <div><dt>One-offs</dt><dd>{row.oneOffs}</dd></div>
                {row.cosmeticOrders > 0 && <div><dt>Of which cosmetic orders</dt><dd>{row.cosmeticOrders}</dd></div>}
                <div><dt>First invoices</dt><dd>{row.firstInvoices}</dd></div>
                <div><dt>Renewals by order</dt><dd>{row.renewalsByOrder}</dd></div>
                <div><dt>Unclassified invoices</dt><dd>{row.unclassifiedInvoices}</dd></div>
                <div><dt>Reversals</dt><dd>{row.reversals}</dd></div>
                {row.refused > 0 && <div><dt>Refused, awaiting reversal</dt><dd>{row.refused}</dd></div>}
            </dl>
            {row.costsFrom && <p className="hint">Review recurring costs from {row.costsFrom} to use them this month.</p>}
        </>
    )
}
