import {useId, useLayoutEffect, useRef} from "react"
import "./ShekelArt.css"

// Jeffrey Epstein in relief. Broad planes carry the face at counter size, the finer cuts show on the piles.
function Portrait() {
    return <g transform="translate(-23 -23) scale(.23 .2)" fill="var(--ink)">
        <path fill="var(--shekel-glint)" stroke="var(--ink)" strokeWidth="10"
              d="M43 101Q30 99 37 128Q40 149 49 148L58 172L76 195Q83 204 101 204Q118 204 126 197L145 174L155 147Q168 150 171 116Q174 99 161 100L158 54Q152 15 100 16Q38 16 43 101Z"/>
        <path fill="var(--shekel-face)"
              d="M44 74L55 52L57 39L92 36L113 28L126 34L140 57L137 84L149 101L146 115L124 124L134 145L135 167L113 190L79 193L91 199L114 198L126 191L141 171L152 143L157 103L150 47L121 17L65 22L42 56Z"/>
        <path fill="var(--shekel-sea)"
              d="M42 110L48 117L48 138L42 124ZM159 116L167 107L159 136Z"/>
        {/* Swept crown, receding temples and silver sideburns. */}
        <path fill="var(--text)" stroke="var(--ink)" strokeWidth="9"
              d="M41 107Q21 87 29 57L22 63Q27 40 42 32L36 31Q53 14 77 13L69 9Q90 -2 108 3L126 -4L124 5L143 0L140 10Q161 16 167 37L173 34L172 49Q187 72 161 107L151 87Q152 49 128 32Q100 36 83 39Q48 45 51 82Z"/>
        <path fill="var(--shekel-face)"
              d="M41 90Q32 69 36 58L39 66L47 53L44 79ZM71 33Q82 22 104 16L98 23L129 12Q112 29 71 33ZM139 21Q160 26 165 51L154 40L153 47ZM159 95Q166 82 172 62L164 69L159 51Z"/>
        <path fill="var(--text)" d="M71 30L79 30L72 43L86 29L89 30L84 41L103 27L105 32L101 36L120 27L112 39L133 24Z"/>
        <path d="M42 59Q52 25 89 17Q68 29 57 43L63 30ZM131 23Q145 24 150 40Z"/>
        {/* Brow ridge, hooded eyes and creases. */}
        <path fill="var(--shekel-face)"
              d="M63 63Q99 53 130 60Q99 58 63 63ZM87 75L92 66L91 83ZM49 100L58 86L84 86L88 102L73 100ZM104 100L103 86L135 85L145 101L114 98Z"/>
        <path d="M47 98Q50 74 83 81L88 91Q68 84 47 98ZM101 80L108 83Q135 74 148 96Q130 84 105 91Z"/>
        <path fill="var(--text)" d="M54 108L70 99L84 103Q70 115 54 108ZM106 101L116 98L136 103Q117 114 106 101Z"/>
        <path d="M51 108Q68 87 86 98L89 103L79 102Q72 112 64 104ZM103 101Q111 84 142 104L128 102Q121 109 114 101Z"/>
        <path fill="var(--shekel-sea)"
              d="M53 109Q68 118 84 108Q68 124 53 109ZM108 107Q123 116 138 107Q125 121 108 107Z"/>
        {/* Nose, cheeks and chin. */}
        <path fill="var(--shekel-face)"
              d="M84 102L87 121L95 132L85 131L78 129ZM70 164Q90 173 119 165L106 182L85 184Z"/>
        <path fill="var(--shekel-edge)" d="M86 96L90 98L87 120L81 128ZM80 132Q96 140 112 131Q97 154 80 132Z"/>
        <path fill="var(--text)" d="M96 105L102 124L92 126ZM56 119L68 122L57 134Z"/>
        <path d="M78 134Q78 124 87 130Q95 142 105 130Q114 123 114 134Q109 131 103 136Q96 142 88 137Q82 131 78 134Z"/>
        <path fill="var(--shekel-sea)"
              d="M78 120Q55 149 62 163Q53 157 61 141ZM115 120Q134 145 131 163Q141 153 115 120ZM82 181Q95 174 111 181Z"/>
        <path d="M64 152Q72 157 90 155L96 156Q106 155 116 156Q123 157 129 152Q126 160 119 160Q77 167 64 152Z"/>
    </g>
}

// The same die on the pocket-size counter and the fronts of the piles.
function Token() {
    return <g strokeLinejoin="round">
        <path d="M-29 1V16L-13 32H13L29 16V1Z" fill="var(--shekel-sea)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M-12 23H12V30H-12Z" fill="var(--shekel-edge)"/>
        <path d="M-27 4V15.2L-12.2 30H-12V18Z" fill="var(--shekel-face)"/>
        <path d="M-12-28H12L29-11V8L13 24H-13L-29 8V-11Z" fill="var(--shekel-face)" stroke="var(--ink)" strokeWidth="4"/>
        <path d="M-12-26H12L8-18H-8ZM-27-10L-12-26L-8-18L-18-8L-27 6Z" fill="var(--text)"/>
        <path d="M12-26L27-10L18-7L8-18ZM-27 7L-18 4L-8 15L-12 22Z" fill="var(--shekel-face)"/>
        <path d="M27-10V7L12 22H-12L-7 14L16 6Z" fill="var(--shekel-edge)"/>
        <path d="M27 7L12 22L8 14L18 4Z" fill="var(--shekel-glint)"/>
        <circle cy="-2" r="19.3" fill="var(--shekel-sea)" stroke="var(--ink)" strokeWidth="2.8"/>
        <Portrait/>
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

// A tight pile's box is as tall as its drawing, so a stack that centres its boxes centres the coins: the small piles
// leave a third of the picture empty over their coins, the big ones none.
export function ShekelPile({tier, tight}: {tier: number, tight?: boolean}) {
    const id = useId()
    const face = `#${id}`
    const svg = useRef<SVGSVGElement>(null)
    useLayoutEffect(() => {
        const element = svg.current
        if (!tight || !element || typeof element.getBBox !== "function") return
        const drawing = element.getBBox()
        if (drawing.height > 0) element.setAttribute("viewBox", `0 ${drawing.y - 2} 160 ${drawing.height + 4}`)
    }, [tight, tier])
    return <svg ref={svg} className="shekel-art shekel-pile" aria-hidden="true" viewBox="0 0 160 120">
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
