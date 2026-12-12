import {useId} from "react"
import {edition} from "./edition.ts"
import {Enamel, Glint, Stamp} from "./Enamel.tsx"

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
