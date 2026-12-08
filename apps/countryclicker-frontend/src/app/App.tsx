import {type CSSProperties, type ReactNode, useCallback, useEffect, useMemo, useRef, useState} from "react"
import type {Backends, Bombing, Infecting, Refusal, Seating} from "../backends/backends.ts"
import {clockOf, secondsLeft} from "../domain/clock.ts"
import {countryName} from "../domain/countries.ts"
import {chooseFlag, currentTimeZone, FALLBACK_FLAG} from "../domain/flagChoice.ts"
import {arrivalOf} from "../domain/landing.ts"
import {
    type ChargeKind,
    flagOf,
    type KnockOut,
    leftOut,
    type Loot,
    type Match,
    type Nation,
    ordinal,
    ranking,
    nationsOf,
    type NationResult,
    type Result,
    showsResult,
    withBlast,
    withClaim,
    withDropped,
    withKnockOut,
    withLoot,
    withTake,
    youAreOut,
    yourCharges,
    yourNation,
    yourResult,
} from "../domain/match.ts"
import {isValidName, MAX_INPUT_LENGTH, nameOf} from "../domain/names.ts"
import {MAP_SIZE_NAMES, minutesOf, type Settings} from "../domain/roomSettings.ts"
import {hasSeat, roomLink, roomOf, type RoomListing, seatGroups, withoutRoom, yourFlag} from "../domain/rooms.ts"
import {Chat} from "./chat/Chat.tsx"
import {writeToClipboard} from "./clipboard.ts"
import {Inventory} from "./components/Inventory.tsx"
import "./components/Inventory.css"
import {FlagList} from "./components/FlagList.tsx"
import {OwnerPanel} from "./components/OwnerPanel.tsx"
import type {Value} from "./components/visibleOptions.ts"
import {Flag} from "./Flag.tsx"
import {useGlobe} from "./useGlobe.ts"
import {boardNamed, boardOf} from "./viewer/boards.ts"
import {BoardChanges} from "../backends/boards.ts"
import {capitalOf, type Capitals, loadCapitals} from "./viewer/capitals.ts"
import {shieldsOf} from "./viewer/territoryLayer.ts"

const BEAT_EVERY_MS = 30_000
const TICK_MS = 250
const NOTE_MS = 1500
const HOME_ZOOM = 1.6
const MATCH_ZOOM = 2.4
const LIST_EVERY_MS = 3000

// A click on a tile already yours says nothing.
const REFUSALS: Record<Refusal, string | undefined> = {
    fast: "Too fast",
    reach: "Out of reach",
    held: undefined,
    other: "Missed",
}

const NOTHING: ReadonlySet<number> = new Set()

const BOMB_REFUSALS = {far: "Too far from your land", other: "No bomb"} as const

const VIRUS_REFUSALS: Record<Extract<Infecting, {kind: "refused"}>["refusal"], string> = {
    own: "Pick enemy or blank land",
    reach: "Out of reach",
    other: "No virus",
}

const LOOT_NAMES: Record<ChargeKind, string> = {spread: "Spread", enclose: "Enclose", virus: "Virus", bomb: "Bomb"}

// What a box gave you, in a word: what it held, or that the stack was full.
function lootNote(loot: Loot): string {
    const name = LOOT_NAMES[loot.kind]
    return loot.gained === 0 ? `${name} full` : `+${loot.gained} ${name}`
}

// ClickPlanet's chat line for a knock-out.
function knockOutNote(nations: readonly Nation[], knockOut: KnockOut): string | undefined {
    const by = nations.find((nation) => nation.index === knockOut.by)
    const lost = nations.find((nation) => nation.index === knockOut.nation)
    if (by === undefined || lost === undefined) return undefined
    return `${countryName(by.flag)} knocked out ${countryName(lost.flag)}`
}

function bombNote(bombing: Bombing): string | undefined {
    if (bombing.kind === "dropped") return undefined
    return bombing.far ? BOMB_REFUSALS.far : BOMB_REFUSALS.other
}

// A short note, shown beside the control that caused it.
type Place = "home" | "flag" | "link" | "room" | "rematch" | "click"
type Note = {text: string, at: Place}

type Screen = {kind: "home"} | {kind: "joining"} | {kind: "match", id: string}

export function App({backends}: {backends: Backends}) {
    const changes = useMemo(
        () => new BoardChanges({reload: () => window.location.reload(), carries: (name) => boardNamed(name) !== undefined}),
        [],
    )
    const board = boardOf(changes.board)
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
    const [looted, setLooted] = useState<Loot>()
    const [knockedOut, setKnockedOut] = useState<KnockOut>()
    const [final, setFinal] = useState<Match>()
    const [note, setNote] = useState<Note>()
    // The room whose Room panel the owner opened.
    const [hosting, setHosting] = useState<string>()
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
                setNote({text: "This match has started", at: "home"})
                setScreen({kind: "home"})
                return
            case "gone":
                setNote({text: "This room is gone", at: "home"})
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

    const marked = painted?.phase === "playing" ? painted : undefined
    useEffect(() => {
        if (globe === undefined) return
        globe.marks(marked?.boxes ?? NOTHING, marked?.infected ?? NOTHING)
    }, [globe, marked?.boxes, marked?.infected])

    const matchId = screen.kind === "match" ? screen.id : undefined
    const yours = match === undefined || resulting ? undefined : yourNation(match)
    const yourCapital = match?.id === matchId ? yours?.capital : undefined
    const phase = match?.phase
    useEffect(() => {
        if (globe === undefined) return
        globe.yours(yourCapital ?? 0)
        // Again at the start: the guest may have turned the globe while the room counted down.
        if (yourCapital !== undefined) globe.lookAt(yourCapital, MATCH_ZOOM)
    }, [globe, matchId, yourCapital, phase])

    // Left out of a match that started without you: back home, as for a link to a match that plays.
    const outside = match !== undefined && match.id === matchId && leftOut(match, result)
    useEffect(() => {
        if (!outside) return
        setNote({text: "This match has started", at: "home"})
        setScreen({kind: "home"})
    }, [outside])

    useEffect(() => {
        if (matchId === undefined) return
        setMatch(undefined)
        setResult(undefined)
        setFinal(undefined)
        return backends.listen(matchId, (update) => {
            switch (update.kind) {
                case "state":
                    if (changes.named(update.match.board)) return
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
                case "claim":
                    setMatch((before) => before === undefined ? before : withClaim(before, update.claim))
                    return
                case "knockOut":
                    setMatch((before) => before === undefined ? before : withKnockOut(before, update.knockOut))
                    setKnockedOut(update.knockOut)
                    return
                case "loot":
                    setMatch((before) => before === undefined ? before : withLoot(before, update.loot))
                    setLooted(update.loot)
                    return
                case "dropped":
                    setMatch((before) => before === undefined ? before : withDropped(before, update.tiles))
                    return
                case "ended":
                    setResult(update.result)
                    return
            }
        })
    }, [backends, changes, matchId])

    useEffect(() => {
        if (note === undefined) return
        const timer = window.setTimeout(() => setNote(undefined), NOTE_MS)
        return () => window.clearTimeout(timer)
    }, [note])

    const you = match?.you
    useEffect(() => {
        if (looted === undefined || looted.seat !== you) return
        setNote({text: lootNote(looted), at: "click"})
    }, [looted, you])

    const nations = useRef(match?.nations)
    nations.current = match?.nations
    useEffect(() => {
        if (knockedOut === undefined) return
        const text = knockOutNote(nations.current ?? [], knockedOut)
        if (text !== undefined) setNote({text, at: "click"})
    }, [knockedOut])

    const playing = match !== undefined && match.phase === "playing" && !youAreOut(match) ? match.id : undefined

    // ClickPlanet's charges, one at a time: spread and enclose stay on for each click while some are held; the virus goes
    // on the next tile clicked; the bomb is aimed and dropped by a hold on a tile. Put away when none is left, when the
    // nation is out or when the match stops.
    const [chosen, setChosen] = useState<ChargeKind>()
    const charges = match === undefined ? undefined : yourCharges(match)
    const armed = chosen !== undefined && playing !== undefined && (charges?.[chosen] ?? 0) > 0 ? chosen : undefined
    useEffect(() => {
        if (phase !== "playing") setChosen(undefined)
    }, [phase])
    const armedRef = useRef(armed)
    armedRef.current = armed

    useEffect(() => {
        if (globe === undefined || playing === undefined) return
        return globe.onTileClicked((tile) => {
            const using = armedRef.current
            if (using === "virus") {
                setChosen(undefined)
                void backends.useVirus(playing, tile)
                    .then((infecting) => {
                        if (infecting.kind === "refused") setNote({text: VIRUS_REFUSALS[infecting.refusal], at: "click"})
                    })
                    .catch((e: unknown) => console.error("the virus was not used", e))
                return
            }
            const use = using === "spread" || using === "enclose" ? using : undefined
            void backends.click(playing, tile, use).then((refusal) => {
                const text = refusal === undefined ? undefined : REFUSALS[refusal]
                if (text !== undefined) setNote({text, at: "click"})
            })
        })
    }, [globe, backends, playing])

    const radius = match?.bombRadius ?? 0
    const range = match?.loot.bombRange ?? 0
    const owners = match?.owners
    const yourOwner = match === undefined ? undefined : yourNation(match)?.index
    useEffect(() => {
        if (globe === undefined) return
        const aiming = armed === "bomb" && owners !== undefined && yourOwner !== undefined
        globe.arm(aiming ? {radius, range, owner: yourOwner + 1, owners} : undefined)
    }, [globe, armed, radius, range, owners, yourOwner])

    useEffect(() => {
        if (armed === undefined) return
        const onKey = (event: KeyboardEvent) => {
            if (event.key === "Escape") setChosen(undefined)
        }
        window.addEventListener("keydown", onKey)
        return () => window.removeEventListener("keydown", onKey)
    }, [armed])

    useEffect(() => {
        if (globe === undefined || playing === undefined) return
        return globe.onBombDropped((tile) => {
            setChosen(undefined)
            void backends.dropBomb(playing, tile)
                .then((bombing) => {
                    const text = bombNote(bombing)
                    if (text !== undefined) setNote({text, at: "click"})
                })
                .catch((e: unknown) => console.error("the bomb was not dropped", e))
        })
    }, [globe, backends, playing])

    const changeFlag = useCallback(async (id: string, chosen: string) => {
        try {
            const seating = await backends.changeFlag(id, chosen)
            if (seating.kind === "seated") setPicked(chosen)
            if (seating.kind === "full") setNote({text: `${countryName(chosen)} is full here`, at: "flag"})
        } catch (e) {
            console.error("the flag did not change", e)
        }
    }, [backends])

    // One Rematch call at a time: a second press while the first is on its way sends nothing.
    const [rematching, setRematching] = useState(false)
    const rematchSent = useRef(false)
    const rematch = useCallback(async (id: string) => {
        if (rematchSent.current) return
        rematchSent.current = true
        setRematching(true)
        try {
            const seating = await backends.rematch(id)
            if (seating.kind === "seated" && seating.id !== id) setScreen({kind: "match", id: seating.id})
            if (seating.kind === "full") setNote({text: "Your flag is full here", at: "rematch"})
            if (seating.kind === "started") setNote({text: "This match has started", at: "rematch"})
            if (seating.kind === "gone") setNote({text: "This room is gone", at: "rematch"})
        } catch (e) {
            console.error("the rematch was not joined", e)
        } finally {
            rematchSent.current = false
            setRematching(false)
        }
    }, [backends])

    // Whether the name was taken.
    const rename = useCallback(async (typed: string): Promise<boolean> => {
        try {
            const naming = await backends.setName(typed)
            return naming.kind === "named"
        } catch (e) {
            console.error("the name was not set", e)
            return false
        }
    }, [backends])

    const kick = useCallback(async (id: string, kicked: string) => {
        try {
            await backends.kick(id, kicked)
        } catch (e) {
            console.error("the guest was not kicked", e)
            setNote({text: "The kick did not go through", at: "flag"})
        }
    }, [backends])

    // Kicked from the room: home, and never back to it.
    const kicked = match?.kicked === true
    useEffect(() => {
        if (!kicked) return
        setNote({text: "You were removed from this room", at: "home"})
        setScreen({kind: "home"})
    }, [kicked])

    const order = useCallback(async (what: string, ordered: () => Promise<void>) => {
        try {
            await ordered()
        } catch (e) {
            console.error(`the room's ${what} did not go through`, e)
            setNote({text: "That did not go through", at: "room"})
        }
    }, [])

    const startNow = useCallback((id: string, bots: number) => void order("start", async () => {
        const ordering = await backends.startNow(id, bots)
        if (ordering.kind === "refused") setNote({text: "Add a bot to play", at: "room"})
    }), [backends, order])

    const changeSettings = useCallback((id: string, settings: Settings) => void order("settings", async () => {
        const ordering = await backends.changeSettings(id, settings)
        if (ordering.kind === "refused") setNote({text: "A player would lose their seat", at: "room"})
    }), [backends, order])

    const copyLink = useCallback(async (id: string) => {
        const copied = await writeToClipboard(roomLink(new URL(window.location.href), id))
        setNote({text: copied ? "Link copied" : "The link was not copied", at: "link"})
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

    const roomShown = screen.kind === "match" && match !== undefined && match.phase === "countdown" && !resulting
    useEffect(() => {
        if (!roomShown) setHosting(undefined)
    }, [roomShown])

    return (
        <>
            <div className="globe" ref={container}/>
            {screen.kind !== "match" && (
                <Home
                    note={noteAt(note, "home")}
                    flag={flag}
                    joining={screen.kind === "joining"}
                    rooms={rooms}
                    now={now}
                    onPlay={() => void play()}
                    onJoin={(id) => flag !== undefined && void join(id, flag)}
                />
            )}
            {roomShown && match !== undefined && (
                <Room
                    match={match}
                    flagNote={noteAt(note, "flag")}
                    linkNote={noteAt(note, "link")}
                    roomNote={noteAt(note, "room")}
                    now={now}
                    flags={flags}
                    wanted={flag}
                    onPick={(chosen) => void (match.you === undefined ? join(match.id, chosen) : changeFlag(match.id, chosen))}
                    onCopyLink={() => void copyLink(match.id)}
                    onRename={rename}
                    onLeave={() => setScreen({kind: "home"})}
                    onKick={(guestId) => void kick(match.id, guestId)}
                    onStop={() => void order("stop", () => backends.stopCountdown(match.id))}
                    onRestart={() => void order("restart", () => backends.restartCountdown(match.id))}
                    onStartNow={(bots) => startNow(match.id, bots)}
                    onChangeSettings={(settings) => changeSettings(match.id, settings)}
                    hosting={hosting === match.id}
                    onHost={(shown) => setHosting(shown ? match.id : undefined)}
                />
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "playing" && !resulting && (
                <Hud
                    match={match}
                    now={now}
                    note={noteAt(note, "click")}
                    armed={armed}
                    onToggle={(kind) => setChosen((before) => before === kind ? undefined : kind)}
                />
            )}
            {screen.kind === "match" && resulting && (
                <ResultCard
                    result={result}
                    note={noteAt(note, "rematch")}
                    rematching={rematching}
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
                    folded={roomShown && hosting === match.id}
                    onUnfold={() => setHosting(undefined)}
                />
            )}
        </>
    )
}

function noteAt(note: Note | undefined, at: Place): string | undefined {
    return note?.at === at ? note.text : undefined
}

// A short note beside the control that caused it.
function NoteLine({text}: {text?: string}) {
    if (text === undefined) return null
    return <div className="note" role="status">{text}</div>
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
                // Read again in a few seconds, as during a server restart: a warning, not an error.
                .catch((e: unknown) => console.warn("the rooms were not listed", e))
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
    note?: string
    flag?: string
    joining: boolean
    rooms: RoomListing[]
    now: number
    onPlay: () => void
    onJoin: (id: string) => void
}

function Home({note, flag, joining, rooms, now, onPlay, onJoin}: HomeProps) {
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
            <NoteLine text={note}/>
            {rooms.length > 0 && (
                <div className="rooms panel">
                    <h2 className="rooms-title">Open rooms</h2>
                    {rooms.map((room) => {
                        const open = room.phase === "countdown"
                        return (
                            <button
                                key={room.id}
                                className="room-row panel-box"
                                disabled={joining || !open || flag === undefined}
                                onClick={() => onJoin(room.id)}
                            >
                                <span className="room-flags">
                                    {room.nations.map((nation) => (
                                        <span key={nation.flag} className="room-flag">
                                            <Flag code={nation.flag} height={18}/>{nation.humans}
                                        </span>
                                    ))}
                                </span>
                                <span className="room-seats">{room.humans}/{room.seatCount}</span>
                                <span className="room-length">{MAP_SIZE_NAMES[room.size]} · {minutesOf(room.lengthMs)}</span>
                                <span className="room-time">{roomTime(room, now)}</span>
                                {open && !room.stopped && <span className="room-join">Join</span>}
                            </button>
                        )
                    })}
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
    flagNote?: string
    linkNote?: string
    // A refusal of the owner's order, under the Room panel.
    roomNote?: string
    now: number
    flags: Value[]
    // The flag the guest came with: shown full when the room had no seat for it.
    wanted?: string
    onPick: (flag: string) => void
    onCopyLink: () => void
    // Whether the name was taken.
    onRename: (name: string) => Promise<boolean>
    onLeave: () => void
    // The owner's kick of a guest's seat.
    onKick: (guest: string) => void
    onStop: () => void
    onRestart: () => void
    onStartNow: (bots: number) => void
    onChangeSettings: (settings: Settings) => void
    // The owner's Room panel shows.
    hosting: boolean
    onHost: (shown: boolean) => void
}

function Room(props: RoomProps) {
    const {match, flagNote, linkNote, roomNote, now, flags, wanted, onPick, onCopyLink, onRename, onLeave, onKick, hosting} = props
    const unseated = match.you === undefined
    const [picking, setPicking] = useState(false)
    const full = useMemo(
        () => new Set(flags.filter((value) => !hasSeat(match, value.code)).map((value) => value.code)),
        [flags, match],
    )
    const mine = unseated ? wanted : yourFlag(match)
    const selected = flags.find((value) => value.code === mine)
    const yourName = match.seats.find((seat) => seat.index === match.you)?.name
    return (
        <div className="overlay">
            <div className="room panel">
                <div className="room-count">
                    {match.stopped ? "Waiting" : `Starting in ${clockOf(secondsLeft(match.countdownEndsAt, now))}`}
                </div>
                <div className="room-settings">
                    {MAP_SIZE_NAMES[match.size]} map · {minutesOf(match.lengthMs)} · {match.seatCount} seats · {BOT_NAMES[match.bots]} bots
                </div>
                {yourName !== undefined && <NameField key={yourName} current={yourName} onSave={onRename}/>}
                {unseated && wanted !== undefined && (
                    <div className="room-line">{countryName(wanted)} is full here. Pick another flag.</div>
                )}
                <div className="seat-groups">
                    {seatGroups(match).map((group, g) => (
                        <div
                            key={group.flag ?? `free-${g}`}
                            className="seat-group"
                            style={{gridTemplateColumns: `28px repeat(${group.seats.length}, minmax(0, 1fr))`}}
                        >
                            <span className="seat-group-flag">
                                {group.flag !== undefined && <Flag code={group.flag} height={18}/>}
                            </span>
                            {group.seats.map((seat, i) => seat === undefined
                                ? <div key={i} className="seat seat-empty panel-box">…</div>
                                : (
                                    <div key={i} className={`seat panel-box${seat.index === match.you ? " nation-yours" : ""}`}>
                                        {seat.name}
                                        {match.owner && !seat.bot && seat.index !== match.you && (
                                            <KickSeat name={seat.name} onKick={() => onKick(seat.guest)}/>
                                        )}
                                    </div>
                                ))}
                        </div>
                    ))}
                </div>
                <NoteLine text={flagNote}/>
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
                <NoteLine text={roomNote}/>
                <div className="room-actions">
                    {unseated
                        ? <button className="button" onClick={onLeave}>Back</button>
                        : <button className="button" onClick={() => setPicking((before) => !before)}>Change flag</button>}
                    <button className="button" onClick={onCopyLink}>Copy link</button>
                    {match.owner && match.offer !== undefined && (
                        <button className="button" aria-expanded={hosting} onClick={() => props.onHost(!hosting)}>
                            Room
                        </button>
                    )}
                </div>
                <NoteLine text={linkNote}/>
            </div>
        </div>
    )
}

type HudProps = {
    match: Match
    now: number
    note?: string
    armed: ChargeKind | undefined
    onToggle: (kind: ChargeKind) => void
}

function Hud({match, now, note, armed, onToggle}: HudProps) {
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
                            <Flag code={nation.flag} height={16}/>
                            {nation.tiles}
                        </div>
                    ))}
                </div>
                {out && <div className="hud-out panel">Your nation is out</div>}
                <NoteLine text={note}/>
            </div>
            {!out && <Inventory charges={yourCharges(match)} armed={armed} onToggle={onToggle}/>}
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

// The guest's name, prefilled with the one its seat shows. Enter and the button save it alike: a name the rules or the
// server refuse says so under the field.
function NameField({current, onSave}: {current: string, onSave: (name: string) => Promise<boolean>}) {
    const [draft, setDraft] = useState(current)
    const [refused, setRefused] = useState(false)
    const name = nameOf(draft)
    const changed = name !== current && name !== ""
    return (
        <form
            className="name-form"
            onSubmit={(event) => {
                event.preventDefault()
                if (!changed) return
                if (!isValidName(name)) {
                    setRefused(true)
                    return
                }
                void onSave(name).then((taken) => setRefused(!taken))
            }}
        >
            <div className="name-row">
            <input
                className="field name-field"
                value={draft}
                aria-label="Your name"
                autoComplete="off"
                autoCapitalize="off"
                spellCheck={false}
                maxLength={MAX_INPUT_LENGTH}
                onChange={(event) => {
                    setDraft(event.target.value)
                    setRefused(false)
                }}
            />
            <button type="submit" className="button" disabled={!changed}>Save</button>
            </div>
            <NoteLine text={refused ? "Pick another name" : undefined}/>
        </form>
    )
}

type ResultCardProps = {
    result: Result
    note?: string
    // A Rematch call is on its way.
    rematching: boolean
    // The room's next match, once someone pressed Rematch: its lobby, or its match playing.
    next?: Match
    now: number
    onRematch: () => void
    onPlay: () => void
}

function ResultCard({result, note, rematching, next, now, onRematch, onPlay}: ResultCardProps) {
    const winner = flagOf(result, result.winner)
    const nations = nationsOf(result)
    const yours = yourResult(result)
    const ownNation = yours === undefined ? undefined : nations.find((nation) => nation.nation === yours.nation)
    const started = next !== undefined && next.phase !== "countdown"
    return (
        <div className="overlay result-overlay">
            <div className="result panel">
                {winner !== undefined && (
                    <div className="result-hero">
                        <div className="result-rays" aria-hidden="true"/>
                        <h2 className="result-winner" style={{"--letters": countryName(winner).length} as CSSProperties}>
                            <Flag code={winner} height="cap"/>
                            <span className="result-winner-name">{countryName(winner)}</span>
                        </h2>
                        {result.reason === "lastStanding" && <div className="result-reason">Last nation standing</div>}
                    </div>
                )}
                {yours !== undefined && ownNation !== undefined && (
                    <div className={`result-you panel-box${ownNation.place === 1 ? " result-you-won" : ""}`}>
                        <ResultStat label={`of ${result.seats.length}`}>{ordinal(yours.matchRank)}</ResultStat>
                        <ResultStat label="taken">{yours.taken}</ResultStat>
                        <ResultStat label={countryName(ownNation.flag)}>
                            <Flag code={ownNation.flag} height="cap"/>{ordinal(ownNation.place)}
                        </ResultStat>
                    </div>
                )}
                <div className="result-scroll">
                    <table className="result-table">
                        <thead>
                            <tr>
                                <th className="result-place-cell"/>
                                <th className="result-flag-cell"/>
                                <th/>
                                <th className="result-number">Tiles</th>
                                <th className="result-number">Taken</th>
                            </tr>
                        </thead>
                        {nations.map((nation) => <ResultNation key={nation.nation} nation={nation} you={result.you}/>)}
                    </table>
                </div>
                <div className="room-actions">
                    {!started && (
                        <button className="button button-action" disabled={rematching} onClick={onRematch}>
                            Rematch
                            {next !== undefined && ` ${clockOf(secondsLeft(next.countdownEndsAt, now))} · ${humansOf(next)} in`}
                        </button>
                    )}
                    <button className="button" onClick={onPlay}>Play again</button>
                </div>
                <NoteLine text={note}/>
            </div>
        </div>
    )
}

function ResultStat({label, children}: {label: string, children: ReactNode}) {
    return (
        <div className="result-stat">
            <span className="result-stat-value">{children}</span>
            <span className="result-stat-label">{label}</span>
        </div>
    )
}

function ResultNation({nation, you}: {nation: NationResult, you?: number}) {
    return (
        <tbody className={nation.tiles === 0 ? "result-out" : undefined}>
            <tr className="result-nation">
                <td className="result-place-cell"><PlaceCoin place={nation.place}/></td>
                <td className="result-flag-cell"><Flag code={nation.flag} height={18} width={28}/></td>
                <td className="result-nation-name">{countryName(nation.flag)}</td>
                <td className="result-number">{nation.tiles}</td>
                <td className="result-number">{nation.taken}</td>
            </tr>
            {nation.seats.map((seat) => (
                <tr key={seat.seat} className={seat.seat === you ? "result-player result-player-you" : "result-player"}>
                    <td/>
                    <td className="result-player-name" colSpan={2}>
                        <span className="result-name">{seat.name}</span>
                        {seat.bot && <span className="result-bot">bot</span>}
                    </td>
                    <td/>
                    <td className="result-number">{seat.taken}</td>
                </tr>
            ))}
        </tbody>
    )
}

function PlaceCoin({place}: {place: number}) {
    if (place <= 3) return <span className={`coin coin-${place}`}>{place}</span>
    return <span className="result-place">{place}</span>
}

function humansOf(match: Match): number {
    return match.seats.filter((seat) => !seat.bot).length
}
