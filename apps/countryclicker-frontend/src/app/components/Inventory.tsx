import type {ReactNode} from "react"
import {CHARGE_KINDS, type ChargeKind, type Charges} from "../../domain/match.ts"

// ClickPlanet's inventory bar (Inventory, with BonusIcon's drawings), trimmed to the four charges a box holds: a square
// with no word in it each, its count in a pill on its corner. A press switches spread or enclose on for the next
// clicks, aims the virus or the bomb, or puts it away. One at a time.
export function Inventory({charges, armed, onToggle}: {charges: Charges, armed: ChargeKind | undefined, onToggle: (kind: ChargeKind) => void}) {
    return (
        <div className="hud-slots">
            {CHARGE_KINDS.map((kind) => (
                <ChargeSlot key={kind} kind={kind} count={charges[kind]} on={armed === kind} onToggle={() => onToggle(kind)}/>
            ))}
        </div>
    )
}

const NAMES: Record<ChargeKind, string> = {spread: "Spread", enclose: "Enclose", virus: "Virus", bomb: "Bomb"}

function ChargeSlot({kind, count, on, onToggle}: {kind: ChargeKind, count: number, on: boolean, onToggle: () => void}) {
    const state = on ? "On" : count === 0 ? "Empty" : "Ready"
    return (
        <button
            className={`inventory-slot inventory-slot--${kind} panel-box${on ? " inventory-slot--on" : ""}${count === 0 ? " inventory-slot--empty" : ""}`}
            aria-label={`${NAMES[kind]}: ${count}, ${state}`}
            aria-pressed={on}
            disabled={count === 0 && !on}
            onClick={onToggle}
        >
            <span className="inventory-box">
                <svg className="bonus-icon" viewBox="0 0 48 48" aria-hidden="true">{DRAWINGS[kind]}</svg>
            </span>
            <span className="inventory-count">{count}</span>
        </button>
    )
}

function hexagon(cx: number, cy: number, r: number): string {
    return Array.from({length: 6}, (_, i) => {
        const angle = Math.PI / 6 + i * Math.PI / 3
        return `${(cx + r * Math.cos(angle)).toFixed(2)},${(cy + r * Math.sin(angle)).toFixed(2)}`
    }).join(" ")
}

function around(cx: number, cy: number, distance: number, count: number): [number, number][] {
    return Array.from({length: count}, (_, i) => {
        const angle = i * 2 * Math.PI / count
        return [cx + distance * Math.cos(angle), cy + distance * Math.sin(angle)]
    })
}

const DRAWINGS: Record<ChargeKind, ReactNode> = {
    spread: <>
        {around(24, 24, 15.5, 6).map(([x, y]) =>
            <polygon key={`${x},${y}`} className="bonus-icon-ink bonus-icon-ink--soft" points={hexagon(x, y, 6.5)}/>)}
        <polygon className="bonus-icon-ink" points={hexagon(24, 24, 9)}/>
    </>,

    enclose: <>
        <polygon className="bonus-icon-ink bonus-icon-ink--soft" points={hexagon(24, 24, 11)}/>
        {around(24, 24, 17.5, 12).map(([x, y]) =>
            <polygon key={`${x},${y}`} className="bonus-icon-ink" points={hexagon(x, y, 3.9)}/>)}
        <polygon className="bonus-icon-spark" points="24,18 25.5,22.5 30,24 25.5,25.5 24,30 22.5,25.5 18,24 22.5,22.5"/>
    </>,

    virus: <>
        {around(24, 24, 1, 8).map(([x, y]) =>
            <line key={`${x},${y}`} className="bonus-icon-fuse"
                  x1={24 + 10 * (x - 24)} y1={24 + 10 * (y - 24)} x2={24 + 17 * (x - 24)} y2={24 + 17 * (y - 24)}/>)}
        {around(24, 24, 18, 8).map(([x, y]) =>
            <circle key={`${x},${y}`} className="bonus-icon-ink" cx={x} cy={y} r={3.4}/>)}
        <circle className="bonus-icon-ink" cx={24} cy={24} r={11.5}/>
        <circle className="bonus-icon-ink bonus-icon-ink--soft" cx={20} cy={21} r={3.2}/>
        <circle className="bonus-icon-ink bonus-icon-ink--soft" cx={28.5} cy={26} r={2.4}/>
        <circle className="bonus-icon-ink bonus-icon-ink--soft" cx={22} cy={29.5} r={1.8}/>
    </>,

    bomb: <>
        <path className="bonus-icon-fuse" d="M32 14 Q34 5 40 8"/>
        <rect className="bonus-icon-dark" x="27" y="11" width="9" height="8" rx="1.5" transform="rotate(40 31.5 15)"/>
        <circle className="bonus-icon-dark" cx="22" cy="29" r="14"/>
        <path className="bonus-icon-shine" d="M13 27 A 9 9 0 0 1 20 20"/>
        <polygon className="bonus-icon-spark" points="41,2 42.6,6.4 47,8 42.6,9.6 41,14 39.4,9.6 35,8 39.4,6.4"/>
    </>,
}
