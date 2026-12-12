import {Glint} from "./Enamel.tsx"

// The outside 81 units of each reef stay visible beside the widest name. Keep the branching tips there.
const coral = `M143 147C113 151 68 122 61 84Q53 51 71 24M60 86Q43 79 30 55L27 36
    M36 64Q23 64 16 53M58 62Q50 53 50 42M59 78Q70 75 82 59L86 42M77 65L97 59
    M80 122Q53 116 38 102L32 88M45 108Q27 112 18 98M89 127Q84 108 104 84`

export function Reef({id}: {id: string}) {
    const metal = `url(#${id}-metal)`
    const glass = `url(#${id}-glass)`
    return <g strokeLinejoin="round" strokeLinecap="round">
        <path d="M183 68Q134 70 122 33Q91 47 102 111L52 114Q72 179 178 170Z"
              fill={metal} stroke="var(--ink)" strokeWidth="5"/>
        <path d="M169 76Q133 73 121 44Q98 89 128 114L89 121L149 153Z" fill={glass}/>
        <g fill="none">
            <path d={coral} stroke="var(--ink)" strokeWidth="19"/>
            <path d={coral} stroke={metal} strokeWidth="11"/>
            <path d={coral} stroke="var(--art-lit)" strokeWidth="3.5"/>
        </g>
        <path d="M187 131Q126 83 92 103Q58 132 10 119Q22 150 66 155L47 165Q72 185 115 173L104 188Q154 183 192 147Z"
              fill={metal} stroke="var(--ink)" strokeWidth="5"/>
        <path d="M176 136Q134 99 97 108Q59 135 20 127Q37 151 89 149L62 164Q90 178 137 158L119 178Q147 176 176 136Z"
              fill={glass} stroke="var(--ink)" strokeWidth="3"/>
        <path d="M29 131Q62 137 92 115Q116 101 148 119Q120 113 112 123Q117 113 93 126Q54 149 29 131Z
                 M69 163Q96 156 112 136Q103 157 133 146Q95 169 69 163Z" fill="var(--art-flash)"/>
        <path d="M45 152C100 161 107 110 145 128Q125 128 110 144Q85 166 45 152Z" fill={metal}/>
        <path d="M73 174Q97 179 114 162Q92 162 73 174Z" fill="var(--art-lit)"/>
        <g fill={`url(#${id}-pearl)`} stroke="var(--ink)" strokeWidth="3">
            <circle cx="23" cy="79" r="6"/>
            <circle cx="46" cy="20" r="5"/>
            <circle cx="99" cy="27" r="8"/>
            <circle cx="34" cy="163" r="8"/>
        </g>
        <path d="M71 181 76 189 84 193 76 197 71 205 66 197 58 193 66 189Z"
              fill={metal} stroke="var(--ink)" strokeWidth="3"/>
        <Glint x={34} y={128} scale={.84}/>
    </g>
}

// Palau's offset disc, the undercut shore of the Rock Islands and a broken reflection on the lagoon.
export function Lagoon({id}: {id: string}) {
    return <>
        <defs>
            <radialGradient id={id + "-moon"} cx=".37" cy=".3" r=".7">
                <stop stopColor="var(--cream)"/>
                <stop offset=".52" stopColor="var(--gold-light)"/>
                <stop offset="1" stopColor="var(--gold)"/>
            </radialGradient>
        </defs>
        <path d="M5 53Q22 31 43 33Q96-14 153 32Q180 31 195 53L100 61Z"
              fill={`url(#${id}-metal)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M18 50Q26 39 45 39Q98-5 151 38Q169 36 182 50Z" fill="var(--art-deep)"/>
        <circle cx="87" cy="27" r="23" fill={`url(#${id}-moon)`} stroke="var(--ink)" strokeWidth="4"/>
        <path d="M70 25Q72 11 86 10" fill="none" stroke="var(--cream)" strokeWidth="3" strokeLinecap="round"/>
        <path d="M32 47Q28 35 46 35Q60 31 66 41L61 49H109L103 43Q97 26 112 24Q123 9 138 23
                 Q150 22 150 35Q166 32 169 45L165 51H35Z" fill="var(--art-deep)" stroke="var(--ink)" strokeWidth="3"/>
        <path d="M33 42Q37 33 48 36Q59 34 64 41L54 40L49 43L46 39ZM104 36Q105 25 114 25Q123 14 137 24
                 Q146 23 148 33L135 29L128 35L125 27L117 32L114 29ZM149 38Q159 33 166 43Z" fill="var(--art-stone)"/>
        <path d="M6 48Q40 51 71 46Q94 42 122 48Q156 52 194 48Q163 60 136 57L100 65L64 57Q31 60 6 48Z"
              fill={`url(#${id}-glass)`} stroke="var(--ink)" strokeWidth="3"/>
        <path d="M64 49Q84 45 113 49L79 51ZM77 54L109 52L91 56ZM88 58H106L99 61Z" fill="var(--art-lit)"/>
        <path d="M44 21 47 27 53 29 47 31 44 37 41 31 35 29 41 27ZM156 15 159 21 165 23 159 25 156 31 153 25 147 23 153 21Z"
              fill="var(--art-lit)" stroke="var(--ink)" strokeWidth="2"/>
    </>
}
