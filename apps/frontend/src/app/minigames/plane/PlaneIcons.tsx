import "./PlaneIcons.css"

// The plane battle's two buttons, drawn the same on its field and on the clash's mode card.
export function BombIcon({className}: {className: string}) {
    return <svg viewBox="0 0 64 64" className={className} aria-hidden="true">
        <ellipse cx="32" cy="34" rx="13" ry="20" className="plane-bomb-body"/>
        <path d="M22 14 L32 6 L42 14 Z" className="plane-bomb-body" strokeLinejoin="round"/>
    </svg>
}

export function LoopIcon({className}: {className: string}) {
    return <svg viewBox="0 0 64 64" className={className} aria-hidden="true">
        <path d="M18 54 V 28 A 14 14 0 0 1 46 28 V 38" className="plane-loop-edge" strokeLinecap="round"/>
        <path d="M18 54 V 28 A 14 14 0 0 1 46 28 V 38" className="plane-loop-line" strokeLinecap="round"/>
        <path d="M35 38 L46 53 L57 38 Z" className="plane-loop-head" strokeLinejoin="round"/>
    </svg>
}
