import {ConnectError, Code} from "@connectrpc/connect"
import {useCallback, useState} from "react"
import {AntibotAdmin, BonusesAdmin, BoxesAdmin, MissionsAdmin, QuizzesAdmin, PlanetAdmin, GamemasterAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {spanOf, zoneOf} from "../components/time.ts"
import {When} from "../components/When.tsx"
import {Entry, GetScheduleResponse} from "../gen/grpc/gamemaster/v1/admin_pb.ts"
import {EntryKind} from "../gen/grpc/gamemaster/v1/gamemaster_pb.ts"
import {localized, wordsOf} from "../refusal.ts"
import {useCall} from "../useCall.ts"
import {Cutoff, cutoffOf, daysEndWords} from "./cutoff.ts"
import {
    addEntry, changeable, complete, deleteEntry, Draft, draftOf, editEntry, ended, keptAnywhere, kinds, lacking, MAX_DESCRIPTION, MAX_TIMES, Modules, playable, plays,
    FinaleRow, linesOf, offCutoffOf, questionOf, Row, shortOf, wordOf,
} from "./schedule.ts"

type Read = Modules & {schedule: GetScheduleResponse, cutoff: Cutoff | undefined}

// The server says which module lacks the set, or since when the entry runs.
const refusal = (err: unknown) => {
    const error = ConnectError.from(err)
    if (error.code === Code.FailedPrecondition) return `The server refused it: ${localized(error.rawMessage)}`
    return wordsOf(err, {notFound: "This entry is no longer kept."})
}

// Editing: an entry to come, or undefined for a new one.
type Editing = {entry: Entry | undefined}

export function SchedulePanel({gamemaster, planet, antibot, boxes, bonuses, quizzes, missions}: {
    gamemaster: GamemasterAdmin, planet: PlanetAdmin, antibot: AntibotAdmin, boxes: BoxesAdmin, bonuses: BonusesAdmin,
    quizzes: QuizzesAdmin, missions: MissionsAdmin,
}) {
    const read = useCallback(async (signal: AbortSignal): Promise<Read> => {
        const [schedule, seasons, planetRules, antibotRules, boxRules, bonusRules, quizRules, missionRules] = await Promise.all([
            gamemaster.getSchedule({}, {signal}), gamemaster.getSeasons({}, {signal}), planet.getRules({}, {signal}),
            antibot.getRules({}, {signal}), boxes.getRules({}, {signal}), bonuses.getRules({}, {signal}),
            quizzes.getRules({}, {signal}), missions.getRules({}, {signal}),
        ])
        return {
            schedule, cutoff: cutoffOf(seasons.dailyCutoff),
            planet: planetRules, antibot: antibotRules, boxes: boxRules, bonuses: bonusRules, quizzes: quizRules,
            missions: missionRules,
        }
    }, [gamemaster, planet, antibot, boxes, bonuses, quizzes, missions])
    const [state, again] = useCall(read)
    const [editing, setEditing] = useState<Editing | undefined>(undefined)

    const changed = () => {
        setEditing(undefined)
        again()
    }

    return (
        <section aria-label="Rule schedule">
            {state.state === "loading" && <p className="muted">Loading…</p>}
            {state.state === "failed" && <FailureNotice failure={state} onRetry={again}/>}
            {state.state === "done" && (
                <>
                    <Playing read={state.value}/>
                    <Rows
                        read={state.value}
                        gamemaster={gamemaster}
                        onEdit={entry => setEditing({entry})}
                        onDeleted={changed}
                    />
                    {editing === undefined && (
                        <button type="button" className="button" onClick={() => setEditing({entry: undefined})}>
                            Add an entry
                        </button>
                    )}
                    {editing !== undefined && (
                        <EntryForm
                            key={editing.entry?.id ?? "new"}
                            gamemaster={gamemaster}
                            entry={editing.entry}
                            sets={playable(state.value)}
                            cutoff={state.value.cutoff}
                            onCancel={() => setEditing(undefined)}
                            onDone={changed}
                        />
                    )}
                </>
            )}
        </section>
    )
}

function Playing({read}: {read: Read}) {
    const playing = read.schedule.playing
    const set = playing?.ruleSet ?? "default"
    return (
        <>
            <p className="hint">
                Playing: <code>{set}</code>, {playing?.finaleSeason === undefined
                    ? <>a {wordOf(playing?.kind ?? EntryKind.PLAIN)} entry</>
                    : <>season {playing.finaleSeason}'s final battle</>}
                {playing?.since !== undefined && <>, since <When at={playing.since}/></>}
            </p>
            <p className="hint">
                Planet plays <code>{read.planet.playing}</code>, the antibot plays <code>{read.antibot.playing}</code>, the
                boxes play <code>{read.boxes.playing}</code>, the bonuses play <code>{read.bonuses.playing}</code>, the
                quizzes play <code>{read.quizzes.playing}</code>, the missions play <code>{read.missions.playing}</code>.
            </p>
            {!plays(read.planet.playing, set, read.planet.sets) && (
                <p className="action-refused" role="alert">Planet does not play <code>{set}</code>.</p>
            )}
            {!plays(read.antibot.playing, set, read.antibot.sets) && (
                <p className="action-refused" role="alert">The antibot does not play <code>{set}</code>.</p>
            )}
            {!plays(read.boxes.playing, set, read.boxes.sets) && (
                <p className="action-refused" role="alert">The boxes do not play <code>{set}</code>.</p>
            )}
            {!plays(read.bonuses.playing, set, read.bonuses.sets) && (
                <p className="action-refused" role="alert">The bonuses do not play <code>{set}</code>.</p>
            )}
            {!plays(read.quizzes.playing, set, read.quizzes.sets) && (
                <p className="action-refused" role="alert">The quizzes do not play <code>{set}</code>.</p>
            )}
            {!plays(read.missions.playing, set, read.missions.sets) && (
                <p className="action-refused" role="alert">The missions do not play <code>{set}</code>.</p>
            )}
        </>
    )
}

function Rows({read, gamemaster, onEdit, onDeleted}: {
    read: Read, gamemaster: GamemasterAdmin, onEdit: (entry: Entry) => void, onDeleted: () => void,
}) {
    const now = new Date()
    const playing = read.schedule.playing?.entryId ?? ""

    return (
        <table className="table schedule">
            <caption>Schedule</caption>
            <thead>
                <tr><th>When</th><th>Set</th><th>Kind</th><th>Times</th><th>Description</th><th>Priority</th><th/></tr>
            </thead>
            <tbody>
                {linesOf(read.schedule).map(row => "finale" in row ? (
                    <FinaleLine key={`finale-${row.finale.season}`} row={row} read={read} now={now}/>
                ) : (
                    <tr
                        key={row.entry.id}
                        aria-current={row.entry.id === playing ? "true" : undefined}
                        className={ended(row, now) ? "muted" : undefined}
                    >
                        <td className="schedule-when">{spanOf(row.startsAt, row.endsAt)}</td>
                        <td className="schedule-set">
                            <strong>{row.entry.ruleSet}</strong>
                            {!ended(row, now) && <Defaults set={row.entry.ruleSet} read={read}/>}
                        </td>
                        <td className="schedule-kind">{wordOf(row.entry.kind)}</td>
                        <td className="schedule-times">{row.entry.kind === EntryKind.BATTLE && `${row.entry.times}×`}</td>
                        <td className="schedule-words" title={row.entry.description}>{shortOf(row.entry.description)}</td>
                        <td className="schedule-priority" data-label="priority">{row.entry.priority}</td>
                        <td className="schedule-actions">{changeable(row, now) && (
                            <EntryActions row={row} gamemaster={gamemaster} onEdit={onEdit} onDeleted={onDeleted}/>
                        )}</td>
                    </tr>
                ))}
            </tbody>
        </table>
    )
}

function FinaleLine({row, read, now}: {row: FinaleRow, read: Read, now: Date}) {
    const set = row.finale.finale?.ruleSet ?? ""
    return (
        <tr
            aria-current={read.schedule.playing?.finaleSeason === row.finale.season ? "true" : undefined}
            className={ended(row, now) ? "muted" : undefined}
        >
            <td className="schedule-when">{spanOf(row.startsAt, row.endsAt)}</td>
            <td className="schedule-set">
                <strong>{set}</strong>
                {!ended(row, now) && <Defaults set={set} read={read}/>}
            </td>
            <td className="schedule-kind">{wordOf(EntryKind.BATTLE)}</td>
            <td className="schedule-times">{`${row.finale.finale?.times ?? 0}×`}</td>
            <td className="schedule-words" title={row.finale.finale?.description}>{shortOf(row.finale.finale?.description ?? "")}</td>
            <td className="schedule-priority" data-label="priority">above all</td>
            <td className="schedule-actions muted">Season {row.finale.season}'s final battle</td>
        </tr>
    )
}

// The modules that keep no set of this name play their own default: what each plays, for the operator to read. A set
// no module keeps is a name the schedule saved before the rule, which plays default everywhere.
function Defaults({set, read}: {set: string, read: Read}) {
    const missing = lacking(set, read)
    if (missing.length === 0) return null
    if (!keptAnywhere(set, read)) return <p className="action-refused" role="alert">No module keeps {set}: every one plays default.</p>
    return <p className="hint">{missing.map(name => `${name}: default`).join(", ")}</p>
}

function EntryActions({row, gamemaster, onEdit, onDeleted}: {
    row: Row, gamemaster: GamemasterAdmin, onEdit: (entry: Entry) => void, onDeleted: () => void,
}) {
    return (
        <div className="schedule-buttons">
            <button type="button" className="button" onClick={() => onEdit(row.entry)}>Edit</button>
            <ConfirmAction
                label="Delete"
                tone="danger"
                question={`Delete the entry ${row.entry.ruleSet}, from ${row.startsAt?.toLocaleString()}?`}
                run={() => deleteEntry(gamemaster, row.entry.id)}
                said={() => "Deleted."}
                refusal={refusal}
                onDone={onDeleted}
            />
        </div>
    )
}

function EntryForm({gamemaster, entry, sets, cutoff, onCancel, onDone}: {
    gamemaster: GamemasterAdmin, entry: Entry | undefined, sets: string[], cutoff: Cutoff | undefined, onCancel: () => void,
    onDone: () => void,
}) {
    const [draft, setDraft] = useState(() => draftOf(entry, sets))
    const change = (part: Partial<Draft>) => setDraft(was => ({...was, ...part}))
    const title = entry === undefined ? "New entry" : `Edit the entry ${entry.ruleSet}`
    const options = sets.includes(draft.set) || draft.set === "" ? sets : [draft.set, ...sets]
    const offCutoff = offCutoffOf(draft, cutoff)
    const endsAt = new Date(draft.endsAt)

    return (
        <section className="panel" aria-label={title}>
            <h2>{title}</h2>
            <p className="hint">Times are in {zoneOf()}.</p>
            <div className="fields">
                <label className="field">
                    <span className="muted">Set</span>
                    <select value={draft.set} onChange={e => change({set: e.target.value})}>
                        {options.map(set => <option key={set} value={set}>{set}</option>)}
                    </select>
                </label>
                <label className="field">
                    <span className="muted">Kind</span>
                    <select value={String(draft.kind)} onChange={e => change({kind: Number(e.target.value) as EntryKind})}>
                        {kinds().map(kind => <option key={kind} value={String(kind)}>{wordOf(kind)}</option>)}
                    </select>
                </label>
                {draft.kind === EntryKind.BATTLE && (
                    <label className="field">
                        <span className="muted">Times</span>
                        <input type="number" inputMode="numeric" min={1} max={MAX_TIMES} value={draft.times}
                            onChange={e => change({times: e.target.value})}/>
                    </label>
                )}
                <label className="field">
                    <span className="muted">Description</span>
                    <textarea rows={2} maxLength={MAX_DESCRIPTION} value={draft.description}
                        onChange={e => change({description: e.target.value})}/>
                </label>
                <label className="field">
                    <span className="muted">Starts</span>
                    <input type="datetime-local" value={draft.startsAt} onChange={e => change({startsAt: e.target.value})}/>
                </label>
                <label className="field">
                    <span className="muted">Ends</span>
                    <input type="datetime-local" value={draft.endsAt} onChange={e => change({endsAt: e.target.value})}/>
                </label>
                <label className="field">
                    <span className="muted">Priority</span>
                    <input type="number" inputMode="numeric" min={0} value={draft.priority}
                        onChange={e => change({priority: e.target.value})}/>
                </label>
            </div>
            {draft.kind === EntryKind.BATTLE && cutoff !== undefined && (
                <p className="hint">{daysEndWords(Number.isNaN(endsAt.getTime()) ? new Date() : endsAt, cutoff)}</p>
            )}
            {offCutoff !== undefined && <p className="action-refused" role="alert">{offCutoff}</p>}
            <ConfirmAction
                label={entry === undefined ? "Add" : "Save"}
                disabled={!complete(draft)}
                question={questionOf(draft)}
                run={() => entry === undefined ? addEntry(gamemaster, draft) : editEntry(gamemaster, entry.id, draft)}
                said={() => "Scheduled."}
                refusal={refusal}
                onDone={onDone}
            />
            <button type="button" className="button" onClick={onCancel}>Cancel</button>
        </section>
    )
}
