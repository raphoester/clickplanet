import {useCallback, useEffect, useMemo, useRef, useState} from "react"
import {PlanetAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {When} from "../components/When.tsx"
import {RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {countOf} from "../support/labels.ts"
import {useAction} from "../useAction.ts"
import {useCall} from "../useCall.ts"
import {Caller, idOf, isAccount} from "./caller.ts"
import {actorWords} from "./history.ts"
import {countWords, PastRevert, revert, Reverted, revertRefusal, revertsOf, stateWords} from "./reverts.ts"

type Props = {planet: PlanetAdmin, caller: Caller, who: string}

export function RevertPanel({planet, caller, who}: Props) {
    const account = isAccount(caller)
    const id = idOf(caller)
    const target = useMemo<Caller>(() => account ? {accountId: id} : {scope: id}, [account, id])
    const [count, start] = useAction<Reverted>(revertRefusal)
    const counted = count.step === "done" ? count.value : undefined
    const [standing, setStanding] = useState<RevertState | undefined>()
    const read = useCallback((signal: AbortSignal) => revertsOf(planet, target, signal), [planet, target])
    const [past, readAgain] = useCall(read)

    // A revert outlives the panel on the server: closed, the panel stops reading it.
    const closed = useRef(new AbortController())
    useEffect(() => {
        const controller = new AbortController()
        closed.current = controller
        return () => controller.abort()
    }, [])

    const run = (dryRun: boolean) => revert(planet, target, dryRun, setStanding, closed.current.signal)
        .finally(() => {
            setStanding(undefined)
            readAgain()
        })

    return (
        <div className="tool-body">
            <p className="hint">
                Gives each tile {who} still holds back to what it held before. Ban first, or the player paints again
                behind the revert. {account
                    ? "An account reverts its takes from every address."
                    : "An address reverts the takes of every account behind it."}
            </p>
            <div className="action">
                <button
                    type="button"
                    className="button"
                    disabled={count.step === "running" || standing !== undefined}
                    onClick={() => start(() => run(true))}
                >
                    {counted === undefined ? "Dry run" : "Dry run again"}
                </button>
                {count.step === "refused" && <p className="action-refused" role="alert">{count.words}</p>}
                {counted !== undefined && (
                    <p className="action-said" role="status">
                        It took {countOf(counted.touched, "tile")} {account ? "this season" : "in the last 72 hours"} and
                        still holds {counted.held}.
                        Only those change{counted.shields > 0 && `, with the ${countOf(counted.shields, "shield")} it struck`}.
                    </p>
                )}
            </div>
            <ConfirmAction
                label="Revert"
                tone="danger"
                disabled={counted === undefined || counted.held === 0}
                question={`Give back the ${countOf(counted?.held ?? 0, "tile")} ${who} holds?`}
                run={() => run(false)}
                said={done => `Restored ${done.restored} of ${countOf(done.held, "tile")} held.`
                    + (done.restored < done.held ? " The rest were retaken while it ran." : "")}
                refusal={revertRefusal}
            />
            {standing !== undefined && <p className="muted" role="status">{stateWords(standing)}…</p>}
            <div className="panel-head">
                <h3>Past reverts</h3>
                <button type="button" className="button-small" onClick={readAgain}>Read again</button>
            </div>
            {past.state === "loading" && <p className="muted">Loading…</p>}
            {past.state === "failed" && <FailureNotice failure={past} onRetry={readAgain}/>}
            {past.state === "done" && past.value.length === 0 && <p className="muted">No revert yet.</p>}
            {past.state === "done" && past.value.length > 0 && (
                <ol className="history" aria-label="Past reverts">
                    {past.value.map(each => <Line key={each.id} past={each}/>)}
                </ol>
            )}
        </div>
    )
}

function Line({past}: {past: PastRevert}) {
    const counted = past.state === RevertState.DONE || past.state === RevertState.FAILED
    return (
        <li className="history-line">
            <div className="history-head">
                <When at={past.askedAt}/>
                <strong>{past.dryRun ? "Dry run" : "Revert"} · {stateWords(past.state)}</strong>
                <span
                    className={past.by.kind === "app" ? "badge badge-app" : "badge"}
                    title={past.by.kind === "operator" ? past.by.accountId : undefined}
                >
                    {actorWords(past.by)}
                </span>
            </div>
            {counted && <p>{countWords(past)}</p>}
        </li>
    )
}
