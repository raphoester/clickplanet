import {useEffect, useRef, useState, type ReactNode} from "react"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {loadTerrain} from "@clickplanet/globe/terrain.ts"
import {cellOf, latticeFaces} from "@clickplanet/globe/domain/latticeCells.ts"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import type {FlagMatch, MatchOver, MinigamesBackend, Standing} from "../../../backends/minigames.ts"
import {t, translator} from "../../../i18n/page.ts"
import {provinceNamesOf} from "../../../i18n/load.ts"
import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {provinceOfGrid, type Province} from "../loop/province.ts"
import {IDENTITY} from "../plane/draw.ts"
import {createFlagStage} from "./stage.ts"
import {runRound, type Arena, type Elsewhere, type Hud, type Running} from "./round.ts"
import {FIRE_DURATION, FLAG_HZ, GUST_DURATION, SHIELD_DURATION, type FlagSetup} from "./types.ts"
import Result from "./Result.tsx"
import {metres, seconds} from "./score.ts"
import "./flag.css"

type Solo = {setup: FlagSetup, name: string, load: () => Promise<Province>}

type Props = {
    match?: FlagMatch
    board?: Promise<BoardAsset>
    backend?: MinigamesBackend
    over?: MatchOver
    cut?: boolean
    stakes?: ReactNode
    title?: string
    solo?: Solo
    onAgain?: () => void
    onClose?: () => void
    onDone: () => void
}

async function fromMatch(match: FlagMatch, board: BoardAsset, signal: AbortSignal): Promise<Arena> {
    const [kinds, labels] = await Promise.all([
        loadTerrain(board.urls.terrain, board.lattice.cols, signal),
        provinceNamesOf(board, translator().language, signal).catch(() => undefined),
    ])
    const faces = latticeFaces(board.lattice)
    const province = provinceOfGrid(match.grid, (x, y, z) => kinds[cellOf(faces, board.lattice, x, y, z)])
    const teamOf = match.pilots.map((p) => p.team)
    const own = match.watching ? 0 : teamOf[match.pilot]
    const colours = IDENTITY.slice()
    ;[colours[0], colours[own]] = [colours[own], colours[0]]
    return {
        province, colours,
        name: labels?.own[match.provinceId] ?? labels?.english[match.provinceId] ?? "",
        setup: {teams: match.teams, teamOf, rules: match.rules},
    }
}

export default function FlagScreen({match, board, backend, over, cut, solo, title, stakes, onAgain, onDone, onClose}: Props) {
    const host = useRef<HTMLDivElement>(null)
    const arrow = useRef<HTMLDivElement>(null)
    const stick = useRef<HTMLDivElement>(null)
    const map = useRef<HTMLCanvasElement>(null)
    const running = useRef<Running>()
    const latest = useRef(match)
    latest.current = match

    const [arena, setArena] = useState<Arena>()
    const [hud, setHud] = useState<Hud>()
    const [failed, setFailed] = useState(false)
    const [elsewhere, setElsewhere] = useState<Elsewhere>()
    const [result, setResult] = useState<Standing[]>()
    const standings = result ?? over?.standings
    const watching = match?.watching ?? false

    useEffect(() => {
        const ctrl = new AbortController()
        const open = async () => {
            const field = solo ? {setup: solo.setup, province: await solo.load(), colours: IDENTITY, name: solo.name}
                : await fromMatch(latest.current!, await board!, ctrl.signal)
            if (ctrl.signal.aborted) return
            const surface = host.current!
            const stage = await createFlagStage(surface, field.province, field.setup, field.colours)
            if (ctrl.signal.aborted) {
                stage.dispose()
                return
            }
            try {
                running.current = runRound(field, stage, {surface, arrow: arrow.current!, stick: stick.current!, minimap: map.current!},
                    {hud: setHud, elsewhere: setElsewhere, finished: setResult}, latest.current, backend)
                setArena(field)
            } catch (error) {
                stage.dispose()
                throw error
            }
        }
        open().catch((error: unknown) => {
            if (ctrl.signal.aborted) return
            console.error("could not load Flag Chase", error)
            setFailed(true)
        })
        return () => {
            ctrl.abort()
            running.current?.dispose()
            running.current = undefined
        }
    }, [backend, board, solo])

    useEffect(() => {
        if (match) running.current?.resync(match)
    }, [match])

    useEffect(() => {
        if (cut || standings) running.current?.halt()
    }, [arena, cut, standings])

    useEffect(() => {
        const key = (e: KeyboardEvent) => {
            if (e.key !== "Escape" || standings) return
            e.stopPropagation()
            if (failed || watching || solo) onDone()
        }
        window.addEventListener("keydown", key, true)
        return () => window.removeEventListener("keydown", key, true)
    }, [watching, solo, onDone, failed, standings])

    return <div className="fc-screen">
        <div className="fc-surface" ref={host}/>
        <div className="fc-stick" ref={stick} hidden/>
        <div className="fc-arrow" ref={arrow} hidden/>
        <canvas className="fc-map" ref={map} hidden={!hud || !!standings || cut}/>
        {!failed && !cut && !standings && <>
            {!hud && <div className="fc-loading display">{t("common.loading")}</div>}
            {arena && hud && <Dashboard arena={arena} hud={hud} watching={watching} follow={(team) => running.current?.follow(team)}/>}
            <div className="fc-tools">
                <Sound/>
                {(watching || solo) && <button className="icon-button" type="button" onClick={onDone} aria-label={t("common.close")}><CloseIcon/></button>}
            </div>
            {elsewhere && <div className="fc-overlay">
                <div className="panel fc-notice" role="alert">
                    <p>{t(elsewhere === "tab" ? "battleTest.elsewhereTab" : "battleTest.elsewhereDevice")}</p>
                    <button className="button button-action" type="button" onClick={() => {
                        running.current?.playHere()
                        setElsewhere(undefined)
                    }}>{t("battleTest.playHere")}</button>
                </div>
            </div>}
        </>}
        {failed && !cut && <div className="fc-overlay">
            <div className="panel fc-notice" role="alert">
                <p>{t("battleTest.failed")}</p>
                <button className="button button-action" type="button" onClick={onDone}>{t("battleTest.back")}</button>
            </div>
        </div>}
        {standings && !cut && arena && <Result arena={arena} standings={standings}
            own={watching ? undefined : arena.setup.teamOf[match?.pilot ?? 0]} title={title} stakes={stakes}
            onAgain={onAgain} onDone={onDone} onClose={onClose}/>}
    </div>
}

function Dashboard({arena, hud, watching, follow}: {arena: Arena, hud: Hud, watching: boolean, follow: (team: number) => void}) {
    const {setup: {teams, teamOf, rules}, colours} = arena
    const {frame, follow: pilot, watchers} = hud
    const {time, carrier, scores, streak, pilots} = frame
    const owner = teamOf[carrier]
    const mine = teamOf[pilot]
    const left = Math.max(0, Math.ceil(rules.roundSeconds - Math.max(time, 0)))
    const tr = translator()
    const clock = tr.number(Math.floor(left / 60)) + ":" + tr.number(left % 60, {minimumIntegerDigits: 2})
    const turbo = carrier === pilot ? Math.max(0, (frame.gustUntil ?? 0) - time) : 0
    const shield = Math.max(0, (pilots[pilot].shieldUntil ?? 0) - Math.max(time, 0))
    const fire = Math.max(0, (pilots[pilot].fireUntil ?? 0) - Math.max(time, 0))
    const status = watching ? "battleTest.watchingLabel"
        : pilots[pilot].spinUntil > time && time >= 0 ? "flagChase.intercept"
        : turbo ? "flagChase.gust"
        : shield ? "flagChase.shield"
        : fire ? "flagChase.fire"
        : hud.hint ? "loopTest.hint"
        : carrier === pilot ? "flagChase.carry"
        : carrier >= 0 && pilots[carrier].steals > 0 && streak < FLAG_HZ ? "flagChase.stolen"
        : undefined
    const charge = status === "flagChase.gust" ? turbo / GUST_DURATION
        : status === "flagChase.shield" ? shield / SHIELD_DURATION
        : status === "flagChase.fire" ? fire / FIRE_DURATION : 0
    return <>
        <div className="fc-hud">
            <div className={left < 10 ? "fc-clock display fc-late" : "fc-clock display"} dir="ltr">{clock}</div>
            <div className="fc-scores">
                {teams.map((code, i) => {
                    const content = <><CountryFlag code={code}/><bdi>{seconds(scores[i].ticks, 1)}</bdi></>
                    const style = {borderColor: colours[i]}
                    const name = i === owner ? "fc-team fc-owner" : "fc-team"
                    return watching
                        ? <button className={name} style={style} key={code} type="button" aria-pressed={i === mine}
                                  aria-label={t("battleTest.follow", {country: tr.country(code)})} onClick={() => follow(i)}>{content}</button>
                        : <div className={name} style={style} key={code} data-me={i === mine}>{content}</div>
                })}
            </div>
            {watchers > 0 && !watching && <span className="chip">{t("battleTest.watchers", {count: watchers})}</span>}
        </div>
        {time < 0 && <div className="fc-countdown display">{tr.number(Math.ceil(-time))}</div>}
        <div className="fc-info">
            {status && <span className="fc-callout display" data-status={status}>
                {t(status)}
                {charge > 0 && <span className="fc-gauge" style={{transform: `scaleX(${charge})`}}/>}
            </span>}
            {carrier >= 0 && <div className="fc-run" style={{borderColor: colours[owner]}}>
                <CountryFlag code={teams[owner]}/>
                <span className="fc-length display" style={{scale: 1 + 0.18 * (1 - Math.exp(-streak / 450))}}>
                    {metres(frame.trailCount, rules.speed)}
                </span>
                <bdi>{seconds(streak, 1)}</bdi>
            </div>}
            {watching && <button className="button button-secondary button-mini" type="button" onClick={() => follow(-1)}>{t("flagChase.follow")}</button>}
        </div>
    </>
}

function Sound() {
    const enabled = useSoundSettings((s) => s.settings.enabled)
    const toggle = () => {
        const {settings, setSettings} = useSoundSettings.getState()
        setSettings({...settings, enabled: !settings.enabled})
    }
    return <button type="button" className="icon-button" onClick={toggle} aria-label={t(enabled ? "loopTest.soundOff" : "loopTest.soundOn")}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M4 9h4l5-4v14l-5-4H4z" fill="currentColor"/>
            {enabled ? <path d="M17 8.5a5 5 0 0 1 0 7M19.5 6a8.5 8.5 0 0 1 0 12"/> : <path d="M17 9l5 6M22 9l-5 6"/>}
        </svg>
    </button>
}
