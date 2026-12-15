import {useId} from "react"
import CountryFlag from "../components/CountryFlag.tsx"

// The Clash tab's crossed swords (SwordsIcon), drawn in the bonus icons' recipe: a thick dark outline under white.
const SWORDS = "M14.5 17.5L4 7 3 3l4 1 10.5 10.5M13 19l6-6M16 16l4 4M19 21l2-2M12 9l5-5 4-1-1 4-5 5M9 12l-2.5 2.5M12 15l-2.5 2.5M5 13l6 6M8 16l-4 4M3 19l2 2"

// A clash's marker, in the bonus icons' recipe (packages/ui/src/bonus): a round head on a pointed tip, whose point is
// the region's centre, with a thick dark outline, a gradient and a white gloss. The head holds the crossed swords, or
// the winner's flag once the clash is won. The state's colours come from the pin (ClashPins.css).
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
            <circle className="clash-pin-core" cx="50" cy="47" r="30" fill={`url(#${id}c)`}/>
            <path className="clash-pin-gloss" d="M15 44Q17 13 47 9Q27 20 24 45Z"/>
            {winner === undefined && <g transform="translate(50 47) scale(2.15) translate(-12 -12)">
                <path className="clash-pin-swords-edge" d={SWORDS}/>
                <path className="clash-pin-swords" d={SWORDS}/>
            </g>}
        </svg>
        {winner !== undefined && <span className="clash-pin-flag"><CountryFlag code={winner}/></span>}
    </span>
}
