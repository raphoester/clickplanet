const clock = (ms: number) => Math.floor(ms / 60000) + ":" + String(Math.floor(ms / 1000) % 60).padStart(2, "0")

export function TerritoryChart({points, opening = 0, label}: {
    points: readonly {elapsedMs: number, area: number}[], opening?: number, label: string,
}) {
    if (points.length < 2) return null
    const from = points[0].elapsedMs, to = points[points.length - 1].elapsedMs
    const areas = points.map(p => p.area)
    if (opening) areas.push(opening)
    const min = Math.max(0, Math.floor((Math.min(...areas) - 10) / 25) * 25)
    const max = Math.ceil((Math.max(...areas) + 10) / 25) * 25
    const x = (ms: number) => 1000 * (ms - from) / Math.max(1, to - from)
    const y = (area: number) => 150 - (area - min) / (max - min) * 140
    const line = points.map(({elapsedMs, area}) => x(elapsedMs) + "," + y(area)).join(" ")
    return <figure className="void-chart">
        <figcaption className="void-row hint">
            <span>Occupied tiles · {label} {clock(from)} to {clock(to)}</span>
            {opening > 0 && <span>Dashed line · {opening} at first contact</span>}
        </figcaption>
        <div>
            <div className="void-axis"><span>{max}</span><span>{min}</span></div>
            <svg viewBox="0 0 1000 160" preserveAspectRatio="none" role="img"
                 aria-label={"From " + points[0].area + " to " + points[points.length - 1].area + " occupied tiles"}>
                {[10, 80, 150].map(level => <path key={level} d={"M0 " + level + "h1000"} stroke="var(--line)"/>)}
                <polygon points={"0,150 " + line + " 1000,150"} fill="currentColor" opacity=".1"/>
                {opening > 0 && <path d={"M0 " + y(opening) + "h1000"} stroke="var(--muted)" strokeDasharray="6 5"/>}
                <polyline points={line} fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinejoin="round" vectorEffect="non-scaling-stroke"/>
            </svg>
        </div>
    </figure>
}
