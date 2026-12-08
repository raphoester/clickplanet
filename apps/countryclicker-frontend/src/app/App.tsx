import {useCallback, useEffect, useMemo, useRef, useState} from "react"
import type {Backends, Refusal, Seating} from "../backends/backends.ts"
import {clockOf, secondsLeft} from "../domain/clock.ts"
import {countryName} from "../domain/countries.ts"
import {chooseFlag, currentTimeZone, FALLBACK_FLAG} from "../domain/flagChoice.ts"
import {arrivalOf} from "../domain/landing.ts"
import {
    flagOf,
    type Match,
    nationOf,
    ordinal,
    ranking,
    type Result,
    showsResult,
    withBlast,
    withGrant,
    withTake,
    youAreOut,
    yourBombs,
    yourNation,
    yourResult,
} from "../domain/match.ts"
import {isValidName, MAX_INPUT_LENGTH, nameOf} from "../domain/names.ts"
import {minutesOf, type Settings} from "../domain/roomSettings.ts"
import {hasSeat, roomLink, roomOf, type RoomListing, withoutRoom, yourFlag} from "../domain/rooms.ts"
import {Chat} from "./chat/Chat.tsx"
import {writeToClipboard} from "./clipboard.ts"
import {BombSlot} from "./components/BombSlot.tsx"
import "./components/BombSlot.css"
import {FlagList} from "./components/FlagList.tsx"
import {OwnerPanel} from "./components/OwnerPanel.tsx"
import type {Value} from "./components/visibleOptions.ts"
import {Flag} from "./Flag.tsx"
import {useGlobe} from "./useGlobe.ts"
import {boardOf, FIRST_BOARD} from "./viewer/boards.ts"
import {capitalOf, type Capitals, loadCapitals} from "./viewer/capitals.ts"
import {shieldsOf} from "./viewer/territoryLayer.ts"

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
    // The result of the room's match that ended, and that match's last state, painted while the result shows.
    const [result, setResult] = useState<Result>()
    const [final, setFinal] = useState<Match>()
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

    const resulting = showsResult(result, match)
    const painted = resulting && final !== undefined ? final : match
    useEffect(() => {
        if (globe === undefined || painted === undefined) return
        globe.paintAll(painted.owners)
        const nations = [...painted.nations].sort((a, b) => a.index - b.index)
        globe.nations(nations)
        globe.shields(shieldsOf(nations, painted.shields))
    }, [globe, painted])

    const matchId = screen.kind === "match" ? screen.id : undefined
    const yours = match === undefined ? undefined : yourNation(match)
    const yourCapital = match?.id === matchId ? yours?.capital : undefined
    useEffect(() => {
        if (globe !== undefined && yourCapital !== undefined) globe.lookAt(yourCapital, MATCH_ZOOM)
    }, [globe, matchId, yourCapital])

    useEffect(() => {
        if (matchId === undefined) return
        setMatch(undefined)
        setResult(undefined)
        setFinal(undefined)
        return backends.listen(matchId, (update) => {
            switch (update.kind) {
                case "state":
                    setMatch(update.match)
                    if (update.match.phase === "ended") setFinal(update.match)
                    // Seated in the room's next match: its lobby takes the place of the result.
                    else if (update.match.you !== undefined) setResult(undefined)
                    return
                case "take":
                    setMatch((before) => before === undefined ? before : withTake(before, update.take))
                    return
                case "blast":
                    setMatch((before) => before === undefined ? before : withBlast(before, update.blast))
                    return
                case "grant":
                    setMatch((before) => before === undefined ? before : withGrant(before, update.grant))
                    return
                case "ended":
                    setResult(update.result)
                    return
            }
        })
    }, [backends, matchId])

    useEffect(() => {
        if (note === undefined) return
        const timer = window.setTimeout(() => setNote(undefined), NOTE_MS)
        return () => window.clearTimeout(timer)
    }, [note])

    const playing = match !== undefined && match.phase === "playing" && !youAreOut(match) ? match.id : undefined
    useEffect(() => {
        if (globe === undefined || playing === undefined) return
        return globe.onTileClicked((tile) => {
            void backends.click(playing, tile).then((refusal) => {
                if (refusal !== undefined) setNote(REFUSALS[refusal])
            })
        })
    }, [globe, backends, playing])

    // A bomb is aimed from its slot and dropped by a hold on a tile, as on ClickPlanet. Put away when none is left,
    // when the nation is out or when the match stops.
    const [armed, setArmed] = useState(false)
    const bombs = match === undefined ? 0 : yourBombs(match)
    const aiming = armed && playing !== undefined && bombs > 0
    const radius = match?.bombRadius
    useEffect(() => {
        if (globe === undefined) return
        globe.arm(aiming ? radius : undefined)
    }, [globe, aiming, radius])

    useEffect(() => {
        if (!aiming) return
        const onKey = (event: KeyboardEvent) => {
            if (event.key === "Escape") setArmed(false)
        }
        window.addEventListener("keydown", onKey)
        return () => window.removeEventListener("keydown", onKey)
    }, [aiming])

    useEffect(() => {
        if (globe === undefined || playing === undefined) return
        return globe.onBombDropped((tile) => {
            setArmed(false)
            void backends.dropBomb(playing, tile)
                .then((bombing) => {
                    if (bombing.kind === "refused") setNote("No bomb")
                })
                .catch((e: unknown) => console.error("the bomb was not dropped", e))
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

    const rematch = useCallback(async (id: string) => {
        try {
            const seating = await backends.rematch(id)
            if (seating.kind === "seated" && seating.id !== id) setScreen({kind: "match", id: seating.id})
            if (seating.kind === "full") setNote("Your flag is full here")
            if (seating.kind === "started") setNote("This match has started")
            if (seating.kind === "gone") setNote("This room is gone")
        } catch (e) {
            console.error("the rematch was not joined", e)
        }
    }, [backends])

    const rename = useCallback(async (typed: string) => {
        try {
            const naming = await backends.setName(typed)
            if (naming.kind === "refused") setNote("Pick another name")
        } catch (e) {
            console.error("the name was not set", e)
        }
    }, [backends])

    const kick = useCallback(async (id: string, kicked: string) => {
        try {
            await backends.kick(id, kicked)
        } catch (e) {
            console.error("the guest was not kicked", e)
            setNote("The kick did not go through")
        }
    }, [backends])

    // Kicked from the room: home, and never back to it.
    const kicked = match?.kicked === true
    useEffect(() => {
        if (!kicked) return
        setNote("You were removed from this room")
        setScreen({kind: "home"})
    }, [kicked])

    const order = useCallback(async (what: string, ordered: () => Promise<void>) => {
        try {
            await ordered()
        } catch (e) {
            console.error(`the room's ${what} did not go through`, e)
            setNote("That did not go through")
        }
    }, [])

    const startNow = useCallback((id: string, bots: number) => void order("start", async () => {
        const ordering = await backends.startNow(id, bots)
        if (ordering.kind === "refused") setNote("Add a bot to play")
    }), [backends, order])

    const changeSettings = useCallback((id: string, settings: Settings) => void order("settings", async () => {
        const ordering = await backends.changeSettings(id, settings)
        if (ordering.kind === "refused") setNote("A player would lose their seat")
    }), [backends, order])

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
            {screen.kind === "match" && match !== undefined && match.phase === "countdown" && !resulting && (
                <Room
                    match={match}
                    now={now}
                    flags={flags}
                    wanted={flag}
                    onPick={(chosen) => void (match.you === undefined ? join(match.id, chosen) : changeFlag(match.id, chosen))}
                    onCopyLink={() => void copyLink(match.id)}
                    onRename={(typed) => void rename(typed)}
                    onLeave={() => setScreen({kind: "home"})}
                    onKick={(guestId) => void kick(match.id, guestId)}
                    onStop={() => void order("stop", () => backends.stopCountdown(match.id))}
                    onRestart={() => void order("restart", () => backends.restartCountdown(match.id))}
                    onStartNow={(bots) => startNow(match.id, bots)}
                    onChangeSettings={(settings) => changeSettings(match.id, settings)}
                />
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "playing" && !resulting && (
                <Hud match={match} now={now} armed={aiming} onToggleBomb={() => setArmed((before) => !before)}/>
            )}
            {screen.kind === "match" && resulting && (
                <ResultCard
                    result={result}
                    next={match?.phase === "ended" ? undefined : match}
                    now={now}
                    onRematch={() => match !== undefined && void rematch(match.id)}
                    onPlay={() => void play()}
                />
            )}
            {screen.kind === "match" && match !== undefined && !match.kicked && (
                <Chat
                    backends={backends}
                    matchId={match.id}
                    canPost={match.you !== undefined || (resulting && result?.you !== undefined)}
                    name={nameIn(match, resulting ? result : undefined)}
                    owner={match.owner}
                    onKick={(guestId) => void kick(match.id, guestId)}
                />
            )}
            {note !== undefined && <div className="note panel">{note}</div>}
        </>
    )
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
                            <span className="room-length">{minutesOf(room.lengthMs)}</span>
                            <span className="room-time">{roomTime(room, now)}</span>
                        </button>
                    ))}
                </div>
            )}
        </div>
    )
}

function roomTime(room: RoomListing, now: number): string {
    if (room.phase !== "countdown") return "Playing"
    return room.stopped ? "Waiting" : clockOf(secondsLeft(room.countdownEndsAt, now))
}

const BOT_NAMES = {easy: "easy", normal: "normal", hard: "hard"} as const

type RoomProps = {
    match: Match
    now: number
    flags: Value[]
    // The flag the guest came with: shown full when the room had no seat for it.
    wanted?: string
    onPick: (flag: string) => void
    onCopyLink: () => void
    onRename: (name: string) => void
    onLeave: () => void
    // The owner's kick of a guest's seat.
    onKick: (guest: string) => void
    onStop: () => void
    onRestart: () => void
    onStartNow: (bots: number) => void
    onChangeSettings: (settings: Settings) => void
}

function Room(props: RoomProps) {
    const {match, now, flags, wanted, onPick, onCopyLink, onRename, onLeave, onKick} = props
    const unseated = match.you === undefined
    const [picking, setPicking] = useState(false)
    const [hosting, setHosting] = useState(false)
    const full = useMemo(
        () => new Set(flags.filter((value) => !hasSeat(match, value.code)).map((value) => value.code)),
        [flags, match],
    )
    const mine = unseated ? wanted : yourFlag(match)
    const selected = flags.find((value) => value.code === mine)
    const slots = Array.from({length: Math.max(match.seatCount, match.seats.length)}, (_, i) => match.seats[i])
    const yourName = match.seats.find((seat) => seat.index === match.you)?.name
    return (
        <div className="overlay">
            <div className="room panel">
                <div className="room-count">{match.stopped ? "Waiting" : clockOf(secondsLeft(match.countdownEndsAt, now))}</div>
                <div className="room-settings">
                    {minutesOf(match.lengthMs)} · {match.seatCount} seats · {BOT_NAMES[match.bots]} bots
                </div>
                {yourName !== undefined && <NameField key={yourName} current={yourName} onSave={onRename}/>}
                {unseated && wanted !== undefined && (
                    <div className="room-line">{countryName(wanted)} is full here. Pick another flag.</div>
                )}
                <div className="seats">
                    {slots.map((seat, i) => {
                        if (seat === undefined) return <div key={i} className="seat seat-empty panel-box">…</div>
                        const nation = nationOf(match, seat.nation)
                        const kickable = match.owner && !seat.bot && seat.index !== match.you
                        return (
                            <div key={i} className={`seat panel-box${seat.index === match.you ? " nation-yours" : ""}`}>
                                {nation !== undefined && <Flag code={nation.flag} height={14}/>} {seat.name}
                                {kickable && <KickSeat name={seat.name} onKick={() => onKick(seat.guest)}/>}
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
                {match.owner && hosting && (
                    <OwnerPanel
                        match={match}
                        onStop={props.onStop}
                        onRestart={props.onRestart}
                        onStartNow={props.onStartNow}
                        onChange={props.onChangeSettings}
                    />
                )}
                <div className="room-actions">
                    {unseated
                        ? <button className="button" onClick={onLeave}>Back</button>
                        : <button className="button" onClick={() => setPicking((before) => !before)}>Change flag</button>}
                    <button className="button" onClick={onCopyLink}>Copy link</button>
                    {match.owner && match.offer !== undefined && (
                        <button className="button" aria-expanded={hosting} onClick={() => setHosting((before) => !before)}>
                            Room
                        </button>
                    )}
                </div>
            </div>
        </div>
    )
}

type HudProps = {
    match: Match
    now: number
    armed: boolean
    onToggleBomb: () => void
}

function Hud({match, now, armed, onToggleBomb}: HudProps) {
    const yours = yourNation(match)
    const out = youAreOut(match)
    return (
        <>
            <div className="hud">
                <div className="hud-clock panel">{clockOf(secondsLeft(match.endsAt, now))}</div>
                <div className="nations">
                    {ranking(match.nations).map((nation) => (
                        <div
                            key={nation.index}
                            className={`nation panel-box${nation.index === yours?.index ? " nation-yours" : ""}${nation.out ? " nation-out" : ""}`}
                        >
                            <Flag code={nation.flag}/>
                            {nation.tiles}
                        </div>
                    ))}
                </div>
                {out && <div className="hud-out panel">Your nation is out</div>}
            </div>
            {!out && match.bombRadius > 0 && (
                <div className="hud-slots">
                    <BombSlot bombs={yourBombs(match)} armed={armed} onToggle={onToggleBomb}/>
                </div>
            )}
        </>
    )
}

// The owner's kick of a seat in the lobby, asked twice.
function KickSeat({name, onKick}: {name: string, onKick: () => void}) {
    const [asking, setAsking] = useState(false)
    if (!asking) {
        return (
            <button type="button" className="seat-kick" aria-label={`Kick ${name} from the room`} onClick={() => setAsking(true)}>
                ×
            </button>
        )
    }
    return (
        <span className="seat-kick-ask">
            <button type="button" className="seat-kick seat-kick-yes" aria-label={`Yes, kick ${name}`} onClick={onKick}>Kick</button>
            <button type="button" className="seat-kick" aria-label="Keep them" onClick={() => setAsking(false)}>Keep</button>
        </span>
    )
}

// Your name in the room: your seat's in its match, else your line's in the result it shows.
function nameIn(match: Match, result: Result | undefined): string | undefined {
    const seated = match.seats.find((seat) => seat.index === match.you)?.name
    if (seated !== undefined) return seated
    return result?.seats.find((seat) => seat.seat === result.you)?.name
}

// The guest's name, prefilled with the one its seat shows. Saved on Enter or with the button.
function NameField({current, onSave}: {current: string, onSave: (name: string) => void}) {
    const [draft, setDraft] = useState(current)
    const name = nameOf(draft)
    const canSave = name !== current && isValidName(name)
    return (
        <form
            className="name-row"
            onSubmit={(event) => {
                event.preventDefault()
                if (canSave) onSave(name)
            }}
        >
            <input
                className="field name-field"
                value={draft}
                aria-label="Your name"
                autoComplete="off"
                autoCapitalize="off"
                spellCheck={false}
                maxLength={MAX_INPUT_LENGTH}
                onChange={(event) => setDraft(event.target.value)}
            />
            <button type="submit" className="button" disabled={!canSave}>Save</button>
        </form>
    )
}

type ResultCardProps = {
    result: Result
    // The room's next match, once someone pressed Rematch: its lobby, or its match playing.
    next?: Match
    now: number
    onRematch: () => void
    onPlay: () => void
}

function ResultCard({result, next, now, onRematch, onPlay}: ResultCardProps) {
    const winner = flagOf(result, result.winner)
    const yours = yourResult(result)
    const yourFlag = yours === undefined ? undefined : flagOf(result, yours.nation)
    const started = next !== undefined && next.phase !== "countdown"
    return (
        <div className="overlay">
            <div className="result panel">
                {winner !== undefined && (
                    <h2 className="result-winner">
                        <Flag code={winner} height={26}/> {countryName(winner)}
                    </h2>
                )}
                {result.reason === "lastStanding" && <div className="result-reason">Last nation standing</div>}
                {result.ranking.map((standing) => (
                    <div key={standing.nation} className="result-row panel-box">
                        <Flag code={standing.flag}/>
                        <span>{countryName(standing.flag)}</span>
                        <span>{standing.tiles}</span>
                    </div>
                ))}
                {yours !== undefined && yourFlag !== undefined && (
                    <div className="result-yours">
                        You: {yours.taken} tiles taken · {ordinal(yours.nationRank)} in {countryName(yourFlag)} ·{" "}
                        {ordinal(yours.matchRank)} of {result.seats.length}
                    </div>
                )}
                <div className="result-seats">
                    {result.seats.map((seat) => {
                        const flag = flagOf(result, seat.nation)
                        return (
                            <div key={seat.seat} className={`result-seat${seat.seat === result.you ? " nation-yours" : ""}`}>
                                <span className="result-rank">{ordinal(seat.matchRank)}</span>
                                {flag !== undefined && <Flag code={flag} height={14}/>}
                                <span className="result-name">{seat.name}</span>
                                {seat.bot && <span className="result-bot">bot</span>}
                                <span className="result-taken">{seat.taken}</span>
                            </div>
                        )
                    })}
                </div>
                <div className="room-actions">
                    {!started && (
                        <button className="button button-action" onClick={onRematch}>
                            Rematch
                            {next !== undefined && ` ${clockOf(secondsLeft(next.countdownEndsAt, now))} · ${humansOf(next)} in`}
                        </button>
                    )}
                    <button className="button" onClick={onPlay}>Play again</button>
                </div>
            </div>
        </div>
    )
}

function humansOf(match: Match): number {
    return match.seats.filter((seat) => !seat.bot).length
}
