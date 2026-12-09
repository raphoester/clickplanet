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

export function ChevronIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M6 9.5 12 15.5 18 9.5"/>
    </svg>
}

export function CloseIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M6 6 18 18"/>
        <path d="M18 6 6 18"/>
    </svg>
}

export function ReplyIcon({size = 16}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M9.5 6 4.5 11l5 5"/>
        <path d="M4.5 11H13a6.5 6.5 0 0 1 6.5 6.5V19"/>
    </svg>
}

export function ReportIcon({size = 16}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M5.5 21V4"/>
        <path d="M5.5 4.5c4.5-2.5 8.5 2.5 13 0v9c-4.5 2.5-8.5-2.5-13 0"/>
    </svg>
}
