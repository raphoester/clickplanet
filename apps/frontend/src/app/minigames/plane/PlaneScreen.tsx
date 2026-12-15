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
import {claimMatch, type MatchClaim} from "./oneTab.ts"
import {BombIcon, LoopIcon} from "./PlaneIcons.tsx"
import "./plane.css"

export type PlaneScreenProps = {
    match: PlaneMatch
    over: MatchOver | undefined
    board: Promise<BoardAsset>
    backend: MinigamesBackend
    // What the match won or lost outside the plane, shown on the end card: a clash's land.
    stakes?: React.ReactNode
    title?: string
    // The match was cut short: it stops where it is, under the card that says so.
    cut?: boolean
    onDone: () => void
}

type Running = {game: Game, province: Province, sender: InputSender, claim: MatchClaim}

// Where else the account flies this match: another tab of this browser, or another device the server tells of.
type Elsewhere = "tab" | "device"

// The end card opens under a thumb still on the bomb or the loop, so Back takes no tap until the taps stop for this long,
// as a pick's Confirm waits (knockout/OutModal.tsx, CONFIRM_ARM_MS).
export const BACK_ARM_MS = 1000

const TIE_LINES = {kills: "battleTest.tieKills", deaths: "battleTest.tieDeaths", lot: "battleTest.tieLot"} as const

export default function PlaneScreen({match, over, board, backend, stakes, title, cut, onDone}: PlaneScreenProps) {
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
            if (asset.name !== match.board) throw new Error(`the match plays ${match.board}, the page draws ${asset.name}`)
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
                share: (share, digits) => translator().number(share, {style: "percent", minimumFractionDigits: digits, maximumFractionDigits: digits}),
                signed: (count) => translator().number(count, {signDisplay: "always"}),
            }
            hud.banner.addEventListener("flag", (e) => setBannerFlag((e as CustomEvent<string>).detail), {signal: controller.signal})
            const game = new Game(field, overlayRef.current!, hud, match)
            game.subscribe((next, outcome) => {
                setPhase(next)
                if (outcome) setResult(outcome)
            })
            const sender = new InputSender(backend, match.matchId, () => setElsewhere((was) => was ?? "device"))
            const claim = claimMatch(match.matchId, () => {
                sender.hold(true)
                setElsewhere("tab")
            })
            game.startNet(match, province, sender)
            started = {game, province, sender, claim}
            running.current = started
            stopTicks = useMinigames.getState().listenForTicks((tick) => game.receive(tick))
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
            started?.sender.stop()
            started?.claim.close()
            started?.game.dispose()
            if (import.meta.env.DEV) delete (window as unknown as {__planeScreen?: Running}).__planeScreen
            running.current = undefined
        }
    }, [board, backend])

    useEffect(() => {
        const now = running.current
        if (now) now.game.startNet(match, now.province, now.sender)
    }, [match])

    // This tab takes the plane: the other tabs stand down; a device the server refused for gets its chance again.
    const playHere = () => {
        const now = running.current
        now?.claim.claim()
        now?.sender.hold(false)
        setElsewhere(undefined)
    }

    const ended = phase === "over" && result !== undefined
    useEffect(() => {
        if (!ended) return
        // A thumb still tapping the bomb or the loop would close the card the moment Back arms, since Back lies under
        // them on a phone: each tap before then starts the wait again, so Back takes a tap only once the taps stop.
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

    useEffect(() => {
        const now = running.current
        if (!now || !over) return
        now.sender.stop()
        now.game.finishNet(over)
    }, [over, loaded])

    useEffect(() => {
        const now = running.current
        if (!now || !cut) return
        now.sender.stop()
        now.game.halt()
    }, [cut, loaded])

    return <div className="plane-screen">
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
                <BombIcon className="plane-bomb-icon"/>
                <span className="plane-pips">{Array.from({length: match.rules.bombs}, (_, k) => <i key={k} className="on"/>)}</span>
            </button>
            <button className="plane-loop" type="button" aria-label={t("battleTest.loop")}>
                <LoopIcon className="plane-loop-icon"/>
            </button>
            <div className="plane-hint display">{t("battleTest.hint")}</div>
            <div className="plane-banner" data-kind="kill">
                <span className="plane-banner-flag">{bannerFlag !== "" && <CountryFlag code={bannerFlag}/>}</span>
                <span className="plane-banner-text display">{t("battleTest.shotDown")}</span>
            </div>
        </div>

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

        {phase === "over" && result && <div className="plane-screen plane-screen-bottom">
            <div className="panel plane-card">
                <h1 className={result.won && title === undefined ? "plane-result display plane-won" : "plane-result display plane-lost"}>
                    {title ?? (result.won ? t("battleTest.victory") : t("battleTest.defeat"))}
                </h1>
                <ul className="plane-rows">
                    {result.rows.map((row) => <li key={row.flag} className={row.player ? "plane-standing plane-standing-you" : "plane-standing"}>
                        <CountryFlag code={row.flag}/>
                        <span className="plane-bar"><span style={{width: `${Math.round(row.share * 100)}%`, "--identity": row.colour} as React.CSSProperties}/></span>
                        <span className="plane-standing-share">{translator().number(row.share, {style: "percent", minimumFractionDigits: result.digits, maximumFractionDigits: result.digits})}</span>
                        <span className="plane-standing-kills">{t("battleTest.killsCount", {count: row.kills})}</span>
                        {row.tie && <span className="plane-standing-tie">{t(TIE_LINES[row.tie])}</span>}
                    </li>)}
                </ul>
                {stakes}
                <button className="button button-action display plane-back" type="button" disabled={!armed} onClick={onDone}>{t("battleTest.back")}</button>
            </div>
        </div>}
    </div>
}

function flagsOf(match: PlaneMatch): string[] {
    const own = match.pilots[match.plane]?.team ?? 0
    return [match.teams[own], ...match.teams.filter((_, k) => k !== own)]
}
