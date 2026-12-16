import {t, translator} from "../../../i18n/page.ts"
import blaster from "../../clashes/icons/flag-blaster.svg"
import {canActivate} from "./charges.ts"
import {BONUS_CAPACITY, FIRE_DURATION, FLAG_HZ, GUST_DURATION, SHIELD_DURATION, type FlagBonus, type FlagPilot} from "./types.ts"
import "./inventory.css"

const BONUSES = [
    {kind: "gust", duration: GUST_DURATION, key: "1"},
    {kind: "shield", duration: SHIELD_DURATION, key: "2"},
    {kind: "fire", duration: FIRE_DURATION, key: "3"},
] as const

type Props = {pilot: FlagPilot, time: number, activate: (kind: FlagBonus) => void}

export default function Inventory({pilot, time, activate}: Props) {
    const tr = translator()
    const picked = pilot.pickupTick && time - pilot.pickupTick / FLAG_HZ < 0.6 ? pilot.pickupKind : undefined
    return <div className="fc-inventory" dir="ltr">
        {BONUSES.map(({kind, duration, key}) => {
            const count = pilot[`${kind}Charges`] ?? 0
            const capacity = tr.number(BONUS_CAPACITY[kind])
            const left = ((pilot[`${kind}Until`] ?? 0) - Math.max(0, time)) / duration
            const disabled = !canActivate(pilot, kind, time)
            const label = t(`flagChase.${kind}`)
            return <button key={kind} type="button" className="fc-bonus panel-box" data-kind={kind}
                           disabled={disabled} data-active={left > 0} title={label} aria-keyshortcuts={key}
                           aria-label={`${label} ${tr.number(count)}/${capacity}`}
                           onPointerDown={(event) => {
                               // A second thumb is a non-primary pointer. Leave the first finger on the stick.
                               if (disabled || event.button !== 0) return
                               event.preventDefault()
                               activate(kind)
                           }}
                           onClick={(event) => {
                               // Keyboard and assistive activation have no preceding pointer press.
                               if (!disabled && event.detail === 0) activate(kind)
                           }}>
                <BonusIcon kind={kind}/>
                <kbd>{key}</kbd>
                <span className="fc-stock">{tr.number(count)}<small>/{capacity}</small></span>
                {left > 0 && <span className="fc-duration">
                    <span style={{transform: `scaleX(${Math.min(1, left)})`}}/>
                </span>}
                {picked === kind && <span key={pilot.pickupTick} className="fc-bonus-pulse"/>}
            </button>
        })}
    </div>
}

// Match the silhouettes on the field at thumb size without loading a second 3D scene.
function BonusIcon({kind}: {kind: FlagBonus}) {
    if (kind === "fire") return <img src={blaster} alt="" draggable={false}/>
    return <svg viewBox="0 0 40 40" aria-hidden="true" fill="var(--text)" stroke="var(--ink)" strokeWidth="2.5">
        {kind === "gust" ? <>
            <circle cx="20" cy="20" r="18" fill="var(--fc-tint)"/>
            <path d="M7 15Q10 8 17 7" stroke="var(--text)" fill="none" strokeLinecap="round"/>
            <path d="M27 5 9 23h9l-5 12 18-18h-9Z" strokeLinejoin="round"/>
        </> : <>
            <path d="M20 2 37 8 35 25 20 38 5 25 3 8Z" fill="var(--virus-light)"/>
            <g stroke="none">
                <path d="M20 5 34 10 32 24 20 34 8 24 6 10Z" fill="var(--virus)"/>
                <path d="M20 5 6 10 8 24 20 34Z" fill="var(--fc-tint)"/>
                <path d="M20 5 6 10 20 21Z" fill="var(--virus-light)"/>
                <path d="M20 9 23 17 29 19 23 21 20 30 17 21 11 19 17 17Z"/>
            </g>
        </>}
    </svg>
}
