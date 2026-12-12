import {useId} from "react"
import "./ShekelArt.css"

// The same die on the pocket-size counter and the fronts of the piles. A deep rim under the
// eight facets, with the globe's meridian picked out in light even at button size.
function Token() {
    return <g strokeLinejoin="round">
        <path d="M-29-7V9L-18 25L0 31L18 25L29 9V-7Z" fill="var(--shekel-edge)" stroke="var(--ink)" strokeWidth="5"/>
        <path d="M-17 16V23L-6 27V20ZM17 16V23L8 26V19Z" fill="var(--shekel-face)"/>
        <path d="M-12-28H12L29-11V8L13 24H-13L-29 8V-11Z" fill="var(--shekel-face)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M-12-26H12L8-18H-8ZM-27-10L-12-26L-8-18L-18-8L-27 6Z" fill="var(--text)"/>
        <path d="M12-26L27-10L18-7L8-18ZM-27 7L-18 4L-8 15L-12 22Z" fill="var(--shekel-face)"/>
        <path d="M27-10V7L12 22H-12L-7 14L16 6Z" fill="var(--shekel-edge)"/>
        <path d="M27 7L12 22L8 14L18 4Z" fill="var(--shekel-glint)"/>
        <g transform="translate(0 -2) rotate(18)" stroke="var(--ink)">
            <circle r="19" fill="var(--shekel-sea)" strokeWidth="3.5"/>
            <g stroke="var(--shekel-glint)" strokeWidth="4" fill="none">
                <circle r="15.5" stroke="var(--prism-1)"/>
                <ellipse rx="6.8" ry="15.5"/>
                <path d="M-16-2Q0 5 16-2"/>
            </g>
        </g>
    </g>
}

export function ShekelIcon() {
    return <svg className="shekel-art shekel-icon" aria-hidden="true" viewBox="-33 -33 66 68">
        <Token/>
    </svg>
}

function Spark({x, y, size}: {x: number, y: number, size: number}) {
    return <path transform={`translate(${x} ${y}) scale(${size / 10})`}
                 d="M0-12L3-3L10 0L3 3L0 12L-3 3L-10 0L-3-3Z" fill="var(--text)" stroke="var(--shekel-face)" strokeWidth="1.5"/>
}

// One little stack, side-on. The top still bears the stamp.
function Stack({x, y, height, face}: {x: number, y: number, height: number, face: string}) {
    return <g transform={`translate(${x} ${y})`}>
        {Array.from({length: height}, (_, i) =>
            <g key={i} transform={`translate(0 ${-i * 8})`}>
                <path d="M-28-12V-3L-15 3H15L28-3V-12Z" stroke="var(--ink)" strokeWidth="3" strokeLinejoin="round" fill="var(--shekel-edge)"/>
                <path d="M-26-10V-4L-15 1H3V-7ZM17-5V0L21-2V-6Z" fill="var(--shekel-face)"/>
                <path d="M-15-6V1H-10V-6Z" fill="var(--text)"/>
            </g>)}
        <use href={face} transform={`translate(0 ${-4 - height * 8}) scale(.96 .4)`}/>
    </g>
}

export function ShekelPile({tier}: {tier: number}) {
    const id = useId()
    const face = `#${id}`
    return <svg className="shekel-art shekel-pile" aria-hidden="true" viewBox="0 0 160 120">
        <defs><g id={id}><Token/></g></defs>
        <ellipse cx="80" cy="104" rx={38 + tier * 9} ry="9" fill="var(--ink)" opacity=".72"/>
        {tier === 0 && <use href={face} transform="translate(80 70) rotate(-13) scale(1.15)"/>}
        {tier === 1 && <>
            <use href={face} transform="translate(99 58) rotate(22)"/>
            <use href={face} transform="translate(61 73) rotate(-23)"/>
        </>}
        {tier === 2 && <>
            <Stack x={98} y={94} height={5} face={face}/>
            <use href={face} transform="translate(55 69) rotate(-20) scale(1.08)"/>
            <use href={face} transform="translate(107 97) scale(.99 .42)"/>
        </>}
        {tier >= 3 && <>
            {tier >= 4 && <Stack x={42} y={86} height={6} face={face}/>}
            <Stack x={80} y={87} height={tier >= 4 ? 8 : 6} face={face}/>
            <Stack x={121} y={95} height={tier >= 4 ? 6 : 3} face={face}/>
            <Stack x={39} y={97} height={tier >= 4 ? 4 : 2} face={face}/>
            <use href={face} transform="translate(79 75) rotate(-14) scale(1.1)"/>
            {tier >= 4 && <use href={face} transform="translate(125 87) rotate(6) scale(.8)"/>}
        </>}
        <Spark x={tier < 3 ? 44 : 26} y={tier < 3 ? 42 - tier * 7 : 20} size={8}/>
        {tier > 0 && <Spark x={tier < 3 ? 132 : 128} y={tier < 3 ? 53 : 27} size={tier >= 3 ? 10 : 6}/>}
        {tier >= 3 && <Spark x={104} y={9} size={5}/>}
        {tier >= 4 && <Spark x={59} y={58} size={11}/>}
    </svg>
}
