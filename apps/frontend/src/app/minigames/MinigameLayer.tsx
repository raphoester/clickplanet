import type React from "react"
import {type ComponentType, lazy, Suspense, useEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {t, translator} from "../../i18n/page.ts"
import {type Game, type Match, type MinigamesBackend, type Practice, PracticeRefused, type WatchRefused} from "../../backends/minigames.ts"
import type {GlobePoint} from "../../backends/backend.ts"
import {useMinigames} from "./minigamesStore.ts"
import {useClashes} from "../clashes/clashesStore.ts"
import PlaneScreen from "./plane/PlaneScreen.tsx"
import NetPanel from "./NetPanel.tsx"
import {netStats} from "./netStats.ts"
import type {LoopLiveProps} from "./loop/LoopLive.tsx"
import "./MinigameLayer.css"

export type MinigameLayerProps = {
    backend: Promise<MinigamesBackend>
    board: Promise<BoardAsset>
    country: string
    flyToPoint: (direction: GlobePoint) => number
    sleep: (asleep: boolean) => void
    practice?: boolean
    flagRoom?: boolean
    loopRoom?: boolean
    stakes?: React.ReactNode
    title?: string
    watch?: {matchId: string, live: boolean}
    onClosed?: () => void
}

type Stage = "idle" | "flying" | "playing" | "leaving"

const FADE_MS = 400
const FLIGHT_AT_LEAST_MS = 300

export default function MinigameLayer({backend: loading, board, country, flyToPoint, sleep, practice: room = true, loopRoom = false, flagRoom = false, stakes, title, watch, onClosed}: MinigameLayerProps) {
    const [backend, setBackend] = useState<MinigamesBackend>()
    const practice = useMinigames((store) => store.rooms.plane)
    const loopPractice = useMinigames((store) => store.rooms.loop)
    const flagPractice = useMinigames((store) => store.rooms.flag)
    const match = useMinigames((store) => store.match)
    const over = useMinigames((store) => store.over)
    const cut = useMinigames((store) => store.cut)
    const refused = useMinigames((store) => store.refused)
    const [stage, setStage] = useState<Stage>("idle")
    const [shown, setShown] = useState(false)
    const [now, setNow] = useState(() => Date.now())
    const [refusal, setRefusal] = useState<WatchRefused["reason"]>()
    const [refusedIn, setRefusedIn] = useState<Game>("plane")
    const flown = useRef<string>()
    const leaving = useRef<number>()
    const unwatch = useRef<() => void>()
    const watching = watch !== undefined

    useEffect(() => {
        let stopped = false
        let stop = () => {
        }
        loading.then((ready) => {
            if (stopped) return
            setBackend(ready)
            if (!watching) stop = ready.follow(useMinigames.getState().take)
        }, (e: unknown) => console.error("could not open the minigames", e))
        return () => {
            stopped = true
            stop()
        }
    }, [loading, watching])

    const watched = watch?.live ? watch.matchId : undefined
    useEffect(() => {
        if (!backend || watched === undefined) return
        setRefusal(undefined)
        const stop = backend.watch(watched, useMinigames.getState().take, (refused) => setRefusal(refused.reason))
        unwatch.current = stop
        return () => {
            unwatch.current = undefined
            stop()
        }
    }, [backend, watched])

    const globe = useRef({flyToPoint, sleep})
    globe.current = {flyToPoint, sleep}
    const matchId = match?.matchId
    const mine = useClashes((state) => state.mine)
    const flying = !watching && !match?.watching && !over && !cut && stage !== "leaving" && matchId === mine ? matchId : undefined
    const reported = useRef<string>()
    useEffect(() => {
        if (!backend || !flying || reported.current === flying) return
        const totals = netStats.begin(flying, window.matchMedia?.("(pointer: coarse)").matches ?? false)
        const visibility = () => totals.visibility(document.hidden, performance.now())
        const pointer = (event: PointerEvent) => { totals.touch = event.pointerType === "touch" }
        visibility()
        document.addEventListener("visibilitychange", visibility)
        document.addEventListener("pointerdown", pointer, true)
        return () => {
            document.removeEventListener("visibilitychange", visibility)
            document.removeEventListener("pointerdown", pointer, true)
            reported.current = flying
            const stats = netStats.finish()
            if (stats) void backend.reportMatchStats(stats).catch(() => undefined)
        }
    }, [backend, flying])

    useEffect(() => {
        const started = useMinigames.getState().match
        if (!started || flown.current === started.matchId) return
        window.clearTimeout(leaving.current)
        flown.current = started.matchId
        setStage("flying")
        hideGame(true)
        const seconds = globe.current.flyToPoint(centreOf(started))
        const landed = window.setTimeout(() => {
            setStage("playing")
            requestAnimationFrame(() => setShown(true))
        }, Math.max(FLIGHT_AT_LEAST_MS, seconds * 1000))
        return () => window.clearTimeout(landed)
    }, [matchId])

    useEffect(() => () => {
        window.clearTimeout(leaving.current)
        hideGame(false)
    }, [])

    useEffect(() => {
        if (stage !== "playing" || !matchId) return
        const pause = globe.current.sleep
        pause(true)
        return () => pause(false)
    }, [stage, matchId])

    const startsAt = practice?.startsAt ?? loopPractice?.startsAt ?? flagPractice?.startsAt
    useEffect(() => {
        if (!startsAt) return
        setNow(Date.now())
        const timer = window.setInterval(() => setNow(Date.now()), 250)
        return () => window.clearInterval(timer)
    }, [startsAt])

    const leave = () => {
        unwatch.current?.()
        if (watching && stage === "idle") {
            useMinigames.getState().close()
            onClosed?.()
            return
        }
        if (stage === "idle" || stage === "leaving") {
            useMinigames.getState().close()
            return
        }
        setStage("leaving")
        setShown(false)
        leaving.current = window.setTimeout(() => {
            if (useMinigames.getState().match?.matchId !== matchId) return
            hideGame(false)
            useMinigames.getState().close()
            setStage("idle")
            onClosed?.()
        }, FADE_MS)
    }

    const join = (game: Game) => {
        if (!backend) return
        useMinigames.getState().refuse(undefined)
        setRefusedIn(game)
        backend.joinPractice(country, game).catch((e: unknown) => {
            if (e instanceof PracticeRefused) useMinigames.getState().refuse(e.reason)
            else console.error("could not join the practice match", e)
        })
    }

    const leaveSeat = (game: Game) => {
        backend?.leavePractice(game).catch((e: unknown) => console.error("could not leave the practice match", e))
    }

    const showing = backend && (stage === "playing" || stage === "leaving") ? match : undefined
    const dogfight = showing?.game === "plane" ? showing : undefined
    const loop = showing?.game === "loop" ? showing : undefined
    const flag = showing?.game === "flag" ? showing : undefined
    const secondsOf = (room: Practice | undefined) => room?.startsAt ? Math.max(0, Math.ceil((room.startsAt - now) / 1000)) : undefined
    const calledOff = watching
        ? <p>{t("battleTest.watchCalledOff")}</p>
        : stakes
        ? <>{title && <p className="display">{title}</p>}{stakes}</>
        : <p>{t("battleTest.ended")}</p>
    // The stream closes on the match's end and is refused when it reopens: that refusal says nothing new.
    const unwelcome = refusal === "over" && (over || cut) ? undefined : refusal

    return <>
        {room && stage === "idle" && !match && !cut && <div className="minigame-entry">
            <Room room={practice} seconds={secondsOf(practice)} label={t("battleTest.button")} disabled={!backend}
                  refused={refusedIn === "plane" ? refused : undefined} onJoin={() => join("plane")} onLeave={() => leaveSeat("plane")}/>
        </div>}

        {loopRoom && stage === "idle" && !match && !cut && <div className="minigame-entry minigame-entry-loop">
            <Room room={loopPractice} seconds={secondsOf(loopPractice)} label={t("loopTest.online")} disabled={!backend}
                  refused={refusedIn === "loop" ? refused : undefined} closed="loopTest.closed" onJoin={() => join("loop")} onLeave={() => leaveSeat("loop")}/>
        </div>}

        {flagRoom && stage === "idle" && !match && !cut && <div className={loopRoom || room ? "minigame-entry minigame-entry-flag" : "minigame-entry"}>
            <Room room={flagPractice} seconds={secondsOf(flagPractice)} label={t("flagChase.online")} disabled={!backend}
                  refused={refusedIn === "flag" ? refused : undefined} closed="flagChase.closed" onJoin={() => join("flag")} onLeave={() => leaveSeat("flag")}/>
        </div>}

        {watch && (unwelcome || !watch.live) && stage === "idle" && !match && !cut && <div className="minigame-entry">
            <div className="panel minigame-card" role={unwelcome ? "alert" : "status"}>
                <p>{t(unwelcome ? WATCH_REFUSALS[unwelcome] : "battleTest.watchSoon")}</p>
                <button className="button button-secondary button-mini" type="button" onClick={leave}>{t("common.close")}</button>
            </div>
        </div>}

        {cut && stage === "idle" && <div className="minigame-entry">
            <div className="panel minigame-card" role="alert">
                {calledOff}
                <button className="button button-secondary button-mini" type="button" onClick={leave}>{t("common.ok")}</button>
            </div>
        </div>}

        {showing && backend && createPortal(<div className={shown ? "minigame-match shown" : "minigame-match"}>
            {dogfight && <PlaneScreen key={dogfight.matchId} match={dogfight} over={over} board={board} backend={backend} stakes={stakes} title={title} cut={cut} onDone={leave}/>}
            {flag && <Suspense fallback={null}>
                <FlagScreen key={flag.matchId} match={flag} over={over} board={board} backend={backend} stakes={stakes} title={title} cut={cut} onDone={leave}/>
            </Suspense>}
            {loop && <Suspense fallback={null}>
                <LoopLive key={loop.matchId} match={loop} over={over} board={board} backend={backend} stakes={stakes} title={title} cut={cut} onDone={leave}/>
            </Suspense>}
            {netStats.on && <NetPanel key={showing.matchId} game={showing.game}/>}
            {cut && <div className="minigame-cut">
                <div className="panel minigame-card" role="alert">
                    {calledOff}
                    <button className="button button-action display" type="button" onClick={leave}>{t("battleTest.back")}</button>
                </div>
            </div>}
            {watching && unwelcome && !over && !cut && <div className="minigame-cut">
                <div className="panel minigame-card" role="alert">
                    <p>{t(WATCH_REFUSALS[unwelcome])}</p>
                    <button className="button button-action display" type="button" onClick={leave}>{t("battleTest.back")}</button>
                </div>
            </div>}
        </div>, document.body)}
    </>
}

const FlagScreen = lazy(() => import("./flag/FlagScreen.tsx"))

const LoopLive = lazy<ComponentType<LoopLiveProps>>(() => import("./loop/LoopLive.tsx").catch((e: unknown) => {
    console.error("could not load the loop match", e)
    return {default: () => null}
}))

const WATCH_REFUSALS = {
    over: "battleTest.watchOver",
    full: "battleTest.watchFull",
    busy: "battleTest.watchBusy",
    network: "battleTest.watchNetwork",
    elsewhere: "battleTest.watchElsewhere",
    pilot: "battleTest.watchPilot",
} as const

type RoomProps = {
    room: Practice | undefined
    seconds: number | undefined
    label: string
    disabled: boolean
    refused: PracticeRefused["reason"] | undefined
    closed?: "loopTest.closed" | "flagChase.closed"
    onJoin: () => void
    onLeave: () => void
}

function Room({room, seconds, label, disabled, refused, closed, onJoin, onLeave}: RoomProps) {
    return <>
        {room?.seated
            ? <div className="panel minigame-card" role="status">
                <p>{seconds !== undefined
                    ? t("battle.startsIn", {time: translator().number(seconds, {style: "unit", unit: "second"})})
                    : t("battleTest.waiting")}</p>
                <button className="button button-secondary button-mini" type="button" onClick={onLeave}>{t("battleTest.leave")}</button>
            </div>
            : <button className="button button-secondary minigame-button" type="button" disabled={disabled || room?.open === false}
                      onClick={onJoin}>{label}</button>}
        {refused && <p className="panel minigame-refused" role="alert">{t(refused === "closed" && closed ? closed : REFUSALS[refused])}</p>}
    </>
}

const REFUSALS = {
    closed: "battleTest.closed",
    inMatch: "battleTest.inMatch",
    full: "battleTest.full",
    countryTaken: "battleTest.countryTaken",
    signedOut: "battleTest.signIn",
} as const

function centreOf(match: Match): GlobePoint {
    const {x, y, z} = match.grid.centre
    const length = Math.hypot(x, y, z) || 1
    return {x: x / length, y: y / length, z: z / length}
}

function hideGame(hidden: boolean) {
    const root = document.getElementById("root")
    if (!root) return
    root.inert = hidden
    root.classList.toggle("minigame-asleep", hidden)
}
