import {permanent} from "./permanent.ts"
import {Copyable} from "../components/AccountId.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {When} from "../components/When.tsx"
import {JuryVerdict, WatchdogReading} from "../gen/grpc/antibot/v1/admin_pb.ts"
import {Call} from "../useCall.ts"
import {Identities, Reading} from "./actions.ts"
import {BanLine, Banner, Bans, evidenceOf, leftOf, lengthOf, runningOf, sameCaller, startOf} from "./bans.ts"
import {Caller, idOf, isAccount} from "./caller.ts"
import {spanOf} from "./durations.ts"
import {actorWords} from "./history.ts"

type Props = {
    caller: Caller
    reading: Call<Reading>
    bans: Call<Bans>
    onOpen: (caller: Caller) => void
    onReload: () => void
}

// Why the player is banned, and every ban it had, above the tools: the readings now say nothing of a ban days old.
export function BanPanel({caller, reading, bans, onOpen, onReload}: Props) {
    const inspection = reading.state === "done" && reading.value.on ? reading.value.value : undefined
    const banned = inspection?.banned === true
    if (bans.state === "done" && !bans.value.on) return null
    if (bans.state === "done" && bans.value.on && bans.value.lines.length === 0 && !banned) return null
    if (bans.state !== "done" && !banned) return null

    return (
        <section className={banned ? "panel ban-panel ban-panel-running" : "panel ban-panel"} aria-label="Bans">
            <div className="panel-head">
                <h2>{banned ? "Banned" : "Past bans"}</h2>
                <button type="button" className="button-small" onClick={onReload}>Read again</button>
            </div>
            {bans.state === "loading" && <p className="muted">Loading…</p>}
            {bans.state === "failed" && <FailureNotice failure={bans} onRetry={onReload}/>}
            {bans.state === "done" && bans.value.on && (
                <Story caller={caller} inspection={inspection} lines={bans.value.lines} names={bans.value.names} onOpen={onOpen}/>
            )}
        </section>
    )
}

type StoryProps = {
    caller: Caller
    inspection: Extract<Reading, {on: true}>["value"] | undefined
    lines: BanLine[]
    names: Identities
    onOpen: (caller: Caller) => void
}

function Story({caller, inspection, lines, names, onOpen}: StoryProps) {
    const running = inspection === undefined ? undefined : runningOf(lines, inspection)
    const past = lines.filter(line => line !== running)
    const forever = permanent(inspection?.bannedUntil?.toDate())
    return (
        <>
            {inspection?.banned === true && inspection.bannedUntil !== undefined && (
                <div className="ban-now">
                    <p className="ban-until">
                        <strong>{forever ? "Permanent ban" : <>Until <When at={inspection.bannedUntil}/></>}</strong>
                        {!forever && <span>{leftOf(inspection.bannedUntil.toDate())} left</span>}
                        <span>offence {inspection.offence}</span>
                        {!forever && running !== undefined && <span>{lengthOf(startOf(lines, running), running.until)} ban</span>}
                    </p>
                    {running !== undefined && !sameCaller(running.on, caller) && (
                        <p className="ban-through">
                            Banned through its {isAccount(running.on) ? "account" : "address"}{" "}
                            <Copyable text={idOf(running.on)}/>
                            <button type="button" className="button-small" onClick={() => onOpen(running.on)}>Open</button>
                        </p>
                    )}
                    {running === undefined
                        ? <p className="ban-unkept">Why: not kept. This ban was given before bans kept their reason.</p>
                        : <Why line={running} names={names} onOpen={onOpen}/>}
                </div>
            )}
            {past.length > 0 && (
                <>
                    {inspection?.banned === true && <h3 className="ban-past-head">Past bans</h3>}
                    <ol className="history">
                        {past.map(line => (
                            <li key={line.id} className="history-line">
                                <PastLine line={line} lines={lines} caller={caller} names={names} onOpen={onOpen}/>
                            </li>
                        ))}
                    </ol>
                </>
            )}
        </>
    )
}

type PastProps = {line: BanLine, lines: BanLine[], caller: Caller, names: Identities, onOpen: (caller: Caller) => void}

function PastLine({line, lines, caller, names, onOpen}: PastProps) {
    return (
        <>
            <div className="history-head">
                <When at={line.at}/>
                <strong>
                    {line.lifted
                        ? `Lifted offence ${line.offence}`
                        : permanent(line.until) ? `Permanently banned, offence ${line.offence}`
                        : `Banned ${lengthOf(startOf(lines, line), line.until)}, offence ${line.offence}, until`}
                </strong>
                {!line.lifted && !permanent(line.until) && <When at={line.until}/>}
                {!sameCaller(line.on, caller) && (
                    <button type="button" className="button-small" onClick={() => onOpen(line.on)}>
                        on its {isAccount(line.on) ? "account" : "address"}
                    </button>
                )}
            </div>
            <Why line={line} names={names} onOpen={onOpen}/>
        </>
    )
}

function Why({line, names, onOpen}: {line: BanLine, names: Identities, onOpen: (caller: Caller) => void}) {
    return (
        <div className="ban-why">
            <p>
                <span className="muted">By </span>
                <ByBadge by={line.by}/>
                {line.imported && <span className="badge" title="Read from the server's log after the ban">from the log</span>}
            </p>
            {line.by.kind !== "jury" && (
                line.reason === ""
                    ? <p className="muted">No reason given.</p>
                    : <p><span className="muted">Reason: </span><span>{line.reason}</span></p>
            )}
            {line.verdict !== undefined && <Verdict verdict={line.verdict} names={names} onOpen={onOpen}/>}
        </div>
    )
}

function ByBadge({by}: {by: Banner}) {
    if (by.kind === "jury") return <span className="badge badge-jury">Jury</span>
    return (
        <span className={by.kind === "app" ? "badge badge-app" : "badge"} title={by.kind === "operator" ? by.accountId : undefined}>
            {actorWords(by)}
        </span>
    )
}

function Verdict({verdict, names, onOpen}: {verdict: JuryVerdict, names: Identities, onOpen: (caller: Caller) => void}) {
    const fired = verdict.readings.filter(reading => reading.level !== "clear")
    const ring = verdict.ring.length > 0 ? verdict.ring : [verdict.clickedBy].filter(id => id !== "")
    return (
        <>
            <ul className="ban-readings">
                {fired.map(reading => <ReadingLine key={reading.watchdog} reading={reading}/>)}
            </ul>
            {verdict.warnedBefore && <p className="status status-warn ban-warned">Ring warned before: a suspect reading was enough</p>}
            {ring.length > 1 && (
                <div className="ban-ring">
                    <span className="muted">Ring</span>
                    {ring.map((accountId, at) => accountId === "" ? (
                        <span key={`deleted-${at}`} className="muted">deleted account</span>
                    ) : (
                        <button key={accountId} type="button" className="button-small" onClick={() => onOpen({accountId})}>
                            {names.get(accountId)?.name || accountId.slice(0, 8)}
                            {accountId === verdict.clickedBy && ring.length > 1 ? " (clicked)" : ""}
                        </button>
                    ))}
                </div>
            )}
            <p className="muted">
                {verdict.clicks} clicks in {spanOf(verdict.activeFor)}, longest gap {spanOf(verdict.longestGap)}
                {verdict.topCountry !== "" && `, ${verdict.topCountry.toUpperCase()} ${verdict.topCountryClicks}`}
            </p>
            <details className="ban-raw">
                <summary>Every reading</summary>
                <ul>
                    {verdict.readings.map(reading => (
                        <li key={reading.watchdog} className="mono">
                            {reading.watchdog}={reading.evidence === "" ? reading.level : `"${reading.level} ${reading.evidence}"`}
                        </li>
                    ))}
                </ul>
            </details>
        </>
    )
}

function ReadingLine({reading}: {reading: WatchdogReading}) {
    const {rule, facts} = evidenceOf(reading.evidence)
    return (
        <li>
            <strong>{reading.watchdog}</strong>
            <span className={reading.level === "certain" ? "status status-bad" : "status status-warn"}>{reading.level}</span>
            {rule !== "" && <span>{rule}</span>}
            {facts.map(([name, value]) => (
                <span key={name} className="ban-fact"><span className="muted">{name}</span> {value}</span>
            ))}
        </li>
    )
}
