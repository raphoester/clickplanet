import {useId} from "react"
import CountryFlag from "../components/CountryFlag.tsx"

function Sword({angle}: {angle: number}) {
    return <g transform={`translate(50 47) rotate(${angle})`}>
        <path d="M0 -44.5 4.75 -35.5V15H-4.75V-35.5Z"/>
        <rect x="-3.25" y="20" width="6.5" height="11" rx="1.5"/>
        <circle cy="34.5" r="5"/>
        <rect x="-12.5" y="14.5" width="25" height="7" rx="3.5"/>
    </g>
}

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
            {winner === undefined && <g className="clash-pin-swords">
                <Sword angle={50}/>
                <Sword angle={-50}/>
            </g>}
        </svg>
        {winner !== undefined && <span className="clash-pin-flag"><CountryFlag code={winner}/></span>}
    </span>
}
