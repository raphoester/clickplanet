import {useState} from "react"
import {Code, ConnectError} from "@connectrpc/connect"
import {ShopAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {CommerceCurrency, CommerceInputs} from "../gen/grpc/shop/v1/admin_pb.ts"
import {wordsOf} from "../refusal.ts"
import {decimal, digitsOf, Draft, inputsOf, total} from "./figures.ts"

type Props = {shop: ShopAdmin, month: string, changing: boolean, row: CommerceCurrency, close: () => void, onSaved: () => void}

export function InputsEditor({shop, month, changing, row, close, onSaved}: Props) {
    const code = row.currency.toUpperCase()
    const places = digitsOf(code)
    const current = row.inputs ?? new CommerceInputs()
    const [draft, setDraft] = useState<Draft>(() => ({
        costs: current.costs.map(cost => ({name: cost.name, amount: decimal(cost.amount, places)})),
        complete: current.costsComplete,
        net: current.netSettlement === undefined ? "" : decimal(current.netSettlement, places),
    }))
    const [saving, setSaving] = useState(false)
    const change = (index: number, patch: {name?: string, amount?: string}) => setDraft({
        ...draft, complete: false,
        costs: draft.costs.map((cost, i) => index === i ? {...cost, ...patch} : cost),
    })
    const inputs = inputsOf(draft, places, current.revision)
    const original = row.costsFrom ? new CommerceInputs() : current
    return (
        <fieldset className="rule-group" disabled={saving || changing}>
            <legend>{code} · {month} UTC</legend>
            <p className="hint">Recurring operating costs for this month. Use {places} decimal places or fewer.
                Previous costs are suggestions until saved. Enter a zero cost if there were none.</p>
            {draft.costs.map((cost, index) => (
                <div key={index} className="commerce-cost">
                    <label className="field">
                        <span>Cost {index + 1}</span>
                        <input maxLength={60} value={cost.name} onChange={event => change(index, {name: event.target.value})}/>
                    </label>
                    <label className="field">
                        <span>Amount {index + 1} ({code})</span>
                        <input inputMode="decimal" maxLength={21} value={cost.amount}
                               onChange={event => change(index, {amount: event.target.value})}/>
                    </label>
                    <button type="button" className="button" aria-label={`Remove cost ${index + 1}`}
                        onClick={() => setDraft({...draft, complete: false, costs: draft.costs.filter((_, i) => i !== index)})}>
                        Remove
                    </button>
                </div>
            ))}
            <div className="actions">
                <button type="button" className="button" disabled={draft.costs.length >= 20}
                    onClick={() => setDraft({...draft, complete: false, costs: [...draft.costs, {name: "", amount: ""}]})}>
                    Add cost
                </button>
                <label className="check">
                    <input type="checkbox" checked={draft.complete} disabled={draft.costs.length === 0}
                        onChange={event => setDraft({...draft, complete: event.target.checked})}/>
                    All costs included for {month}
                </label>
            </div>
            <label className="field">
                <span>Actual net settlement ({code})</span>
                <input maxLength={21} value={draft.net} placeholder="Unknown"
                    onChange={event => setDraft({...draft, net: event.target.value})}/>
            </label>
            <p className="hint">Use the live monthly settlement statement after deductions. Count any wallet refunds
                already deducted there only once. Negative amounts are allowed. Leave blank if unknown or to clear the saved net.</p>
            {typeof inputs === "string" && <p className="hint">{inputs}</p>}
            <div className="actions">
                {typeof inputs !== "string" && (
                    <ConfirmAction
                        key={JSON.stringify(draft)}
                        label="Save figures"
                        disabled={changing || CommerceInputs.equals(original, inputs)}
                        question={<>
                            Replace {month} UTC figures in {code}? Costs {inputs.costs.length ? decimal(total(inputs), places) : "unknown"}
                            {inputs.costsComplete ? " (complete)" : " (incomplete)"}. Net {inputs.netSettlement === undefined
                                ? current.netSettlement === undefined ? "unknown" : "will be cleared"
                                : decimal(inputs.netSettlement, places)}.
                        </>}
                        run={async () => {
                            setSaving(true)
                            try {
                                return await shop.saveCommerceInputs({month, currency: row.currency, inputs})
                            } finally {
                                setSaving(false)
                            }
                        }}
                        said={() => "Saved."} onDone={onSaved} refusal={err => ConnectError.from(err).code === Code.Aborted
                            ? `Another edit changed ${code} for ${month}. Copy your changes, then reload before saving again.`
                            : wordsOf(err)}
                    />
                )}
                <button type="button" className="button" onClick={close}>Close editor</button>
            </div>
        </fieldset>
    )
}
