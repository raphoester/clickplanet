import {useCallback, useState} from "react"
import {ShopAdmin} from "../clients.ts"
import {decimal} from "../commerce/figures.ts"
import {Fact} from "../components/Fact.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {
    GetJourneyFunnelRequest, GetJourneyFunnelResponse, JourneySales, WalletMethodFunding, WalletReport, XsollaPayouts,
} from "../gen/grpc/shop/v1/admin_pb.ts"
import {WalletPaymentMethod as Method} from "../gen/grpc/shop/v1/wallet_pb.ts"
import {ReceiptScope} from "../commerce/ReceiptScope.tsx"
import {useCall} from "../useCall.ts"

const steps = [
    ["eligible", "Eligible active"], ["exposure", "Shop shown"], ["visit", "Shop opened"],
    ["impression", "Product shown"], ["detail", "Details opened"], ["preview", "Preview"],
    ["intent", "Purchase intent"], ["auth_required", "Sign-in required"], ["auth_return", "Signed in"],
    ["checkout", "Redirect to checkout"], ["cancel", "Cancel return"], ["equip", "Equipped"],
] as const

const products: Record<string, string> = {
    shekels: "Shekel top-ups", freeze: "Streak freeze",
    flag: "All flag time", "flag.week": "Flag week", "flag.month": "Flag month", "flag.year": "Flag year",
    "nameplate.aurora": "Polar ice frame", "nameplate.solar": "Sunwing frame", "nameplate.tidal": "Tidal frame",
    "pack.pl": "Poland set", "pack.pw": "Palau set", "pack.void": "Void set",
    "emotes.rivals": "Rivals emotes", "frame.orbit": "Orbit frame",
    supporter: "Season supporter",
}

const defaults = {days: "7", product: "", season: "", entry: "", accountType: "", tenure: "", device: "", source: "", experiment: "", promo: ""}
type Filters = typeof defaults

const methods: Partial<Record<Method, string>> = {
    [Method.UNSPECIFIED]: "Not stated", [Method.CARD]: "Card", [Method.PAYSAFECARD]: "paysafecard",
    [Method.PHONE_CREDIT]: "Phone credit", [Method.EPIN]: "E-PIN",
}
const methodName = (method: Method) => methods[method] ?? `Method ${method}`

function walletOnly(product?: string) {
    return product === "shekels" || product === "freeze"
}

function queryOf({days, product, season, promo, ...rest}: Filters) {
    return new GetJourneyFunnelRequest({
        ...rest, days: Number(days), product: product === "supporter" ? `supporter.${Number(season)}` : product,
        promo: promo === "" ? undefined : promo === "yes",
    })
}

function choices(values: string[]) {
    return Object.fromEntries(values.map(v => [v, v[0].toUpperCase() + v.slice(1)]))
}

function FiltersForm({apply}: {apply: (next: Filters) => void}) {
    const [draft, setDraft] = useState(defaults)
    const field = (name: keyof Filters, label: string, options: Record<string, string>) =>
        <label className="field">{label}
            <select value={draft[name]} onChange={e => setDraft({...draft, [name]: e.target.value})}>
                {name !== "days" && <option value="">All</option>}
                {Object.entries(options).map(([id, title]) => <option key={id} value={id}>{title}</option>)}
            </select>
        </label>
    return <form className="panel" onSubmit={e => { e.preventDefault(); apply({...draft}) }}>
        <div className="fields">
            {field("days", "UTC window", {"1": "Today", "7": "Last 7 days", "14": "Last 14 days"})}
            {field("product", "Product", products)}
            {draft.product === "supporter" && <label className="field">Season number
                <input type="number" min={0} max={4294967295} required value={draft.season}
                       onChange={e => setDraft({...draft, season: e.target.value})}/>
            </label>}
            {field("entry", "Entry point", choices(["menu", "profile", "tag", "chat", "flag", "mail", "season", "collection", "country"]))}
            {field("accountType", "Account at event", {guest: "Guest", registered: "Registered"})}
            {field("tenure", "Account age", {day_one: "Under 24 hours", week_one: "1–6 days", returning: "7+ days", unknown: "Unknown"})}
            {field("device", "Device", {android: "Android", iphone: "iPhone", desktop: "Desktop", other: "Other"})}
            {field("source", "Source", {mail: "Mail tag", unknown: "Unknown"})}
            {field("experiment", "Experiment", choices(["control", "variant", "a", "b"]))}
            {field("promo", "Promotion", {yes: "Shown", no: "None reported"})}
        </div>
        <div className="actions">
            <button type="submit" className="button button-primary">Apply filters</button>
            <button type="button" className="button" onClick={() => { setDraft(defaults); apply({...defaults}) }}>Reset</button>
        </div>
    </form>
}

function rate(n: number, total: number) {
    return total ? (n / total).toLocaleString("en", {style: "percent", maximumFractionDigits: 2}) : "Unavailable"
}

function euros(cents: bigint) {
    return cents < 0n ? `-€${decimal(-cents, 2)}` : `€${decimal(cents, 2)}`
}

type WalletProps = {period: string, filters?: Filters}

export function WalletReports({report, ...props}: WalletProps & {
    report: {liveWallet?: WalletReport, testWallet?: WalletReport, sales?: JourneySales}
}) {
    const {liveWallet, testWallet} = report
    if (!liveWallet && !testWallet) {
        return walletOnly(props.filters?.product) ? <p className="hint">Wallet records are unavailable for this segment.</p> : null
    }
    const repeats = props.filters?.product === "shekels" ? report.sales?.repeatPayers : undefined
    return <>
        {liveWallet && <WalletPanel {...props} wallet={liveWallet} live repeats={repeats}/>}
        {testWallet && <WalletPanel {...props} wallet={testWallet} live={false}/>}
    </>
}

function WalletPanel({wallet, period, filters, live, repeats}: WalletProps & {
    wallet: WalletReport, live: boolean, repeats?: number
}) {
    const funding = wallet.funding
    if (filters?.source && !funding) return null
    if (!walletOnly(filters?.product) && !funding?.checkouts && !funding?.topUps &&
        !funding?.reversedEurCents && !funding?.revokedShekels && !wallet.products.length) return null
    const title = `${period} · ${live ? "Live" : "Test"} wallet`
    return <section className="panel" aria-label={title}>
        <h3 className="list-title">{title}</h3>
        {live
            ? <p className="hint">The monthly report counts paid card top-ups in live payments and gross. Xsolla sells the
                card-free ones: only its payout reaches the shop. The funnel's sales count every paid top-up at its euro price.
                Spending or returning Shekels creates no additional cash transaction.</p>
            : <p className="commerce-warning">Sandbox only. These figures stay separate from live receipts, payer counts and settlement.</p>}
        {funding && <>
            <dl className="stats">
                <Fact label="Top-up checkouts">{funding.checkouts}</Fact>
                <Fact label="Pending">{funding.pending}</Fact>
                <Fact label="Failed">{funding.failed}</Fact>
                <Fact label="Expired">{funding.expired}</Fact>
            </dl>
            <dl className="stats">
                <Fact label="Paid top-ups">{funding.topUps}</Fact>
                <Fact label="Funding accounts">{funding.funders}</Fact>
                {repeats !== undefined && <Fact label="Repeat funders">{repeats}</Fact>}
                <Fact label={live ? "Top-up gross" : "Test charges"}>{euros(funding.grossEurCents)}</Fact>
                <Fact label={live ? "Reversals posted" : "Reversed"}>{euros(funding.reversedEurCents)}</Fact>
                <Fact label="Shekels credited">{funding.creditedShekels.toString()}</Fact>
                <Fact label="Shekels revoked">{funding.revokedShekels.toString()}</Fact>
            </dl>
            {funding.methods.length > 0 && <MethodFunding rows={funding.methods}/>}
            <p className="hint">Hosted checkouts count by agreement date. Top-ups count by payment date. {live
                ? "Reversals include partial refunds and lost disputes posted in this period, even for earlier payments. " +
                    "Negative totals show net euros returned to the shop or Shekels restored to buyers after failed refunds."
                : "Reversals follow the original test payment."}</p>
        </>}
        {wallet.products.length > 0 && <>
            <h4 className="list-title">Game purchases in Shekels</h4>
            {wallet.products.map(row => <div key={row.product}>
                <strong>{products[row.product] ?? row.product}</strong>
                <dl className="stats">
                    <Fact label="Buyers">{row.buyers}</Fact>
                    <Fact label="Delivered">{row.delivered}</Fact>
                    <Fact label="Processing">{row.processing}</Fact>
                    <Fact label="Refunded">{row.refunded}</Fact>
                    <Fact label="Shekels spent">{row.spentShekels.toString()}</Fact>
                    <Fact label="Shekels returned">{row.returnedShekels.toString()}</Fact>
                </dl>
            </div>)}
            <p className="hint">Purchases count by agreement date. Only delivered orders count toward buyers and Shekels spent.</p>
        </>}
        {filters?.product === "freeze" && !filters.source && !wallet.products.length &&
            <p className="hint">No matching purchases in this window.</p>}
    </section>
}

function MethodFunding({rows}: {rows: WalletMethodFunding[]}) {
    const sums = (rows: XsollaPayouts[], pick: (row: XsollaPayouts) => [string, string]) =>
        rows.map(row => pick(row).join(" ")).join(" · ") || "None"
    const paid = (rows: XsollaPayouts[]) =>
        [...new Set(rows.map(row => `${row.paidMethodName || "Unnamed"} #${row.paidMethodId}`))].join(" · ") || "None"
    return <table className="table" aria-label="Paid top-ups by method">
        <thead><tr>
            <th scope="col">Method</th><th scope="col">Paid with</th><th scope="col" className="num">Top-ups</th><th scope="col" className="num">Price</th>
            <th scope="col" className="num">Xsolla payout</th><th scope="col" className="num">Xsolla fee</th>
            <th scope="col" className="num">Method fee</th>
        </tr></thead>
        <tbody>{rows.map(row => <tr key={row.method}>
            <th scope="row">{methodName(row.method)}</th>
            <td>{row.method === Method.CARD ? "" : paid(row.xsolla)}</td>
            <td className="num">{row.topUps}</td>
            <td className="num">{euros(row.grossEurCents)}</td>
            <td className="num">{row.method === Method.CARD ? "" : sums(row.xsolla, x => [x.payout, x.payoutCurrency])}</td>
            <td className="num">{row.method === Method.CARD ? "" : sums(row.xsolla, x => [x.xsollaFee, x.xsollaFeeCurrency])}</td>
            <td className="num">{row.method === Method.CARD ? "" : sums(row.xsolla, x => [x.methodFee, x.methodFeeCurrency])}</td>
        </tr>)}</tbody>
    </table>
}

function Sales({sales, topUps}: {sales?: JourneySales, topUps?: number}) {
    if (sales && !sales.excluded) return <ReceiptScope/>
    const active = sales?.active
    const outcomes = sales?.outcomes
    const eur = active?.grossEurCents
    const incomplete = !!sales?.excluded?.unknown
    return <section className="panel">
        <h3 className="list-title">Direct checkouts</h3>
        {sales ? <>
            <dl className="stats">
                <Fact label="Checkouts created">{sales.created ?? "Unknown"}</Fact>
                {outcomes && <>
                    <Fact label="Known checkout accounts">{outcomes.knownBuyers}</Fact>
                    <Fact label="Paid live">{outcomes.paid}</Fact>
                    <Fact label="Pending">{outcomes.pending}</Fact>
                    <Fact label="Failed">{outcomes.failed}</Fact>
                    <Fact label="Expired">{outcomes.expired}</Fact>
                    <Fact label="Checkout reversed">{outcomes.reversed}</Fact>
                    <Fact label="Grant refused">{outcomes.refused}</Fact>
                    <Fact label="Unknown outcome">{outcomes.unknown}</Fact>
                </>}
            </dl>
            <p className="hint">Direct flag and cosmetic checkouts count when opened, including tests. Payments without verified
                live mode appear under unknown outcome. A pending page can
                still be paid. Expiry can include a deliberate plan change. Neither proves abandonment.
                Older pages without a plan appear only in the all-flags and all-products totals.</p>
            <h3 className="list-title">Live payments</h3>
            <ReceiptScope excluded={sales.excluded}/>
            <dl className="stats">
                <Fact label="Payments">{sales.payments}</Fact>
                <Fact label="Including cosmetics">{sales.cosmeticPayments}</Fact>
                {topUps !== undefined && <Fact label="Including top-ups">{topUps}</Fact>}
                <Fact label="Payers">{sales.payers}</Fact>
                <Fact label="Repeat payers">{sales.repeatPayers}</Fact>
                <Fact label="Direct reversals">{sales.takenBack}</Fact>
                <Fact label="Refused">{sales.refused}</Fact>
            </dl>
            <p className="hint">Payments include renewals and live Shekel top-ups by payment date.
                Repeat payers made at least two matching payments in this window. Direct reversals include
                full refunds and lost disputes on flags and cosmetics. Refused payments still await reversal.</p>
            <p className="hint">A browser redirect cannot identify a payment. A mail tag alone does not establish
                acquisition. Renewals have no mail tag.</p>
        </> : <p className="hint">Sales are unavailable for this segment. Shop records support product and mail tag filters only.</p>}
        <h3 className="list-title">Eligible accounts in this window</h3>
        {active ? <>
            <dl className="stats">
                <Fact label="Paying accounts">{active.payers} of {active.accounts}</Fact>
                <Fact label="Paying conversion">{incomplete ? "Unavailable" : rate(active.payers, active.accounts)}</Fact>
                <Fact label="Gross per active">{!incomplete && active.accounts > 0 && eur !== undefined
                    ? (Number(eur) / 100 / active.accounts).toLocaleString("en", {style: "currency", currency: "EUR", maximumFractionDigits: 4})
                    : "Unavailable"}</Fact>
            </dl>
            {incomplete && <p className="hint">Unknown payment modes prevent reliable rates for this window.</p>}
            <p className="hint">Eligible accounts can include testers. Only verified live payments by these same
                accounts in this period count, including renewals and later reversals.
                An account switch can break the match. Gross is unavailable for mixed or non-euro payments.</p>
        </> : <p className="hint">Clear all segment filters to compare the same active accounts and payments.</p>}
    </section>
}

function Report({data, filters}: {data: GetJourneyFunnelResponse, filters: Filters}) {
    const byEvent = new Map(data.steps.map(row => [row.event, row]))
    const peak = Math.max(1, ...data.steps.map(row => row.accounts))
    const ended = data.prompted - data.pending
    const missing = ended - data.returned
    const unobservedArm = !!filters.experiment && data.steps.length === 0
    const eligible = !filters.product && !filters.entry && !filters.experiment && !filters.promo
    const stamp = (date: Date) => date.toISOString().slice(0, 16).replace("T", " ")
    const segment = Object.entries(filters).filter(([key, value]) => key !== "days" && key !== "season" && value)
        .map(([key, value]) => `${key === "accountType" ? "account" : key} = ${value === "supporter" ? "supporter." + filters.season : value}`)
    return <>
        <div role="status">
            {data.since && data.until && <strong>{stamp(data.since.toDate())} – {stamp(data.until.toDate())} UTC</strong>}
            <p className="hint">{segment.join(" · ") || "All segments"}</p>
            {data.firstReport && <p className="hint">First browser report in the window at {stamp(data.firstReport.toDate())} UTC, across all segments.</p>}
            {data.capped && <p className="status-warn">A daily site limit was reached. Browser counts are incomplete.</p>}
        </div>
        <div className="columns">
            <section className="panel">
                <h3 className="list-title">Browser reports</h3>
                {data.steps.length > 0 ? <table className="table" aria-label="Browser reports by step">
                    <thead><tr><th scope="col">Step</th><th scope="col" className="num">Accounts</th><th scope="col" className="num">Reports</th></tr></thead>
                    <tbody>{steps.map(([event, title]) => {
                        const row = byEvent.get(event)
                        const known = event !== "eligible" || eligible
                        return <tr key={event}>
                            <th scope="row" style={{overflowWrap: "anywhere"}}>{title}
                                {row && <span className="share" aria-hidden="true"><span style={{width: `${100 * row.accounts / peak}%`}}/></span>}
                            </th>
                            <td className="num">{known ? row?.accounts ?? 0 : "N/A"}</td>
                            <td className="num">{known ? row?.interactions ?? 0 : "N/A"}</td>
                        </tr>
                    })}</tbody>
                </table> : unobservedArm
                    ? <p className="hint">No experiment observations for this segment. This arm may never have been assigned.
                        Conversion is unavailable.</p>
                    : <p className="hint">No matching browser reports in this window.</p>}
                {data.methods.length > 0 && <table className="table" aria-label="Shekels checkouts by method">
                    <thead><tr><th scope="col">Method</th><th scope="col" className="num">Accounts</th><th scope="col" className="num">Reports</th></tr></thead>
                    <tbody>{data.methods.map(row => <tr key={row.method}>
                        <th scope="row">{methodName(row.method)}</th>
                        <td className="num">{row.accounts}</td>
                        <td className="num">{row.interactions}</td>
                    </tr>)}</tbody>
                </table>}
                <p className="hint">Eligible means a first accepted tile take with offers available, once per account per UTC day.
                    Product, entry, experiment and promotion don’t apply to that step.</p>
                <p className="hint">Each row counts distinct accounts and received reports independently. Reports can be missing or
                    inaccurate. A cancel return cannot establish a failed payment.</p>
            </section>
            <div className="detail">
                <section className="panel">
                    <h3 className="list-title">Sign-in attrition</h3>
                    {data.prompted > 0 ? <dl className="stats">
                        <Fact label="Prompted">{data.prompted}</Fact>
                        <Fact label="Returned">{data.returned}</Fact>
                        <Fact label="Still open">{data.pending}</Fact>
                        <Fact label="No return">{missing} ({rate(missing, ended)})</Fact>
                    </dl> : <p className="hint">No sign-in prompts observed. The return rate is unavailable.</p>}
                    <p className="hint">Filters apply to the prompt. A linked return within 30 minutes counts once per tab journey,
                        even after an account switch. The rate excludes still-open prompts. A closed tab or blocked storage can hide a return.</p>
                </section>
                {!walletOnly(filters.product) && <Sales sales={data.sales} topUps={data.liveWallet?.funding?.topUps}/>}
            </div>
        </div>
        {(data.liveWallet || data.testWallet) && filters.source && filters.product !== "shekels" &&
            <p className="hint">Clear the source filter to see game purchases. Only top-ups carry a wallet source tag.</p>}
        <WalletReports report={data} period="Recent" filters={filters}/>
    </>
}

export function ShopFunnel({client}: {client: Pick<ShopAdmin, "getJourneyFunnel">}) {
    const [filters, setFilters] = useState(defaults)
    const read = useCallback(async (signal: AbortSignal) => ({
        data: await client.getJourneyFunnel(queryOf(filters), {signal}), filters,
    }), [client, filters])
    const [call, retry] = useCall(read)
    return <section className="detail" aria-label="Shop funnel">
        <div className="panel-head">
            <h2 className="list-title">Shop funnel</h2>
            <button type="button" className="button" onClick={retry} disabled={call.state === "loading"}>Refresh</button>
        </div>
        {import.meta.env.MODE === "demo" && <p className="commerce-warning">Demo data. Only the unfiltered 7-day view has simulated figures.</p>}
        <FiltersForm apply={setFilters}/>
        {call.state === "loading" && <p role="status">Reading shop reports…</p>}
        {call.state === "failed" && <FailureNotice failure={call} onRetry={retry}/>}
        {call.state === "done" && <Report {...call.value}/>}
    </section>
}
