export type IconProps = {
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

export function TrendIcon({size = 8, down}: IconProps & {down: boolean}) {
    return <svg width={size} height={size} viewBox="0 0 10 10" fill="currentColor" stroke="currentColor"
                strokeWidth={1.6} strokeLinejoin="round" aria-hidden={true}>
        <path d={down ? "M1.5 2.5h7L5 8.5z" : "M1.5 7.5h7L5 1.5z"}/>
    </svg>
}

// Points to the inline start: mirrored in a right-to-left page (base.css).
export function BackIcon({size = 22}: IconProps) {
    return <svg {...base(size)} className="icon-back">
        <path d="M14.5 5.5 8 12l6.5 6.5"/>
    </svg>
}

// Points to the inline end: next, go on. Mirrored in a right-to-left page (base.css).
export function NextIcon({size = 22}: IconProps) {
    return <svg {...base(size)} className="icon-next">
        <path d="M9.5 5.5 16 12l-6.5 6.5"/>
    </svg>
}

export function HideIcon({size = 20}: IconProps) {
    return <svg {...base(size)}>
        <path d="M11.5 6.5 6 12l5.5 5.5"/>
        <path d="M18 6.5 12.5 12l5.5 5.5"/>
    </svg>
}

export function CloseIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M6 6 18 18"/>
        <path d="M18 6 6 18"/>
    </svg>
}

export function SwapIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M4 8h13l-3.5-3.5"/>
        <path d="M20 16H7l3.5 3.5"/>
    </svg>
}

export function LockIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <rect x="5" y="11" width="14" height="10" rx="2"/>
        <path d="M8 11V8a4 4 0 0 1 8 0v3"/>
    </svg>
}

export function ShareIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <circle cx="18" cy="5" r="2.6"/>
        <circle cx="6" cy="12" r="2.6"/>
        <circle cx="18" cy="19" r="2.6"/>
        <path d="M8.3 10.7 15.7 6.5"/>
        <path d="M8.3 13.3 15.7 17.5"/>
    </svg>
}

export function CameraIcon({size = 20}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <path d="M3 8.8a2 2 0 0 1 2-2h2.3l1.3-2.1h6.8l1.3 2.1H19a2 2 0 0 1 2 2v8.4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>
        <circle cx="12" cy="12.9" r="3.5"/>
    </svg>
}

export function CopyIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <rect x="9" y="9" width="11.5" height="11.5" rx="2.6"/>
        <path d="M15 5.5A2 2 0 0 0 13 3.5H5.5a2 2 0 0 0-2 2V13a2 2 0 0 0 2 2"/>
    </svg>
}

export function DownloadIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M12 3.5v11"/>
        <path d="M7 10l5 4.5 5-4.5"/>
        <path d="M4 19.5h16"/>
    </svg>
}

export function SearchIcon({size = 20}: IconProps) {
    return <svg {...base(size)} strokeWidth={2} className="input-search-icon">
        <circle cx="11" cy="11" r="7"/>
        <path d="M16.5 16.5 21 21"/>
    </svg>
}

export function MailIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <rect x="3" y="5.5" width="18" height="13" rx="2.5"/>
        <path d="m4 8 8 5.5L20 8"/>
    </svg>
}

export function InfoIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <circle cx="12" cy="12" r="8.5"/>
        <path d="M12 11v5.5"/>
        <path d="M12 7.5h.01"/>
    </svg>
}

export function ClipIcon({size = 18}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M20 11.5 12.2 19.3a5 5 0 0 1-7.1-7.1l8.2-8.2a3.4 3.4 0 0 1 4.8 4.8l-8.1 8.1a1.7 1.7 0 0 1-2.4-2.4l7.4-7.4"/>
    </svg>
}

export function FilmIcon({size = 20}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/>
        <path d="M10 9.2v5.6l4.8-2.8z"/>
    </svg>
}

export function CheckIcon({size = 16}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.8}>
        <path d="M5 12.5 10 17.5 19 7.5"/>
    </svg>
}

export function DiscordIcon({size = 22}: IconProps) {
    return <svg {...base(size)} viewBox="0 0 127.14 96.36" fill="currentColor" stroke="none">
        <path d="M107.7 8.07A105.15 105.15 0 0 0 81.47 0a72.06 72.06 0 0 0-3.36 6.83 97.68 97.68 0 0 0-29.11 0A72.37 72.37 0 0 0 45.64 0a105.89 105.89 0 0 0-26.25 8.09C2.79 32.65-1.71 56.6.54 80.21a105.73 105.73 0 0 0 32.17 16.15 77.7 77.7 0 0 0 6.89-11.11 68.42 68.42 0 0 1-10.85-5.18c.91-.66 1.8-1.34 2.66-2a75.57 75.57 0 0 0 64.32 0c.87.71 1.76 1.39 2.66 2a68.68 68.68 0 0 1-10.87 5.19 77 77 0 0 0 6.89 11.1 105.25 105.25 0 0 0 32.19-16.14c2.64-27.38-4.51-51.11-18.9-72.15zM42.45 65.69C36.18 65.69 31 60 31 53s5-12.74 11.43-12.74S54 46 53.89 53s-5.05 12.69-11.44 12.69zm42.24 0C78.41 65.69 73.25 60 73.25 53s5-12.74 11.44-12.74S96.23 46 96.12 53s-5.04 12.69-11.43 12.69z"/>
    </svg>
}

export function TikTokIcon({size = 22}: IconProps) {
    return <svg {...base(size)}>
        <path d="M14 3v11.5a3.5 3.5 0 1 1-3.5-3.5"/>
        <path d="M14 3a5 5 0 0 0 5 5"/>
    </svg>
}

export function InstagramIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <rect x="3" y="3" width="18" height="18" rx="5"/>
        <circle cx="12" cy="12" r="4"/>
        <circle cx="17.5" cy="6.5" r="0.5" fill="currentColor"/>
    </svg>
}

export function YouTubeIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <rect x="2.5" y="5" width="19" height="14" rx="4.5"/>
        <path d="M10 9.2v5.6l4.8-2.8z" fill="currentColor"/>
    </svg>
}

export function UserIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <circle cx="12" cy="8" r="4"/>
        <path d="M4.5 20.5a7.5 7.5 0 0 1 15 0"/>
    </svg>
}

export function ShopIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <path d="M5 8h14l-1.2 11.2a1.6 1.6 0 0 1-1.6 1.4H7.8a1.6 1.6 0 0 1-1.6-1.4z"/>
        <path d="M9 10.5V7a3 3 0 0 1 6 0v3.5"/>
    </svg>
}

export function UsersIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <circle cx="9" cy="8.5" r="3.5"/>
        <path d="M2.5 19.5a6.5 6.5 0 0 1 13 0"/>
        <path d="M15.5 5.2a3.5 3.5 0 0 1 0 6.6"/>
        <path d="M18 14.2a6.5 6.5 0 0 1 3.5 5.3"/>
    </svg>
}

export function PlayIcon({size = 18}: IconProps) {
    return <svg {...base(size)} fill="currentColor" strokeWidth={1.6}>
        <path d="M7.5 5.2v13.6L18.5 12z"/>
    </svg>
}

export function PauseIcon({size = 18}: IconProps) {
    return <svg {...base(size)} fill="currentColor" strokeWidth={1.6}>
        <rect x="6.5" y="5.5" width="3.6" height="13" rx="0.8"/>
        <rect x="13.9" y="5.5" width="3.6" height="13" rx="0.8"/>
    </svg>
}

export function CrownIcon({size = 14}: IconProps) {
    return <svg {...base(size)} fill="currentColor" strokeWidth={1.6}>
        <path d="M3.5 8.5 8 12l4-6.5 4 6.5 4.5-3.5-2 10h-13z"/>
    </svg>
}

export function AddReactionIcon({size = 16}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M20.5 12.5A8.5 8.5 0 1 1 11.5 3.5"/>
        <path d="M8.5 14.5c.9 1.2 2.1 1.8 3.5 1.8s2.6-.6 3.5-1.8"/>
        <path d="M9 9.8h.01M15 9.8h.01"/>
        <path d="M18.5 2.5v6M15.5 5.5h6"/>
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

export function TrophyIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <path d="M8 20.5h8M12 16.5v4"/>
        <path d="M7 3.5h10v5a5 5 0 0 1-10 0z"/>
        <path d="M17 5h2.5a2 2 0 0 1 0 4H17M7 5H4.5a2 2 0 0 0 0 4H7"/>
    </svg>
}

export function TargetIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <circle cx="12" cy="12" r="8.5"/>
        <circle cx="12" cy="12" r="4.5"/>
        <circle cx="12" cy="12" r="0.8" fill="currentColor"/>
    </svg>
}

export function ChatIcon({size = 22}: IconProps) {
    return <svg {...base(size)} strokeWidth={2}>
        <path d="M4 5h16v11H10l-5 4v-4H4z"/>
    </svg>
}

export function SettingsIcon({size = 22}: IconProps) {
    return <svg {...base(size)}>
        <path d="M4 7h8"/>
        <path d="M18 7h2"/>
        <circle cx="15" cy="7" r="2.6"/>
        <path d="M4 17h2"/>
        <path d="M12 17h8"/>
        <circle cx="9" cy="17" r="2.6"/>
    </svg>
}

export function ClockIcon({size = 18}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.4}>
        <circle cx="12" cy="12" r="8.5"/>
        <path d="M12 7.5V12l3 2"/>
    </svg>
}

export function HourglassIcon({size = 12}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.6}>
        <path d="M6 3h12M6 21h12M7 3v3l5 6-5 6v3M17 3v3l-5 6 5 6v3"/>
    </svg>
}

export function SwordsIcon({size = 18}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.6}>
        <path d="M14.5 17.5L4 7 3 3l4 1 10.5 10.5M13 19l6-6M16 16l4 4M19 21l2-2M12 9l5-5 4-1-1 4-5 5M9 12l-2.5 2.5M12 15l-2.5 2.5M5 13l6 6M8 16l-4 4M3 19l2 2"/>
    </svg>
}

export function FlagIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M5 21V4"/>
        <path d="M5 4h11l-2.5 4.5L16 13H5"/>
    </svg>
}

export function PinIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M12 21s-6.5-6.2-6.5-11a6.5 6.5 0 0 1 13 0c0 4.8-6.5 11-6.5 11z"/>
        <circle cx="12" cy="10" r="2.3"/>
    </svg>
}

export function PictureIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <rect x="3.5" y="5" width="17" height="14" rx="2"/>
        <path d="m3.5 16 5-5 4 4 2.5-2.5 5.5 5.5"/>
        <circle cx="15.5" cy="9.5" r="1.3"/>
    </svg>
}

export function HomeIcon({size = 14}: IconProps) {
    return <svg {...base(size)}>
        <path d="M3.5 11 12 3.5l8.5 7.5"/>
        <path d="M6 9.5V20h12V9.5"/>
        <path d="M10 20v-5.5h4V20"/>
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

export function ShieldIcon({size = 14}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M12 2.8 4.5 5.6v6c0 4.6 3.1 8 7.5 9.6 4.4-1.6 7.5-5 7.5-9.6v-6z"/>
        <path d="m8.8 12 2.3 2.3 4.3-4.6"/>
    </svg>
}

export function TruckIcon({size = 18}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M14 16.5V6H3v10.5h2"/>
        <path d="M14 9.5h3.8l3.2 3.8v3.2h-1.5"/>
        <path d="M9 16.5h6.5"/>
        <circle cx="7" cy="17" r="2"/>
        <circle cx="17.5" cy="17" r="2"/>
    </svg>
}

export function FinishFlagIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M5 21V4"/>
        <path d="M5 4h14v9H5"/>
        <path d="M5 4h4.7v4.5H5zM14.3 4H19v4.5h-4.7zM9.7 8.5h4.6V13H9.7z" fill="currentColor" strokeWidth={1}/>
    </svg>
}

export function MutedIcon({size = 18}: IconProps) {
    return <svg {...base(size)}>
        <path d="M3.5 9.5h3.5l4.5-4v13l-4.5-4H3.5z"/>
        <path d="m15.5 9.5 5 5M20.5 9.5l-5 5"/>
    </svg>
}

export function WaveIcon({size = 22}: IconProps) {
    return <svg {...base(size)} className="wave-icon">
        <path d="M2 9c2.5 0 2.5-3 5-3s2.5 3 5 3 2.5-3 5-3 2.5 3 5 3"/>
        <path d="M2 17c2.5 0 2.5-3 5-3s2.5 3 5 3 2.5-3 5-3 2.5 3 5 3"/>
    </svg>
}

export function SignalLostIcon({size = 18}: IconProps) {
    return <svg {...base(size)} strokeWidth={2.2}>
        <path d="M12 19.5h.01"/>
        <path d="M8.6 15.6a4.8 4.8 0 0 1 6.8 0"/>
        <path d="M5.2 12.2a9.6 9.6 0 0 1 13.6 0"/>
        <path d="M1.8 8.8a14.4 14.4 0 0 1 20.4 0"/>
        <path d="M3.5 3.5l17 17"/>
    </svg>
}
