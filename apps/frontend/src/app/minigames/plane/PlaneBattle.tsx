import type React from "react"
import {useEffect, useRef, useState} from "react"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {loadTerrain} from "@clickplanet/globe/terrain.ts"
import CountryFlag from "../../components/CountryFlag.tsx"
import {t, translator} from "../../../i18n/page.ts"
import type {MatchOver, MinigamesBackend, PlaneMatch} from "../../../backends/minigames.ts"
import {useMinigames} from "../minigamesStore.ts"
import {Field} from "./field.ts"
import {Game, type Hud, type Phase, type Result} from "./run.ts"
import {IDENTITY, loadAtlas} from "./draw.ts"
import {Province} from "./province.ts"
import {InputSender} from "./inputs.ts"
import "./plane.css"

export type PlaneBattleProps = {
    match: PlaneMatch
    over: MatchOver | undefined
    board: Promise<BoardAsset>
    backend: MinigamesBackend
    // What the battle won or lost outside the plane, shown on the end card: a lobby's land.
    stakes?: React.ReactNode
    onDone: () => void
}

type Running = {game: Game, province: Province, sender: InputSender}

export default function PlaneBattle({match, over, board, backend, stakes, onDone}: PlaneBattleProps) {
    const fieldRef = useRef<HTMLDivElement>(null)
    const overlayRef = useRef<HTMLCanvasElement>(null)
    const hudRef = useRef<HTMLDivElement>(null)
    const running = useRef<Running>()
    const [phase, setPhase] = useState<Phase>("loading")
    const [failed, setFailed] = useState(false)
    const [result, setResult] = useState<Result>()
    const [bannerFlag, setBannerFlag] = useState("")
    const flags = flagsOf(match)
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
            if (asset.name !== match.board) throw new Error(`the battle plays ${match.board}, the page draws ${asset.name}`)
            const kinds = await loadTerrain(asset.urls.terrain, asset.lattice.cols, controller.signal)
            if (controller.signal.aborted) return
            const province = new Province(match.grid, {lattice: asset.lattice, kinds})
            const field = new Field(fieldRef.current!, atlas)
            const root = hudRef.current!
            const pick = (selector: string) => root.querySelector(selector) as HTMLElement
            const hud: Hud = {
                root,
                timer: pick(".plane-timer"),
                shares: pick(".plane-shares"),
                kills: pick(".plane-kills-count"),
                health: pick(".plane-health"),
                bombs: pick(".plane-pips"),
                bombButton: pick(".plane-bomb"),
                loopButton: pick(".plane-loop"),
                banner: pick(".plane-banner"),
                hint: pick(".plane-hint"),
                share: (share) => translator().number(share, {style: "percent", maximumFractionDigits: 0}),
            }
            hud.banner.addEventListener("flag", (e) => setBannerFlag((e as CustomEvent<string>).detail), {signal: controller.signal})
            const game = new Game(field, overlayRef.current!, hud, match)
            game.subscribe((next, outcome) => {
                setPhase(next)
                if (outcome) setResult(outcome)
            })
            const sender = new InputSender(backend, match.matchId)
            game.startNet(match, province, sender)
            started = {game, province, sender}
            running.current = started
            stopTicks = useMinigames.getState().listenForTicks((tick) => game.receive(tick))
            if (import.meta.env.DEV) (window as unknown as {__planeBattle: Running}).__planeBattle = started
        }
        load().catch((e: unknown) => {
            if (controller.signal.aborted) return
            console.error("could not open the plane battle", e)
            setFailed(true)
        })
        return () => {
            controller.abort()
            stopTicks()
            started?.sender.stop()
            started?.game.dispose()
            if (import.meta.env.DEV) delete (window as unknown as {__planeBattle?: Running}).__planeBattle
            running.current = undefined
        }
    }, [board, backend])

    useEffect(() => {
        const now = running.current
        if (now) now.game.startNet(match, now.province, now.sender)
    }, [match])

    useEffect(() => {
        const now = running.current
        if (!now || !over) return
        now.sender.stop()
        now.game.finishNet(over)
    }, [over, loaded])

    return <div className="plane-battle">
        <div className="plane-field" ref={fieldRef}/>
        <canvas className="plane-overlay" ref={overlayRef}/>
        <div className="plane-hud" ref={hudRef} data-phase="loading">
            <div className="plane-top">
                <div className="plane-shares">
                    {flags.map((flag, k) => <div key={flag} className={k === 0 ? "plane-share plane-share-you" : "plane-share"}
                                                 style={{"--identity": IDENTITY[k]} as React.CSSProperties}>
                        <CountryFlag code={flag}/>
                        <span className="plane-share-pct"/>
                    </div>)}
                </div>
                <div className="plane-row">
                    <span className="plane-timer display"/>
                    <span className="plane-kills">{t("battleTest.killsLabel")} <span className="plane-kills-count">0</span></span>
                </div>
            </div>
            <div className="plane-health"><div className="plane-health-fill"/></div>
            <button className="plane-bomb" type="button" aria-label={t("battleTest.bomb")}>
                <svg viewBox="0 0 64 64" className="plane-bomb-icon" aria-hidden="true">
                    <ellipse cx="32" cy="34" rx="13" ry="20" className="plane-bomb-body"/>
                    <path d="M22 14 L32 6 L42 14 Z" className="plane-bomb-body" strokeLinejoin="round"/>
                </svg>
                <span className="plane-pips">{Array.from({length: match.rules.bombs}, (_, k) => <i key={k} className="on"/>)}</span>
            </button>
            <button className="plane-loop" type="button" aria-label={t("battleTest.loop")}>
                <svg viewBox="0 0 64 64" className="plane-loop-icon" aria-hidden="true">
                    <path d="M18 54 V 28 A 14 14 0 0 1 46 28 V 38" className="plane-loop-edge" strokeLinecap="round"/>
                    <path d="M18 54 V 28 A 14 14 0 0 1 46 28 V 38" className="plane-loop-line" strokeLinecap="round"/>
                    <path d="M35 38 L46 53 L57 38 Z" className="plane-loop-head" strokeLinejoin="round"/>
                </svg>
            </button>
            <div className="plane-hint display">{t("battleTest.hint")}</div>
            <div className="plane-banner" data-kind="kill">
                <span className="plane-banner-flag">{bannerFlag !== "" && <CountryFlag code={bannerFlag}/>}</span>
                <span className="plane-banner-text display">{t("battleTest.shotDown")}</span>
            </div>
        </div>

        {phase === "loading" && failed && <div className="plane-screen">
            <div className="panel plane-card">
                <p>{t("battleTest.failed")}</p>
                <button className="button button-action display" type="button" onClick={onDone}>{t("battleTest.back")}</button>
            </div>
        </div>}

        {phase === "over" && result && <div className="plane-screen plane-screen-bottom">
            <div className="panel plane-card">
                <h1 className={result.won ? "plane-result display plane-won" : "plane-result display plane-lost"}>
                    {result.won ? t("battleTest.victory") : t("battleTest.defeat")}
                </h1>
                <ul className="plane-rows">
                    {result.rows.map((row) => <li key={row.flag} className={row.player ? "plane-standing plane-standing-you" : "plane-standing"}>
                        <CountryFlag code={row.flag}/>
                        <span className="plane-bar"><span style={{width: `${Math.round(row.share * 100)}%`}}/></span>
                        <span className="plane-standing-share">{translator().number(row.share, {style: "percent", maximumFractionDigits: 0})}</span>
                        <span className="plane-standing-kills">{t("battleTest.killsCount", {count: row.kills})}</span>
                    </li>)}
                </ul>
                {stakes}
                <button className="button button-action display plane-back" type="button" onClick={onDone}>{t("battleTest.back")}</button>
            </div>
        </div>}
    </div>
}

function flagsOf(match: PlaneMatch): string[] {
    const own = match.pilots[match.plane]?.team ?? 0
    return [match.teams[own], ...match.teams.filter((_, k) => k !== own)]
}
