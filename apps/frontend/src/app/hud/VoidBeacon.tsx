import {type ReactNode, useEffect, useLayoutEffect, useRef, useState} from "react"
import {cardPlacement} from "../../domain/cardPlacement.ts"
import {countdownTo} from "../../domain/seasonClock.ts"
import type {VoidStatus} from "../../domain/worldVoid.ts"
import {t, translator} from "../../i18n/page.ts"
import mark from "../components/void-flag.svg"
import {heartAtlas} from "../viewer/voidAnatomy.ts"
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
    recovery: "worldVoid.seedRecovery", cover: "worldVoid.seedCover", helpers: "worldVoid.allies",
} as const

// A spoken equivalent of the two gauges for players using a screen reader.
function levelDescription({supplied, nextLevelTiles, nextLevelBeats, levelHeld}: VoidStatus) {
    if (!nextLevelTiles || supplied === undefined || !nextLevelBeats) return
    const time = translator().countdown(countdownTo(nextLevelBeats * 1500, 0))
    if (supplied < nextLevelTiles) {
        return t("worldVoid.expand", {
            missing: t("common.tiles", {count: nextLevelTiles - supplied}), minimum: nextLevelTiles, time,
        })
    }
    return t(levelHeld ? "worldVoid.hold" : "worldVoid.advancing", {
        tiles: t("common.tiles", {count: nextLevelTiles}), time,
    })
}

// Interpolate just the second between two 1.5 s server beats. A stalled
// connection can never complete an unlock or advance another beat locally.
function RemainingTime({beats, running}: {beats: number, running: boolean}) {
    const [elapsed, setElapsed] = useState(0)
    useEffect(() => {
        if (!running) return
        const timer = setTimeout(() => setElapsed(1), beats % 2 ? 500 : 1000)
        return () => clearTimeout(timer)
    }, [beats, running])
    const remaining = Math.ceil(1.5 * beats) - elapsed
    const digits = (n: number) => translator().number(n, {minimumIntegerDigits: 2})
    return <bdi dir="ltr" role="timer">{digits(Math.floor(remaining / 60))}:{digits(remaining % 60)}</bdi>
}

function RewardHeart({level}: {level: number}) {
    const ref = useRef<HTMLCanvasElement>(null)
    useLayoutEffect(() => {
        if (!ref.current || !window.CanvasRenderingContext2D) return
        const atlas = heartAtlas()
        const side = atlas.height
        const ctx = ref.current.getContext("2d")
        if (!ctx) return
        ctx.clearRect(0, 0, 96, 96)
        ctx.drawImage(atlas, (level - 1) * side, 0, side, side, 0, 0, 96, 96)
    }, [level])
    return <canvas aria-hidden="true" ref={ref} width={96} height={96}/>
}

function Goal({label, current, goal, icon, description}: {
    label: string, current?: number, goal: number, icon: ReactNode, description?: string,
}) {
    const met = current !== undefined && current >= goal
    return <div className={`void-goal ${met ? "complete" : "active"}`}>
        <span className="void-step" aria-hidden="true">{met
            ? <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="3" strokeLinejoin="round">
                <path d="m2 8 4 4 8-8"/>
            </svg> : icon}</span>
        <span>{label}</span>
        <bdi dir="ltr">{current === undefined ? "…" : translator().number(current)} <span>/ {translator().number(goal)}</span></bdi>
        <div className="void-track" role={current === undefined ? "progressbar" : "meter"} aria-label={label}
            aria-valuemin={0} aria-valuemax={goal} aria-valuenow={current === undefined ? undefined : Math.min(goal, current)}
            aria-valuetext={description}>
            {current !== undefined && <span style={{width: `${100 * Math.min(1, current / goal)}%`}}/>}
        </div>
    </div>
}

function TimerGoal({label, beats, running, progress, name, description}: {
    label: string, beats?: number, running: boolean, progress?: number, name?: string, description?: string,
}) {
    return <div className={`void-goal ${running ? "active" : "waiting"}`}>
        <span className="void-step" aria-hidden="true">{name ? translator().number(2) :
            <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2">
                <circle cx="8" cy="8" r="7"/><path d="M8 3v5l3 2"/>
            </svg>}</span>
        <span>{label}</span>
        {!!beats && <span className="void-countdown">
            <svg aria-hidden="true" viewBox="0 0 16 16" fill="currentColor">
                {running ? <path d="M3 1 15 8 3 15Z"/> : <path d="M3 2H7V14H3ZM10 2H14V14H10Z"/>}
            </svg>
            <RemainingTime key={`${beats}-${running}`} beats={beats} running={running}/>
        </span>}
        {progress !== undefined && <div className="void-track" role="progressbar" aria-label={name ?? label}
            aria-valuetext={description} aria-valuemin={0} aria-valuemax={100} aria-valuenow={progress}>
            <span style={{width: `${progress}%`}}/>
        </div>}
    </div>
}

function Reward({level, title, caption, movingHearts, state = "locked"}: {
    level: number, title: string, caption: string, movingHearts?: number, state?: "locked" | "arriving" | "landed",
}) {
    return <div className={`void-reward ${state}`}>
        <svg aria-hidden="true" viewBox="0 0 16 16" fill="currentColor">
            {state === "landed" ? <path d="m2 8 4 4 8-8" fill="none" stroke="currentColor" strokeWidth="3" strokeLinejoin="round"/> :
                state === "arriving" ? <path d="M7 1h2v10l4-4 2 2-7 7-7-7 2-2 4 4Z"/> :
                <path d="M3 7V5a5 5 0 0 1 10 0v2h1v8H2V7zm2 0h6V5a3 3 0 0 0-6 0zM7 10v3h2v-3z" fillRule="evenodd"/>}
        </svg>
        <div><span>{caption}</span>{title}</div>
        {movingHearts ? <bdi dir="ltr" className="void-moving-hearts" role="img"
            aria-label={`${translator().number(movingHearts)} × ${t("reaction.heart")}`}>
            <Heart/>{translator().number(movingHearts)}
        </bdi> : <RewardHeart level={level}/>}
    </div>
}

function TileGoal({supplied, goal}: {supplied?: number, goal: number}) {
    return <Goal label={t("worldVoid.holdTiles")} current={supplied} goal={goal} icon={translator().number(1)}
        description={supplied === undefined ? undefined : t("common.tiles", {count: supplied})}/>
}

function Unlock({status, next}: {status: VoidStatus, next: number}) {
    const {supplied, nextLevelTiles: goal, nextLevelBeats: beats, levelProgress = 0} = status
    const met = !!goal && supplied !== undefined && supplied >= goal
    const running = met && !status.levelHeld && !status.paused && !status.remainingBeats
    const level = t("level.level", {level: next})
    const skill = t(abilities[next - 1])
    const name = `${level} · ${skill}`
    return <div className="void-unlock" role="group" aria-label={name}>
        {!!goal && <TileGoal supplied={supplied} goal={goal}/>}
        <TimerGoal label={t("worldVoid.timeLeft")} name={name} beats={beats} running={running}
            progress={levelProgress} description={levelDescription(status)}/>
        <Reward level={next} title={skill} caption={level}/>
    </div>
}

function Territory({supplied}: {supplied?: number}) {
    return supplied ? <span className="void-heart-area">
        {t("worldVoid.territory")}<bdi>{t("common.tiles", {count: supplied})}</bdi>
    </span> : null
}

// A cooldown is a chance to try again. Only the heart that actually
// launched the spore can show a journey or count down to its arrival.
function Departure({status, full}: {status: VoidStatus, full: boolean}) {
    const {arrivalBeats, journeyBeats, seedBlock, seedHeld, seedWait, otherSeeding, paused} = status
    if (paused) return <span className="void-condition">{t("worldVoid.paused")}</span>
    if (arrivalBeats && !otherSeeding) {
        const progress = journeyBeats ? Math.max(0, 100 * (1 - arrivalBeats / journeyBeats)) : undefined
        return <TimerGoal label={t("worldVoid.arrival")} beats={arrivalBeats} running={!seedHeld} progress={progress}/>
    }
    const reason = status.budding ? t("worldVoid.seedBirth") : seedBlock ? t(seedBlocks[seedBlock])
        : seedHeld ? t("worldVoid.seedHeld") : undefined
    if (reason) return <span className="void-condition">{reason}</span>
    if (!full) return null
    if (seedWait) return <TimerGoal label={t("worldVoid.nextAttempt")} beats={seedWait} running/>
    return <span className="void-condition">{t(otherSeeding ? "worldVoid.seedOther" : "worldVoid.allies")}</span>
}

function Colony({status, energy, capacity}: {status: VoidStatus, energy: number, capacity: number}) {
    const {seedMinimum, supplied, colonyTiles, arrivalBeats, otherSeeding, movingHearts} = status
    const needsLand = !movingHearts && !!seedMinimum && (supplied === undefined || supplied < seedMinimum)
    const level = t("level.short", {level: 1})
    const tiles = colonyTiles ? t("common.tiles", {count: colonyTiles}) : ""
    const caption = movingHearts ? tiles : tiles ? `${level} · ${tiles}` : level
    if (status.landed && !status.paused) {
        return <div className="void-unlock void-colony" role="status">
            <Reward level={1} title={t("worldVoid.founded")} caption={caption} movingHearts={movingHearts} state="landed"/>
        </div>
    }
    const reward = t("worldVoid.newColony")
    return <>
        {!needsLand && <Territory supplied={supplied}/>}
        <div className="void-unlock void-colony" role="group" aria-label={reward}>
            {needsLand && <TileGoal supplied={supplied} goal={seedMinimum}/>}
            {!movingHearts && <Goal label={t("worldVoid.energy")} current={energy} goal={capacity} icon={<Heart/>}
                description={energy < capacity ? t("worldVoid.seedEnergy", {energy: capacity - energy}) : undefined}/>}
            <Departure status={status} full={!needsLand && energy === capacity}/>
            <Reward level={1} title={reward} caption={caption} movingHearts={movingHearts}
                state={arrivalBeats && !otherSeeding ? "arriving" : "locked"}/>
        </div>
    </>
}

// While protected the player needs the exact balance. Show the maximum
// only when it gives scale to an exposed heart or the next spore.
function Balance({energy, capacity, compact, exposed}: {
    energy: number, capacity: number, compact?: boolean, exposed?: boolean,
}) {
    const meter = {role: "meter", "aria-label": t("worldVoid.energy"),
        "aria-valuemin": 0, "aria-valuemax": capacity, "aria-valuenow": energy}
    if (compact) return <bdi className="void-balance" {...meter}><Heart/>{translator().number(energy)}</bdi>
    return <>
        <strong><Heart/>{t(exposed ? "worldVoid.exposed" : "worldVoid.energy")}
            <bdi dir="ltr">{translator().number(energy)} / {translator().number(capacity)}</bdi>
        </strong>
        <div className="void-heart-energy" {...meter}>
            <span style={{width: `${100 * energy / capacity}%`}}/>
        </div>
    </>
}

// A tap still strikes an exposed heart. The tip follows server acknowledgments
// and is transparent to the next click, including a fast second touch.
export function VoidHeartTip({status}: {status: VoidStatus}) {
    const {pressedHeart, paused, remainingBeats, sealedHeart, hits: energy, energyCapacity: capacity} = status
    const {level, supplied, seedMinimum, aid} = status
    const unlocked = level ? abilities[level - 1] : undefined
    const next = level && abilities[level] ? level + 1 : undefined
    const exposed = !!unlocked && sealedHeart === false && !paused && !remainingBeats
    const colony = !exposed && (!!status.movingHearts || level === abilities.length && !!(seedMinimum || status.arrivalBeats))
    const compact = !!unlocked && !exposed && (!colony || !!status.movingHearts || status.landed && !paused)
    const tip = useRef<HTMLDivElement>(null)
    const hint = colony || exposed ? undefined
        : paused ? t("worldVoid.paused")
        : remainingBeats ? t("worldVoid.eruption", {seconds: Math.ceil(remainingBeats * 1.5)})
        : next ? undefined
        : status.migrating ? t("worldVoid.spore")
        : !sealedHeart ? undefined
        : status.contracting ? t("worldVoid.contracting")
        : status.seeding ? t("worldVoid.seeding")
        : undefined
    useLayoutEffect(() => {
        const node = tip.current
        if (!node || !pressedHeart) return
        const {point, touch} = pressedHeart
        const {x, y} = cardPlacement(point, node.getBoundingClientRect(),
            {width: window.innerWidth, height: window.innerHeight}, touch, aid?.point)
        node.style.left = `${x}px`
        node.style.top = `${y}px`
    }, [pressedHeart, hint, energy, capacity, aid?.point, level, supplied, status.nextLevelTiles, status.nextLevelBeats,
        colony, status.landed, exposed, paused, seedMinimum, status.seedBlock, status.budding, status.arrivalBeats, status.seedHeld,
        status.otherSeeding, status.seedWait, status.colonyTiles, status.movingHearts])
    if (!pressedHeart || !energy || !capacity) return null
    return <div ref={tip} role="tooltip" className={`void-heart-tip${exposed ? " void-exposed" : ""}`}>
        {level !== undefined && unlocked && <div className="void-heart-level">
            <span>{t("level.short", {level})}</span>
            {t(unlocked)}
            {compact && <Balance compact energy={energy} capacity={capacity}/>}
        </div>}
        {colony ? <Colony key={pressedHeart.spot} status={status} energy={energy} capacity={capacity}/> : <>
            {!compact && <Balance exposed={exposed} energy={energy} capacity={capacity}/>}
            {!exposed && (next ? <Unlock key={pressedHeart.spot} status={status} next={next}/> : <Territory supplied={supplied}/>)}
        </>}
        {hint && <span className="void-heart-hint">{hint}</span>}
    </div>
}
