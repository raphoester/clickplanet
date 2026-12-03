import {useCallback} from "react"
import {CoinsAdmin} from "../clients.ts"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {timeOf} from "../components/time.ts"
import {useCall} from "../useCall.ts"
import {entryWords, flagTimeOutcomeOf, flagTimeWords, outcomeOf, purchaseWords, signedOf} from "./coins.ts"

type Props = {coins: CoinsAdmin, accountId: string}

// An account's coins: its ledger, newest first, and the purchases its debits name.
export function CoinsPanel({coins, accountId}: Props) {
    const read = useCallback((signal: AbortSignal) => coins.getCoins({accountId, limit: 50}, {signal}), [coins, accountId])
    const [held, again] = useCall(read)

    return (
        <div className="tool-body">
            {held.state === "loading" && <p className="muted">Loading…</p>}
            {held.state === "failed" && <FailureNotice failure={held} onRetry={again}/>}
            {held.state === "done" && (
                <>
                    <p>{`${held.value.balance} coins`}</p>
                    <h3>Purchases</h3>
                    {held.value.purchases.length === 0
                        ? <p className="muted">No purchase.</p>
                        : (
                            <ul aria-label="Purchases">
                                {held.value.purchases.map(purchase => (
                                    <li key={purchase.id}>
                                        {`${purchase.boughtAt ? timeOf(purchase.boughtAt.toDate()) : ""} · ${purchaseWords(purchase)} · ${outcomeOf(purchase)}`}
                                    </li>
                                ))}
                            </ul>
                        )}
                    {held.value.flagTimePurchases.length > 0 && (
                        <>
                            <h3>Flag time</h3>
                            <ul aria-label="Flag time">
                                {held.value.flagTimePurchases.map(purchase => (
                                    <li key={purchase.id}>
                                        {`${purchase.boughtAt ? timeOf(purchase.boughtAt.toDate()) : ""} · ${flagTimeWords(purchase)} · ${flagTimeOutcomeOf(purchase)}`}
                                    </li>
                                ))}
                            </ul>
                        </>
                    )}
                    <h3>Ledger</h3>
                    {held.value.entries.length === 0
                        ? <p className="muted">No entry.</p>
                        : (
                            <ul aria-label="Ledger">
                                {held.value.entries.map(entry => (
                                    <li key={entry.id}>
                                        {`${entry.at ? timeOf(entry.at.toDate()) : ""} · ${signedOf(entry.coins)} · ${entryWords(entry)}`}
                                    </li>
                                ))}
                            </ul>
                        )}
                </>
            )}
        </div>
    )
}
