import {useCallback, useEffect, useMemo, useRef, useState} from "react"
import type {Backends, MatchUpdate, Refusal} from "../backends/backends.ts"
import {clockOf, secondsLeft} from "../domain/clock.ts"
import {countryName} from "../domain/countries.ts"
import {chooseFlag, currentTimeZone, FALLBACK_FLAG} from "../domain/flagChoice.ts"
import {arrivalOf} from "../domain/landing.ts"
import {type Match, nationOf, ranking, withResult, withTake, yourNation} from "../domain/match.ts"
import {Flag} from "./Flag.tsx"
import {useGlobe} from "./useGlobe.ts"
import {boardOf, FIRST_BOARD} from "./viewer/boards.ts"
import {capitalOf, type Capitals, loadCapitals} from "./viewer/capitals.ts"

const BEAT_EVERY_MS = 30_000
const TICK_MS = 250
const NOTE_MS = 1500
const HOME_ZOOM = 1.6
const MATCH_ZOOM = 2.4

const REFUSALS: Record<Refusal, string> = {
    fast: "Too fast",
    reach: "Out of reach",
    other: "Missed",
}

type Screen = {kind: "home"} | {kind: "joining"} | {kind: "match", id: string}

export function App({backends}: {backends: Backends}) {
    const board = boardOf(FIRST_BOARD)
    const container = useRef<HTMLDivElement>(null)
    const globe = useGlobe(container, board)
    const guest = useGuest(backends)
    const capitals = useCapitals(board.urls.capitals, board.tiles)
    const flag = useMemo(
        () => capitals === undefined ? undefined : chooseFlag(new URL(window.location.href), currentTimeZone(), new Set(capitals.values())),
        [capitals],
    )

    const [screen, setScreen] = useState<Screen>({kind: "home"})
    const [match, setMatch] = useState<Match>()
    const [note, setNote] = useState<string>()
    const now = useNow(screen.kind === "match")

    useEffect(() => {
        if (guest === undefined) return
        let cancelled = false
        guest
            .then(() => backends.currentMatch())
            .then((id) => {
                if (cancelled || id === undefined) return
                setScreen((before) => before.kind === "home" ? {kind: "match", id} : before)
            })
            .catch((e: unknown) => console.error("the current match was not read", e))
        return () => {
            cancelled = true
        }
    }, [backends, guest])

    useEffect(() => {
        if (globe === undefined || capitals === undefined || flag === undefined || screen.kind !== "home") return
        const capital = capitalOf(capitals, flag)
        if (capital !== undefined) globe.lookAt(capital, HOME_ZOOM)
    }, [globe, capitals, flag, screen.kind])

    useEffect(() => {
        if (globe === undefined || match === undefined) return
        globe.paintAll(match.owners)
        globe.nations([...match.nations].sort((a, b) => a.index - b.index))
    }, [globe, match])

    const matchId = screen.kind === "match" ? screen.id : undefined
    const yours = match === undefined ? undefined : yourNation(match)
    const yourCapital = match?.id === matchId ? yours?.capital : undefined
    useEffect(() => {
        if (globe !== undefined && yourCapital !== undefined) globe.lookAt(yourCapital, MATCH_ZOOM)
    }, [globe, matchId, yourCapital])

    useEffect(() => {
        if (matchId === undefined) return
        setMatch(undefined)
        return backends.listen(matchId, (update) => setMatch((before) => matchAfter(before, update)))
    }, [backends, matchId])

    useEffect(() => {
        if (note === undefined) return
        const timer = window.setTimeout(() => setNote(undefined), NOTE_MS)
        return () => window.clearTimeout(timer)
    }, [note])

    const playing = match !== undefined && match.phase === "playing" ? match.id : undefined
    useEffect(() => {
        if (globe === undefined || playing === undefined) return
        return globe.onTileClicked((tile) => {
            void backends.click(playing, tile).then((refusal) => {
                if (refusal !== undefined) setNote(REFUSALS[refusal])
            })
        })
    }, [globe, backends, playing])

    const play = useCallback(async () => {
        if (guest === undefined) return
        setScreen({kind: "joining"})
        try {
            await guest
            const id = await backends.play(flag ?? FALLBACK_FLAG)
            setScreen({kind: "match", id})
        } catch (e) {
            console.error("the match did not start", e)
            setScreen({kind: "home"})
        }
    }, [backends, guest, flag])

    return (
        <>
            <div className="globe" ref={container}/>
            {screen.kind !== "match" && (
                <Home flag={flag} joining={screen.kind === "joining"} onPlay={() => void play()}/>
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "countdown" && (
                <Room match={match} now={now}/>
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "playing" && (
                <Hud match={match} now={now}/>
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "ended" && (
                <ResultCard match={match} onPlay={() => void play()}/>
            )}
            {note !== undefined && <div className="note panel">{note}</div>}
        </>
    )
}

function matchAfter(before: Match | undefined, update: MatchUpdate): Match | undefined {
    switch (update.kind) {
        case "state":
            return update.match
        case "take":
            return before === undefined ? before : withTake(before, update.take)
        case "ended":
            return before === undefined ? before : withResult(before, update.result)
    }
}

// The guest this browser plays as, made on its first visit; its arrival is told once it has a token, then a beat
// every 30 seconds while the page shows.
function useGuest(backends: Backends): Promise<void> | undefined {
    const [guest, setGuest] = useState<Promise<void>>()

    useEffect(() => {
        const ready = backends.ensureGuest().then(() => undefined)
        setGuest(ready)
        ready
            .then(() => backends.arrive(arrivalOf(new URL(window.location.href), document.referrer)))
            .catch((e: unknown) => console.error("the arrival was not told", e))

        const timer = window.setInterval(() => {
            if (document.visibilityState !== "visible") return
            ready.then(() => backends.beat()).catch(() => undefined)
        }, BEAT_EVERY_MS)
        return () => window.clearInterval(timer)
    }, [backends])

    return guest
}

function useCapitals(url: string, tiles: number): Capitals | undefined {
    const [capitals, setCapitals] = useState<Capitals>()

    useEffect(() => {
        const abort = new AbortController()
        loadCapitals(url, tiles, abort.signal)
            .then(setCapitals)
            .catch((e: unknown) => {
                if (!abort.signal.aborted) console.error("the capitals did not load", e)
            })
        return () => abort.abort()
    }, [url, tiles])

    return capitals
}

function useNow(ticking: boolean): number {
    const [now, setNow] = useState(() => Date.now())

    useEffect(() => {
        if (!ticking) return
        const timer = window.setInterval(() => setNow(Date.now()), TICK_MS)
        return () => window.clearInterval(timer)
    }, [ticking])

    return now
}

function Home({flag, joining, onPlay}: {flag?: string, joining: boolean, onPlay: () => void}) {
    return (
        <div className="overlay">
            <h1 className="home-title display">Country Clicker</h1>
            {flag !== undefined && (
                <div className="home-flag">
                    <Flag code={flag} height={28}/>
                    {countryName(flag)}
                </div>
            )}
            <button className="button button-action button-play" disabled={joining || flag === undefined} onClick={onPlay}>
                Play
            </button>
        </div>
    )
}

function Room({match, now}: {match: Match, now: number}) {
    const slots = Array.from({length: Math.max(match.seatCount, match.seats.length)}, (_, i) => match.seats[i])
    return (
        <div className="overlay">
            <div className="room panel">
                <div className="room-count">{clockOf(secondsLeft(match.countdownEndsAt, now))}</div>
                <div className="seats">
                    {slots.map((seat, i) => {
                        if (seat === undefined) return <div key={i} className="seat seat-empty panel-box">…</div>
                        const nation = nationOf(match, seat.nation)
                        return (
                            <div key={i} className={`seat panel-box${seat.index === match.you ? " nation-yours" : ""}`}>
                                {nation !== undefined && <Flag code={nation.flag} height={14}/>} {seat.name}
                            </div>
                        )
                    })}
                </div>
            </div>
        </div>
    )
}

function Hud({match, now}: {match: Match, now: number}) {
    const yours = yourNation(match)
    return (
        <div className="hud">
            <div className="hud-clock panel">{clockOf(secondsLeft(match.endsAt, now))}</div>
            <div className="nations">
                {ranking(match.nations).map((nation) => (
                    <div key={nation.index} className={`nation panel-box${nation.index === yours?.index ? " nation-yours" : ""}`}>
                        <Flag code={nation.flag}/>
                        {nation.tiles}
                    </div>
                ))}
            </div>
        </div>
    )
}

function ResultCard({match, onPlay}: {match: Match, onPlay: () => void}) {
    const result = match.result
    const winner = result === undefined ? undefined : nationOf(match, result.winner)
    return (
        <div className="overlay">
            <div className="result panel">
                {winner !== undefined && (
                    <h2 className="result-winner">
                        <Flag code={winner.flag} height={26}/> {countryName(winner.flag)}
                    </h2>
                )}
                {result?.ranking.map((standing) => {
                    const nation = nationOf(match, standing.nation)
                    if (nation === undefined) return null
                    return (
                        <div key={standing.nation} className="result-row panel-box">
                            <Flag code={nation.flag}/>
                            <span>{countryName(nation.flag)}</span>
                            <span>{standing.tiles}</span>
                        </div>
                    )
                })}
                {result !== undefined && <div className="result-yours">You: {result.yourTiles}</div>}
                <button className="button button-action" onClick={onPlay}>Play again</button>
            </div>
        </div>
    )
}
