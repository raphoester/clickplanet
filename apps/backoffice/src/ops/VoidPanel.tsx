import {PartialMessage} from "@bufbuild/protobuf"
import {Code, ConnectError} from "@connectrpc/connect"
import {useCallback, useRef, useState} from "react"
import {PlanetAdmin} from "../clients.ts"
import {ConfirmAction} from "../components/ConfirmAction.tsx"
import {FailureNotice} from "../components/FailureNotice.tsx"
import {ControlVoidRehearsalRequest, VoidControls, VoidPlayers, VoidRehearsal} from "../gen/grpc/planet/v1/admin_pb.ts"
import {wordsOf} from "../refusal.ts"
import {useCall, useRefresh} from "../useCall.ts"
import {TerritoryChart} from "./TerritoryChart.tsx"
import {powerLimits, powerSettings} from "./voidPower.ts"
import "./void.css"

type Order = PartialMessage<ControlVoidRehearsalRequest>
type Controls = {send: (order: Order) => Promise<VoidRehearsal>, pending: boolean}
const phaseNames: Record<string, string> = {
    idle: "Ready", eruption: "Eruption", combat: "In combat", stopped: "Stopped", defeated: "Defeated", expired: "Time limit",
}
const changes: Record<string, string> = {
    start: "Rehearsal started", prepare: "Invitations opened", combat: "Combat opened", defend: "Automatic defence", brake: "Automatic brake",
    normal: "Back to base power", pause: "Paused", resume: "Resumed", tune: "Controls updated",
    players: "Group adjusted", stopped: "Stopped by operator", defeated: "Players won", expired: "Time limit reached",
}
const presets = [
    {name: "Typical afternoon", count: 12, effort: 40, tactics: "mixed", pattern: "steady"},
    {name: "Ten coordinated attackers", count: 25, effort: 40, tactics: "focused", pattern: "rally"},
    {name: "Fifteen coordinated attackers", count: 25, effort: 60, tactics: "focused", pattern: "rally"},
    {name: "All 25 attack", count: 25, effort: 100, tactics: "focused", pattern: "rally"},
    {name: "Everyone ignores it", count: 25, effort: 0, tactics: "mixed", pattern: "rally"},
    {name: "Staggered arrivals", count: 12, effort: 60, tactics: "mixed", pattern: "sessions"},
    {name: "Humans only", count: 0, effort: 0, tactics: "mixed", pattern: "steady"},
]
const clock = (ms: number) => Math.floor(ms / 60000) + ":" + String(Math.floor(ms / 1000) % 60).padStart(2, "0")
const seconds = (ms: number) => Math.ceil(ms / 1000) + "s"
const running = (s?: VoidRehearsal) => s?.phase === "eruption" || s?.phase === "combat"
const refusal = (err: unknown) => ConnectError.from(err).code === Code.Aborted
    ? "Another order took effect. Check the latest settings before trying again."
    : wordsOf(err, {failedPrecondition: "The rehearsal has changed. Check its current phase."})

// A poll already in flight cannot overwrite the answer to an order. An ambiguous
// failure triggers a fresh read, never an automatic retry of the command.
type Props = {planet: Pick<PlanetAdmin, "getVoidRehearsal" | "controlVoidRehearsal">, playerURL?: string}

export function VoidPanel({planet, playerURL = import.meta.env.VITE_VOID_PLAYER_URL}: Props) {
    const [event, display] = useState<VoidRehearsal>()
    const [pending, setPending] = useState(false)
    const [notice, setNotice] = useState({ok: true, text: "", revision: ""})
    const generation = useRef(0)
    const read = useCallback(async (signal: AbortSignal) => {
        const at = generation.current
        const {event} = await planet.getVoidRehearsal({}, {signal, timeoutMs: 3500})
        if (!event) throw new Error("Missing rehearsal status")
        if (!signal.aborted && at === generation.current) display(event)
    }, [planet])
    const [call, reload] = useCall(read)
    useRefresh(!pending && call.state !== "loading", running(event) ? 500 : 2500, reload)

    async function send(order: Order) {
        generation.current++
        setPending(true)
        setNotice({ok: true, text: "", revision: ""})
        try {
            const {event: next} = await planet.controlVoidRehearsal({...order, revision: event?.revision}, {timeoutMs: 3500})
            if (!next) throw new Error("Missing rehearsal status")
            display(next)
            setNotice({ok: true, text: (order.action === "stop" ? changes.stopped : changes[order.action!]) + " at " + clock(next.elapsedMs) + ".", revision: next.revision})
            return next
        } catch (error) {
            // ConfirmAction shows a refusal inline until a new revision replaces it.
            setNotice({ok: false, text: refusal(error), revision: event?.revision ?? ""})
            throw error
        } finally {
            generation.current++
            setPending(false)
            reload()
        }
    }

    return <div className="void-desk">
        <p className="hint">Shared server simulation on Earth 2. Live claims, player balances and season scores stay untouched.</p>
        {call.state === "failed" && <>
            <FailureNotice failure={call} onRetry={reload}/>
            {event && <strong role="alert">Showing the last successful read. Check the connection before acting.</strong>}
        </>}
        {!event && call.state === "loading" && <p role="status">Reading the server…</p>}
        {notice.text && (notice.ok ? notice.revision === event?.revision : notice.revision !== event?.revision) &&
            <div role={notice.ok ? "status" : "alert"} className={notice.ok ? "hint" : "action-refused"}>{notice.text}</div>}
        {event && <div className="void-desk" key={event.revision}>
            {event.invitation && <Invite s={event} playerURL={playerURL}/>}
            {event.phase !== "idle" && <Readout s={event} send={send} pending={pending}/>}
            {running(event) && event.controls && <Power s={event} controls={event.controls} pending={pending} send={send}/>}
            <Group s={event} pending={pending} send={send}/>
            {event.changes.length > 0 && <section className="panel" aria-label="Recent changes">
                <h2>Recent changes</h2>
                <ol className="void-changes">
                    {event.changes.slice().reverse().map((entry, i) => <li key={i}>
                        <time>{clock(entry.elapsedMs)}</time><span>{changes[entry.action] ?? entry.action}</span>
                        <span>{entry.area} tiles</span><b>{entry.effective}%</b>
                    </li>)}
                </ol>
            </section>}
        </div>}
    </div>
}

function Invite({s, playerURL}: {s: VoidRehearsal, playerURL?: string}) {
    const url = playerURL ? playerURL.split("#")[0] + "#" + s.invitation : ""
    const [copied, setCopied] = useState<"ready" | "done" | "manual">("ready")
    const copy = async () => {
        try {
            await navigator.clipboard.writeText(url || s.invitation)
            setCopied("done")
        } catch {
            setCopied("manual")
        }
    }
    return <section className="panel" aria-label="Player invitation">
        <div className="void-row">
            <h2>{s.joined} joined · {s.humanStrikes} human strikes</h2>
            <div className="void-buttons">
                {url && <a href={url} target="_blank" rel="noreferrer">Open player view</a>}
                <button type="button" className="button-small" onClick={copy}>{url ? "Copy link" : "Copy code"}</button>
                {copied !== "ready" && <span className="hint" role="status">
                    {copied === "manual" ? "Select the text and copy it manually." : url ? "Link copied" : "Code copied"}
                </span>}
            </div>
        </div>
        {(!url || copied === "manual") &&
            <input aria-label="Invitation" className="mono" readOnly value={url || s.invitation} onFocus={e => e.currentTarget.select()}/>}
        {!url && <p className="hint">Set VITE_VOID_PLAYER_URL to the hosted practice page to show a shareable link. This code follows the # in its address.</p>}
    </section>
}

type CommandProps = Controls & {label: string, question: string, order: Order, danger?: boolean, disabled?: boolean}
function Command({send, pending, label, order, question, danger, disabled}: CommandProps) {
    return <ConfirmAction key={JSON.stringify(order)} label={label} question={question} tone={danger ? "danger" : undefined}
        disabled={pending || disabled} run={() => send(order)} said={() => null} refusal={refusal}/>
}

function describe(s: VoidRehearsal) {
    if (!running(s)) return "The territory has been released. Only an operator can launch the next event."
    if (s.paused && s.invitation && !s.elapsedMs) return s.players?.scenario === "channel"
        ? "Players can join now. Resume to start the crossing. Attacks open immediately."
        : "Players can join now. Resume to begin the 15-second wave."
    if (s.paused) return "The event clock and all attacks are paused."
    if (s.phase === "eruption") return "Combat opens in " + seconds(s.eruptionLeftMs) + ". Strikes are locked until then." +
        (s.sporeInMs ? " Spore landing in " + seconds(s.sporeInMs) + "." : "") +
        (s.controls?.contain ? " Growth will stop when combat opens." : "")
    if (s.controls?.contain) return "Containment is on. Attacks still count and the Void cannot occupy any new tiles."
    if (s.response === "brake") return "Fast growth. New occupation is blocked for " + seconds(s.responseLeftMs) + "."
    if (s.response === "defend") return "Contraction pauses expansion. Energy income at " + s.effective + "% for " + seconds(s.responseLeftMs) + "."
    if (s.counterattackLeftMs) return "Players can strike. Hearts can repair and reconnect while expansion is on hold."
    if (!s.growthLeft) return "The 30-second growth allowance is spent. It replenishes as the window moves."
    if (!s.controls?.automatic) return "Manual strength. The growth rate limit still applies."
    if (s.readyInMs) return "Corrections are resting for " + seconds(s.readyInMs) + "."
    return "Automatic responses are ready."
}

function tune(c: VoidControls, settings: PartialMessage<VoidControls>): Order {
    return {action: "tune", controls: powerSettings(c, settings)}
}

function Readout({s, ...actions}: {s: VoidRehearsal} & Controls) {
    const c = s.controls
    const {max} = powerLimits(c)
    const change = s.area - s.reference
    const signed = s.reference && running(s) ? (change > 0 ? "+" : "") + change : "–"
    const combatMs = s.players?.scenario === "channel" ? s.elapsedMs : Math.max(0, s.elapsedMs - 15000)
    const span = s.players?.scenario === "channel" ? 30000 : Math.min(30000, combatMs)
    return <section className="panel" aria-label="Live territory">
        <div className="void-row">
            <h2><i className={"void-light " + (s.paused ? "held" : running(s) ? "active" : "")}/>
                {s.paused ? (s.phase === "combat" ? "Combat paused" : "Paused") : phaseNames[s.phase]}{" "}
                <span className="mono muted">{clock(s.phase === "combat" ? combatMs : s.elapsedMs)}</span>
            </h2>
            {running(s) && <div className="void-buttons">
                {c && <>
                    <Command {...actions} label="Max power" disabled={c.strength === max} order={tune(c, {strength: max})}
                        question={"Set base power to " + max + "% now? The growth rate limit stays in force."}/>
                    <Command {...actions} label={c.contain ? "Allow growth" : "Block growth"} order={tune(c, {contain: !c.contain})}
                        question={c.contain ? "Allow expansion at the permitted rate?" : s.phase === "eruption"
                            ? "Block growth after this wave? Pause stops the wave immediately."
                            : "Block new occupation while attacks continue?"}/>
                </>}
                <Command {...actions} label={s.paused ? "Resume" : "Pause"} order={{action: s.paused ? "resume" : "pause"}}
                    question={s.paused ? "Continue from this exact point?" : "Stop the clock and all attacks?"}/>
                <Command {...actions} danger label="End rehearsal" order={{action: "stop"}}
                    question={"Release all simulated territory and end this run?"}/>
            </div>}
        </div>
        <div className="void-explanation" data-response={s.response}>{describe(s)}</div>
        <dl className="void-metrics">
            <div><dt>Occupied</dt><dd>{s.area}</dd></div>
            <div><dt>Change{span && running(s) ? " · " + seconds(span) : ""}</dt><dd>{signed} {s.reference > 0 && running(s) && <small>{(100 * change / s.reference).toFixed(1)}%</small>}</dd></div>
            <div><dt>Hearts</dt><dd>{s.hearts} {s.killed > 0 && <small>−{s.killed} lost</small>}</dd></div>
            <div><dt>Effective power</dt><dd>{s.effective}%</dd></div>
            <div><dt>Clicks / s</dt><dd>{s.power.toFixed(1)}</dd></div>
        </dl>
        <TerritoryChart points={s.samples} opening={s.opening} label="Event time"/>
        <div className="void-row hint">
            <span>Peak {s.peak} · {s.liberated} liberated</span>
            {(s.liveFilaments > 0 || s.pendingFilaments > 0 || s.players?.scenario === "channel") &&
                <span>Sea links · {s.liveFilaments} live · {s.pendingFilaments} pending</span>}
            {s.counterattackLeftMs > 0 ? <strong>Counterattack · {seconds(s.counterattackLeftMs)} left</strong> :
                s.phase === "combat" && <span>30s growth allowance · {s.growthLeft} tiles left</span>}
            <span>{s.clicks ? (s.strikes * 100 / s.clicks).toFixed(1) + "% against the Void" : "No clicks yet"} · {s.clicks} clicks</span>
        </div>
    </section>
}

function Power({s, controls: c, ...actions}: {s: VoidRehearsal, controls: VoidControls} & Controls) {
    const {min, max, step} = powerLimits(c)
    return <section className="panel" aria-label="Live controls">
        <div className="void-row">
            <h2>Base power · {c.strength}%</h2>
            <span className="hint">{c.automatic ? "Automatic" : "Manual"} · {s.defences} {s.defences === 1 ? "defence" : "defences"} · {s.brakes} {s.brakes === 1 ? "brake" : "brakes"}</span>
        </div>
        <div className="void-buttons">
            {[-25, 0, 25].map(by => {
                const strength = step(by)
                return <Command {...actions} key={by} label={by ? (by < 0 ? "Weaken" : "Strengthen") : "Reset power"}
                    disabled={c.strength === strength} order={tune(c, {strength})}
                    question={"Set base power to " + strength + "% now?"}/>
            })}
            <Command {...actions} label={c.automatic ? "Use manual" : "Use automatic"} order={tune(c, {automatic: !c.automatic})}
                question={c.automatic ? "End any active correction and keep the base power?" : "Enable temporary corrections?"}/>
        </div>
        <p className="hint">Weaken and Strengthen adjust power by 25 points, from {min}% to {max}%. Energy income changes on the next beat. Both fronts share a growth allowance of up to 60 tiles per rolling 30 seconds. Total occupation is uncapped.</p>
        <details><summary>Automatic responses</summary>
            <p className="hint">Losing 10% of the area in 30 seconds or a heart in the first 30 seconds raises income by 40%, capped at {max}%. Expansion stops. Mature hearts convert shields on connected outer tiles into energy. A hit costs one energy. At zero, the heart dies. Below half the opening area, defence cannot trigger again.</p>
            <p className="hint">Gaining 6% in 30 seconds blocks new occupation and cuts income by 45%, with a floor of {min}%. Both thresholds use at least the opening area. Each response lasts up to 18 seconds, then rests for 30 seconds.</p>
        </details>
    </section>
}

function Group({s, ...actions}: {s: VoidRehearsal} & Controls) {
    const live = running(s)
    const [players, set] = useState(() => s.players?.clone() ?? new VoidPlayers({...presets[0], seed: 42}))
    const [seed, setSeed] = useState(String(players.seed))
    const validSeed = /^\d{1,9}$/.test(seed)
    const change = (patch: PartialMessage<VoidPlayers>) => set(new VoidPlayers({...players, ...patch}))
    const scenario = players.scenario || "outbreak"
    const channel = scenario === "channel"
    const order = {action: live ? "players" : "start", players: {
        scenario, count: players.count, effort: players.effort, tactics: players.tactics, pattern: players.pattern, seed: Number(seed),
    }}
    const controls = <>
        {!live && <div className="void-buttons">{presets.map(preset =>
            <button type="button" className="button-small" key={preset.name} onClick={() => change(preset)}>{preset.name}</button>)}</div>}
        <div className="fields">
            {!live && <label className="field">Starting point
                <select value={scenario} onChange={e => change({scenario: e.target.value})}>
                    <option value="outbreak">Eruption</option>
                    <option value="channel">Channel crossing</option>
                </select>
            </label>}
            <label className="field">Simulated players · {players.count}
                <input type="range" min="0" max="25" value={players.count} onChange={e => change({count: e.target.valueAsNumber})}/>
            </label>
            <label className="field">Effort · {players.effort}%
                <input type="range" min="0" max="100" step="5" value={players.effort} onChange={e => change({effort: e.target.valueAsNumber})}/>
            </label>
            <label className="field">Targeting
                <select value={players.tactics} onChange={e => change({tactics: e.target.value})}>
                    <option value="mixed">Mixed</option><option value="focused">Hearts first</option><option value="scattered">Scattered</option>
                </select>
            </label>
            <label className="field">Arrival
                <select disabled={live} value={players.pattern} onChange={e => change({pattern: e.target.value})}>
                    <option value="steady">Steady</option><option value="rally">Full banks</option><option value="sessions">Visits</option>
                </select>
            </label>
            <label className="field">Seed
                <input disabled={live} inputMode="numeric" value={seed} onChange={e => setSeed(e.target.value)} aria-invalid={!validSeed}/>
            </label>
        </div>
        {!live && channel && <p className="hint">24 filaments are leaving France. Players can cut the French anchors immediately and either end after landfall. The crossing needs click activity to advance.</p>}
        {!validSeed && <p className="action-refused">Use one to nine digits.</p>}
        <div className="void-buttons">
            <Command {...actions} disabled={!validSeed || live && players.equals(s.players)} order={order}
                label={live ? "Update group" : channel ? "Start crossing" : "Start eruption"}
                question={(live ? "Update the running group to " : channel ? "Start the Channel crossing with " : "Start one 15-second wave with ") +
                    players.count + " simulated players and " + players.effort + "% effort?"}/>
            {!live && <Command {...actions} disabled={!validSeed} order={{...order, action: "prepare"}} label="Invite players"
                question={"Prepare a paused rehearsal with " + players.count + " simulated players and open invitations?"}/>}
        </div>
    </>
    return live
        ? <details className="panel"><summary>Simulated group · {s.players?.count} players · {s.players?.effort}% effort</summary>{controls}</details>
        : <section className="panel" aria-label="Start rehearsal">
            <h2>Launch a shared rehearsal</h2>
            <p className="hint">Start a simulation immediately, or invite people first and resume when ready. Each player gets 60 practice clicks. The server keeps running when you close this tab, for up to six hours of play. A restart clears the run.</p>
            {controls}
        </section>
}
