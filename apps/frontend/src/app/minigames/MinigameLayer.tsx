import type React from "react"
import {useEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {t, translator} from "../../i18n/page.ts"
import {type MinigamesBackend, type PlaneMatch, PracticeRefused, type WatchRefused} from "../../backends/minigames.ts"
import type {GlobePoint} from "../../backends/backend.ts"
import {useMinigames} from "./minigamesStore.ts"
import PlaneScreen from "./plane/PlaneScreen.tsx"
import "./MinigameLayer.css"

export type MinigameLayerProps = {
    backend: Promise<MinigamesBackend>
    board: Promise<BoardAsset>
    country: string
    flyToPoint: (direction: GlobePoint) => number
    sleep: (asleep: boolean) => void
    // The testers' practice room: its entry and its seat. A clash's match has its own.
    practice?: boolean
    // A clash's land, on the end card, and what closing the match also closes.
    stakes?: React.ReactNode
    // Said on the end card in place of won or lost.
    title?: string
    // A clash's match the player watches, opened once it started: the player sits in no seat.
    watch?: {matchId: string, live: boolean}
    onClosed?: () => void
}

type Stage = "idle" | "flying" | "playing" | "leaving"

const FADE_MS = 400
const FLIGHT_AT_LEAST_MS = 300

export default function MinigameLayer({backend: loading, board, country, flyToPoint, sleep, practice: room = true, stakes, title, watch, onClosed}: MinigameLayerProps) {
    const [backend, setBackend] = useState<MinigamesBackend>()
    const practice = useMinigames((store) => store.practice)
    const match = useMinigames((store) => store.match)
    const over = useMinigames((store) => store.over)
    const cut = useMinigames((store) => store.cut)
    const refused = useMinigames((store) => store.refused)
    const [stage, setStage] = useState<Stage>("idle")
    const [shown, setShown] = useState(false)
    const [now, setNow] = useState(() => Date.now())
    const [refusal, setRefusal] = useState<WatchRefused["reason"]>()
    const flown = useRef<string>()
    const unwatch = useRef<() => void>()
    const watching = watch !== undefined

    // A watcher hears only the match it watches.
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
    useEffect(() => {
        const started = useMinigames.getState().match
        if (!started || flown.current === started.matchId) return
        flown.current = started.matchId
        setStage("flying")
        hideGame(true)
        const seconds = globe.current.flyToPoint(centreOf(started))
        const landed = window.setTimeout(() => {
            globe.current.sleep(true)
            setStage("playing")
            requestAnimationFrame(() => setShown(true))
        }, Math.max(FLIGHT_AT_LEAST_MS, seconds * 1000))
        return () => window.clearTimeout(landed)
    }, [matchId])

    useEffect(() => () => {
        hideGame(false)
    }, [])

    useEffect(() => {
        if (!practice?.startsAt) return
        setNow(Date.now())
        const timer = window.setInterval(() => setNow(Date.now()), 250)
        return () => window.clearInterval(timer)
    }, [practice?.startsAt])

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
        globe.current.sleep(false)
        window.setTimeout(() => {
            hideGame(false)
            useMinigames.getState().close()
            setStage("idle")
            onClosed?.()
        }, FADE_MS)
    }

    const join = () => {
        if (!backend) return
        useMinigames.getState().refuse(undefined)
        backend.joinPractice(country).catch((e: unknown) => {
            if (e instanceof PracticeRefused) useMinigames.getState().refuse(e.reason)
            else console.error("could not join the plane match", e)
        })
    }

    const leaveSeat = () => {
        backend?.leavePractice().catch((e: unknown) => console.error("could not leave the plane match", e))
    }

    const dogfight = match && backend && (stage === "playing" || stage === "leaving")
    const seconds = practice?.startsAt ? Math.max(0, Math.ceil((practice.startsAt - now) / 1000)) : undefined
    // A match cut short says only that it ended; a clash's says what its end card says: called off, and the bets kept.
    // A watcher bet nothing.
    const calledOff = watching
        ? <p>{t("battleTest.watchCalledOff")}</p>
        : stakes
        ? <>{title && <p className="display">{title}</p>}{stakes}</>
        : <p>{t("battleTest.ended")}</p>
    // The stream closes on the match's end and is refused when it reopens: that refusal says nothing new.
    const unwelcome = refusal === "over" && (over || cut) ? undefined : refusal

    return <>
        {room && stage === "idle" && !match && !cut && <div className="minigame-entry">
            {practice?.seated
                ? <div className="panel minigame-card" role="status">
                    <p>{seconds !== undefined
                        ? t("battle.startsIn", {time: translator().number(seconds, {style: "unit", unit: "second"})})
                        : t("battleTest.waiting")}</p>
                    <button className="button button-secondary button-mini" type="button" onClick={leaveSeat}>{t("battleTest.leave")}</button>
                </div>
                : <button className="button button-secondary minigame-button" type="button" disabled={!backend || practice?.open === false}
                          onClick={join}>{t("battleTest.button")}</button>}
            {refused && <p className="panel minigame-refused" role="alert">{t(REFUSALS[refused])}</p>}
        </div>}

        {watch && stage === "idle" && !match && !cut && <div className="minigame-entry">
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

        {dogfight && createPortal(<div className={shown ? "minigame-match shown" : "minigame-match"}>
            <PlaneScreen key={match.matchId} match={match} over={over} board={board} backend={backend} stakes={stakes} title={title} cut={cut} onDone={leave}/>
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

const WATCH_REFUSALS = {
    over: "battleTest.watchOver",
    full: "battleTest.watchFull",
    busy: "battleTest.watchBusy",
    network: "battleTest.watchNetwork",
    elsewhere: "battleTest.watchElsewhere",
    pilot: "battleTest.watchPilot",
} as const

const REFUSALS = {
    closed: "battleTest.closed",
    inMatch: "battleTest.inMatch",
    full: "battleTest.full",
    countryTaken: "battleTest.countryTaken",
    signedOut: "battleTest.signIn",
} as const

function centreOf(match: PlaneMatch): GlobePoint {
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
