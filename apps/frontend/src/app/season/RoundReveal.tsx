import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {ClosedRound, RoundStanding} from "../../backends/standings.ts"
import {Champion, championOf} from "../../domain/champion.ts"
import {Move, moveOf, podiumOf, RevealRow, revealRowsOf, ROUND_REVEAL} from "../../domain/roundReveal.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import RankCoin from "@clickplanet/ui/RankCoin.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import "../titles/TitleUnlocked.css"
import {roundOverLine, winsLine} from "./seasonLines.ts"
import {Trophy} from "./SeasonFacts.tsx"
import "./Moment.css"
import "./RoundReveal.css"

const COUNT_STEPS = 24

export type RoundRevealProps = {
    closed: ClosedRound
    results?: boolean
    countryCode: string
    play: PlaySound
    // A day the flag won: its video is offered.
    onMakeVideo?: () => void
    onClose: () => void
}

type Stage = "podium" | "table" | "champion"

export default function RoundReveal({closed, results = false, countryCode, play, onMakeVideo, onClose}: RoundRevealProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const [podium] = useState(() => results ? [] : podiumOf(closed))
    const [rows] = useState(() => revealRowsOf(closed, countryCode))
    const [champion] = useState(() => championOf(closed))
    const [stage, setStage] = useState<Stage>(podium.length > 0 ? "podium" : "table")
    const [moved, setMoved] = useState(false)
    const [ready, setReady] = useState(false)
    const last: Stage = champion ? "champion" : rows.length > 0 ? "table" : "podium"

    useEffect(() => {
        play("title")
    }, [play])

    useEffect(() => {
        if (stage === "champion") play("title")
    }, [play, stage])

    useEffect(() => {
        if (stage !== "podium") return
        const timer = setTimeout(() => last === "podium" ? setReady(true) : setStage("table"), ROUND_REVEAL.podium * 1000)
        return () => clearTimeout(timer)
    }, [stage, last])

    useEffect(() => {
        if (stage !== "table") return
        const settled = (ROUND_REVEAL.slide + ROUND_REVEAL.settle) * 1000
        const slide = setTimeout(() => setMoved(true), ROUND_REVEAL.slide * 1000)
        const settle = last === "table"
            ? setTimeout(() => setReady(true), settled)
            : setTimeout(() => setStage("champion"), settled + ROUND_REVEAL.hold * 1000)
        return () => {
            clearTimeout(slide)
            clearTimeout(settle)
        }
    }, [stage, last])

    useEffect(() => {
        if (stage !== "champion") return
        const timer = setTimeout(() => setReady(true), ROUND_REVEAL.champion * 1000)
        return () => clearTimeout(timer)
    }, [stage])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    return createPortal(
        <div ref={dialog}
             className="title-reveal moment round-reveal"
             role="dialog"
             aria-modal="true"
             aria-labelledby={headId}
             tabIndex={-1}
             style={{"--steps": podium.length} as CSSProperties}>
            <div className="moment-burst" aria-hidden="true"/>
            <div className="round-reveal-stage">
                <h2 id={headId} className="title-reveal-head moment-title round-reveal-head">
                    {stage === "champion" && champion
                        ? winsLine(champion)
                        : results ? t("round.seasonOver", {season: closed.season}) : roundOverLine({...closed, own: closed.moment !== "day"})}
                </h2>

                {stage === "podium" && <Podium podium={podium}/>}
                {stage === "table" && <Table label={results ? t("season.finalTable") : t("season.name", {season: closed.season})} rows={rows} moved={moved}/>}
                {stage === "champion" && champion && <Crowned champion={champion}/>}

                <div className="title-reveal-actions round-reveal-actions">
                    {!ready && stage !== last &&
                        <button type="button" className="button button-action button-hero" onClick={() => setStage(stage === "podium" ? "table" : "champion")}>{t("common.next")}</button>}
                    {ready && onMakeVideo && <button type="button" className="button button-action button-hero" onClick={() => {
                        onClose()
                        onMakeVideo()
                    }}>{t("round.makeMyVideo")}</button>}
                    {ready && <button type="button" className={onMakeVideo ? "button button-hero round-reveal-close" : "button button-action button-hero"} onClick={onClose}>{t("common.close")}</button>}
                </div>
            </div>
            {stage === "podium" && <div className="title-reveal-flash round-reveal-flash" aria-hidden="true"/>}
            {stage === "champion" && <div className="title-reveal-flash round-reveal-champion-flash" aria-hidden="true"/>}
        </div>,
        document.body,
    )
}

export function Podium({podium}: {podium: RoundStanding[]}) {
    const [first, second, third] = podium
    const shown = [second, first, third].filter((standing): standing is RoundStanding => standing !== undefined)

    return <ol className="round-reveal-podium">
        {shown.map((standing) => <li key={standing.countryCode}
                                     className={`round-reveal-step round-reveal-step-${Math.min(standing.rank, 3)}`}
                                     style={{"--rise": podium.length - 1 - podium.indexOf(standing)} as CSSProperties}>
            {standing === first && <div className="title-reveal-rays round-reveal-rays" aria-hidden="true"/>}
            <span className="round-reveal-flag"><CountryFlag code={standing.countryCode}/></span>
            <span className="round-reveal-country">{translator().country(standing.countryCode)}</span>
            <span className="round-reveal-gain">{gainOf(standing.points)}</span>
            <span className="round-reveal-block" aria-label={t("standings.rank", {rank: standing.rank})}>
                <span aria-hidden="true">{standing.rank}</span>
            </span>
        </li>)}
    </ol>
}

function Crowned({champion}: {champion: Champion}) {
    return <div className="round-reveal-champion">
        <div className="title-reveal-rays round-reveal-champion-rays" aria-hidden="true"/>
        <Trophy className="season-art round-reveal-trophy"/>
        <span className="round-reveal-champion-flags">
            {champion.countryCodes.map((code) => <CountryFlag key={code} code={code}/>)}
        </span>
    </div>
}

function Table({label, rows, moved}: {label: string, rows: RevealRow[], moved: boolean}) {
    return <>
        <p className="round-reveal-season">{label}</p>
        <ol className="round-reveal-table" style={{"--rows": rows.length} as CSSProperties}>
            {rows.map((row) => {
                const move = moveOf(row)
                const rank = moved ? row.after.rank : row.before?.rank
                return <li key={row.countryCode}
                           className={rowClass(row, move, moved)}
                           style={{"--slot": moved ? row.to : row.from, "--enter": row.from} as CSSProperties}>
                    <span className="round-reveal-rank">{rank === undefined ? "–" : <RankCoin rank={rank} you={false}/>}</span>
                    <CountryFlag code={row.countryCode}/>
                    <span className="round-reveal-name">{translator().country(row.countryCode)}</span>
                    {moved && row.gained > 0 && <span className="round-reveal-gained">{gainOf(row.gained)}</span>}
                    <span className="moment-row-value round-reveal-points">
                        <CountUp from={row.before?.points ?? 0} to={row.after.points} run={moved}/>
                    </span>
                    <span className="round-reveal-move">{moved && <MoveMark move={move}/>}</span>
                </li>
            })}
        </ol>
    </>
}

function MoveMark({move}: {move: Move}) {
    switch (move.kind) {
        case "up":
            return <span className="round-reveal-up" aria-label={t("round.movedUp", {places: move.by})}>▲{translator().number(move.by)}</span>
        case "down":
            return <span className="round-reveal-down" aria-label={t("round.movedDown", {places: move.by})}>▼{translator().number(move.by)}</span>
        case "new":
            return <span className="round-reveal-new">{t("round.newInTable")}</span>
        case "same":
            return <span className="round-reveal-same" aria-label={t("round.sameRank")}>–</span>
    }
}

function CountUp({from, to, run}: {from: number, to: number, run: boolean}) {
    const [value, setValue] = useState(from)

    useEffect(() => {
        if (!run) return
        let step = 0
        const timer = setInterval(() => {
            step += 1
            setValue(Math.round(from + (to - from) * eased(step / COUNT_STEPS)))
            if (step >= COUNT_STEPS) clearInterval(timer)
        }, ROUND_REVEAL.settle * 1000 / 2 / COUNT_STEPS)
        return () => clearInterval(timer)
    }, [from, to, run])

    return <>{translator().number(value)}</>
}

function eased(k: number): number {
    return 1 - (1 - Math.min(k, 1)) ** 3
}

function rowClass(row: RevealRow, move: Move, moved: boolean): string {
    return [
        "moment-row round-reveal-row",
        row.mine && "moment-row--mine round-reveal-row-mine",
        moved && move.kind === "up" && "round-reveal-row-up",
        moved && move.kind === "new" && "round-reveal-row-new",
    ].filter(Boolean).join(" ")
}

function gainOf(points: number): string {
    return translator().number(points, {signDisplay: "always"})
}
