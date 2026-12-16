import {useEffect, useState} from "react"
import {netStats, reportLines, reportText, type NetReport} from "./netStats.ts"
import "./netPanel.css"

const REFRESH_MS = 1_000

type Copied = "idle" | "copied" | "failed"

export default function NetPanel({game}: {game: string}) {
    const [report, setReport] = useState<NetReport>(() => netStats.report())
    const [copied, setCopied] = useState<Copied>("idle")

    useEffect(() => {
        netStats.reset()
        let frame = 0
        const onFrame = (now: number) => {
            netStats.frame(now)
            frame = requestAnimationFrame(onFrame)
        }
        frame = requestAnimationFrame(onFrame)
        const timer = window.setInterval(() => setReport(netStats.report()), REFRESH_MS)
        return () => {
            cancelAnimationFrame(frame)
            window.clearInterval(timer)
        }
    }, [])

    const copy = () => {
        const text = reportText(netStats.report(), game, new Date())
        const told = (done: boolean) => {
            setCopied(done ? "copied" : "failed")
            window.setTimeout(() => setCopied("idle"), 1_500)
        }
        if (!navigator.clipboard) {
            told(copyBySelection(text))
            return
        }
        navigator.clipboard.writeText(text).then(() => told(true), () => told(copyBySelection(text)))
    }

    return <div className="net-panel">
        <div className="net-panel-head">
            <span>net {game} · {Math.round(report.seconds)} s</span>
            <button type="button" className="net-panel-copy" onClick={copy}>{copied === "copied" ? "Copied" : copied === "failed" ? "Copy failed" : "Copy"}</button>
        </div>
        {reportLines(report).map((line) => <div key={line.slice(0, 10)}>{line}</div>)}
    </div>
}

function copyBySelection(text: string): boolean {
    const area = document.createElement("textarea")
    area.value = text
    area.setAttribute("readonly", "")
    area.style.position = "fixed"
    area.style.opacity = "0"
    document.body.appendChild(area)
    area.select()
    try {
        return document.execCommand("copy")
    } catch {
        return false
    } finally {
        area.remove()
    }
}
