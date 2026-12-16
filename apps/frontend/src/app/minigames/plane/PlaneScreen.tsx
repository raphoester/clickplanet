import type React from "react"
import {useEffect, useRef, useState} from "react"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {loadTerrain} from "@clickplanet/globe/terrain.ts"
import CountryFlag from "../../components/CountryFlag.tsx"
import {t, translator} from "../../../i18n/page.ts"
import type {MatchOver, MinigamesBackend, PlaneMatch} from "../../../backends/minigames.ts"
import MatchFinish from "../MatchFinish.tsx"
import MatchHeader, {MatchLoading} from "../MatchHeader.tsx"
import {useMinigames} from "../minigamesStore.ts"
import {Field} from "./field.ts"
import {Game, type Hud, type Phase, type Result} from "./run.ts"
import {IDENTITY, loadAtlas} from "./draw.ts"
import {Province} from "./province.ts"
import {InputSender} from "./inputs.ts"
import {claimMatch, type MatchClaim} from "./oneTab.ts"
import {BombIcon, LoopIcon} from "./PlaneIcons.tsx"
import type {Link} from "./play.ts"
import {leaderOf} from "./standings.ts"
import PingChip from "../PingChip.tsx"
import "./plane.css"

export type PlaneScreenProps = {
    match: PlaneMatch
    over: MatchOver | undefined
    board: Promise<BoardAsset>
    backend: MinigamesBackend
    stakes?: React.ReactNode
    title?: string
    cut?: boolean
    onDone: () => void
}

type Running = {game: Game, province: Province, link: Link, sender?: InputSender, claim?: MatchClaim}

const SILENT: Link = {
    send: () => {
    },
    rtt: () => 0,
}

type Elsewhere = "tab" | "device"

export const BACK_ARM_MS = 1000

const TIE_LINES = {kills: "battleTest.tieKills", deaths: "battleTest.tieDeaths", lot: "battleTest.tieLot"} as const

export default function PlaneScreen({match, over, board, backend, stakes, title, cut, onDone}: PlaneScreenProps) {
    const watching = match.watching
    const [seat, setSeat] = useState(() => watching ? leaderOf(match) : match.plane)
    const seatNow = useRef(seat)
    const colourSeat = useRef(seat)
    seatNow.current = seat
    const [watchers, setWatchers] = useState(0)
    const [clock, setClock] = useState({duration: match.rules.roundSeconds, elapsed: match.time})
    const fieldRef = useRef<HTMLDivElement>(null)
    const overlayRef = useRef<HTMLCanvasElement>(null)
    const hudRef = useRef<HTMLDivElement>(null)
    const running = useRef<Running>()
    const [phase, setPhase] = useState<Phase>("loading")
    const [failed, setFailed] = useState(false)
    const [result, setResult] = useState<Result>()
    const [bannerFlag, setBannerFlag] = useState("")
    const [armed, setArmed] = useState(false)
    const [elsewhere, setElsewhere] = useState<Elsewhere>()
    const [sender, setSender] = useState<InputSender>()
    const flags = flagsOf({...match, plane: watching ? colourSeat.current : seat})
    const followed = match.teams[match.pilots[seat]?.team ?? 0]
    const first = useRef(match)
    const loaded = phase !== "loading"

    useEffect(() => {
        const match = first.current
        const controller = new AbortController()
        let stopTicks = () => {
        }
        let started: Running | undefined
        const load = async () => {
            const [asset, atlas] = await Promise.all([board, loadAtlas()])
            if (asset.name !== match.board) throw new Error(`the match plays ${match.board}, the page draws ${asset.name}`)
            const kinds = await loadTerrain(asset.urls.terrain, asset.lattice.cols, controller.signal)
            if (controller.signal.aborted) return
            const province = new Province(match.grid, {lattice: asset.lattice, kinds})
            const field = new Field(fieldRef.current!, atlas)
            const root = hudRef.current!
            const pick = (selector: string) => root.querySelector(selector) as HTMLElement
            const hud: Hud = {
                root,
                timer: setClock,
                stick: pick(".match-stick"),
                shares: pick(".plane-shares"),
                kills: pick(".plane-kills-count"),
                health: pick(".plane-health"),
                bombs: pick(".plane-pips"),
                bombButton: pick(".plane-bomb"),
                loopButton: pick(".plane-loop"),
                banner: pick(".plane-banner"),
                hint: pick(".plane-hint"),
                share: (share, digits) => translator().number(share, {style: "percent", minimumFractionDigits: digits, maximumFractionDigits: digits}),
                signed: (count) => translator().number(count, {signDisplay: "always"}),
            }
            hud.banner.addEventListener("flag", (e) => setBannerFlag((e as CustomEvent<string>).detail), {signal: controller.signal})
            const game = new Game(field, overlayRef.current!, hud, match)
            game.subscribe((next, outcome) => {
                setPhase(next)
                if (outcome) setResult(outcome)
            })
            if (match.watching) {
                game.picked = setSeat
                game.startNet({...match, plane: seatNow.current}, province, SILENT)
                started = {game, province, link: SILENT}
            } else {
                const sender = new InputSender(backend, match.matchId, () => setElsewhere("device"))
                const claim = claimMatch(match.matchId, () => {
                    sender.standDown()
                    setElsewhere("tab")
                }, () => {
                    sender.claim()
                    game.takeOver()
                    setElsewhere(undefined)
                })
                game.startNet(match, province, sender)
                started = {game, province, link: sender, sender, claim}
                setSender(sender)
            }
            running.current = started
            let told = 0
            stopTicks = useMinigames.getState().listenForTicks((tick) => {
                if (tick.game !== "plane") return
                game.receive(tick)
                if (tick.watchers !== told) {
                    told = tick.watchers
                    setWatchers(told)
                }
            })
            if (import.meta.env.DEV) (window as unknown as {__planeScreen: Running}).__planeScreen = started
        }
        load().catch((e: unknown) => {
            if (controller.signal.aborted) return
            console.error("could not open the plane match", e)
            setFailed(true)
        })
        return () => {
            controller.abort()
            stopTicks()
            started?.sender?.stop()
            started?.claim?.close()
            started?.game.dispose()
            if (import.meta.env.DEV) delete (window as unknown as {__planeScreen?: Running}).__planeScreen
            running.current = undefined
        }
    }, [board, backend])

    useEffect(() => {
        const now = running.current
        if (now) now.game.startNet(match.watching ? {...match, plane: seatNow.current} : match, now.province, now.link)
    }, [match])

    useEffect(() => {
        running.current?.game.follow(seat)
    }, [seat])

    const playHere = () => {
        const now = running.current
        now?.claim?.claim()
        now?.sender?.claim()
        now?.game.takeOver()
        setElsewhere(undefined)
    }

    const followTeam = (country: string) => {
        const team = match.teams.indexOf(country)
        const pilots = match.pilots.flatMap((pilot, k) => pilot.team === team ? [k] : [])
        if (pilots.length === 0) return
        setSeat(pilots[(pilots.indexOf(seat) + 1) % pilots.length])
    }

    const ended = phase === "over" && result !== undefined
    useEffect(() => {
        if (!ended) return
        // Back lies under the bomb and the loop on a phone: each tap restarts the wait.
        const listening = new AbortController()
        let timer = 0
        const wait = () => {
            clearTimeout(timer)
            timer = window.setTimeout(() => {
                setArmed(true)
                listening.abort()
            }, BACK_ARM_MS)
        }
        wait()
        for (const type of ["pointerdown", "touchstart"] as const) {
            window.addEventListener(type, wait, {capture: true, passive: true, signal: listening.signal})
        }
        return () => {
            clearTimeout(timer)
            listening.abort()
        }
    }, [ended])

    const armedNow = useRef(armed)
    armedNow.current = armed
    const done = useRef(onDone)
    done.current = onDone
    useEffect(() => {
        if (!ended) return
        const onKey = (event: KeyboardEvent) => {
            if (event.key !== "Escape") return
            event.preventDefault()
            // The hidden page's own Escape handlers must not close what lies under the match.
            event.stopImmediatePropagation()
            if (armedNow.current) done.current()
        }
        window.addEventListener("keydown", onKey, {capture: true})
        return () => window.removeEventListener("keydown", onKey, {capture: true})
    }, [ended])

    useEffect(() => {
        const now = running.current
        if (!now || !over) return
        now.sender?.stop()
        now.game.finishNet(over, !cut && !elsewhere && title === undefined)
    }, [over, loaded, cut, elsewhere, title])

    useEffect(() => {
        const now = running.current
        if (!now || !cut) return
        now.sender?.stop()
        now.game.halt()
    }, [cut, loaded])

    const playing = (phase === "intro" || phase === "play") && !over && !cut && !failed
    return <div className="plane-screen">
        <div className="plane-field" ref={fieldRef}/>
        <canvas className="plane-overlay" ref={overlayRef}/>
        <div className="plane-hud" ref={hudRef} data-phase="loading" data-watching={watching || undefined} hidden={!playing}>
            <div className="match-stick" hidden aria-hidden="true"/>
            <div className="match-top plane-top">
                <div className="plane-shares">
                    {flags.map((flag, k) => watching
                        ? <button key={flag} type="button" className={flag === followed ? "plane-share plane-share-you" : "plane-share"}
                                  style={{"--identity": IDENTITY[k]} as React.CSSProperties}
                                  aria-label={t("battleTest.follow", {country: translator().country(flag)})}
                                  onClick={() => followTeam(flag)}>
                            <CountryFlag code={flag}/>
                            <span className="plane-share-pct"/>
                        </button>
                        : <div key={flag} className={k === 0 ? "plane-share plane-share-you" : "plane-share"}
                               style={{"--identity": IDENTITY[k]} as React.CSSProperties}>
                            <CountryFlag code={flag}/>
                            <span className="plane-share-pct"/>
                        </div>)}
                </div>
                <MatchHeader clock={playing ? clock : undefined}
                    status={<>
                        <span className="plane-kills">{t("battleTest.killsLabel")} <span className="plane-kills-count">0</span></span>
                        {watching && <span className="chip">{t("battleTest.watchingLabel")}</span>}
                        {!watching && watchers > 0 && <span className="chip">{t("battleTest.watchers", {count: watchers})}</span>}
                    </>}
                    tools={sender && playing && !elsewhere && <PingChip pinger={sender} idleCalls={false} className="plane-ping"/>}
                    onClose={watching ? onDone : undefined}/>
                <div className="plane-hint display">{t("battleTest.hint")}</div>
            </div>
            <div className="plane-health"><div className="plane-health-fill"/></div>
            <button className="plane-bomb" type="button" aria-label={t("battleTest.bomb")}>
                <BombIcon className="plane-bomb-icon"/>
                <span className="plane-pips">{Array.from({length: match.rules.bombs}, (_, k) => <i key={k} className="on"/>)}</span>
            </button>
            <button className="plane-loop" type="button" aria-label={t("battleTest.loop")}>
                <LoopIcon className="plane-loop-icon"/>
            </button>
            <div className="plane-banner" data-kind="kill">
                <span className="plane-banner-flag">{bannerFlag !== "" && <CountryFlag code={bannerFlag}/>}</span>
                <span className="plane-banner-text display">{t("battleTest.shotDown")}</span>
            </div>
        </div>

        {!loaded && !failed && !cut && !over && <MatchLoading onClose={watching ? onDone : undefined}/>}

        {elsewhere && phase !== "over" && !cut && <div className="plane-screen">
            <div className="panel plane-card" role="alert">
                <p>{t(elsewhere === "tab" ? "battleTest.elsewhereTab" : "battleTest.elsewhereDevice")}</p>
                <button className="button button-action display" type="button" onClick={playHere}>{t("battleTest.playHere")}</button>
            </div>
        </div>}

        {phase === "loading" && failed && <div className="plane-screen">
            <div className="panel plane-card">
                <p>{t("battleTest.failed")}</p>
                <button className="button button-action display" type="button" onClick={onDone}>{t("battleTest.back")}</button>
            </div>
        </div>}

        {phase === "over" && result && !cut && <MatchFinish won={result.won} watching={watching} title={title}
            armed={armed} onDone={onDone} places={result.rows.map(row => ({
                country: row.flag,
                me: row.player,
                colour: row.colour,
                amount: row.share,
                score: translator().number(row.share, {style: "percent", minimumFractionDigits: result.digits, maximumFractionDigits: result.digits}),
                detail: t("battleTest.killsCount", {count: row.kills}),
                tie: row.tie && t(TIE_LINES[row.tie]),
            }))}>
            {stakes}
        </MatchFinish>}
    </div>
}

function flagsOf(match: PlaneMatch): string[] {
    const own = match.pilots[match.plane]?.team ?? 0
    return [match.teams[own], ...match.teams.filter((_, k) => k !== own)]
}
