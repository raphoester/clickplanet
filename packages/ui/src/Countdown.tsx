import {CRITICAL_SECONDS, FINAL_SECONDS, type MatchClock, secondsLeft} from "./matchClock.ts"
import "./Countdown.css"

const ticks = Array.from({length: FINAL_SECONDS}, (_, i) => i)

type Props = MatchClock & {
    numbers: {number(value: number, options?: Intl.NumberFormatOptions): string}
}

export default function Countdown(props: Props) {
    const {elapsed, numbers} = props
    const left = secondsLeft(props)
    const clock = numbers.number(Math.floor(left / 60)) + ":" + numbers.number(left % 60, {minimumIntegerDigits: 2})
    if (elapsed < 0 || left > FINAL_SECONDS || left === 0) return <>
        <div className="countdown-clock display" role="timer" dir="ltr"><span>{clock}</span></div>
        {elapsed < 0 && <div className="countdown-start display" dir="ltr"><span>{numbers.number(Math.ceil(-elapsed))}</span></div>}
    </>

    const critical = left <= CRITICAL_SECONDS
    return <>
        <div key={left} aria-hidden="true" className="countdown-time-edge" style={{opacity: 0.26 + (FINAL_SECONDS - left) * 0.05}}/>
        <div className="countdown-clock display countdown-dial" data-critical={critical} role="timer" aria-label={clock} dir="ltr">
            <svg viewBox="-36 -36 72 72" aria-hidden="true" className="countdown-dial-face">
                {ticks.map(i => <path key={i} d="M1.3 -31 A31 31 0 0 1 17.2 -25.8"
                    transform={`rotate(${i * 36})`} stroke={i < left ? "var(--gold)" : "color-mix(in srgb, var(--threat-shade) 70%, var(--ink))"} strokeWidth="4.5" fill="none"/>)}
                {critical && [-1, 1].map(side => <g key={side} transform={`scale(${side} 1)`}
                    stroke="var(--ink)" strokeWidth="3" strokeLinejoin="round">
                    <path d="M39 -6 L62 -12 L55 1 L39 3Z" fill="var(--gold)"/>
                    <path d="M38 5 L54 4 L47 13 L36 12Z" fill="var(--pumpkin)"/>
                </g>)}
            </svg>
            <span key={left} className="countdown-dial-number" data-double={left >= 10}>{numbers.number(left)}</span>
        </div>
    </>
}
