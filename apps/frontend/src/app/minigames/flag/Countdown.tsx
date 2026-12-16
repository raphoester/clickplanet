import "./countdown.css"

const ticks = Array.from({length: 10}, (_, i) => i)

export default function Countdown({left, clock}: {left: number, clock: string}) {
    if (left > 10 || left <= 0) return <div className="fc-clock display" role="timer" dir="ltr">{clock}</div>

    // Keep the translator's digits, including in locales which use directional marks.
    const seconds = clock.match(/\p{Nd}/gu)?.slice(-String(left).length).join("") ?? clock
    const critical = left <= 3
    return <>
        <div key={left} aria-hidden="true" className="fc-time-edge" style={{opacity: 0.26 + (10 - left) * 0.05}}/>
        <div className="fc-clock display fc-dial" data-critical={critical} role="timer" aria-label={clock} dir="ltr">
            <svg viewBox="-36 -36 72 72" aria-hidden="true" className="fc-dial-face">
                {ticks.map(i => <path key={i} d="M1.3 -31 A31 31 0 0 1 17.2 -25.8"
                    transform={`rotate(${i * 36})`} stroke={i < left ? "var(--gold)" : "color-mix(in srgb, var(--threat-shade) 70%, var(--ink))"} strokeWidth="4.5" fill="none"/>)}
                {critical && [-1, 1].map(side => <g key={side} transform={`scale(${side} 1)`}
                    stroke="var(--ink)" strokeWidth="3" strokeLinejoin="round">
                    <path d="M39 -6 L62 -12 L55 1 L39 3Z" fill="var(--gold)"/>
                    <path d="M38 5 L54 4 L47 13 L36 12Z" fill="var(--pumpkin)"/>
                </g>)}
            </svg>
            <span key={left} className="fc-dial-number" data-double={left === 10}>{seconds}</span>
        </div>
    </>
}
