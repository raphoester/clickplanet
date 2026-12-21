import {Fragment, ReactNode, useCallback, useState} from "react"
import {Decisions} from "../clients.ts"
import {GetDecisionResponse, ShownBlock} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {useCall} from "../useCall.ts"

// Preserve the original text for older formats, fragments and unexpected data.
function raw(text: string) {
    return <pre className="evidence-raw">{text}</pre>
}

function flag(text: string) {
    try {
        const {name, capital, flags_in_the_game: flags} = JSON.parse(text.slice(text.indexOf("{")))
        if (typeof name !== "string" || !Number.isFinite(capital?.latitude) || !Number.isFinite(capital?.longitude) ||
            !Array.isArray(flags) || !flags.every(f => typeof f === "string")) return raw(text)
        const matches = flags.filter(f => f.trim().toLowerCase() === name.trim().toLowerCase())
        return <>
            <h4 className="evidence-flag-name" dir="auto">{name}</h4>
            <p className="muted">Capital at {capital.latitude}°, {capital.longitude}°</p>
            {matches.length > 0 && <p className="evidence-caution">An existing flag uses this name.</p>}
            <details>
                <summary>Names in use at capture ({flags.length})</summary>
                <p>{flags.join(" · ") || "None"}</p>
            </details>
        </>
    } catch { return raw(text) }
}

// Older captures give the time alone, without the day.
const CHAT_LINE = /^\[([^\]]+)\] ((?:[A-Z][a-z]{2} \d{1,2} )?\d\d:\d\d) (\S+) (REPORTED|REPORTER|P\d+)( \(removed\))?: (.*)$/s
const REPORTED_MESSAGE = /^The message reported: \[([^\]]+)\]\.$/
const GIF_CAPTION = /^The GIF of \[([^\]]+)\]:$/

function chatLine(row: RegExpExecArray, gif: ReactNode, reported: boolean) {
    const [, , at, room, who, removed, message] = row
    return <div className={"evidence-line" + (reported ? " evidence-target" : "") + (removed ? " evidence-removed" : "")}>
        <small className="muted">
            {at} UTC · {room} · {reported ? "Reported message" : who}{removed && " · removed"}
        </small>
        {gif ?? <div dir="auto">{message}</div>}
    </div>
}

// Mark the reported line in its conversation, keeping the surrounding messages in order.
function transcript(text: string, gifs: Map<string, ReactNode>) {
    const lines = text.split("\n")
    const header = lines.find(line => REPORTED_MESSAGE.test(line))
    const target = header && REPORTED_MESSAGE.exec(header)?.[1]
    const rows = lines.map(line => CHAT_LINE.exec(line))
    const reported = rows.find(row => row?.[1] === target)
    return <div className="evidence-chat">{lines.map((line, i) => {
        const row = rows[i]
        if (row) {
            return <Fragment key={i}>{chatLine(row, gifs.get(row[1]), row[1] === target)}</Fragment>
        }
        if (reported && line === header) return null
        return line && <p key={i} className="evidence-context">{line}</p>
    })}</div>
}

// The judge is sent each GIF after the text, under a caption with its message's id: each is shown in its message.
function chatBlocks(blocks: ShownBlock[], media: (i: number) => ReactNode) {
    const gifs = new Map<string, ReactNode>()
    const placeholders = new Set<string>()
    const rest: number[] = []
    for (let i = 0; i < blocks.length; i++) {
        const {kind} = blocks[i]
        const id = kind.case === "text" ? GIF_CAPTION.exec(kind.value)?.[1] : undefined
        const next = blocks[i + 1]?.kind.case
        if (id && placeholders.delete(id) && (next === "pictureLink" || next === "picture")) {
            gifs.set(id, media(++i))
            continue
        }
        rest.push(i)
        if (kind.case === "text") {
            for (const line of kind.value.split("\n")) {
                const row = CHAT_LINE.exec(line)
                if (row?.[6] === "[GIF, shown below]") placeholders.add(row[1])
            }
        }
    }
    return {gifs, rest}
}

type Account = {label: string, active_seconds: number, takes: number, networks: number, age_hours?: number}
type Pair = {first: string, second: string, shared_seconds: number, chance_seconds: number, switches_under_60s: number, shortest_gaps_seconds: number[] | null}

function activity(text: string) {
    try {
        const {window_hours: hours, accounts, pairs} = JSON.parse(text) as {window_hours: number, accounts: Account[], pairs?: Pair[]}
        if (!Number.isFinite(hours) || !Array.isArray(accounts)) return raw(text)
        return <>
            <strong>Activity over {hours} hours</strong>
            {accounts.map(a => <p key={a.label}>
                <strong>{a.label}{a.label === "A1" && " (reported)"}</strong> · {a.takes} takes · {a.active_seconds}s active
                {" · "}{a.networks} {a.networks === 1 ? "network" : "networks"}{a.age_hours != null && <> · {a.age_hours}h old</>}
            </p>)}
            {pairs?.map(p => <p key={p.first + p.second}>
                <strong>{p.first} / {p.second}</strong> · {p.shared_seconds}s together · {p.chance_seconds.toFixed(2)}s expected
                <br/>{p.switches_under_60s} switches under 60s
                {!!p.shortest_gaps_seconds?.length && <> · shortest gaps (s) {p.shortest_gaps_seconds.join(", ")}</>}
            </p>)}
        </>
    } catch { return raw(text) }
}

function Picture({src}: {src: string}) {
    const [failed, setFailed] = useState(false)
    return failed ? <p>Picture unavailable</p>
        : <img className="evidence-picture" alt="Captured evidence" src={src} referrerPolicy="no-referrer" onError={() => setFailed(true)}/>
}

type PictureProps = {decisions: Decisions, decisionId: string, position: number}

function SavedPicture({decisions, decisionId, position}: PictureProps) {
    const read = useCallback(async (signal: AbortSignal) => {
        const {picture} = await decisions.getDecisionPicture({decisionId, position}, {signal})
        if (!picture || !/^image\/(png|jpeg|webp|gif)$/.test(picture.mediaType)) return
        const chunks = []
        const bytes = picture.data
        for (let i = 0; i < bytes.length; i += 8192) chunks.push(String.fromCharCode(...bytes.subarray(i, i + 8192)))
        return "data:" + picture.mediaType + ";base64," + btoa(chunks.join(""))
    }, [decisions, decisionId, position])
    const [call, retry] = useCall(read)
    if (call.state === "loading") return <span className="muted">Loading picture…</span>
    if (call.state === "failed") return <button type="button" className="button-small" onClick={retry}>Retry picture</button>
    return call.value ? <Picture src={call.value}/> : <p>Picture unavailable</p>
}

type Props = {decision: GetDecisionResponse, decisions: Decisions}

export function Evidence({decision, decisions}: Props) {
    const {content, facts} = decision
    if (!facts) return null
    const media = (position: number) => {
        const {kind} = content[position]
        if (kind.case === "picture") return <SavedPicture decisions={decisions} decisionId={facts.decisionId} position={position}/>
        if (kind.case === "pictureLink" && /^https:\/\/static[12]?\.klipy\.com\//.test(kind.value.url)) {
            return <Picture src={kind.value.url}/>
        }
        return <p>Picture unavailable</p>
    }
    const chat = facts.taskName === "chat.report" ? chatBlocks(content, media) : undefined
    return <div className="evidence">
        {(chat?.rest ?? content.map((_, i) => i)).map(i => {
            const {kind} = content[i]
            return <div key={i} className={kind.case === "text" ? "evidence-text" : "evidence-media"}>
                {kind.case !== "text" ? media(i)
                    : facts.taskName === "flags.submission" ? flag(kind.value)
                        : facts.taskName === "antibot.cheating_report" ? activity(kind.value)
                            : chat ? transcript(kind.value, chat.gifs) : raw(kind.value)}
            </div>
        })}
    </div>
}

function parsed(text: string): unknown {
    try { return JSON.parse(text) } catch { return text }
}

export function Formatted({text}: {text: string}) {
    const value = parsed(text)
    return <pre>{typeof value === "string" ? value : JSON.stringify(value, null, 2)}</pre>
}

// A live answer is the provider's whole reply. A reconstructed one can hold the verdict directly.
function answers(text: string): unknown[] {
    const value = parsed(text)
    if (value && typeof value === "object" && "content" in value && Array.isArray(value.content)) {
        const blocks = value.content.filter(part => part?.type === "text" && typeof part.text === "string")
        if (blocks.length) return blocks.map(part => parsed(part.text))
    }
    return [value]
}

export function Answer({decision}: {decision: GetDecisionResponse}) {
    const lines = new Map<string, string>()
    if (decision.facts?.taskName === "chat.report") {
        for (const {kind} of decision.content) {
            if (kind.case !== "text") continue
            for (const line of kind.value.split("\n")) {
                const row = CHAT_LINE.exec(line)
                if (row) lines.set(row[1], row[6])
            }
        }
    }
    return <>{answers(decision.answer).map((value, i) => {
        if (typeof value === "string") return <p className="text" key={i}>{value}</p>
        if (!value || Array.isArray(value) || typeof value !== "object") return <Fragment key={i}>{raw(JSON.stringify(value))}</Fragment>
        if ("answer" in value && typeof value.answer === "string" && Object.keys(value).length === 1) {
            return <p className="text" key={i}>{value.answer}</p>
        }
        return <dl key={i} className="answer">
            {Object.entries(value).map(([field, part]) => {
                if (part === "" || part == null) return null
                if (field === "offending" && Array.isArray(part) && lines.size) {
                    return <div key={field}><dt>Flagged messages</dt><dd>
                        {part.length === 0 ? "None" : part.map((id, i) => <q key={i}>{lines.get(id) ?? "Message unavailable"}</q>)}
                    </dd></div>
                }
                return <div key={field}>
                    <dt>{field.replaceAll("_", " ")}</dt>
                    <dd dir="auto">{typeof part === "string" ? part : typeof part === "boolean" ? part ? "Yes" : "No" : JSON.stringify(part, null, 2)}</dd>
                </div>
            })}
        </dl>
    })}</>
}
