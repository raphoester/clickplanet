import type {PartialMessage} from "@bufbuild/protobuf"
import {Code, ConnectError} from "@connectrpc/connect"
import {useCallback, useRef, useState} from "react"
import type {VoidAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import type {ControlWorldVoidRequest, VoidControls, WorldVoidStatus} from "../gen/grpc/void/v1/admin_pb.ts"
import {wordsOf} from "../refusal.ts"
import {useAction} from "../useAction.ts"
import {useCall, useRefresh} from "../useCall.ts"
import {TerritoryChart} from "./TerritoryChart.tsx"
import {ResolvedSite, VoidPlacement} from "./VoidPlacement.tsx"
import {powerLimits, powerSettings} from "./voidPower.ts"
import {automatic, colonySize, readSites, siteNames} from "./voidSites.ts"
import "./void.css"

type Client = Pick<VoidAdmin, "getWorldVoid" | "controlWorldVoid">
type Order = PartialMessage<ControlWorldVoidRequest>
type Controls = {status: WorldVoidStatus, send: (order: Order) => Promise<void>, pending: boolean}
type Sample = {area: number, elapsedMs: number}
const active = (s?: WorldVoidStatus) => s?.phase === "eruption" || s?.phase === "combat"
const recordOf = ({strikes, liberated}: WorldVoidStatus) =>
    `${strikes} ${strikes === 1n ? "hit" : "hits"} · ${liberated} ${liberated === 1n ? "tile" : "tiles"} liberated`
const seconds = (beats: number) => Math.ceil(beats * 1.5) + "s"
const refusal = (err: unknown) => ConnectError.from(err).code === Code.Aborted
    ? "The map or another operator changed this event. Check the latest reading before acting again."
    : wordsOf(err, {failedPrecondition: "Check the map, the freeze and the available ground around the origin."})
const receipts: Record<string, string> = {
    start: "Eruption started", stop: "Occupation lifted", pause: "Event paused", resume: "Event resumed", tune: "Controls updated",
}

export function WorldVoidPanel({invasion}: {invasion: Client}) {
    const [status, display] = useState<WorldVoidStatus>()
    const [pending, setPending] = useState(false)
    const [notice, setNotice] = useState({ok: true, text: "", revision: ""})
    const [samples, setSamples] = useState<Sample[]>([])
    const generation = useRef(0)
    const observe = useCallback((s: WorldVoidStatus) => {
        display(s)
        const now = Date.now()
        // Local observations survive a tune or a pause. A new run starts
        // a new curve. No extra storage or request for every beat.
        setSamples(previous => {
            if (!active(s)) return previous.length ? [] : previous
            const slice = previous.filter(p => p.elapsedMs > now - 120000 && p.elapsedMs < now)
            return [...slice, {area: s.area, elapsedMs: now}]
        })
    }, [])
    const read = useCallback(async (signal: AbortSignal) => {
        const at = generation.current
        const {event} = await invasion.getWorldVoid({}, {signal, timeoutMs: 3500})
        if (!event) throw new Error("Missing world state")
        if (!signal.aborted && at === generation.current) observe(event)
    }, [invasion, observe])
    const [call, reload] = useCall(read)
    useRefresh(!pending && call.state !== "loading", active(status) ? 750 : 2500, reload)

    async function send(order: Order) {
        if (!status || pending) return
        generation.current++
        setPending(true)
        setNotice({ok: true, text: "", revision: ""})
        try {
            const {event} = await invasion.controlWorldVoid({
                ...order, revision: status.revision, board: status.board,
            }, {timeoutMs: 5000})
            if (!event) throw new Error("Missing world receipt")
            observe(event)
            setNotice({ok: true, text: receipts[order.action!] + " on " + event.board + ".", revision: event.revision})
        } catch (error) {
            setNotice({ok: false, text: refusal(error), revision: status.revision})
            throw error
        } finally {
            // An unanswered write may have succeeded. Refresh, never replay.
            generation.current++
            setPending(false)
            reload()
        }
    }

    return <div className="void-desk">
        <p className="void-explanation"><strong>Live map{status?.board && " · " + status.board}</strong> · Occupied tiles leave the current totals.
            Liberation restores the original flag. Stopping cannot undo a score already recorded.</p>
        {!status && call.state === "loading" && <span role="status">Reading the map…</span>}
        {call.state === "failed" && <>
            <FailureNotice failure={call} onRetry={reload}/>
            {status && <strong role="alert">Last known state. Check the connection before acting.</strong>}
        </>}
        {notice.text && (notice.ok ? notice.revision === status?.revision : notice.revision !== status?.revision) &&
            <div role={notice.ok ? "status" : "alert"} className={notice.ok ? "hint" : "action-refused"}>{notice.text}</div>}
        {status && (status.phase === "arena" ? <p>Unavailable while an arena is on the map.</p>
            : active(status)
                ? <Live key={status.revision} status={status} pending={pending} send={send} samples={samples}/>
                : <Launch key={status.revision} status={status} pending={pending || call.state === "failed"} send={send} invasion={invasion}/>)}
    </div>
}

function destinations(s: WorldVoidStatus) {
    return [
        {tile: s.origin, coordinates: s.originCoordinates},
        ...(s.spore ? [{tile: s.spore, coordinates: s.sporeCoordinates}] : []),
        ...s.extraSites,
    ]
}

function Launch({invasion, status, pending, send}: Controls & {invasion: Client}) {
    const [sites, choose] = useState(automatic)
    const [strength, power] = useState(175)
    const {min, max} = powerLimits(status.controls)
    const [contain, block] = useState(false)
    const [preview, inspect, clear] = useAction<WorldVoidStatus>(err => {
        const error = ConnectError.from(err)
        return error.code === Code.FailedPrecondition ? error.rawMessage : refusal(err)
    })
    const request = readSites(sites)
    const busy = pending || preview.step === "running"
    const projected = preview.step === "done" ? preview.value : undefined
    const resolved = projected ? destinations(projected) : []
    const tiles = resolved.map(s => s.tile)
    const landings = tiles.slice(1)
    const flight = !landings.length ? "one front" : (landings.length === 1 ? "a spore to " : "spores to ") + landings.join(", ")
    const dryRun = () => request && inspect(async () => {
        const [origin, spore, ...extraSites] = request
        const {event} = await invasion.getWorldVoid({
            preview: true, fronts: sites.length, origin: origin.tile, spore: spore?.tile ?? 0,
            originCoordinates: origin.coordinates, sporeCoordinates: spore?.coordinates,
            ...(extraSites.length > 0 && {extraSites}),
        }, {timeoutMs: 5000})
        const ids = event ? destinations(event).map(s => s.tile) : []
        if (!event || event.revision !== status.revision || event.board !== status.board ||
            event.fronts !== sites.length || event.projectedArea !== sites.length * colonySize ||
            Boolean(event.spore) !== (sites.length >= 2) || ids.length !== sites.length || new Set(ids).size !== ids.length ||
            ids.some((id, i) => !id || (request[i].tile && request[i].tile !== id))) {
            throw new ConnectError("Map changed", Code.Aborted)
        }
        return event
    })
    return <section className="panel" aria-label="Prepare live event">
        <h2>{status.phase === "defeated" ? "Players defeated the Void" : status.phase === "stopped" ? "Event stopped" : "Prepare an eruption"}</h2>
        {(status.strikes > 0n || status.liberated > 0n) && <span className="hint">
            Last event · {recordOf(status)}
        </span>}
        <VoidPlacement board={status.board} value={sites} change={next => {choose(next); clear()}} disabled={busy}/>
        <div className="void-buttons">
            <button type="button" className="button" disabled={busy || !request} onClick={dryRun}>
                {preview.step === "running" ? "Checking…" : "Preview eruption"}
            </button>
        </div>
        {preview.step === "refused" && <span role="alert" className="action-refused">{preview.words}</span>}
        {projected && <>
            <dl className="void-metrics">
                {resolved.map((site, i) => <div key={site.tile}><dt>{siteNames[i]}</dt><dd>{site.tile}</dd>
                    <ResolvedSite pin={site.coordinates} requested={request?.[i].coordinates}/></div>)}
                <div><dt>Projected area</dt><dd>{projected.projectedArea}</dd></div>
                <div><dt>Projected hearts</dt><dd>{projected.fronts * 6}</dd></div>
                <div><dt>Already held</dt><dd>{projected.projectedHeld}</dd></div>
                <div><dt>Shielded tiles</dt><dd>{projected.projectedShielded}</dd></div>
            </dl>
            <p className="hint">Existing shields stay on the land beneath the Void. Adding a shield after launch can still block the wave.
                Each heart starts with 48 energy. Total area stays uncapped.</p>
            <div className="void-buttons">
                <label>Base power <select value={strength} disabled={pending} onChange={e => power(Number(e.target.value))}>
                    {[10, 25, 50, 75, 100, 125, 150, 175, 200, 225, 250, 275, 300].filter(n => n >= min && n <= max)
                        .map(n => <option value={n} key={n}>{n}%</option>)}
                </select></label>
                <label><input type="checkbox" checked={contain} disabled={pending} onChange={e => block(e.target.checked)}/> Block growth after the wave</label>
            </div>
            <ConfirmAction key={[...tiles, strength, contain].join("-")} label="Start live event" tone="danger" disabled={busy}
                question={"Launch on " + status.board + " at tile " + projected.origin + " with " + flight + "? About " + projected.projectedArea +
                    " tiles in the first 15 seconds, including " + projected.projectedHeld + " already held. " +
                    (projected.projectedShielded ? projected.projectedShielded + " shielded tiles will be covered temporarily. " : "") + strength +
                    "% base power with automatic responses. " + (contain ? "Block all new occupation after the wave." : "Expansion can resume after the 30s counterattack.")}
                run={() => send({action: "start", fronts: projected.fronts, origin: projected.origin, spore: projected.spore,
                    ...(landings.length > 1 && {extraTiles: landings.slice(1)}), controls: powerSettings(status.controls, {strength, automatic: true, contain})})}
                said={() => null} refusal={refusal}/>
        </>}
    </section>
}

function description(s: WorldVoidStatus) {
    if (s.paused) return "The clock, growth and strikes are paused. Occupied tiles still count as lost."
    if (s.phase === "eruption") return "Strikes open in " + seconds(s.remainingBeats) +
        (s.sporeInBeats ? (s.fronts > 2 ? ". Spores landing in " : ". Spore landing in ") + seconds(s.sporeInBeats) : "") +
        (s.controls?.contain ? ". Growth will then stop." : ". Pause halts this wave immediately.")
    if (s.controls?.contain) return "Growth is blocked. Players can keep fighting."
    if (s.response === "brake") return "Rapid expansion. Growth is blocked for " + seconds(s.responseBeats) + "."
    if (s.response === "defend") return "Contraction pauses expansion. Energy income at " + s.effective + "% for " + seconds(s.responseBeats) + "."
    if (s.counterattackBeats) return "Players can strike. Hearts can repair and reconnect while expansion is on hold."
    if (!s.growthLeft) return "The rolling 30-second growth allowance is spent."
    return s.controls?.automatic ? "Automatic responses enabled." : "Manual strength. The rolling growth allowance still applies."
}

function Trend({status}: {status: WorldVoidStatus}) {
    const t = status.trend
    if (!t) return null
    const area = t.finalArea - t.initialArea
    const duration = t.beats === 200 ? "5 min" : seconds(t.beats)
    const pressure = t.paid ? (Number(t.paidStrikes) * 100 / Number(t.paid)).toFixed(1) + "%" : "–"
    return <section className="void-trend" aria-label="Colony trend">
        <div className="void-row">
            <strong>Last {duration}</strong>
            {t.declining && <strong className="void-decline">Sustained losses</strong>}
        </div>
        <dl className="void-metrics">
            <div><dt>Births / deaths</dt><dd>{t.births} / {t.deaths}</dd></div>
            <div><dt>Sites · 3+ hearts</dt><dd>{t.initialFronts} → {t.finalFronts}</dd></div>
            <div><dt>Net tiles</dt><dd>{area > 0 && "+"}{area}</dd></div>
            <div><dt>Direct attacks</dt><dd>{pressure}</dd></div>
        </dl>
        {t.recoveryPoints > 0 ? <strong>Quiet hearts +{t.recoveryPoints} power points · {seconds(t.recoveryBeats)} left</strong>
            : t.recoveryBeats > 0 ? <span>Recovery on hold · {seconds(t.recoveryBeats)} left</span>
                : t.cooldownBeats > 0 && <span className="hint">Recovery cooldown · {seconds(t.cooldownBeats)}</span>}
    </section>
}

function Colonies({status}: {status: WorldVoidStatus}) {
    const {migration, destination, colonies, seedWindow, groupRestBeats} = status
    const group = seedWindow?.movingHearts
    const preparing = migration && migration.remainingBeats > migration.flightBeats
    const heading = group ? (preparing ? "Preparing group transfer" : "Group in flight")
        : (preparing ? "Preparing a new colony" : "Spore in flight")
    const rest = Math.ceil(groupRestBeats * 1.5)
    return <>
        {migration && <div className="void-row">
            <strong>{heading}{" · #" + migration.fromTile + " → #" + migration.toTile}</strong>
            <span>{migration.held ? (group ? "Transfer on hold" : "Spore on hold") : "Landing in " + seconds(migration.remainingBeats)}</span>
            <span className="hint">{group
                ? `${group} hearts move with ${seedWindow.colonyTiles} tiles and keep their energy.`
                : "The parent stays in place. The new heart starts with 108 of 144 energy."}</span>
            <ResolvedSite pin={destination}/>
        </div>}
        {rest > 0 && <div className="void-row">
            <strong>Group transfers recovering</strong>
            <span>Cooldown {Math.floor(rest / 60)}:{String(rest % 60).padStart(2, "0")}
                {seedWindow?.suspended && " · on hold"}</span>
        </div>}
        {colonies.length > 0 && <details>
            <summary>Living colonies · {colonies.length}</summary>
            {colonies.map(({site, hearts, phase}) => site && <div key={site.tile} className="void-row">
                <span>#{site.tile} · {phase} · {hearts} {hearts === 1 ? "heart" : "hearts"}</span>
                <ResolvedSite pin={site.coordinates}/>
            </div>)}
        </details>}
    </>
}

function Live({status: s, pending, send, samples}: Controls & {samples: Sample[]}) {
    const c = s.controls
    const {min, max, step} = powerLimits(c)
    const [target, setTarget] = useState(String(c?.strength ?? 100))
    const value = Number(target)
    const valid = Number.isInteger(value) && value >= min && value <= max
    const action = (label: string, question: string, order: Order, disabled = false) =>
        <ConfirmAction key={label + question} label={label} question={question} tone={order.action === "stop" ? "danger" : undefined}
            disabled={pending || disabled} run={() => send(order)} said={() => null} refusal={refusal}/>
    const tune = (current: VoidControls, patch: PartialMessage<VoidControls>): Order =>
        ({action: "tune", controls: powerSettings(current, patch)})
    const delta = s.area - s.reference
    const series = samples.map(p => ({...p, elapsedMs: p.elapsedMs - samples[0].elapsedMs}))
    return <section className="panel" aria-label="Live occupation">
        <div className="void-row">
            <div>
                <h2><i className={"void-light " + (s.paused ? "held" : "active")}/>
                    {s.paused ? "Paused" : s.phase === "eruption" ? "Eruption" : "In combat"} · #{s.origin}
                    {s.spore > 0 && " → #" + destinations(s).slice(1).map(site => site.tile).join(", #")}</h2>
                <div className="void-buttons">
                    {destinations(s).map(site => <ResolvedSite key={site.tile} pin={site.coordinates}/>)}
                </div>
            </div>
            <div className="void-buttons">
                {c && action("Max power", "Set base power to " + max + "% now?", tune(c, {strength: max}), c.strength === max)}
                {c && action(c.contain ? "Allow growth" : "Block growth",
                    c.contain ? "Allow new occupation again?" : s.phase === "eruption" ? "Block growth once the wave ends? Pause halts it immediately."
                        : "Stop new occupation and keep attacks open?", tune(c, {contain: !c.contain}))}
                {s.paused ? action("Resume", "Resume the clock from here?", {action: "resume"})
                    : action("Pause", "Halt growth and all strikes now?", {action: "pause"})}
                {action("Stop live event", "Release all occupied tiles on " + s.board + " and end the event?", {action: "stop"})}
            </div>
        </div>
        <div className="void-explanation" data-response={s.response}>{description(s)}</div>
        <Trend status={s}/>
        <Colonies status={s}/>
        <dl className="void-metrics">
            <div><dt>Occupied</dt><dd>{s.area}</dd></div>
            <div><dt>Change · up to 30s</dt><dd>{s.reference ? <>
                {delta > 0 && "+"}{delta} <small>{(delta * 100 / s.reference).toFixed(1)}%</small>
            </> : "–"}</dd></div>
            <div><dt>Hearts</dt><dd>{s.hearts}</dd></div>
            <div><dt>Effective power</dt><dd>{s.effective}%</dd></div>
            <div><dt>Clicks / s</dt><dd>{s.power.toFixed(1)}</dd></div>
        </dl>
        {s.heartsByLevel.length > 0 && <dl className="void-metrics void-levels" aria-label="Hearts by level">
            {s.heartsByLevel.map((count, i) => <div key={i}>
                <dt>Lv {i + 1}</dt>
                <dd>{count}</dd>
            </div>)}
        </dl>}
        <div className="void-row hint">
            <span>{recordOf(s)}</span>
            <span>Sea links · {s.liveFilaments} live · {s.pendingFilaments} pending</span>
            {s.counterattackBeats > 0 ? <strong>Counterattack · {seconds(s.counterattackBeats)} left</strong> :
                s.phase === "combat" && <span>30s growth allowance · {s.growthLeft} {s.growthLeft === 1 ? "tile" : "tiles"} left</span>}
        </div>
        {c && <div className="void-row">
            <h2>Base power · {c.strength}%</h2>
            <div className="void-buttons">
                {[-25, 0, 25].map(by => {
                    const strength = step(by)
                    return action(by ? (by > 0 ? "Strengthen" : "Weaken") : "Reset power",
                        "Set base power to " + strength + "%?", tune(c, {strength}), c.strength === strength)
                })}
                {action(c.automatic ? "Use manual" : "Use automatic", c.automatic ? "Disable temporary corrections?" :
                    "Enable emergency defence, braking and recovery for quiet hearts?", tune(c, {automatic: !c.automatic}))}
            </div>
        </div>}
        {c && <div>
            <div className="void-buttons">
                <label>Target power (%) <input type="number" inputMode="numeric" min={min} max={max} step={1}
                    value={target} onChange={e => setTarget(e.target.value)} disabled={pending}/></label>
                {action("Set power", "Set base power to " + value + "%?", tune(c, {strength: value}), !valid || value === c.strength)}
            </div>
            <p className="hint">{min}–{max}% · 100% is the baseline. {c.maxStrength ?
                "Power changes income and aid between hearts on the next beat. Below 100%, all fronts share a smaller 30-second growth allowance." :
                "Income changes on the next beat. All fronts share the same 30-second growth allowance."}</p>
        </div>}
        <TerritoryChart points={series} label="Observed time"/>
    </section>
}
