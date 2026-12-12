import {type ReactNode, useId} from "react"
import {countrySetFor} from "../countrySets.ts"
import {edition} from "./edition.ts"
import {Enamel, Glint, Planet, Stamp} from "./Enamel.tsx"
import {Comet} from "./Orbit.tsx"
import "./ProfileArt.css"

export function ProfileArt({design, children}: {design: string, children: ReactNode}) {
    const id = useId()
    const country = countrySetFor("frame", design)
    const finish = country?.finish ?? (design === "frame.orbit" ? "orbit"
        : design.startsWith("frame.") ? edition(design.slice(6)) : undefined)
    if (!finish) return <>{children}</>
    const end = country?.frame.end ?? (finish === "orbit" ? "orbit" : "stamp")

    return <span className="cosmetic-profile">
        <span className={`cosmetic-enamel cosmetic-frame cosmetic-${finish}`} aria-hidden="true">
            <svg viewBox="0 0 80 120" focusable="false">
                <Enamel id={id}/>
                <g id={id + "-end"}>
                    <FrameEnd id={id} end={end}/>
                </g>
            </svg>
            <svg viewBox="0 0 80 120" focusable="false">
                {end === "orbit" ? <Comet id={id}/> : <use href={`#${id}-end`} transform="translate(80 0) scale(-1 1)"/>}
            </svg>
        </span>
        {children}
    </span>
}

function FrameEnd({id, end}: {id: string, end: "orbit" | "feather" | "stamp"}) {
    if (end === "orbit") return <g transform="translate(38 60)">
        <path d="M-25-57Q25-43 22-29M-29 54Q26 47 28 11" stroke="var(--art-lit)" strokeDasharray="3 5"
              strokeWidth="3" fill="none"/>
        <Planet id={id}/>
        <circle cx="4" cy="41" r="5" stroke="var(--ink)" strokeWidth="2" fill="var(--art-rim)"/>
    </g>
    if (end === "feather") return <g stroke="var(--ink)" strokeWidth="4" strokeLinejoin="round">
        <path d="M4 98Q9 45 67 5Q83 24 61 48L69 44Q67 65 48 76L57 75Q42 102 4 98Z" fill={`url(#${id}-metal)`}/>
        <path d="M12 89Q26 40 64 16Q70 37 44 53L57 51Q47 64 32 67L41 69Z" fill={`url(#${id}-pearl)`} strokeWidth="2"/>
        <path d="M15 90 60 53 34 80 44 78Q37 91 15 90Z" fill={`url(#${id}-glass)`} strokeWidth="2"/>
        <path d="M7 111Q13 85 60 30" strokeWidth="6" fill="none"/>
        <path d="M7 111Q13 85 60 30" stroke="var(--art-rim)" strokeWidth="2.5" fill="none"/>
        <Glint x={48} y={29} scale={.8}/>
    </g>
    return <g transform="translate(38 60)">
        <path d="M-28-49 14-30 6-14 28 0 6 14 14 30-28 49 1 27-16 0 1-27Z" fill={`url(#${id}-metal)`}
              stroke="var(--ink)" strokeWidth="4" strokeLinejoin="round"/>
        <g transform="rotate(-9) scale(.72)"><Stamp id={id}/></g>
        <Glint x={9} y={-38} scale={.65}/>
    </g>
}

export function SupporterPin({season}: {season: string}) {
    const id = useId()
    const finish = edition(season)
    if (!finish) return null
    return <svg className={`cosmetic-enamel cosmetic-pin cosmetic-${finish}`} aria-hidden="true" focusable="false"
                viewBox="-54 -54 108 108" width="1.5em" height="1.5em">
        <Enamel id={id}/>
        <g transform="rotate(-10)"><Stamp id={id}/></g>
        <Glint x={28} y={-33} scale={1.2}/>
    </svg>
}
