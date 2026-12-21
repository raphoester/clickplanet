import {createContext, ReactNode, useCallback, useContext, useEffect, useRef, useState} from "react"
import {Decisions} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {When} from "../components/When.tsx"
import {DecisionFacts} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {wordsOf} from "../refusal.ts"
import {useCall} from "../useCall.ts"
import {decisionLink} from "./links.ts"
import "./decisions.css"

type Source = {
    decisions: Decisions
    read: (id: string) => Promise<DecisionFacts>
    updated: Map<string, DecisionFacts>
    reload: (facts?: DecisionFacts) => void
}

const SourceContext = createContext<Source | undefined>(undefined)

// A report, a mute and several removed lines can all refer to the same decision.
// Share their read for the lifetime of the open case. Keep only the facts.
export function DecisionSource({decisions, onMarked, children}: {
    decisions: Decisions, onMarked: () => void, children: ReactNode,
}) {
    const reads = useRef(new Map<string, Promise<DecisionFacts>>())
    const [updated, setUpdated] = useState(() => new Map<string, DecisionFacts>())
    const read = useCallback((decisionId: string) => {
        const saved = reads.current.get(decisionId)
        if (saved) return saved
        const result = decisions.getDecision({decisionId}).then(({facts}) => {
            if (!facts) throw new Error("Missing decision")
            return facts
        }).catch(error => {
            reads.current.delete(decisionId)
            throw error
        })
        reads.current.set(decisionId, result)
        return result
    }, [decisions])
    const reload = (facts?: DecisionFacts) => {
        if (facts) setUpdated(was => new Map(was).set(facts.decisionId, facts))
        onMarked()
    }
    return <SourceContext.Provider value={{decisions, read, reload, updated}}>{children}</SourceContext.Provider>
}

export function WrongDecision({id, facts, showLink = true}: {id?: string, facts?: DecisionFacts, showLink?: boolean}) {
    const source = useContext(SourceContext)
    if (!id || !source) return null
    const known = source.updated.get(id) ?? facts
    return <div className="wrong-decision">
        {showLink && <a href={decisionLink(id)}>AI decision</a>}
        {known ? <Mark key={id} source={source} facts={known}/> : <ReadMark key={id} source={source} id={id}/>}
    </div>
}

// A history can hold hundreds of actions. Only fetch decisions near the visible rows.
function ReadMark({source, id}: {source: Source, id: string}) {
    const placeholder = useRef<HTMLSpanElement>(null)
    const [visible, setVisible] = useState(typeof IntersectionObserver === "undefined")
    useEffect(() => {
        if (visible || !placeholder.current) return
        const observer = new IntersectionObserver(([entry]) => {
            if (entry.isIntersecting) setVisible(true)
        }, {rootMargin: "400px"})
        observer.observe(placeholder.current)
        return () => observer.disconnect()
    }, [visible])
    return visible ? <LoadedMark source={source} id={id}/> : <span ref={placeholder}/>
}

function LoadedMark({source, id}: {source: Source, id: string}) {
    const {read} = source
    const [call, retry] = useCall(useCallback(() => read(id), [read, id]))
    if (call.state === "loading") return <span className="muted">Loading…</span>
    if (call.state === "failed") return <>
        <span role="alert">{call.detail || "Decision unavailable"}</span>
        <button type="button" className="button-small" onClick={retry}>Try again</button>
    </>
    return <Mark source={source} facts={call.value}/>
}

function showNote(field: HTMLTextAreaElement | null) {
    field?.focus({preventScroll: true})
    field?.closest(".confirm")?.scrollIntoView?.({block: "nearest"})
}

const MAX_NOTE = 500

function Mark({source, facts}: {source: Source, facts: DecisionFacts}) {
    const [note, setNote] = useState("")
    const [learn, setLearn] = useState(true)
    const length = [...note].length
    if (facts.mark) return <div role="status">
        <strong>Marked wrong</strong> <When at={facts.mark.markedAt}/>
        {facts.mark.note && <p className="text" dir="auto">{facts.mark.note}</p>}
    </div>
    return <ConfirmAction
        tone="danger"
        label="Mark as wrong"
        confirmDisabled={length > MAX_NOTE}
        question={<>
            <label className="field">
                Why was this wrong? · {length}/{MAX_NOTE}
                <textarea ref={showNote} rows={2} value={note} aria-invalid={length > MAX_NOTE} onChange={event => setNote(event.target.value)}/>
            </label>
            {length > MAX_NOTE && <span className="action-refused" role="alert">Use at most {MAX_NOTE} characters.</span>}
            <label className="check">
                <input type="checkbox" checked={learn} onChange={event => setLearn(event.target.checked)}/>
                Learn from that mistake
            </label>
        </>}
        run={() => source.decisions.markDecisionWrong({decisionId: facts.decisionId, note, learn})}
        refusal={wordsOf}
        said={() => "Marked wrong"}
        onDone={({facts}) => source.reload(facts)}
    />
}
