import {useLayoutEffect, useRef} from "react"
import {cardPlacement} from "../../domain/cardPlacement.ts"
import type {VoidStatus} from "../../domain/worldVoid.ts"
import {t, translator} from "../../i18n/page.ts"
import mark from "../components/void-flag.svg"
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
        <img className="void-beacon-mark" src={mark} alt=""/>
        <span className="void-beacon-overview">
            <strong>Void</strong>
            <span className="void-beacon-counts">
                <svg aria-hidden="true" viewBox="0 0 16 16" fill="currentColor"><path d="M8 0 15 4V12L8 16 1 12V4Z"/></svg>
                {translator().number(area)}
                <Heart/>
                {translator().number(hearts)}
            </span>
        </span>
        <svg className="void-beacon-aim" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5">
            <circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="1"/>
            <path d="M12 0V6M12 18V24M0 12H6M18 12H24"/>
        </svg>
    </button>
}

const abilities = [
    "worldVoid.growth", "worldVoid.brood", "worldVoid.bridges", "worldVoid.supply", "worldVoid.metastasis",
] as const

const seedBlocks = {
    maturity: "worldVoid.seedMaturity", companion: "worldVoid.seedCompanion", birth: "worldVoid.seedBirth",
    recovery: "worldVoid.seedRecovery", cover: "worldVoid.seedCover", helpers: "worldVoid.seedSupport",
} as const

// The shared rest only gates the next attempt. An arrival countdown
// starts once the server locks in a destination and stops on a hold.
function seedHint(status: VoidStatus) {
    const {arrivalBeats, seedWait, seedBlock, seedMinimum, supplied, hits, energyCapacity} = status
    if (status.seedHeld) return t("worldVoid.seedHeld")
    if (arrivalBeats) return t(status.otherSeeding ? "worldVoid.seedOtherArrival" : "worldVoid.seedArrival",
        {seconds: Math.ceil(arrivalBeats * 1.5)})
    if (seedWait) return t("worldVoid.seedWait", {seconds: Math.ceil(seedWait * 1.5)})
    if (status.otherSeeding) return t("worldVoid.seedOther")
    if (seedMinimum && supplied !== undefined && supplied < seedMinimum) {
        return t("worldVoid.seedTiles", {tiles: t("common.tiles", {count: seedMinimum - supplied})})
    }
    if (status.budding) return t("worldVoid.seedBirth")
    if (seedBlock) return t(seedBlocks[seedBlock])
    if (!status.seeding) return t("worldVoid.seedSupport")
    if (hits && energyCapacity && hits < energyCapacity) return t("worldVoid.seedEnergy", {energy: energyCapacity - hits})
    return t("worldVoid.seeding")
}

// A tap still strikes an exposed heart. The tip follows server acknowledgments
// and is transparent to the next click, including a fast second touch.
export function VoidHeartTip({status}: {status: VoidStatus}) {
    const {pressedHeart, paused, remainingBeats, sealedHeart, hits: energy, energyCapacity: capacity} = status
    const {level, supplied, nextLevelTiles, levelProgress, creditedElsewhere, creditedRemotely, seedMinimum} = status
    const unlocked = level ? abilities[level - 1] : undefined
    const next = level ? abilities[level] : undefined
    const missing = next && nextLevelTiles && supplied !== undefined ? Math.max(0, nextLevelTiles - supplied) : 0
    const tip = useRef<HTMLDivElement>(null)
    const hint = paused ? t("worldVoid.paused")
        : remainingBeats ? t("worldVoid.eruption", {seconds: Math.ceil(remainingBeats * 1.5)})
        : seedMinimum || status.arrivalBeats ? seedHint(status)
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
    }, [pressedHeart, hint, energy, capacity, aided, level, supplied, missing, levelProgress, nextLevelTiles,
        creditedElsewhere, creditedRemotely, seedMinimum])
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
            {!!seedMinimum && <bdi>{t("worldVoid.minimum", {count: seedMinimum})}</bdi>}
            {next && !!levelProgress && <bdi>{t("worldVoid.progress", {
                percent: translator().number(levelProgress / 100, {style: "percent"}),
            })}</bdi>}
        </span>}
        {!!creditedRemotely && <span className="void-heart-detail">
            {t("worldVoid.remote", {tiles: t("common.tiles", {count: creditedRemotely})})}
        </span>}
        {!!creditedElsewhere && <span className="void-heart-detail void-heart-elsewhere">
            {t("worldVoid.elsewhere", {tiles: t("common.tiles", {count: creditedElsewhere})})}
        </span>}
        {next && !!nextLevelTiles && supplied !== undefined && <span className="void-heart-hint">
            {missing > 0 ? t("worldVoid.missing", {tiles: t("common.tiles", {count: missing})})
                : t("worldVoid.xpFloor", {tiles: t("common.tiles", {count: nextLevelTiles})})}
        </span>}
        {hint && <span className="void-heart-hint">{hint}</span>}
        {aided && <span className="void-heart-aid">{t("worldVoid.aided")}</span>}
    </div>
}
