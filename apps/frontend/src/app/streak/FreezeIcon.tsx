// A streak freeze: an ice cube, flat, with one light edge at the top left and one shade at the bottom right. Sized by
// its CSS when no size is given.
export default function FreezeIcon({size}: {size?: number}) {
    return <svg className="freeze-icon" width={size} height={size} viewBox="0 0 32 32" aria-hidden={true}>
        <g transform="rotate(-8 16 16)">
            <rect x="5" y="5" width="22" height="22" rx="5" fill="var(--freeze)" stroke="var(--ink)" strokeWidth={2.5}/>
            <path d="M9.5 20V12a2.5 2.5 0 0 1 2.5-2.5h8" fill="none" stroke="var(--freeze-light)" strokeWidth={2.5}
                  strokeLinecap="round"/>
            <path d="M22.5 13v7a2.5 2.5 0 0 1-2.5 2.5h-7" fill="none" stroke="var(--freeze-shade)" strokeWidth={2.5}
                  strokeLinecap="round"/>
        </g>
    </svg>
}
