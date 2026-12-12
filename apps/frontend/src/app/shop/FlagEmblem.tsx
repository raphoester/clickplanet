import {useId} from "react"

// An illustrated mountain standard over a capture of ClickPlanet. The real flag editor previews uploaded art at the pin.
export default function FlagEmblem() {
    const prefix = useId()
    return <>
        <svg className="world-stars" viewBox="0 0 700 390" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
            <defs>
                <linearGradient id={`${prefix}-metal`} x2="0.14" y2="1">
                    <stop stopColor="var(--cream)"/>
                    <stop offset=".26" stopColor="var(--gold)"/>
                    <stop offset=".65" stopColor="var(--gold-shade)"/>
                    <stop offset="1" stopColor="var(--gold-light)"/>
                </linearGradient>
                <path id={`${prefix}-star`} d="M0-12Q1-1 9 0Q1 1 0 12Q-1 1-9 0Q-1-1 0-12" fill="currentColor"/>
            </defs>
            <g fill="var(--text-soft)" opacity=".8">
                <circle cx="23" cy="21" r="1.3"/>
                <circle cx="286" cy="27" r="1.7"/>
                <circle cx="194" cy="19" r="1.3"/>
                <circle cx="11" cy="241" r="1.6"/>
                <circle cx="245" cy="279" r="1.2"/>
                <circle cx="400" cy="18" r="1.3"/>
                <circle cx="295" cy="345" r="1.6"/>
                <circle cx="307" cy="349" r=".8"/>
                <circle cx="348" cy="205" r="1.4"/>
                <circle cx="359" cy="210" r="1.1"/>
                <circle cx="385" cy="75" r="1.6"/>
                <circle cx="330" cy="113" r=".8"/>
                <circle cx="624" cy="368" r="1.6"/>
            </g>
            <g color="var(--freeze)">
                <use href={`#${prefix}-star`} transform="translate(255 60) scale(.43)"/>
                <use href={`#${prefix}-star`} transform="translate(330 250) scale(.62)"/>
                <use href={`#${prefix}-star`} transform="translate(271 326) scale(.42)"/>
            </g>
        </svg>
        <svg className="world-emblem" viewBox="0 0 360 360" aria-hidden="true">
            <defs>
                <path id={`${prefix}-cloth`} d="M96 62C151 16 192 21 233 50S297 73 344 40Q328 90 300 116Q321 143 347 157C286 208 246 204 205 180Q165 156 129 188Z"/>
                <clipPath id={`${prefix}-fabric`}>
                    <use href={`#${prefix}-cloth`}/>
                </clipPath>
                <path id={`${prefix}-tile`} d="M0-14 21-7 21 7 0 14-21 7-21-7Z" stroke="var(--ink)" strokeWidth="1.8"/>
            </defs>
            <path d="M-19 368Q4 313 47 328C126 356 103 279 150 286" fill="none" stroke="var(--cream)" opacity=".8" strokeLinecap="round" strokeWidth="3" strokeDasharray="4 10"/>
            <g transform="translate(146 284)">
                <ellipse cy="8" rx="104" ry="38" fill="var(--ground)" opacity=".34"/>
                <g opacity=".95" fill="var(--world-fold)">
                    <use href={`#${prefix}-tile`} x="-22" y="-21"/>
                    <use href={`#${prefix}-tile`} x="22" y="-21"/>
                    <use href={`#${prefix}-tile`} x="66" y="-21"/>
                </g>
                <g fill="var(--world-fabric)">
                    <use href={`#${prefix}-tile`} x="-44"/>
                    <use href={`#${prefix}-tile`}/>
                    <use href={`#${prefix}-tile`} x="44"/>
                    <use href={`#${prefix}-tile`} x="-22" y="21"/>
                    <use href={`#${prefix}-tile`} x="22" y="21"/>
                </g>
            </g>
            <ellipse cx="146" cy="284" rx="97" ry="40" fill="none" stroke="var(--gold)" strokeWidth="3" className="world-locator"/>
            <ellipse cx="146" cy="284" rx="41" ry="15" fill="var(--scrim)" stroke="var(--gold)" strokeWidth="3"/>
            <ellipse cx="146" cy="284" rx="22" ry="7" fill="var(--ground)"/>
            <g stroke="var(--ink)" strokeLinejoin="round" strokeLinecap="round">
                <path d="m89 40 14-3 49 245-6 7-7-5Z" fill="var(--gold-shade)" strokeWidth="4"/>
                <path d="m94 44 49 234" stroke="var(--gold-light)" strokeWidth="4"/>
                <g className="world-silk">
                    <use href={`#${prefix}-cloth`} transform="translate(1 7)" fill="var(--ink)" strokeWidth="6"/>
                    <use href={`#${prefix}-cloth`} fill="var(--world-fabric)" strokeWidth="4"/>
                    <g clipPath={`url(#${prefix}-fabric)`} stroke="none">
                        <path d="M199 21 Q225 77 219 123L224 197 257 208Q245 138 258 48Z" fill="var(--world-fold)" opacity=".55"/>
                        <path d="M259 52Q249 130 260 195L278 196Q269 123 295 53Z" fill="var(--text)" opacity=".13"/>
                        <path d="M107 67Q165 20 221 52T339 55" stroke="var(--gold-light)" opacity=".74" strokeWidth="4" fill="none"/>
                        <g transform="translate(184 88) rotate(-10)" fill="var(--gold)">
                            <circle r="31" stroke="var(--gold-light)" strokeWidth="4"/>
                            <path d="M-5-38 0-51 5-38ZM-5-38 0-51 5-38Z M-5 38 0 51 5 38Z M38-5 51 0 38 5Z M-38-5-51 0-38 5Z"/>
                            <path d="M-5-38 0-49 5-38ZM-5 38 0 49 5 38ZM38-5 49 0 38 5ZM-38-5-49 0-38 5Z" transform="rotate(45)"/>
                        </g>
                        <path d="m90 154 67-56 26 15 34-32 44 59 20-20 62 45-23 45-186 3Z" fill="var(--ground-glow)" stroke="var(--cream)" strokeWidth="5"/>
                        <path d="m125 147 32-49 25 17 35-33 43 57-42-25-20 7-17 13-27-15Z" fill="var(--cream)"/>
                        <path d="m215 104 5 14 29 28-29-12-7 5-21-10Z" fill="var(--world-ridge)"/>
                        <path d="M92 166q52-29 113-13t125 2l-32 52-194 4Z" fill="var(--world-ridge)"/>
                        <path d="M126 172q67-29 114-4 32 17 84-9" fill="none" stroke="var(--gold-light)" strokeWidth="4"/>
                        <path d="M104 43 133 193 146 182 114 37Z" fill="var(--ground)" opacity=".15"/>
                        <path d="M213 31Q247 72 231 199L260 206Q247 142 267 44Z" fill="var(--ground)" opacity=".13"/>
                    </g>
                    <use href={`#${prefix}-cloth`} fill="none" strokeWidth="5"/>
                </g>
                <path d="M93 50 108 47 112 65 96 69ZM118 175 133 172 137 191 122 194Z" fill="var(--gold)" strokeWidth="3.5"/>
                <circle cx="93" cy="34" r="14" fill="var(--gold-shade)" strokeWidth="4"/>
                <circle cx="90" cy="30" r="10" fill="var(--gold-light)" stroke="none"/>
                <circle cx="87.5" cy="28" r="4" fill="var(--cream)" stroke="none"/>
                <path d="M129 274 126 255 137 262 145 249 153 261 163 252 161 273 151 279 138 279Z" fill={`url(#${prefix}-metal)`} strokeWidth="3.5"/>
                <path fill="var(--action)" strokeWidth="1.5" d="M142 262 145 258 148 262 145 266Z"/>
                <path d="m134 270 21-1" stroke="var(--gold-light)" strokeWidth="3"/>
            </g>
            <g color="var(--gold)">
                <g transform="translate(66 81) scale(1.6)">
                    <use href={`#${prefix}-star`} className="world-spark"/>
                </g>
                <g transform="translate(294 216) scale(1.2)">
                    <use href={`#${prefix}-star`} className="world-spark alt"/>
                </g>
            </g>
            <g color="var(--text)">
                <g transform="translate(65 181) scale(.78)">
                    <use href={`#${prefix}-star`} className="world-spark late"/>
                </g>
                <g transform="translate(321 200) scale(.68)">
                    <use href={`#${prefix}-star`} className="world-spark"/>
                </g>
                <use href={`#${prefix}-star`} transform="translate(69 49) scale(.55)"/>
            </g>
        </svg>
    </>
}
