import {useCallback, useState} from "react"
import {CoinsAdmin} from "../clients.ts"
import {ChangeList} from "../components/Changes.tsx"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {wordsOf} from "../refusal.ts"
import {changesWord} from "../support/labels.ts"
import {useCall} from "../useCall.ts"
import {changesOf, COINS, Draft, draftOf, flawOf, KINDS, perLabel, rulesOf, saveRules} from "./coinRules.ts"

// What each kind of mission pays in coins: one document, saved whole.
export function CoinRulesPanel({coins}: {coins: CoinsAdmin}) {
    const read = useCallback((signal: AbortSignal) => coins.getRules({}, {signal}), [coins])
    const [rules, again] = useCall(read)

    return (
        <section aria-label="Coin rules" className="detail">
            {rules.state === "loading" && <p className="muted">Loading…</p>}
            {rules.state === "failed" && <FailureNotice failure={rules} onRetry={again}/>}
            {rules.state === "done" && <CoinsForm coins={coins} read={draftOf(rules.value.rules)}/>}
        </section>
    )
}

// What a save kept is what the next save changes from, so the form stays, with what the server said.
function CoinsForm({coins, read}: {coins: CoinsAdmin, read: Draft}) {
    const [kept, setKept] = useState(read)
    const [draft, setDraft] = useState(read)
    const changes = changesOf(kept, draft)
    const flaw = flawOf(draft)
    const typed = (kind: keyof Draft, value: "coins" | "per", text: string) =>
        setDraft(was => ({...was, [kind]: {...was[kind], [value]: text}}))

    return (
        <>
            <p className="hint">A mission pays coins for every per of its goal, rounded down.</p>
            <div className="rule-groups">
                {KINDS.map(({kind, label, unit}) => (
                    <fieldset key={kind} className="rule-group">
                        <legend>{label}</legend>
                        <div className="fields">
                            <label className="field">
                                <span className="muted">{COINS}</span>
                                <input type="number" inputMode="numeric" min={0} value={draft[kind].coins}
                                       onChange={e => typed(kind, "coins", e.target.value)}/>
                            </label>
                            <label className="field">
                                <span className="muted">{perLabel(unit)}</span>
                                <input type="number" inputMode="numeric" min={1} value={draft[kind].per}
                                       onChange={e => typed(kind, "per", e.target.value)}/>
                            </label>
                        </div>
                    </fieldset>
                ))}
            </div>
            {flaw !== undefined && <p className="action-refused" role="alert">{flaw}</p>}
            <div className="save-bar">
                <span className={changes.length === 0 ? "muted" : "save-count"}>{changesWord(changes.length)}</span>
                <ConfirmAction
                    label="Save"
                    disabled={flaw !== undefined || changes.length === 0}
                    question={(
                        <>
                            <p>Pay every mission done from now on at these rates?</p>
                            <ChangeList changes={changes}/>
                        </>
                    )}
                    run={() => saveRules(coins, draft)}
                    said={() => "Saved."}
                    refusal={wordsOf}
                    onDone={() => setKept(draftOf(rulesOf(draft)))}
                />
            </div>
        </>
    )
}
