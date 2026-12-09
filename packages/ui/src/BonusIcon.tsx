import type {ReactNode} from "react"
import "./BonusIcon.css"

export type BonusKind = "refill" | "spreadClicks" | "bomb" | "encloseClicks" | "virus" | "mine" | "trap" | "rally" | "shields"

export default function BonusIcon({kind}: { kind: BonusKind }) {
    return <svg className="bonus-icon" viewBox="0 0 48 48" aria-hidden="true">
        {DRAWINGS[kind]}
    </svg>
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

const DRAWINGS: Record<BonusKind, ReactNode> = {
    refill: <>
        <path className="bonus-icon-line" d="M7 14 H37 V34 H7 Z"/>
        <path className="bonus-icon-ink" d="M37 20 H42 V28 H37 Z"/>
        <path className="bonus-icon-ink" d="M11 18 H17 V30 H11 Z M19 18 H25 V30 H19 Z M27 18 H33 V30 H27 Z"/>
    </>,

    spreadClicks: <>
        {around(24, 24, 15.5, 6).map(([x, y]) =>
            <polygon key={`${x},${y}`} className="bonus-icon-ink bonus-icon-ink--soft"
                     points={hexagon(x, y, 6.5)}/>)}
        <polygon className="bonus-icon-ink" points={hexagon(24, 24, 9)}/>
    </>,

    bomb: <>
        <path className="bonus-icon-fuse" d="M32 14 Q34 5 40 8"/>
        <rect className="bonus-icon-dark" x="27" y="11" width="9" height="8" rx="1.5"
              transform="rotate(40 31.5 15)"/>
        <circle className="bonus-icon-dark" cx="22" cy="29" r="14"/>
        <path className="bonus-icon-shine" d="M13 27 A 9 9 0 0 1 20 20"/>
        <polygon className="bonus-icon-spark"
                 points="41,2 42.6,6.4 47,8 42.6,9.6 41,14 39.4,9.6 35,8 39.4,6.4"/>
    </>,

    encloseClicks: <>
        <polygon className="bonus-icon-ink bonus-icon-ink--soft" points={hexagon(24, 24, 11)}/>
        {around(24, 24, 17.5, 12).map(([x, y]) =>
            <polygon key={`${x},${y}`} className="bonus-icon-ink" points={hexagon(x, y, 3.9)}/>)}
        <polygon className="bonus-icon-spark"
                 points="24,18 25.5,22.5 30,24 25.5,25.5 24,30 22.5,25.5 18,24 22.5,22.5"/>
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

    mine: <>
        <path className="bonus-icon-fuse" d="M24 18 V9 M14 22 L8.5 16 M34 22 L39.5 16"/>
        <circle className="bonus-icon-dark" cx="24" cy="9" r="2.5"/>
        <circle className="bonus-icon-dark" cx="8.5" cy="16" r="2.5"/>
        <circle className="bonus-icon-dark" cx="39.5" cy="16" r="2.5"/>
        <path className="bonus-icon-dark" d="M9 32 A 15 13 0 0 1 39 32 Z"/>
        <rect className="bonus-icon-dark" x="6" y="31" width="36" height="7" rx="3.5"/>
        <path className="bonus-icon-shine" d="M15 28 A 9 8 0 0 1 21 22"/>
        <circle className="bonus-icon-spark" cx="24" cy="26" r="3.5"/>
    </>,

    trap: <>
        <circle className="bonus-icon-ink" cx={24} cy={24} r={16}/>
        <circle className="bonus-icon-dark" cx={24} cy={24} r={9.5}/>
        {around(24, 24, 9.5, 10).map(([x, y]) =>
            <path key={`${x},${y}`} className="bonus-icon-ink"
                  d={`M${24 + 1.5 * (x - 24) / 9.5 * 2.2 + (y - 24) / 9.5 * 2.2} ${24 + 1.5 * (y - 24) / 9.5 * 2.2 - (x - 24) / 9.5 * 2.2}`
                      + ` L${24 + (x - 24) * 0.5} ${24 + (y - 24) * 0.5}`
                      + ` L${24 + 1.5 * (x - 24) / 9.5 * 2.2 - (y - 24) / 9.5 * 2.2} ${24 + 1.5 * (y - 24) / 9.5 * 2.2 + (x - 24) / 9.5 * 2.2} Z`}/>)}
        <rect className="bonus-icon-dark" x={3} y={20.5} width={7} height={7} rx={1.5}/>
        <rect className="bonus-icon-dark" x={38} y={20.5} width={7} height={7} rx={1.5}/>
        <circle className="bonus-icon-spark" cx={24} cy={24} r={3.5}/>
    </>,

    rally: <>
        <ellipse className="bonus-icon-line" cx={24} cy={38} rx={17} ry={5.5}/>
        <path className="bonus-icon-fuse" d="M18 38 V6"/>
        <path className="bonus-icon-ink" d="M18 7 L39 13.5 L18 20 Z"/>
        <circle className="bonus-icon-spark" cx={18} cy={38} r={3}/>
    </>,

    shields: <>
        <path className="bonus-icon-ink" d="M24 5 L39 10 V22 C39 32 32 39 24 43 C16 39 9 32 9 22 V10 Z"/>
        <path className="bonus-icon-ink bonus-icon-ink--soft" d="M24 11 L33 14 V22 C33 28 29 33 24 36 Z"/>
        <polygon className="bonus-icon-spark"
                 points="24,16 26,21.5 31.5,23.5 26,25.5 24,31 22,25.5 16.5,23.5 22,21.5"/>
    </>,
}
