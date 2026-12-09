// ClickPlanet's icons (apps/frontend/src/app/components/icons.tsx), the ones this page uses, and a bot in their style.
type IconProps = {
    size?: number
}

const base = (size: number) => ({
    width: size,
    height: size,
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 2.4,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    "aria-hidden": true,
})

export function CopyIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <rect x="9" y="9" width="11.5" height="11.5" rx="2.6"/>
        <path d="M15 5.5A2 2 0 0 0 13 3.5H5.5a2 2 0 0 0-2 2V13a2 2 0 0 0 2 2"/>
    </svg>
}

export function CrownIcon({size = 14}: IconProps) {
    return <svg {...base(size)} fill="currentColor" strokeWidth={1.6}>
        <path d="M3.5 8.5 8 12l4-6.5 4 6.5 4.5-3.5-2 10h-13z"/>
    </svg>
}

export function BotIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <rect x="4" y="8" width="16" height="12" rx="3.5"/>
        <path d="M12 8V4.5M2 13v3M22 13v3"/>
        <circle cx="12" cy="3.5" r="1" fill="currentColor"/>
        <path d="M9 13.5v1M15 13.5v1"/>
    </svg>
}

export function ChevronIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M6 9.5 12 15.5 18 9.5"/>
    </svg>
}

export function HomeIcon({size = 14}: IconProps) {
    return <svg {...base(size)}>
        <path d="M3.5 11 12 3.5l8.5 7.5"/>
        <path d="M6 9.5V20h12V9.5"/>
        <path d="M10 20v-5.5h4V20"/>
    </svg>
}
