import {Code, ConnectError} from "@connectrpc/connect"
import {useCallback, useState} from "react"
import {Evaluations} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {When} from "../components/When.tsx"
import {Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {Decision, GetEvaluationResponse, ReviewItem} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"
import {hashOf} from "../navigation.ts"
import {wordsOf} from "../refusal.ts"
import {useCall} from "../useCall.ts"
import {agrees, decision, options, sourceOf} from "./decisions.ts"
import {Evidence} from "./Evidence.tsx"

function refusal(error: unknown) {
    if (ConnectError.from(error).code === Code.Aborted) return "This review changed in another tab. Reload the case before saving."
    return wordsOf(error, {notFound: "This case was removed. Return to the queue."})
}

type EditorProps = {
    review: GetEvaluationResponse
    item: ReviewItem
    evaluations: Evaluations
    onSaved: (review: GetEvaluationResponse) => void
}

function Editor({review, item, evaluations, onSaved}: EditorProps) {
    const [reference, choose] = useState(item.reference)
    const [pinned, pin] = useState(item.pinned)
    const [note, write] = useState(review.note)
    const [later, defer] = useState(false)
    const choices = options(review.task)
    const save = async () => {
        const saved = await evaluations.reviewEvaluation({
            id: item.id, revision: item.revision, skip: later,
            reference: later ? Decision.UNSPECIFIED : reference, note: later ? "" : note, pinned: !later && pinned,
        })
        if (!saved.review?.item) throw new Error("Missing saved review")
        return saved.review
    }
    const label = later ? "Set aside" : "Save review"
    const unchanged = item.reference === reference && item.pinned === pinned && review.note === note
    return <div className="eval-editor">
        <fieldset>
            <legend>{review.task === Task.CHAT_REPORT ? "How bad is it?" : "What should have happened?"}</legend>
            {choices.map(d => <label key={d} className={"eval-choice" + (!later && d === reference ? " is-chosen" : "")}>
                <input type="radio" name="verdict" value={d} checked={!later && d === reference}
                    onChange={() => {defer(false); choose(d)}}/>
                {decision[d]}
                {d === Decision.SEVERE && <small className="muted">Slur, Nazi, threat, sexual, personal info</small>}
            </label>)}
            {item.reference === Decision.UNSPECIFIED && !item.skipped &&
                <label className={"eval-choice" + (later ? " is-chosen" : "")}>
                    <input type="radio" name="verdict" checked={later} onChange={() => defer(true)}/>
                    Set aside for later
                </label>}
        </fieldset>
        {!later && <>
            <label className="eval-note">Why? <span className="muted">Optional</span>
                <textarea rows={2} maxLength={500} value={note} onChange={event => write(event.target.value)}/>
            </label>
            {item.canPin && <label className="eval-pin">
                <input type="checkbox" checked={pinned} onChange={event => pin(event.target.checked)}/>
                Require this result on every release check
            </label>}
        </>}
        <ConfirmAction key={[reference, pinned, note, later].join("/")} label={label}
            disabled={!later && (reference === Decision.UNSPECIFIED || unchanged || (!choices.includes(reference) && reference !== item.reference))}
            question={later ? "Set this case aside without scoring it?"
                : <>Save “{decision[reference]}”{pinned && " as a required result"}? This affects evaluations only.</>}
            run={save} said={() => "Saved."} onDone={onSaved} refusal={refusal}/>
    </div>
}

function Prediction({title, reference, value, reason, model}: {
    title: string, reference: Decision, value: Decision, reason: string, model: string,
}) {
    if (value === Decision.UNSPECIFIED) return null
    const match = agrees(reference, value)
    return <div className="eval-prediction">
        <div className="eval-row"><strong>{title}</strong>
            <span className={match ? "eval-match" : "eval-caution"}>{match ? "Matches" : "Differs"}</span>
        </div>
        <p>{decision[value]}</p>
        {reason && <p className="text">{reason}</p>}
        <small className="muted">{model}</small>
    </div>
}

type Props = {id: string, evaluations: Evaluations, onSaved: () => void, next?: () => void}

export function Review({id, evaluations, onSaved, next}: Props) {
    const read = useCallback((signal: AbortSignal) => evaluations.getEvaluation({id}, {signal}), [evaluations, id])
    const [call, reload] = useCall(read)
    const [saved, setSaved] = useState<GetEvaluationResponse>()
    const [editing, edit] = useState(false)
    if (call.state === "loading") return <p role="status">Loading evidence…</p>
    if (call.state === "failed") return <FailureNotice failure={call} onRetry={reload}/>
    const review = saved ?? call.value
    const {item, subject, task} = review
    if (!item) return <p role="alert">This case has no evidence.</p>
    const show = item.reference !== Decision.UNSPECIFIED
    const flag = task === Task.FLAG_SUBMISSION
    const reread = () => {setSaved(undefined); edit(false); reload()}
    const finish = (answer: GetEvaluationResponse) => {setSaved(answer); edit(false); onSaved()}
    return <article className="eval-case" aria-label="Review case">
        <div className="eval-case-head eval-row">
            <span><strong>{sourceOf(item)}</strong>{item.backfilled && " · Reconstructed"} · <When at={item.capturedAt}/></span>
            <div className="eval-row">
                <button type="button" className="button-small" onClick={reread}>Reload case</button>
                {next && <button type="button" className="button-small" onClick={next}>Next case →</button>}
            </div>
        </div>
        {saved && <p className="eval-saved" role="status">{item.skipped ? "Set aside without scoring." : "Review saved."} No game action was taken.</p>}
        <div className="eval-body">
            <Evidence review={review}/>
            <div className="eval-verdict">
                {show && !editing ? <>
                    <h3>{decision[item.reference]}</h3>
                    <p className="muted">{sourceOf(item)}{item.pinned && " · Required on every check"}</p>
                    {review.note && <p className="text">{review.note}</p>}
                    <Prediction title="Live judge" reference={item.reference} value={item.original} model={review.model} reason={review.explanation}/>
                    <Prediction title={task === Task.CHEATING_REPORT ? "AI suggestion" : "Second opinion"}
                        reference={item.reference} value={item.opinion} model={review.opinionModel} reason={review.opinionReason}/>
                    {item.original === Decision.UNSPECIFIED && item.opinion === Decision.UNSPECIFIED && <p>No model decision is available to compare.</p>}
                    <div className="eval-row">
                        <button type="button" className="button-small" onClick={() => edit(true)}>Edit review</button>
                        {subject && <a href={hashOf({page: flag ? "submissions" : "reports", item: subject})}>
                            {flag ? "Find submission" : "Find report"}
                        </a>}
                    </div>
                    {next && <button type="button" className="button button-primary" onClick={next}>Continue →</button>}
                </> : <>
                    {editing && <button className="button-small" type="button" onClick={() => edit(false)}>Cancel edit</button>}
                    <Editor key={item.revision} review={review} item={item} evaluations={evaluations} onSaved={finish}/>
                </>}
            </div>
        </div>
    </article>
}
