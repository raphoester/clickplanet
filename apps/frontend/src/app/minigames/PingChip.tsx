import {useEffect, useState} from "react"
import {translator} from "../../i18n/page.ts"
import {PingDisplay, type PingMeter, pingText, qualityOf} from "./ping.ts"
import "./ping.css"

export type Pinger = {keepAlive(): void, readonly meter: PingMeter}

const NUDGE_MS = 250
const SHOW_MS = 500
const COLOURS = {good: "chip-gain", fair: "chip-gold", bad: "chip-loss"} as const

export default function PingChip({pinger, className}: {pinger: Pinger, className: string}) {
    const [ms, setMs] = useState<number>()
    useEffect(() => {
        const display = new PingDisplay()
        const nudge = window.setInterval(() => pinger.keepAlive(), NUDGE_MS)
        const show = window.setInterval(() => setMs(display.update(pinger.meter.read())), SHOW_MS)
        pinger.keepAlive()
        return () => {
            window.clearInterval(nudge)
            window.clearInterval(show)
        }
    }, [pinger])
    if (ms === undefined) return null
    return <span className={`chip ${COLOURS[qualityOf(ms)]} ping-chip ${className}`}>
        <svg width={14} height={14} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2.6} strokeLinecap="round" aria-hidden="true">
            <path d="M5 20v-3"/>
            <path d="M10 20v-7"/>
            <path d="M15 20v-11"/>
            <path d="M20 20v-15"/>
        </svg>
        <span className="ping-chip-value">{pingText(ms, translator())}</span>
    </span>
}
