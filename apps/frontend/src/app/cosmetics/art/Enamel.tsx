import type {ReactNode} from "react"
import "./Enamel.css"

// Keep paint servers inside each illustration. A shop tray, a preview and the equipped piece can all be visible.
export function Enamel({id}: {id: string}) {
    return <defs>
        <linearGradient id={id + "-metal"} x2=".18" y2="1">
            <stop stopColor="var(--art-lit)"/>
            <stop offset=".13" stopColor="var(--text)"/>
            <stop offset=".22" stopColor="var(--art-rim)"/>
            <stop offset=".46" stopColor="var(--art-edge)"/>
            <stop offset=".51" stopColor="var(--art-lit)"/>
            <stop offset=".7" stopColor="var(--art-rim)"/>
            <stop offset=".91" stopColor="var(--art-edge)"/>
            <stop offset="1" stopColor="var(--art-lit)"/>
        </linearGradient>
        <linearGradient id={id + "-glass"} x2=".25" y2="1">
            <stop stopColor="var(--art-flash)"/>
            <stop offset=".36" stopColor="var(--art-stone)"/>
            <stop offset="1" stopColor="var(--art-deep)"/>
        </linearGradient>
        <linearGradient id={id + "-pearl"} x2=".15" y2="1">
            <stop stopColor="var(--text)"/>
            <stop offset=".55" stopColor="var(--cream)"/>
            <stop offset="1" stopColor="var(--text-muted)"/>
        </linearGradient>
        <linearGradient id={id + "-sky"} x2=".08" y2="1">
            <stop stopColor="var(--art-sky)"/>
            <stop offset=".53" stopColor="var(--ground-glow)"/>
            <stop offset="1" stopColor="var(--ground)"/>
        </linearGradient>
    </defs>
}

export function Mirror({id, width, children}: {id: string, width: number, children: ReactNode}) {
    return <>
        <g id={id}>{children}</g>
        <use href={"#" + id} transform={`translate(${width} 0) scale(-1 1)`}/>
    </>
}

export function Glint({x, y, scale = 1}: {x: number, y: number, scale?: number}) {
    return <g transform={`translate(${x} ${y}) scale(${scale})`} stroke="none">
        <path className="cosmetic-glint" fill="var(--text)"
              d="M0-15Q1.5-2 12 0Q1.5 2 0 15Q-1.5 2-12 0Q-1.5-2 0-15"/>
    </g>
}

export function Jewel({id}: {id: string}) {
    return <g strokeLinejoin="round">
        <path d="M0-25 20 0 0 25-20 0Z" fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="3"/>
        <path d="M0-18 14 0 0 18-14 0Z" fill={`url(#${id}-glass)`} stroke="var(--art-lit)" strokeWidth="2"/>
        <path d="M0-17V-2L-12 0Z" fill="var(--text)" opacity=".8"/>
        <path d="M0-2 12 0 0 16Z" fill="var(--art-deep)"/>
        <path d="M0-2-12 0 0 16Z" fill="var(--art-stone)"/>
        <path d="M-12 0 0-2 12 0" fill="none" stroke="var(--art-flash)" strokeWidth="1.5"/>
    </g>
}

// A miniature of the globe with a tilted orbit. The rim crosses behind the globe on its far side.
export function Planet({id}: {id: string}) {
    return <g stroke="var(--ink)" strokeLinejoin="round" strokeLinecap="round">
        <ellipse rx="39" ry="10" transform="rotate(-24)" fill="none" strokeWidth="7"/>
        <ellipse rx="39" ry="10" transform="rotate(-24)" fill="none" stroke="var(--art-rim)" strokeWidth="3"/>
        <circle r="26" fill={`url(#${id}-glass)`} strokeWidth="3.5"/>
        <path d="M-23 6Q-10 26 17-11L21-12 24-5Q28 14 7 23Q-16 29-23 6Z" fill="var(--art-deep)" opacity=".55" stroke="none"/>
        <path fill={`url(#${id}-pearl)`} stroke="none"
              d="M-21-9-13-19-4-21 1-15-6-10-4-4-10 2-14 13-18 9-16 0ZM6-9 12-15 19-9 23 0 14-1 13 8 3 14-1 3Z
                 M-1-8 3-10 4-6 1-4ZM13 11 19 7 16 15 9 19Z"/>
        <path d="M-18 9-16 0-5-5-10 2-14 13ZM6-9 12-15 9-6-1 3ZM14-1 18-6 23 0Z" fill="var(--text-muted)" stroke="none"/>
        <path fill="none" stroke="var(--text)" strokeWidth="2.5" d="M-19-12Q-11-24 2-22"/>
        <path fill="none" strokeWidth="8" d="M-35 16C-31 31 39-2 35-16"/>
        <path fill="none" stroke="var(--art-rim)" strokeWidth="4" d="M-35 16C-31 31 39-2 35-16"/>
        <path fill="none" stroke="var(--art-lit)" strokeWidth="2" d="M-33 18Q-28 23-5 12"/>
        <Glint x={21} y={-20} scale={.65}/>
    </g>
}

// A perforated postage stamp with a heart in orbit. No ribbon, laurel, rank number or crown.
export function Stamp({id}: {id: string}) {
    return <g strokeLinejoin="round" strokeLinecap="round">
        <path d="M-39-43H-26q6 10 12 0H-6q6 10 12 0H14q6 10 12 0H39V-27q-10 6 0 12V-6q-10 6 0 12V15q-10 6 0 12V43
                 H26q-6-10-12 0H6q-6-10-12 0H-14q-6-10-12 0H-39V27q10-6 0-12V6q10-6 0-12V-15q10-6 0-12Z"
              fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="5"/>
        <rect x="-27" y="-31" width="54" height="62" rx="4" fill={`url(#${id}-sky)`} stroke="var(--ink)" strokeWidth="3"/>
        <path d="M0-12C12-30 32-13 17 2L0 19-17 2C-32-13-12-30 0-12Z"
              fill={`url(#${id}-glass)`} stroke="var(--art-lit)" strokeWidth="3"/>
        <path d="M-16-9Q-14-15-9-13" fill="none" stroke="var(--text)" strokeWidth="4"/>
        <path d="M-21 5C-43 30 30 5 23-8" fill="none" stroke="var(--ink)" strokeWidth="8"/>
        <path d="M-21 5C-43 30 30 5 23-8" fill="none" stroke="var(--art-rim)" strokeWidth="4"/>
        <Glint x={14} y={18} scale={.58}/>
    </g>
}
