import {type ReactNode, useId} from "react"
import {countrySets} from "../countrySets.ts"
import {Enamel, Glint, Jewel, Mirror} from "./Enamel.tsx"
import {Feathers, Ice, Sunwing, Wave} from "./Plumage.tsx"
import "./NameplateArt.css"

type Plate = {finish: string, side: typeof Sunwing, crest: typeof Sunrise, tip: ReactNode}

const plates: Record<string, Plate> = {
    "nameplate.solar": {
        finish: "solar", side: Sunwing, crest: Sunrise,
        tip: <>
            <path fill="var(--gold)" d="M0 1 7 4V8Q2 6 0 1ZM0 6 7 9V12Q1 11 0 6ZM0 10 7 13 8 18Q1 16 0 10Z"/>
            <path fill="var(--cream)" d="M0 1 7 4V6L2 4ZM0 6 7 9 2 9Z"/>
            <path fill="var(--art-stone)" stroke="var(--ink)" d="M4 8 7 12 4 16 1 12Z"/>
            <path fill="var(--art-flash)" d="M4 9V12H2Z"/>
        </>,
    },
    "nameplate.aurora": {
        finish: "aurora", side: Ice, crest: North,
        tip: <>
            <path fill="var(--freeze)" d="M0 9 5 1 7 9 4 17Z"/>
            <path fill="var(--text)" d="M0 9 5 1 3 9ZM3 9H7L4 17Z"/>
            <path fill="var(--secondary-light)" d="M0 9H3L4 17ZM3 9 7 6V9Z"/>
        </>,
    },
    "nameplate.tidal": {
        finish: "tidal", side: Wave, crest: Shell,
        tip: <>
            <path fill="var(--surf)" d="M0 13C0 1 7 2 7 7C5 4 2 7 3 10Q4 13 7 11Q7 16 2 16Z"/>
            <path fill="var(--text)" d="M0 10C0 1 8 1 7 8Q6 10 5 8C7 6 3 5 2 9L2 7Z"/>
            <path fill="var(--art-deep)" d="M0 11Q2 16 7 12Q6 16 8 17Q1 16 0 11Z"/>
        </>,
    },
}

const crests = {eagle: Eagle, sunrise: Sunrise, north: North, shell: Shell}
for (const {finish, nameplate} of Object.values(countrySets)) {
    plates[nameplate.id] = {
        finish, side: Feathers, crest: crests[nameplate.crest],
        tip: <>
            <path fill="var(--art-stone)" d="M0 4H7V15L4 12 1 15Z"/>
            <path fill="var(--text)" d="M0 4H7V9H0Z"/>
            <path fill="var(--gold)" d="M0 3H7V4H0Z"/>
        </>,
    }
}

type Props = {design: string, size: "showcase" | "tag", children: ReactNode}

export function NameplateArt({design, size, children}: Props) {
    if (!Object.hasOwn(plates, design)) return <>{children}</>
    const plate = plates[design]
    if (size === "tag") {
        // The flag, title and name stay direct flex items of the map pill. Even its intrinsic width must not change.
        return <>
            <span className={`cosmetic-enamel cosmetic-trim cosmetic-${plate.finish}`} aria-hidden="true">
                {[0, 1].map(side => <svg key={side} viewBox="0 0 8 18" preserveAspectRatio="none" focusable="false">
                    {plate.tip}
                </svg>)}
            </span>
            {children}
        </>
    }
    return <span className="cosmetic-showcase">
        <span className="cosmetic-plate">
            <Illustration plate={plate}/>
            {children}
        </span>
    </span>
}

function Illustration({plate}: {plate: Plate}) {
    const id = useId()
    const {side: Side, crest: Crest, finish} = plate
    return <span className={`cosmetic-enamel cosmetic-illustration cosmetic-${finish}`} aria-hidden="true">
        <svg className="cosmetic-wings" viewBox="0 0 600 220" preserveAspectRatio="none" focusable="false">
            <Enamel id={id}/>
            <Mirror id={id + "-wing"} width={600}><Side id={id}/></Mirror>
            <Glint x={88} y={55}/>
            <Glint x={524} y={142} scale={.65}/>
            <path fill="var(--art-lit)" d="M66 144h4v4h-4zM481 40h4v4h-4zM117 25h3v3h-3zM562 165h3v3h-3z"/>
        </svg>
        <svg className="cosmetic-keel" viewBox="0 0 280 60" focusable="false">
            <path d="M39 2 8 39 83 26 140 55 197 26 272 39 241 2Z" fill={`url(#${id}-metal)`}
                  stroke="var(--ink)" strokeWidth="5" strokeLinejoin="round"/>
            <path d="M42 8 24 31 84 19 140 47 196 19 256 31 238 8Z" fill={`url(#${id}-glass)`}/>
            <path d="M108 16 140 43 172 16Z" fill={`url(#${id}-metal)`}/>
            <path d="M128 22 140 34 152 22Z" fill="var(--art-deep)"/>
            <path d="M45 22 94 13M235 22 186 13" fill="none" stroke="var(--art-flash)" strokeWidth="2"/>
        </svg>
        <svg className="cosmetic-bed" viewBox="0 0 320 110" preserveAspectRatio="none" focusable="false">
            <Bed id={id}/>
            <Glint x={264} y={98} scale={.95}/>
        </svg>
        <svg className="cosmetic-crest" viewBox="0 0 200 68" focusable="false" strokeLinejoin="round">
            <Crest id={id}/>
            <Glint x={88} y={22} scale={.74}/>
        </svg>
        <span className="cosmetic-reflection"/>
    </span>
}

const SLAB = "M33 3H287L316 30V74L287 101H33L4 74V30Z"

function Bed({id}: {id: string}) {
    return <g strokeLinejoin="round">
        <path d={SLAB} transform="translate(0 5)" fill="var(--art-edge)" stroke="var(--ink)" strokeWidth="6"/>
        <path d={SLAB} fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M9 33 35 7H285L310 31" fill="none" stroke="var(--text)" strokeWidth="2.5"/>
        <path d="M38 12H282L305 34V70L282 92H38L15 70V34Z" fill={`url(#${id}-sky)`}
              stroke="var(--ink)" strokeWidth="3"/>
        <path d="M41 17H279L300 36V68L279 87H41L20 68V36Z" fill="none" stroke="var(--art-rim)" strokeWidth="1.5"/>
        <path d="M42 19H278L296 36 27 49V33Z" fill="var(--text)" opacity=".08"/>
        <Mirror id={id + "-clasp"} width={320}>
            <path d="M41 24 30 52 41 80 13 54Z" fill={`url(#${id}-metal)`}/>
            <g transform="translate(16 52) scale(.8 1.28)"><Jewel id={id}/></g>
            <path d="M47 48 51 52 47 56 43 52Z" fill="var(--art-lit)"/>
            <path d="M52 7H72M76 7H80M35 96H52" stroke="var(--art-edge)" strokeWidth="2"/>
        </Mirror>
    </g>
}

function Sunrise({id}: {id: string}) {
    return <>
        <path d="M5 53 53 39 30 22 77 30 70 10 100 24 130 10 123 30 170 22 147 39 195 53Z"
              fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M37 47 73 38 55 31 93 37 100 51 107 37 145 31 127 38 163 47Z" fill={`url(#${id}-glass)`}/>
        <path d="M57 53Q100-9 143 53Z" fill="var(--art-edge)" stroke="var(--art-lit)" strokeWidth="3"/>
        <g transform="translate(100 35) scale(1.18)"><Jewel id={id}/></g>
    </>
}

function North({id}: {id: string}) {
    return <>
        <path d="M4 54 41 26 62 45 69 14 81 30 100 3 119 30 131 14 138 45 159 26 196 54Z"
              stroke="var(--ink)" strokeWidth="4" fill={`url(#${id}-glass)`}/>
        <path d="M15 50 41 31 39 41 57 50ZM70 22 84 42 74 50ZM100 8V54L84 33ZM131 22 118 42 135 50Z
                 M159 31 186 50 160 42Z" fill="var(--art-lit)"/>
        <g transform="translate(100 40)"><Jewel id={id}/></g>
    </>
}

function Shell({id}: {id: string}) {
    return <>
        <path d="M10 55Q13 28 31 42Q22 41 25 48Q40 52 38 30Q54 31 55 40Q62 14 78 21Q82 2 100 10
                 Q118 2 122 21Q138 14 145 40Q146 31 162 30Q160 52 175 48Q178 41 169 42Q187 28 190 55Z"
              fill={`url(#${id}-glass)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M54 39 94 53 77 21 97 48 100 12 103 48 123 21 106 53 146 39 100 62Z" fill="var(--art-rim)"/>
        <circle cx="100" cy="50" r="13" fill={`url(#${id}-pearl)`} stroke="var(--ink)" strokeWidth="3"/>
        <circle cx="96" cy="46" r="4" fill="var(--text)"/>
        <path d="M62 32Q65 23 73 25M86 20Q89 12 97 15M128 25Q134 23 138 31" stroke="var(--text)" strokeWidth="3" fill="none"/>
    </>
}

function Eagle({id}: {id: string}) {
    return <>
        <path d="M8 53 54 30 107 48 146 30 192 53 100 64Z" fill={`url(#${id}-glass)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M54 55 77 36 66 38Q73 8 103 10L119 18 130 29 112 32 139 55 112 50 102 64 87 49Z"
              fill={`url(#${id}-pearl)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M114 20Q140 16 134 39Q127 29 110 34Z" fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="3"/>
        <path d="M91 17 111 22 107 28 102 28Z" fill="var(--ink)"/>
        <path d="M75 48 91 33 86 43 100 36 97 50 109 40 122 51 104 47 102 58 89 44Z" fill="var(--text-muted)"/>
    </>
}
