import {Fragment, useState} from "react"
import {Block, Task} from "../gen/grpc/arbitration/v1/call_pb.ts"
import {GetEvaluationResponse} from "../gen/grpc/arbitration/v1/evaluation_pb.ts"

// Preserve the original text for older formats, fragments and unexpected data.
function raw(text: string) {
    return <pre className="eval-raw">{text}</pre>
}

function flag(text: string) {
    try {
        const {name, capital, flags_in_the_game: flags} = JSON.parse(text.slice(text.indexOf("{")))
        if (typeof name !== "string" || !Number.isFinite(capital?.latitude) || !Number.isFinite(capital?.longitude) ||
            !Array.isArray(flags) || !flags.every(f => typeof f === "string")) return raw(text)
        const matches = flags.filter(f => f.trim().toLowerCase() === name.trim().toLowerCase())
        return <>
            <h4 className="eval-flag-name" dir="auto">{name}</h4>
            <p className="muted">Capital at {capital.latitude}°, {capital.longitude}°</p>
            {matches.length > 0 && <p className="eval-caution">An existing flag uses this name.</p>}
            <details>
                <summary>Names in use at capture ({flags.length})</summary>
                <p>{flags.join(" · ") || "None"}</p>
            </details>
        </>
    } catch { return raw(text) }
}

const CHAT_LINE = /^\[([^\]]+)\] (\d\d:\d\d) (\S+) (REPORTED|REPORTER|P\d+)( \(removed\))?: (.*)$/s
const REPORTED_MESSAGE = /^The message reported: \[([^\]]+)\]\.$/
const GIF_CAPTION = /^The GIF of \[([^\]]+)\]:$/

function chatLine(row: RegExpExecArray, gif: Block | undefined, reported: boolean, label?: string) {
    const [, , at, room, who, removed, message] = row
    return <div className={reported ? "eval-line eval-target" : "eval-line"}>
        <small className="muted">{label && label + " · "}{at} UTC · {room} · {who}{removed}</small>
        {gif ? media(gif) : <div dir="auto">{message}</div>}
    </div>
}

// The text names the reported message by its id alone: the message itself is shown in that line's place.
function transcript(text: string, gifs: Map<string, Block>) {
    const lines = text.split("\n")
    const header = lines.find(line => REPORTED_MESSAGE.test(line))
    const target = header && REPORTED_MESSAGE.exec(header)?.[1]
    const rows = lines.map(line => CHAT_LINE.exec(line))
    const reported = rows.find(row => row?.[1] === target)
    return <div className="eval-chat">{lines.map((line, i) => {
        const row = rows[i]
        if (row) {
            const isTarget = row[1] === target
            return <Fragment key={i}>{chatLine(row, gifs.get(row[1]), isTarget, isTarget ? "Reported message" : undefined)}</Fragment>
        }
        if (reported && line === header) {
            return <div key={i} className="eval-reported">{chatLine(reported, gifs.get(reported[1]), true, "Reported message")}</div>
        }
        return line && <p key={i} className="eval-context">{line}</p>
    })}</div>
}

// The judge is sent each GIF after the text, under a caption with its message's id: each is shown in its message.
function chatBlocks(blocks: Block[]) {
    const gifs = new Map<string, Block>()
    const placeholders = new Set<string>()
    const rest: Block[] = []
    for (let i = 0; i < blocks.length; i++) {
        const {kind} = blocks[i]
        const id = kind.case === "text" ? GIF_CAPTION.exec(kind.value)?.[1] : undefined
        const next = blocks[i + 1]?.kind.case
        if (id && placeholders.delete(id) && (next === "pictureLink" || next === "picture")) {
            gifs.set(id, blocks[++i])
            continue
        }
        rest.push(blocks[i])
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

export function Activity({text}: {text: string}) {
    try {
        const {window_hours: hours, accounts, pairs} = JSON.parse(text) as {window_hours: number, accounts: Account[], pairs?: Pair[]}
        if (!Number.isFinite(hours) || !Array.isArray(accounts)) return raw(text)
        return <>
            <p><strong>A1</strong> is the reported account. The activity window covers {hours} hours.</p>
            <div className="eval-scroll">
                <table>
                    <caption>Accounts in the same network group</caption>
                    <thead><tr><th>Label</th><th>Takes</th><th>Active (s)</th><th>Networks</th><th>Age (h)</th></tr></thead>
                    <tbody>{accounts.map(a => <tr key={a.label}>
                        <th>{a.label}</th><td>{a.takes}</td><td>{a.active_seconds}</td><td>{a.networks}</td><td>{a.age_hours ?? "—"}</td>
                    </tr>)}</tbody>
                </table>
                {pairs?.length ? <table>
                    <caption>Overlap and handovers with A1</caption>
                    <thead><tr><th>Pair</th><th>Shared (s)</th><th>Expected (s)</th><th>Switches under 60s</th><th>Shortest gaps (s)</th></tr></thead>
                    <tbody>{pairs.map(p => <tr key={p.first + p.second}>
                        <th>{p.first} / {p.second}</th><td>{p.shared_seconds}</td><td>{p.chance_seconds.toFixed(2)}</td>
                        <td>{p.switches_under_60s}</td><td>{p.shortest_gaps_seconds?.join(", ") || "—"}</td>
                    </tr>)}</tbody>
                </table> : <p>No other active account was captured.</p>}
            </div>
            <p className="muted">Expected overlap assumes independent play. A shared network alone proves nothing.</p>
        </>
    } catch { return raw(text) }
}

function Picture({src}: {src: string}) {
    const [failed, setFailed] = useState(false)
    return failed ? <p className="eval-caution">Picture unavailable. Set this case aside if it affects the decision.</p>
        : <img className="eval-picture" alt="Captured evidence" src={src} referrerPolicy="no-referrer" onError={() => setFailed(true)}/>
}

function media(block: Block) {
    const {kind} = block
    if (kind.case === "picture" && /^image\/(png|jpeg|webp|gif)$/.test(kind.value.mediaType)) {
        const chunks = []
        const bytes = kind.value.data
        for (let i = 0; i < bytes.length; i += 8192) chunks.push(String.fromCharCode(...bytes.subarray(i, i + 8192)))
        return <Picture src={"data:" + kind.value.mediaType + ";base64," + btoa(chunks.join(""))}/>
    }
    if (kind.case === "pictureLink" && /^https:\/\/static[12]?\.klipy\.com\//.test(kind.value.url)) {
        return <Picture src={kind.value.url}/>
    }
    return <p className="eval-caution">This picture cannot be displayed.</p>
}

export function Evidence({review}: {review: GetEvaluationResponse}) {
    const blocks = review.evidence?.blocks ?? []
    const {gifs, rest} = review.task === Task.CHAT_REPORT ? chatBlocks(blocks) : {gifs: new Map<string, Block>(), rest: blocks}
    return <div className="eval-evidence">
        {review.summary && <p className="eval-summary">{review.summary}</p>}
        {review.task === Task.CHAT_REPORT && !review.item?.hasContext &&
            <p className="eval-caution">The prior history was not captured. Only the decision to act can be assessed.</p>}
        {rest.map((block, i) => {
            const {kind} = block
            return <div key={i}>
                {kind.case !== "text" ? media(block)
                    : review.task === Task.FLAG_SUBMISSION ? flag(kind.value)
                        : review.task === Task.CHEATING_REPORT ? <Activity text={kind.value}/> : transcript(kind.value, gifs)}
            </div>
        })}
    </div>
}
