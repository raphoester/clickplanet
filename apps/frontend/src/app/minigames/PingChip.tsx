import {useEffect, useState} from "react"
import {translator} from "../../i18n/page.ts"
import {barsOf, keepAliveOnScreen, PingDisplay, type PingMeter, pingText, qualityOf} from "./ping.ts"
import "./ping.css"

export type Pinger = {keepAlive(): void, readonly meter: PingMeter}

const NUDGE_MS = 250
const SHOW_MS = 500
const BARS = [3, 7, 11, 15]
const WIDEST = [888, 8_800]

export default function PingChip({pinger, idleCalls, className}: {pinger: Pinger, idleCalls: boolean, className: string}) {
    const [ms, setMs] = useState<number>()
    useEffect(() => {
        const display = new PingDisplay()
        const nudge = idleCalls ? window.setInterval(() => keepAliveOnScreen(pinger), NUDGE_MS) : undefined
        const show = window.setInterval(() => setMs(display.update(pinger.meter.read())), SHOW_MS)
        if (idleCalls) keepAliveOnScreen(pinger)
        return () => {
            window.clearInterval(nudge)
            window.clearInterval(show)
        }
    }, [pinger, idleCalls])
    if (ms === undefined) return null
    const lit = barsOf(ms)
    return <span className={`ping-chip ${className}`} data-quality={qualityOf(ms)}>
        <svg className="ping-chip-bars" width={12} height={12} viewBox="0 0 24 24" fill="none" strokeWidth={3.4} strokeLinecap="round" aria-hidden="true">
            {BARS.map((height, k) => <path key={k} d={`M${4 + k * 5.4} 20v-${height}`} className={k < lit ? "on" : undefined}/>)}
        </svg>
        <span className="ping-chip-value">
            {WIDEST.map((wide) => <span key={wide} className="ping-chip-sizer" aria-hidden="true">{pingText(wide, translator())}</span>)}
            <span>{pingText(ms, translator())}</span>
        </span>
    </span>
}
