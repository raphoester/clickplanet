// ClickPlanet's bomb slot (Inventory's, with BonusIcon's bomb): a square with no word in it, its count in a pill on its
// corner. A press aims the bomb or puts it away.
export function BombSlot({bombs, armed, onToggle}: {bombs: number, armed: boolean, onToggle: () => void}) {
    const state = armed ? "Aim" : bombs === 0 ? "Empty" : "Ready"
    return (
        <button
            className={`inventory-slot inventory-slot--bomb panel-box${armed ? " inventory-slot--on" : ""}${bombs === 0 ? " inventory-slot--empty" : ""}`}
            aria-label={`Bomb: ${bombs}, ${state}`}
            aria-pressed={armed}
            disabled={bombs === 0 && !armed}
            onClick={onToggle}
        >
            <span className="inventory-box">
                <svg className="bonus-icon" viewBox="0 0 48 48" aria-hidden="true">
                    <path className="bonus-icon-fuse" d="M32 14 Q34 5 40 8"/>
                    <rect className="bonus-icon-dark" x="27" y="11" width="9" height="8" rx="1.5" transform="rotate(40 31.5 15)"/>
                    <circle className="bonus-icon-dark" cx="22" cy="29" r="14"/>
                    <path className="bonus-icon-shine" d="M13 27 A 9 9 0 0 1 20 20"/>
                    <polygon className="bonus-icon-spark" points="41,2 42.6,6.4 47,8 42.6,9.6 41,14 39.4,9.6 35,8 39.4,6.4"/>
                </svg>
            </span>
            <span className="inventory-count">{bombs}</span>
        </button>
    )
}
