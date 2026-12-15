import {useId} from "react"
import swords from "../art/swords.svg"
import CountryFlag from "../components/CountryFlag.tsx"

export default function ClashPinMarker({winner}: {winner?: string}) {
    const id = useId().replace(/[^a-zA-Z0-9]/g, "")
    return <span className="clash-pin-marker">
        <svg viewBox="-4 -4 108 132" aria-hidden="true">
            <defs>
                <linearGradient id={`${id}f`} x1="0%" y1="0%" x2="25%" y2="100%">
                    <stop offset="0" className="clash-pin-stop-light"/>
                    <stop offset="0.45" className="clash-pin-stop-mid"/>
                    <stop offset="1" className="clash-pin-stop-dark"/>
                </linearGradient>
                <radialGradient id={`${id}c`} cx="35%" cy="30%" r="80%">
                    <stop offset="0" className="clash-pin-stop-mid"/>
                    <stop offset="1" className="clash-pin-stop-dark"/>
                </radialGradient>
            </defs>
            <path className="clash-pin-outline" d="M50 122C40 102 7 79 7 47A43 43 0 1 1 93 47C93 79 60 102 50 122Z" fill={`url(#${id}f)`}/>
            {winner !== undefined && <circle className="clash-pin-core" cx="50" cy="47" r="30" fill={`url(#${id}c)`}/>}
            <path className="clash-pin-gloss" d="M15 44Q17 13 47 9Q27 20 24 45Z"/>
            {winner === undefined && <image href={swords} x="21.7" y="18.65" width="56.6" height="56.6"/>}
        </svg>
        {winner !== undefined && <span className="clash-pin-flag"><CountryFlag code={winner}/></span>}
    </span>
}
