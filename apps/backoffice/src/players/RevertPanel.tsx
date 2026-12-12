import {PlanetAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {When} from "../components/When.tsx"
import {RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {countOf} from "../support/labels.ts"
import {useAction} from "../useAction.ts"
import {refusalOf} from "./actions.ts"
import {Caller, isAccount} from "./caller.ts"
import {actorWords} from "./history.ts"
import {countWords, PastRevert, pending, stateWords} from "./reverts.ts"
import {useReverts} from "./useReverts.ts"

type Props = {planet: PlanetAdmin, caller: Caller, who: string}

const refusal = (err: unknown) => refusalOf("revert", err)

export function RevertPanel({planet, caller, who}: Props) {
    const account = isAccount(caller)
    const {ask, busy, awaitingRead, current, problem, rows, call, readAgain} = useReverts(planet, caller)
    const [preview, start] = useAction<void>(refusal)
    const done = current?.state === RevertState.DONE ? current.counts : undefined
    const counted = preview.step === "done" && current?.dryRun ? done : undefined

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
                    disabled={busy}
                    onClick={() => start(() => ask(true))}
                >
                    {counted === undefined ? "Dry run" : "Dry run again"}
                </button>
                {preview.step === "refused" && <p className="action-refused" role="alert">{preview.words}</p>}
                {counted !== undefined && (
                    <p className="action-said" role="status">
                        It took {countOf(counted.touched, "tile")} {account ? "this season" : "in the last 72 hours"} and
                        still holds {counted.held}.
                        Only those change{counted.shields > 0 && `, with the ${countOf(counted.shields, "shield")} it struck`}.
                    </p>
                )}
            </div>
            <ConfirmAction
                key={preview.step}
                label="Revert"
                tone="danger"
                disabled={busy || counted === undefined || counted.held === 0}
                question={`Give back the ${countOf(counted?.held ?? 0, "tile")} ${who} holds?`}
                run={() => ask(false)}
                said={() => done === undefined
                    ? "The server accepted the revert."
                    : `Restored ${done.restored} of ${countOf(done.held, "tile")} held.`
                    + (done.restored < done.held ? " The rest were retaken while it ran." : "")}
                refusal={refusal}
            />
            {awaitingRead && <p className="muted" role="status">Checking the request…</p>}
            {current !== undefined && pending(current) && <p className="muted" role="status">{stateWords(current.state)}…</p>}
            {problem && <p className="action-refused" role="alert">{problem}</p>}
            <div className="panel-head">
                <h3>Past reverts</h3>
                <button type="button" className="button-small" disabled={call.state === "loading"} onClick={readAgain}>Read again</button>
            </div>
            {call.state === "loading" && rows === undefined && <p className="muted">Loading…</p>}
            {call.state === "failed" && <FailureNotice failure={call} onRetry={readAgain}/>}
            {!awaitingRead && rows?.length === 0 && <p className="muted">No revert yet.</p>}
            {rows !== undefined && rows.length > 0 && (
                <ol className="history" aria-label="Past reverts">
                    {rows.map(each => <Line key={each.id} past={each}/>)}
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
