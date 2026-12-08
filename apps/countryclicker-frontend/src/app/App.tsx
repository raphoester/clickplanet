import {useCallback, useEffect, useMemo, useRef, useState} from "react"
import type {Backends, MatchUpdate, Refusal, Seating} from "../backends/backends.ts"
import {clockOf, secondsLeft} from "../domain/clock.ts"
import {countryName} from "../domain/countries.ts"
import {chooseFlag, currentTimeZone, FALLBACK_FLAG} from "../domain/flagChoice.ts"
import {arrivalOf} from "../domain/landing.ts"
import {type Match, nationOf, ranking, withResult, withTake, yourNation} from "../domain/match.ts"
import {hasSeat, roomLink, roomOf, type RoomListing, withoutRoom, yourFlag} from "../domain/rooms.ts"
import {writeToClipboard} from "./clipboard.ts"
import {FlagList} from "./components/FlagList.tsx"
import type {Value} from "./components/visibleOptions.ts"
import {Flag} from "./Flag.tsx"
import {useGlobe} from "./useGlobe.ts"
import {boardOf, FIRST_BOARD} from "./viewer/boards.ts"
import {capitalOf, type Capitals, loadCapitals} from "./viewer/capitals.ts"

const BEAT_EVERY_MS = 30_000
const TICK_MS = 250
const NOTE_MS = 1500
const HOME_ZOOM = 1.6
const MATCH_ZOOM = 2.4
const LIST_EVERY_MS = 3000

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
    const [picked, setPicked] = useState<string>()
    const linked = useMemo(
        () => capitals === undefined ? undefined : chooseFlag(new URL(window.location.href), currentTimeZone(), new Set(capitals.values())),
        [capitals],
    )
    const flag = picked ?? linked
    const flags = useMemo(() => capitals === undefined ? [] : valuesOf(capitals), [capitals])

    const [screen, setScreen] = useState<Screen>({kind: "home"})
    const [match, setMatch] = useState<Match>()
    const [note, setNote] = useState<string>()
    const now = useNow(screen.kind === "match" || screen.kind === "home")
    const rooms = useRooms(backends, guest, screen.kind === "home")

    const seated = useCallback((seating: Seating, id: string, chosen: string) => {
        switch (seating.kind) {
            case "seated":
                setPicked(chosen)
                setScreen({kind: "match", id: seating.id})
                return
            case "full":
                // Unseated, the room shows its flags: the guest picks one with a seat.
                setScreen({kind: "match", id})
                return
            case "started":
                setNote("This match has started")
                setScreen({kind: "home"})
                return
            case "gone":
                setNote("This room is gone")
                setScreen({kind: "home"})
                return
        }
    }, [])

    const join = useCallback(async (id: string, chosen: string) => {
        if (guest === undefined) return
        setScreen({kind: "joining"})
        try {
            await guest
            seated(await backends.joinRoom(id, chosen), id, chosen)
        } catch (e) {
            console.error("the room was not joined", e)
            setScreen({kind: "home"})
        }
    }, [backends, guest, seated])

    const booted = useRef(false)
    useEffect(() => {
        if (guest === undefined || flag === undefined || booted.current) return
        booted.current = true
        const url = new URL(window.location.href)
        const room = roomOf(url)
        if (room !== undefined) window.history.replaceState(null, "", withoutRoom(url))
        guest
            .then(() => backends.currentMatch())
            .then((id) => {
                if (id !== undefined) {
                    setScreen((before) => before.kind === "home" ? {kind: "match", id} : before)
                    return
                }
                if (room !== undefined) void join(room, flag)
            })
            .catch((e: unknown) => console.error("the current match was not read", e))
    }, [backends, guest, flag, join])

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

    const changeFlag = useCallback(async (id: string, chosen: string) => {
        try {
            const seating = await backends.changeFlag(id, chosen)
            if (seating.kind === "seated") setPicked(chosen)
            if (seating.kind === "full") setNote(`${countryName(chosen)} is full here`)
        } catch (e) {
            console.error("the flag did not change", e)
        }
    }, [backends])

    const copyLink = useCallback(async (id: string) => {
        const copied = await writeToClipboard(roomLink(new URL(window.location.href), id))
        setNote(copied ? "Link copied" : "The link was not copied")
    }, [])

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
                <Home
                    flag={flag}
                    joining={screen.kind === "joining"}
                    rooms={rooms}
                    now={now}
                    onPlay={() => void play()}
                    onJoin={(id) => flag !== undefined && void join(id, flag)}
                />
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "countdown" && (
                <Room
                    match={match}
                    now={now}
                    flags={flags}
                    wanted={flag}
                    onPick={(chosen) => void (match.you === undefined ? join(match.id, chosen) : changeFlag(match.id, chosen))}
                    onCopyLink={() => void copyLink(match.id)}
                    onLeave={() => setScreen({kind: "home"})}
                />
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

function valuesOf(capitals: Capitals): Value[] {
    return [...new Set(capitals.values())]
        .map((code) => ({code, name: countryName(code)}))
        .sort((a, b) => a.name.localeCompare(b.name))
}

// The public list of rooms, read every few seconds while it shows.
function useRooms(backends: Backends, guest: Promise<void> | undefined, showing: boolean): RoomListing[] {
    const [rooms, setRooms] = useState<RoomListing[]>([])

    useEffect(() => {
        if (guest === undefined || !showing) return
        let cancelled = false
        const read = () => {
            guest
                .then(() => backends.listRooms())
                .then((listed) => {
                    if (!cancelled) setRooms(listed)
                })
                .catch((e: unknown) => console.error("the rooms were not listed", e))
        }
        read()
        const timer = window.setInterval(read, LIST_EVERY_MS)
        return () => {
            cancelled = true
            window.clearInterval(timer)
        }
    }, [backends, guest, showing])

    return rooms
}

type HomeProps = {
    flag?: string
    joining: boolean
    rooms: RoomListing[]
    now: number
    onPlay: () => void
    onJoin: (id: string) => void
}

function Home({flag, joining, rooms, now, onPlay, onJoin}: HomeProps) {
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
            {rooms.length > 0 && (
                <div className="rooms panel">
                    {rooms.map((room) => (
                        <button
                            key={room.id}
                            className="room-row panel-box"
                            disabled={joining || room.phase !== "countdown" || flag === undefined}
                            onClick={() => onJoin(room.id)}
                        >
                            <span className="room-flags">
                                {room.nations.map((nation) => (
                                    <span key={nation.flag} className="room-flag">
                                        <Flag code={nation.flag} height={14}/>{nation.humans}
                                    </span>
                                ))}
                            </span>
                            <span className="room-seats">{room.humans}/{room.seatCount}</span>
                            <span className="room-time">
                                {room.phase === "countdown" ? clockOf(secondsLeft(room.countdownEndsAt, now)) : "Playing"}
                            </span>
                        </button>
                    ))}
                </div>
            )}
        </div>
    )
}

type RoomProps = {
    match: Match
    now: number
    flags: Value[]
    // The flag the guest came with: shown full when the room had no seat for it.
    wanted?: string
    onPick: (flag: string) => void
    onCopyLink: () => void
    onLeave: () => void
}

function Room({match, now, flags, wanted, onPick, onCopyLink, onLeave}: RoomProps) {
    const unseated = match.you === undefined
    const [picking, setPicking] = useState(false)
    const full = useMemo(
        () => new Set(flags.filter((value) => !hasSeat(match, value.code)).map((value) => value.code)),
        [flags, match],
    )
    const mine = unseated ? wanted : yourFlag(match)
    const selected = flags.find((value) => value.code === mine)
    const slots = Array.from({length: Math.max(match.seatCount, match.seats.length)}, (_, i) => match.seats[i])
    return (
        <div className="overlay">
            <div className="room panel">
                <div className="room-count">{clockOf(secondsLeft(match.countdownEndsAt, now))}</div>
                {unseated && wanted !== undefined && (
                    <div className="room-line">{countryName(wanted)} is full here. Pick another flag.</div>
                )}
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
                {(unseated || picking) && (
                    <FlagList
                        values={flags}
                        selected={selected}
                        full={full}
                        onChange={(value) => {
                            setPicking(false)
                            onPick(value.code)
                        }}
                    />
                )}
                <div className="room-actions">
                    {unseated
                        ? <button className="button" onClick={onLeave}>Back</button>
                        : <button className="button" onClick={() => setPicking((before) => !before)}>Change flag</button>}
                    <button className="button" onClick={onCopyLink}>Copy link</button>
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
