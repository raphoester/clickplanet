import {Glint, Jewel, Mirror, Planet} from "./Enamel.tsx"

// The trails run under the bezel. Each body scales into the space beside the name to stay in view.
export function Trails({id}: {id: string}) {
    return <g stroke="var(--ink)" strokeLinejoin="round">
        <path d="M201 84Q141 60 54 99Q65 79 90 67L62 65Q99 47 153 53L131 35Q167 37 207 64Z
                 M202 112Q113 168 28 154Q75 197 147 161L133 179Q165 173 208 145Z"
              fill={`url(#${id}-metal)`} strokeWidth="5"/>
        <path d="M65 90Q87 69 151 66L102 60Q140 54 192 70L176 83ZM55 162Q114 165 186 127L158 149Q95 181 55 162Z"
              fill={`url(#${id}-glass)`} strokeWidth="2"/>
        <path d="M75 48Q104 10 174 32M48 174Q96 209 170 181" fill="none" stroke="var(--art-flash)"
              strokeDasharray="4 8" strokeLinecap="round" strokeWidth="3.5"/>
        <path d="M47 21 51 32 62 36 51 40 47 52 43 40 32 36 43 32ZM99 177 102 185 110 188 102 191 99 199 96 191 88 188 96 185Z"
              fill="var(--art-lit)" strokeWidth="3"/>
        <circle cx="103" cy="28" r="8" fill={`url(#${id}-pearl)`} strokeWidth="3"/>
    </g>
}

export function OrbitEnds({id}: {id: string}) {
    return <>
        <svg className="cosmetic-orbit-end" viewBox="-44 -44 88 88" focusable="false">
            <Planet id={id}/>
        </svg>
        <svg className="cosmetic-orbit-end" viewBox="-4 -4 90 128" focusable="false">
            <Comet id={id}/>
        </svg>
    </>
}

export function Comet({id}: {id: string}) {
    return <g strokeLinejoin="round">
        <path d="M75 10Q74 37 59 55L74 44Q67 70 48 86L55 84Q44 102 19 96L7 78Q4 56 26 34L22 48Q48 35 75 10Z"
              fill={`url(#${id}-glass)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M68 23Q44 58 16 70L20 53Q42 47 68 23ZM68 55Q59 75 38 86L44 70Z" fill="var(--art-flash)"/>
        <path d="M66 26 35 72 22 69ZM55 49 44 66 40 62ZM65 58 51 79 46 79Z" fill="var(--art-lit)"/>
        <path d="M60 33 33 66 27 65ZM64 59 55 69 53 68Z" fill="var(--text)"/>
        <g transform="translate(30 76) rotate(28) scale(1.13)"><Jewel id={id}/></g>
        <path d="M35 31 50 19 39 34ZM58 83 73 70 67 81Z" stroke="var(--ink)" strokeWidth="2" fill="var(--art-flash)"/>
        <Glint x={21} y={65} scale={.65}/>
    </g>
}

export function Star({id}: {id: string}) {
    return <>
        <Mirror id={id + "-arc"} width={200}>
            <path d="M5 53Q45 21 100 19V53Z" fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="4"/>
            <path d="M24 49Q57 28 100 26V50Z" fill={`url(#${id}-sky)`} stroke="var(--ink)" strokeWidth="2"/>
            <path d="M31 49Q53 37 78 35L58 42Z" fill="var(--art-flash)"/>
            <circle cx="54" cy="30" r="6" fill={`url(#${id}-pearl)`} stroke="var(--ink)" strokeWidth="3"/>
        </Mirror>
        <path d="M100 3 109 23 125 15 118 30 145 38 116 44 124 56 109 50 100 66 91 50 76 56 84 44 55 38 82 30 75 15 91 23Z"
              fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="3"/>
        <path d="M100 9V37L90 29ZM100 37 110 29 135 38ZM100 37 90 45 66 38Z" fill="var(--cream)"/>
        <g transform="translate(100 37) scale(.71)"><Jewel id={id}/></g>
    </>
}
