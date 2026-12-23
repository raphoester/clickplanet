import {useLayoutEffect, useRef} from "react"
import {cardPlacement} from "../../domain/cardPlacement.ts"
import type {VoidStatus} from "../../domain/worldVoid.ts"
import {t, translator} from "../../i18n/page.ts"
import "./VoidBeacon.css"

function Heart() {
    return <svg className="void-heart-mark" aria-hidden="true" viewBox="0 0 16 16" fill="currentColor">
        <path d="M8 15C6 13 0 9 0 5 0 0 6 0 8 3 10 0 16 0 16 5 16 9 10 13 8 15Z"/>
    </svg>
}

// The locator lives inside the leaderboard. It never floats above the map.
export default function VoidBeacon({status: {area, hearts}, go}: {status: VoidStatus, go: () => void}) {
    const label = t("worldVoid.go", {area, hearts})
    return <button type="button" className="void-beacon panel-box" onClick={go} aria-label={label} title={label}>
        <strong>Void</strong>
        <svg aria-hidden="true" viewBox="0 0 16 16" fill="currentColor"><path d="M8 0 15 4V12L8 16 1 12V4Z"/></svg>
        {translator().number(area)}
        <Heart/>
        {translator().number(hearts)}
        <svg className="void-beacon-aim" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
            <circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="1"/>
            <path d="M12 0V6M12 18V24M0 12H6M18 12H24"/>
        </svg>
    </button>
}

const abilities = [
    "worldVoid.growth", "worldVoid.brood", "worldVoid.bridges", "worldVoid.supply", "worldVoid.metastasis",
] as const

// A tap still strikes an exposed heart. The tip follows server acknowledgments
// and is transparent to the next click, including a fast second touch.
export function VoidHeartTip({status}: {status: VoidStatus}) {
    const {pressedHeart, paused, remainingBeats, sealedHeart, hits: energy, energyCapacity: capacity} = status
    const {level, supplied, nextLevelTiles, levelProgress} = status
    const unlocked = level ? abilities[level - 1] : undefined
    const next = level ? abilities[level] : undefined
    const missing = next && nextLevelTiles && supplied !== undefined ? Math.max(0, nextLevelTiles - supplied) : 0
    const tip = useRef<HTMLDivElement>(null)
    const hint = paused ? t("worldVoid.paused")
        : remainingBeats ? t("worldVoid.eruption", {seconds: Math.ceil(remainingBeats * 1.5)})
        : status.migrating ? t("worldVoid.spore")
        : !sealedHeart ? undefined
        : status.contracting ? t("worldVoid.contracting")
        : status.budding ? t("worldVoid.budding")
        : status.seeding ? t("worldVoid.seeding")
        : undefined
    const aided = status.aided && sealedHeart && !paused && !remainingBeats
    useLayoutEffect(() => {
        const node = tip.current
        if (!node || !pressedHeart) return
        const {point, touch} = pressedHeart
        const {x, y} = cardPlacement(point, node.getBoundingClientRect(),
            {width: window.innerWidth, height: window.innerHeight}, touch)
        node.style.left = `${x}px`
        node.style.top = `${y}px`
    }, [pressedHeart, hint, energy, capacity, aided, level, supplied, missing, levelProgress])
    if (!pressedHeart || !energy || !capacity) return null
    const label = t("worldVoid.energy")
    return <div ref={tip} role="tooltip" className="void-heart-tip">
        {level !== undefined && unlocked && <div className="void-heart-level">
            <span>{t("level.short", {level})}</span>
            {t(unlocked)}
        </div>}
        <strong><Heart/>{label}
            <bdi dir="ltr">{translator().number(energy)} / {translator().number(capacity)}</bdi>
        </strong>
        <div className="void-heart-energy" role="meter" aria-label={label}
            aria-valuemin={0} aria-valuemax={capacity} aria-valuenow={energy}>
            <span style={{width: `${100 * energy / capacity}%`}}/>
        </div>
        {level !== undefined && next && <div className="void-heart-next">
            <span aria-hidden="true">→</span>
            {t("level.short", {level: level + 1})} · {t(next)}
        </div>}
        {supplied !== undefined && supplied > 0 && <span className="void-heart-area">
            {t("common.tiles", {count: supplied})}
            {next && !!levelProgress && <bdi>{t("worldVoid.progress", {
                percent: translator().number(levelProgress / 100, {style: "percent"}),
            })}</bdi>}
        </span>}
        {missing > 0 && <span className="void-heart-hint">
            {t("worldVoid.missing", {tiles: t("common.tiles", {count: missing})})}
        </span>}
        {hint && <span className="void-heart-hint">{hint}</span>}
        {aided && <span className="void-heart-aid">{t("worldVoid.aided")}</span>}
    </div>
}
