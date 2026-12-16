import type React from "react"
import {useEffect, useRef, useState} from "react"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {loadTerrain} from "@clickplanet/globe/terrain.ts"
import {cellOf, latticeFaces} from "@clickplanet/globe/domain/latticeCells.ts"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {nameOf} from "../../nameplates/nameplate.ts"
import {useNameplate} from "../../nameplates/nameplatesStore.ts"
import {t, translator} from "../../../i18n/page.ts"
import type {LoopCommand, LoopMatch, MatchOver, MinigamesBackend} from "../../../backends/minigames.ts"
import {useMinigames} from "../minigamesStore.ts"
import {InputSender} from "../plane/inputs.ts"
import PingChip from "../PingChip.tsx"
import {claimMatch, type MatchClaim} from "../plane/oneTab.ts"
import {BACK_ARM_MS} from "../plane/PlaneScreen.tsx"
import {tieBreakOf} from "../plane/standings.ts"
import {LiveBattle} from "./live.ts"
import {apartPercents} from "./percents.ts"
import {DEFAULT_KNOBS} from "./tuning.ts"
import {type BattleView, type Hud, startLive} from "./view.ts"
import "./loop.css"

export type LoopLiveProps = {
    match: LoopMatch
    over: MatchOver | undefined
    board: Promise<BoardAsset>
    backend: MinigamesBackend
    stakes?: React.ReactNode
    title?: string
    cut?: boolean
    onDone: () => void
}

type Running = {view: BattleView, battle: LiveBattle, sender?: InputSender<LoopCommand>, claim?: MatchClaim}

type Elsewhere = "tab" | "device"

const PING_APART_MS = 100

const TIE_LINES = {kills: "loopTest.tieCuts", deaths: "loopTest.tieCutsTaken", lot: "battleTest.tieLot"} as const

export default function LoopLive({match, over, board, backend, stakes, title, cut, onDone}: LoopLiveProps) {
    const watching = match.watching
    const host = useRef<HTMLDivElement>(null)
    const top = useRef<HTMLCanvasElement>(null)
    const map = useRef<HTMLCanvasElement>(null)
    const running = useRef<Running>()
    const first = useRef(match)
    const [hud, setHud] = useState<Hud | null>(null)
    const [colours, setColours] = useState<string[]>([])
    const [codes, setCodes] = useState<string[]>([])
    const [accounts, setAccounts] = useState<string[]>([])
    const [watchers, setWatchers] = useState(0)
    const [followed, setFollowed] = useState(0)
    const [failed, setFailed] = useState(false)
    const [loaded, setLoaded] = useState(false)
    const [elsewhere, setElsewhere] = useState<Elsewhere>()
    const [armed, setArmed] = useState(false)
    const [sender, setSender] = useState<InputSender<LoopCommand>>()

    useEffect(() => {
        const match = first.current
        const controller = new AbortController()
        let stopTicks = () => {
        }
        let started: Running | undefined
        const load = async () => {
            const asset = await board
            if (asset.name !== match.board) throw new Error(`the match plays ${match.board}, the page draws ${asset.name}`)
            const kinds = await loadTerrain(asset.urls.terrain, asset.lattice.cols, controller.signal)
            if (controller.signal.aborted || !host.current || !top.current || !map.current) return
            const faces = latticeFaces(asset.lattice)
            const kindAt = (x: number, y: number, z: number) => kinds[cellOf(faces, asset.lattice, x, y, z)]
            const own = match.watching ? 0 : match.pilots[match.pilot]?.team ?? 0
            const knobs = {...DEFAULT_KNOBS, flag: match.teams[own] ?? DEFAULT_KNOBS.flag, speed: match.rules.speed, roundSeconds: match.rules.roundSeconds}
            const sender = match.watching ? undefined : new InputSender<LoopCommand>(backend, match.matchId, () => {
                running.current?.battle.land()
                setElsewhere("device")
            }, (matchId, commands) => backend.sendLoopInputs(matchId, commands))
            const view = await startLive(host.current, top.current, map.current, knobs, {
                grid: match.grid,
                kindAt,
                battle: (province) => new LiveBattle(province, match, (command) => sender?.send(command)),
            }, setHud, () => undefined)
            if (controller.signal.aborted) {
                view.dispose()
                sender?.stop()
                return
            }
            const battle = view.live!
            const claim = sender && claimMatch(match.matchId, () => {
                sender.standDown()
                battle.land()
                setElsewhere("tab")
            }, () => {
                sender.claim()
                battle.fly()
                setElsewhere(undefined)
            })
            started = {view, battle, sender, claim}
            running.current = started
            setColours(view.colours)
            setCodes(battle.codes)
            setAccounts(battle.order.map((pilot) => match.pilots[pilot].accountId))
            let told = 0
            stopTicks = useMinigames.getState().listenForTicks((tick) => {
                if (tick.game !== "loop") return
                battle.receive(tick)
                if (tick.watchers !== told) {
                    told = tick.watchers
                    setWatchers(told)
                }
            })
            view.start()
            if (sender) void measureRoundTrip(backend, match.matchId, battle, sender, controller.signal)
            setSender(sender)
            setLoaded(true)
            if (probed()) (window as unknown as {__loopLive: Running}).__loopLive = started
        }
        load().catch((e: unknown) => {
            if (controller.signal.aborted) return
            console.error("could not open the loop match", e)
            setFailed(true)
        })
        return () => {
            controller.abort()
            stopTicks()
            started?.sender?.stop()
            started?.claim?.close()
            started?.view.dispose()
            if (probed()) delete (window as unknown as {__loopLive?: Running}).__loopLive
            running.current = undefined
        }
    }, [board, backend])

    useEffect(() => {
        if (match !== first.current) running.current?.battle.resync(match)
    }, [match])

    useEffect(() => {
        const now = running.current
        if (!now || !over) return
        now.sender?.stop()
        const m = first.current
        now.battle.finish(!m.watching && over.standings[0]?.country === m.teams[m.pilots[m.pilot]?.team ?? 0])
    }, [over, loaded])

    useEffect(() => {
        const now = running.current
        if (!now || !cut) return
        now.sender?.stop()
        now.view.halt()
    }, [cut, loaded])

    const [shown, setShown] = useState(false)
    useEffect(() => {
        if (!over) return
        const timer = window.setTimeout(() => setShown(true), 900)
        return () => window.clearTimeout(timer)
    }, [over])

    useEffect(() => {
        if (!shown) return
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
    }, [shown])

    const follow = (k: number) => {
        const battle = running.current?.battle
        if (!battle) return
        battle.follow(battle.order[k])
        setFollowed(k)
    }

    const playHere = () => {
        const now = running.current
        now?.claim?.claim()
        now?.sender?.claim()
        now?.battle.fly()
        setElsewhere(undefined)
    }

    const shares = hud?.shares ?? []
    const mine = shares[0] ?? 0
    const leader = shares.length > 0 && mine >= Math.max(...shares)
    const own = watching ? undefined : match.teams[match.pilots[match.pilot]?.team ?? 0]
    const won = over !== undefined && own !== undefined && over.standings[0]?.country === own
    const total = Math.max(1, match.grid.cells.length)
    const most = Math.max(1, ...(over?.standings.map((s) => s.tiles) ?? [1]))
    const endShares = over ? apartPercents(over.standings.map((s) => s.tiles), total) : []
    return <div className="loop-app">
        <div className="loop-round" ref={host}>
            <canvas className="loop-layer loop-layer-top" ref={top}/>
            <canvas className={shown ? "loop-minimap loop-minimap--hidden" : "loop-minimap"} ref={map}/>
            {hud && !shown && <div className="loop-hud">
                <div className="loop-hud-row">
                    {watching
                        ? <span className="chip">{t("battleTest.watchingLabel")}</span>
                        : <div className={leader ? "loop-mine loop-mine--lead" : "loop-mine"}>
                            <CountryFlag code={codes[0] ?? ""}/>
                            <span>{percentOf(mine)}</span>
                        </div>}
                    <div className={hud.seconds < 10 ? "loop-clock loop-clock--late" : "loop-clock"}>{clockOf(hud.seconds)}</div>
                </div>
                <div className="loop-share-bar">
                    {shares.map((share, i) => <span key={i} style={{width: `${share * 100}%`, background: colours[i]}}/>)}
                </div>
            </div>}
            {hud && !shown && <div className="loop-side">
                {!watching && watchers > 0 && <span className="chip">{t("battleTest.watchers", {count: watchers})}</span>}
                {watching && <>
                    <button type="button" className="icon-button" aria-label={t("common.close")} onClick={onDone}><CloseIcon/></button>
                    {codes.map((code, k) => <FollowButton key={k} code={code} accountId={accounts[k] ?? ""} on={k === followed}
                                                          share={shares[codes.indexOf(code)] ?? 0} onClick={() => follow(k)}/>)}
                </>}
                {sender && !over && !elsewhere && !cut && <PingChip pinger={sender} idleCalls className="loop-ping"/>}
            </div>}
            {hud?.hint && !watching && !shown && <div className="loop-hint">{t("loopTest.hint")}</div>}
            {elsewhere && !over && !cut && <div className="loop-end">
                <div className="loop-end-card panel" role="alert">
                    <p>{t(elsewhere === "tab" ? "battleTest.elsewhereTab" : "battleTest.elsewhereDevice")}</p>
                    <button className="button button-action loop-play" type="button" onClick={playHere}>{t("battleTest.playHere")}</button>
                </div>
            </div>}
            {failed && <div className="loop-end">
                <div className="loop-end-card panel">
                    <p>{t("battleTest.failed")}</p>
                    <button className="button button-action loop-play" type="button" onClick={onDone}>{t("battleTest.back")}</button>
                </div>
            </div>}
            {over && shown && <div className="loop-end">
                <div className="loop-end-card panel">
                    <h2 className={watching ? "loop-end-title" : won && title === undefined ? "loop-end-title loop-end-title--won" : "loop-end-title loop-end-title--lost"}>
                        {title ?? (watching ? t("battleTest.matchOver") : won ? t("battleTest.victory") : t("battleTest.defeat"))}
                    </h2>
                    <ol className="loop-end-list">
                        {over.standings.map((standing, rank) => {
                            const at = codes.indexOf(standing.country)
                            const next = over.standings[rank + 1]
                            const tie = next === undefined ? undefined : tieBreakOf(standing, next)
                            return <li key={standing.country} className={standing.country === own ? "loop-end-row loop-end-row--me" : "loop-end-row"}>
                                <span className="loop-end-flag"><CountryFlag code={standing.country}/> <span>{translator().country(standing.country)}</span></span>
                                <span className="loop-end-bar"><span style={{width: `${Math.max(2, standing.tiles / most * 100)}%`, background: colours[at] ?? colours[0]}}/></span>
                                <span className="loop-end-share">{endShares[rank]}</span>
                                <span className="loop-end-cuts">{t("loopTest.cutsCount", {count: standing.kills})}</span>
                                {tie && <span className="loop-end-tie">{t(TIE_LINES[tie])}</span>}
                            </li>
                        })}
                    </ol>
                    {stakes}
                    <button className="button button-action loop-play loop-end-again" type="button" disabled={!armed} onClick={onDone}>{t("battleTest.back")}</button>
                </div>
            </div>}
        </div>
    </div>
}

function FollowButton({code, accountId, on, share, onClick}: {code: string, accountId: string, on: boolean, share: number, onClick: () => void}) {
    const plate = useNameplate(accountId)
    const name = accountId === "" ? "" : nameOf(plate)
    const label = name === "" ? t("battleTest.follow", {country: translator().country(code)}) : t("loopTest.followPilot", {name})
    return <button type="button" className={on ? "loop-follow loop-follow--on" : "loop-follow"} aria-label={label} aria-pressed={on} onClick={onClick}>
        <CountryFlag code={code}/>
        <span>{percentOf(share)}</span>
    </button>
}

async function measureRoundTrip(backend: MinigamesBackend, matchId: string, battle: LiveBattle, sender: InputSender<LoopCommand>, signal: AbortSignal) {
    while (!signal.aborted && !battle.started) {
        const at = performance.now()
        const id = sender.meter.begin(at)
        const heard = await backend.sendLoopInputs(matchId, []).then(() => true, () => false)
        sender.meter.end(id, heard ? "heard" : "lost")
        if (heard) battle.heardBack((performance.now() - at) / 1000)
        await new Promise((resolve) => setTimeout(resolve, PING_APART_MS))
    }
}

function probed(): boolean {
    return import.meta.env.DEV || new URLSearchParams(window.location.search).get("loopTest") === "1"
}

function percentOf(share: number): string {
    return translator().number(share, {style: "percent", maximumFractionDigits: share < 0.1 ? 1 : 0})
}

function clockOf(seconds: number): string {
    const s = Math.ceil(seconds)
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`
}
