import {type ReactNode, useId} from "react"
import {canonicalFrameId} from "../../../domain/cosmetics.ts"
import {cosmeticSets} from "../cosmeticSets.ts"
import {edition} from "./edition.ts"
import {Enamel, Glint, Jewel, Mirror, Stamp} from "./Enamel.tsx"
import {OrbitEnds, Star, Trails} from "./Orbit.tsx"
import {Lagoon, Reef} from "./Palau.tsx"
import {AirMail, Feathers, Ice, Sunwing, Wave} from "./Plumage.tsx"
import TagTrim from "./TagTrim.tsx"
import {Tendrils, VoidHeart} from "./Void.tsx"
import "./NameplateArt.css"

const sides = {sunwing: Sunwing, ice: Ice, wave: Wave, feathers: Feathers, reef: Reef, orbit: Trails, mail: AirMail, tendrils: Tendrils}
const crests = {eagle: Eagle, sunrise: Sunrise, north: North, shell: Shell, lagoon: Lagoon, star: Star, stamp: Postmark, heart: VoidHeart}
type Plate = {finish: string, side: keyof typeof sides, crest: keyof typeof crests}

const plates = new Map<string, Plate>([
    ["nameplate.solar", {finish: "solar", side: "sunwing", crest: "sunrise"}],
    ["nameplate.aurora", {finish: "aurora", side: "ice", crest: "north"}],
    ["nameplate.tidal", {finish: "tidal", side: "wave", crest: "shell"}],
    ["frame.orbit", {finish: "orbit", side: "orbit", crest: "star"}],
])

for (const {finish, frame} of Object.values(cosmeticSets)) {
    plates.set(frame.id, {finish, side: frame.side, crest: frame.crest})
}

function plateFor(design: string): Plate | undefined {
    const plate = plates.get(design)
    if (plate || !design.startsWith("frame.")) return plate
    const finish = edition(design.slice("frame.".length))
    if (finish) return {finish, side: "mail", crest: "stamp"}
}

type Props = {design: string, size: "showcase" | "tag", children: ReactNode}

export function NameplateArt({design, size, children}: Props) {
    const plate = plateFor(canonicalFrameId(design))
    if (!plate) return <>{children}</>
    if (size === "tag") return <><TagTrim {...plate}/>{children}</>
    return <span className="cosmetic-showcase">
        <span className="cosmetic-plate">
            <Illustration plate={plate}/>
            {children}
        </span>
    </span>
}

function Illustration({plate}: {plate: Plate}) {
    const id = useId()
    const {side, crest, finish} = plate
    const Side = sides[side]
    const Crest = crests[crest]
    return <span className={`cosmetic-enamel cosmetic-illustration cosmetic-${finish}`} aria-hidden="true">
        <svg className="cosmetic-wings" viewBox="0 0 600 220" preserveAspectRatio="none" focusable="false">
            <Enamel id={id}/>
            <Mirror id={id + "-wing"} width={600}><Side id={id}/></Mirror>
            {side !== "orbit" && side !== "tendrils" && <>
                <Glint x={88} y={55}/>
                <Glint x={524} y={142} scale={.65}/>
                <path fill="var(--art-lit)" d="M66 144h4v4h-4zM481 40h4v4h-4zM117 25h3v3h-3zM562 165h3v3h-3z"/>
            </>}
        </svg>
        {side === "orbit" && <OrbitEnds id={id}/>}
        <svg className="cosmetic-keel" viewBox="0 0 280 60" focusable="false">
            <path d="M39 3 8 39 83 26 140 55 197 26 272 39 241 3Z" fill={`url(#${id}-metal)`}
                  stroke="var(--ink)" strokeWidth="5" strokeLinejoin="round"/>
            <path d="M42 8 24 31 84 19 140 47 196 19 256 31 238 8Z" fill={`url(#${id}-glass)`}/>
            <path d="M108 16 140 43 172 16Z" fill={`url(#${id}-metal)`}/>
            <path d="M128 22 140 34 152 22Z" fill="var(--art-deep)"/>
            <path d="M45 22 94 13M235 22 186 13" fill="none" stroke="var(--art-flash)" strokeWidth="2"/>
        </svg>
        <svg className="cosmetic-bed" viewBox="0 0 320 110" preserveAspectRatio="none" focusable="false">
            <Bed id={id}/>
            <Glint x={264} y={96} scale={.8}/>
        </svg>
        <svg className="cosmetic-crest" viewBox="0 0 200 68" focusable="false" strokeLinejoin="round">
            <Crest id={id}/>
            {crest !== "heart" && <Glint x={88} y={22} scale={.74}/>}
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
            <g transform="translate(18 52) scale(.8 1.28)"><Jewel id={id}/></g>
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

function Postmark({id}: {id: string}) {
    return <>
        <path d="M8 53Q22 35 48 39L32 25Q60 23 100 40Q140 23 168 25L152 39Q178 35 192 53Z"
              fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M32 48Q48 42 79 48L52 31 94 48H106L148 31 121 48Q152 42 168 48Z" fill="var(--art-stone)"/>
        <g transform="translate(100 34) rotate(-8) scale(.65)"><Stamp id={id}/></g>
    </>
}
