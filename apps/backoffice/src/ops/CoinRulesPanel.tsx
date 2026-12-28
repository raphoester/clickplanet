import {useCallback, useState} from "react"
import {CoinsAdmin} from "../clients.ts"
import {ChangeList} from "../components/Changes.tsx"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {FlagTimeSale} from "../gen/grpc/coins/v1/rules_pb.ts"
import {wordsOf} from "../refusal.ts"
import {changesWord} from "../support/labels.ts"
import {useCall} from "../useCall.ts"
import {
    changesOf, COINS, Draft, draftOf, flawOf, ITEMS, itemValue, KINDS, OfferDraft, offerChangesOf, offerFlawOf,
    offersOf, perLabel, rulesOf, saveRules, selectItem, STORAGE_LEVELS,
} from "./coinRules.ts"

// What each kind of mission pays in coins, and the items on sale for coins: one document, saved whole.
export function CoinRulesPanel({coins}: {coins: CoinsAdmin}) {
    const read = useCallback((signal: AbortSignal) => coins.getRules({}, {signal}), [coins])
    const [rules, again] = useCall(read)

    return (
        <section aria-label="Coin rules" className="detail">
            {rules.state === "loading" && <p className="muted">Loading…</p>}
            {rules.state === "failed" && <FailureNotice failure={rules} onRetry={again}/>}
            {rules.state === "done" && (
                <CoinsForm coins={coins} read={draftOf(rules.value.rules)} readOffers={offersOf(rules.value.rules)}
                           flagTime={rules.value.rules?.flagTime}/>
            )}
        </section>
    )
}

// What a save kept is what the next save changes from, so the form stays, with what the server said.
function CoinsForm({coins, read, readOffers, flagTime}: {
    coins: CoinsAdmin, read: Draft, readOffers: OfferDraft[], flagTime: FlagTimeSale | undefined,
}) {
    const [kept, setKept] = useState(read)
    const [draft, setDraft] = useState(read)
    const [keptOffers, setKeptOffers] = useState(readOffers)
    const [offers, setOffers] = useState(readOffers)
    const changes = [...changesOf(kept, draft), ...offerChangesOf(keptOffers, offers)]
    const flaw = flawOf(draft) ?? offerFlawOf(offers)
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
            <OffersEditor offers={offers} onChange={setOffers}/>
            {flaw !== undefined && <p className="action-refused" role="alert">{flaw}</p>}
            <div className="save-bar">
                <span className={changes.length === 0 ? "muted" : "save-count"}>{changesWord(changes.length)}</span>
                <ConfirmAction
                    label="Save"
                    disabled={flaw !== undefined || changes.length === 0}
                    question={(
                        <>
                            <p>Pay every mission done and sell every offer from now on at these values?</p>
                            <ChangeList changes={changes}/>
                        </>
                    )}
                    run={() => saveRules(coins, draft, offers, flagTime)}
                    said={() => "Saved."}
                    refusal={wordsOf}
                    onDone={() => {
                        const saved = rulesOf(draft, offers, flagTime)
                        setKept(draftOf(saved))
                        setKeptOffers(offersOf(saved))
                        setOffers(offersOf(saved))
                    }}
                />
            </div>
        </>
    )
}

// The offers on sale, in the order the page shows them.
function OffersEditor({offers, onChange}: {offers: OfferDraft[], onChange: (offers: OfferDraft[]) => void}) {
    const changed = (at: number, change: Partial<OfferDraft>) =>
        onChange(offers.map((offer, i) => i === at ? {...offer, ...change} : offer))

    return (
        <fieldset className="rule-group">
            <legend>Offers</legend>
            <p className="hint">Players buy storage levels in order. Each level has its own price. Set the extra space for each level in Game rules.</p>
            {offers.length === 0 && <p className="muted">Nothing on sale.</p>}
            {offers.map((offer, i) => (
                <div key={i} role="group" aria-label={`Offer ${i + 1}`} className="fields">
                    <label className="field">
                        <span className="muted">Item</span>
                        <select value={itemValue(offer.item)} onChange={e => changed(i, selectItem(e.target.value))}>
                            {ITEMS.map(choice => <option key={choice.value} value={choice.value}>{choice.label}</option>)}
                        </select>
                    </label>
                    <label className="field">
                        {offer.item.case === "capacity" ? <>
                            <span className="muted">Level</span>
                            <select value={offer.quantity} onChange={e => changed(i, {quantity: e.target.value})}>
                                {STORAGE_LEVELS.map(level => <option key={level} value={level}>{level}</option>)}
                            </select>
                        </> : <>
                            <span className="muted">Quantity</span>
                            <input type="number" inputMode="numeric" min={1} value={offer.quantity}
                                   onChange={e => changed(i, {quantity: e.target.value})}/>
                        </>}
                    </label>
                    <label className="field">
                        <span className="muted">Price, coins</span>
                        <input type="number" inputMode="numeric" min={1} value={offer.price}
                               onChange={e => changed(i, {price: e.target.value})}/>
                    </label>
                    <button type="button" className="button-small" aria-label={`Remove offer ${i + 1}`}
                            onClick={() => onChange(offers.filter((_, at) => at !== i))}>Remove</button>
                </div>
            ))}
            <button type="button" className="button-small"
                    onClick={() => onChange([...offers, {item: ITEMS[0].item, quantity: "1", price: "25"}])}>
                Add an offer
            </button>
        </fieldset>
    )
}
