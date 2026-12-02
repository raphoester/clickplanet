import {useCallback, useState} from "react"
import {FlagMissionsAdmin, MissionsAdmin} from "../clients.ts"
import {ChangeList} from "../components/Changes.tsx"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {wordsOf} from "../refusal.ts"
import {changesWord} from "../support/labels.ts"
import {useCall} from "../useCall.ts"
import {RuleSet as MissionsRuleSet} from "../gen/grpc/missions/v1/admin_pb.ts"
import {changesOf, Draft, draftOf, FIELDS, flawOf, rulesOf, saveRules} from "./missionRules.ts"
import * as missionRuleSets from "./missionRuleSets.ts"
import {Column, RuleSetsPanel} from "./RuleSetsPanel.tsx"

const PLAYER_COLUMNS: Column<MissionsRuleSet>[] = [{title: "Missions", of: missionRuleSets.playsOf}]

// A player's missions' rule sets, which the schedule plays, and the numbers a flag's mission is drawn with: one
// document, saved whole. While a set is edited, its form takes the page's place.
export function MissionRulesPanel({missions, flagMissions}: {missions: MissionsAdmin, flagMissions: FlagMissionsAdmin}) {
    const [editing, setEditing] = useState(false)
    const readSets = useCallback((signal: AbortSignal) => missions.getRules({}, {signal}), [missions])
    const read = useCallback((signal: AbortSignal) => flagMissions.getRules({}, {signal}), [flagMissions])
    const [rules, again] = useCall(read)

    return (
        <section aria-label="Mission rules" className="detail">
            <RuleSetsPanel
                title="Player missions"
                hint="A battle's set may turn them off."
                book={missionRuleSets.BOOK}
                columns={PLAYER_COLUMNS}
                read={readSets}
                save={draft => missionRuleSets.saveRuleSet(missions, draft)}
                onOpen={setEditing}
            />
            {!editing && rules.state === "loading" && <p className="muted">Loading…</p>}
            {!editing && rules.state === "failed" && <FailureNotice failure={rules} onRetry={again}/>}
            {!editing && rules.state === "done" && <FlagMissionForm missions={flagMissions} read={draftOf(rules.value.rules)}/>}
        </section>
    )
}

// What a save kept is what the next save changes from, so the form stays, with what the server said.
function FlagMissionForm({missions, read}: {missions: FlagMissionsAdmin, read: Draft}) {
    const [kept, setKept] = useState(read)
    const [draft, setDraft] = useState(read)
    const changes = changesOf(kept, draft)
    const flaw = flawOf(draft)

    return (
        <>
            <fieldset className="rule-group">
                <legend>Flag missions</legend>
                <div className="fields">
                    {FIELDS.map(field => (
                        <label key={field.key} className="field">
                            <span className="muted">{field.label}</span>
                            <input type="number" inputMode="numeric" min={0} value={draft[field.key]}
                                   onChange={e => setDraft(was => ({...was, [field.key]: e.target.value}))}/>
                        </label>
                    ))}
                </div>
            </fieldset>
            {flaw !== undefined && <p className="action-refused" role="alert">{flaw}</p>}
            <div className="save-bar">
                <span className={changes.length === 0 ? "muted" : "save-count"}>{changesWord(changes.length)}</span>
                <ConfirmAction
                    label="Save"
                    disabled={flaw !== undefined || changes.length === 0}
                    question={(
                        <>
                            <p>Draw every flag mission with these numbers? A flag draws its mission once a day, so most
                                flags see them from the next day.</p>
                            <ChangeList changes={changes}/>
                        </>
                    )}
                    run={() => saveRules(missions, draft)}
                    said={() => "Saved."}
                    refusal={wordsOf}
                    onDone={() => setKept(draftOf(rulesOf(draft)))}
                />
            </div>
        </>
    )
}
