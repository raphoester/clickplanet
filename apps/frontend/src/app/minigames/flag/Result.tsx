import {useEffect, useState, type ReactNode} from "react"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {DownloadIcon} from "@clickplanet/ui/icons.tsx"
import type {Standing} from "../../../backends/minigames.ts"
import {t, translator} from "../../../i18n/page.ts"
import {deliveriesOffered, deliverShare} from "../../share/deliverShare.ts"
import {BACK_ARM_MS} from "../plane/PlaneScreen.tsx"
import {recordImage, type FlagRecord} from "./record.ts"
import type {Arena} from "./round.ts"
import {metres, seconds} from "./score.ts"

function tieLine([a, b]: Standing[]) {
    if (!b || a.tiles !== b.tiles) return
    if (a.kills !== b.kills) return t("flagChase.byRun")
    if (a.deaths !== b.deaths) return t("flagChase.byBlocks")
    return t("flagChase.byDraw")
}

type ResultProps = {
    arena: Arena
    standings: Standing[]
    records: (FlagRecord | undefined)[]
    own?: number
    title?: string
    stakes?: ReactNode
    onDone: () => void
    onClose?: () => void
    onAgain?: () => void
}

export default function Result({arena, standings, records, own, title, stakes, onDone, onAgain, onClose}: ResultProps) {
    const [armed, setArmed] = useState(false)
    const {setup: {teams, rules}} = arena
    const winner = standings[0].country
    const me = own === undefined ? undefined : teams[own]
    const won = winner === me
    const tie = tieLine(standings)
    const [choice, setChoice] = useState(own ?? teams.indexOf(winner))
    const record = records[choice]
    const result = standings.find((s) => s.country === teams[choice])!
    const [file, setFile] = useState<File>()
    const [failed, setFailed] = useState(false)
    const [saved, setSaved] = useState(false)
    const sheet = deliveriesOffered().includes("sheet")
    const tr = translator()

    useEffect(() => {
        let delay = 0
        const idle = new AbortController()
        const wait = () => {
            clearTimeout(delay)
            delay = window.setTimeout(() => {
                setArmed(true)
                idle.abort()
            }, BACK_ARM_MS)
        }
        wait()
        window.addEventListener("pointerdown", wait, {capture: true, signal: idle.signal})
        return () => {
            idle.abort()
            clearTimeout(delay)
        }
    }, [])

    useEffect(() => {
        if (!armed) return
        const back = (event: KeyboardEvent) => {
            if (event.key !== "Escape") return
            event.preventDefault()
            event.stopImmediatePropagation()
            onDone()
        }
        window.addEventListener("keydown", back, true)
        return () => window.removeEventListener("keydown", back, true)
    }, [armed, onDone])

    useEffect(() => {
        let stopped = false
        setFile(undefined)
        setSaved(false)
        setFailed(false)
        if (!record || title || record.ticks !== result.kills) return
        const labels = {
            country: tr.country(result.country),
            province: arena.name,
            duration: seconds(record.ticks, 2),
            length: metres(record.trail.length, rules.speed),
            interceptions: t("flagChase.blocks", {count: result.deaths}),
        }
        void recordImage(arena.province, arena.setup, {...record, interceptions: result.deaths}, labels).then((blob) => {
            if (!stopped) setFile(new File([blob], "clickplanet-flag-chase.png", {type: "image/png"}))
        }, () => {
            if (!stopped) setFailed(true)
        })
        return () => { stopped = true }
    }, [record, arena, rules.speed, title, result.country, result.deaths, result.kills, tr])

    const share = () => {
        if (!file) return
        void deliverShare(sheet ? "sheet" : "download", file, t("clashes.game.flag")).then((outcome) => {
            setSaved(outcome === "downloaded")
        }, () => setFailed(true))
    }
    const precision = standings.some((s, i) => i > 0 && s.tiles !== standings[i - 1].tiles
        && seconds(s.tiles, 1) === seconds(standings[i - 1].tiles, 1)) ? 2 : 1

    return <div className="fc-overlay">
        <section className="panel fc-result">
            <h2 className={won && !title ? "fc-win" : ""}>{title ?? t(!me ? "battleTest.matchOver" : won ? "battleTest.victory" : "battleTest.defeat")}</h2>
            <ol>
                {standings.map((standing, i) => {
                    const team = teams.indexOf(standing.country)
                    return <li key={team}>
                        <button className="fc-row" type="button" aria-pressed={team === choice} onClick={() => setChoice(team)}>
                            <b>{tr.number(i + 1)}</b>
                            <CountryFlag code={standing.country}/>
                            <span className="fc-country" data-me={me === standing.country}>{tr.country(standing.country)}</span>
                            <span className="fc-meter"><span style={{background: arena.colours[team], width: `${100 * standing.tiles / Math.max(1, standings[0].tiles)}%`}}/></span>
                            <bdi>{seconds(standing.tiles, precision)}</bdi>
                        </button>
                    </li>
                })}
            </ol>
            {tie && <p>{tie}</p>}
            {!title && <div className="fc-record">
                <CountryFlag code={result.country}/>
                <div>
                    <span>{t("flagChase.best")}</span>
                    <strong>{seconds(result.kills, 2)} {record && record.ticks === result.kills && <> · {metres(record.trail.length, rules.speed)}</>}</strong>
                    <span>{t("flagChase.blocks", {count: result.deaths})}</span>
                </div>
                {file && <button className="button button-secondary button-mini" type="button" onClick={share}>
                    {!sheet && <DownloadIcon/>}{t(sheet ? "common.share" : saved ? "share.downloaded" : "share.download")}
                </button>}
            </div>}
            {failed && <p role="alert">{t("share.pictureFailed")}</p>}
            {stakes}
            <div className="fc-actions">
                {onAgain && <button className="button button-secondary" type="button" disabled={!armed} onClick={onDone}>{t("loopTest.maps")}</button>}
                {onAgain && <button className="button button-action" type="button" disabled={!armed} onClick={onAgain}>{t("loopTest.again")}</button>}
                <button className={onAgain ? "button button-secondary" : "button button-action"} type="button" disabled={!armed} onClick={onClose ?? onDone}>
                    {t("battleTest.back")}
                </button>
            </div>
        </section>
    </div>
}
