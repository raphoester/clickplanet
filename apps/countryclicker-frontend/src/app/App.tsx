import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {HomeIcon} from "@clickplanet/ui/icons.tsx"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import type {Value} from "@clickplanet/ui/visibleOptions.ts"
import {type ReactNode, useCallback, useEffect, useMemo, useRef, useState} from "react"
import {ClickMeter} from "@clickplanet/ui/ClickMeter.tsx"
import ConnectionLost from "@clickplanet/ui/ConnectionLost.tsx"
import {useConnection} from "@clickplanet/ui/useConnection.ts"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"
import {useEdge} from "@clickplanet/ui/useEdge.ts"
import {canClick, type ClickStock, now as clock, tokensAt, withInFlight} from "@clickplanet/ui/clickBudget.ts"
import type {Backends, Bombing, Infecting, Refusal, Seating} from "../backends/backends.ts"
import {clockOf, secondsLeft, withTimeLeft} from "../domain/clock.ts"
import {fullCountryName} from "../domain/countries.ts"
import {chooseFlag, currentTimeZone, FALLBACK_FLAG} from "../domain/flagChoice.ts"
import {arrivalOf} from "../domain/landing.ts"
import {
    type Blast,
    type ChargeKind,
    type Claim,
    clickCost,
    type KnockOut,
    leftOut,
    type Loot,
    type Match,
    type Nation,
    ranking,
    type Result,
    shieldTapOf,
    showsResult,
    withBlast,
    withClaim,
    withDropped,
    withKnockOut,
    withLoot,
    withPlacement,
    withRefill,
    withTake,
    youAreOut,
    yourCharges,
    yourNation,
} from "../domain/match.ts"
import {afterGone, overdue, OVERDUE_AGAIN_MS} from "../domain/resync.ts"
import {MAP_SIZE_NAMES, minutesOf, type Settings} from "../domain/roomSettings.ts"
import {roomLink, roomOf, type RoomListing, withoutRoom} from "../domain/rooms.ts"
import {Chat} from "./chat/Chat.tsx"
import {writeToClipboard} from "./clipboard.ts"
import {Inventory} from "./components/Inventory.tsx"
import "./components/Inventory.css"
import {NoteLine} from "./NoteLine.tsx"
import {ResultCard} from "./result/ResultCard.tsx"
import {Room} from "./room/Room.tsx"
import {useGlobe} from "./useGlobe.ts"
import {GlobeFailed} from "./viewer/GlobeFailed.tsx"
import {useSound} from "./useSound.ts"
import {useWide} from "./useWide.ts"
import {boardNamed, boardOf} from "./viewer/boards.ts"
import {BoardChanges} from "../backends/boards.ts"
import {hostingKept, keepHosting} from "./room/hostingMemory.ts"
import {useRoomSettings} from "./room/useRoomSettings.ts"
import {capitalOf, type Capitals, loadCapitals} from "./viewer/capitals.ts"

const BEAT_EVERY_MS = 30_000
const TICK_MS = 250
const NOTE_MS = 1500
const HOME_ZOOM = 1.6
const MATCH_ZOOM = 2.4
const LIST_EVERY_MS = 3000

// A click on a tile already yours says nothing, one with no click left shakes the meter, and one whose answer never
// came says nothing either, as ClickPlanet's: the connection card says why.
const REFUSALS: Record<Refusal, string | undefined> = {
    spent: undefined,
    limited: "Too many clicks. Slow down",
    reach: "Out of reach",
    held: undefined,
    lost: undefined,
    other: "Missed",
}

// A join the rate limit refused: not a full flag.
const TOO_MANY_TRIES = "Too many tries. Wait a moment"

const NOTHING: ReadonlySet<number> = new Set()

const BOMB_REFUSALS = {far: "Too far from your land", other: "No bomb"} as const
// ClickPlanet's line as the bomb is armed: it drops on a hold, never on a tap.
const BOMB_LEARN = "Hold your finger still on the planet to drop it"

const VIRUS_REFUSALS: Record<Extract<Infecting, {kind: "refused"}>["refusal"], string> = {
    own: "Pick enemy or blank land",
    reach: "Out of reach",
    other: "No virus",
}

// ClickPlanet's lines for the shield: as it is switched on, and after a tap with it on.
const SHIELD_LEARN = "Tap one of your tiles to shield it"
const SHIELD_NOTES = {
    full: "That tile holds all the shields it can",
    taken: "Tile taken. Tap it again to shield it",
    notYours: "Shields go on your own tiles",
} as const

// ClickPlanet's line for a refill pressed with the clicks full: nothing is sent.
const REFILL_FULL = "Your clicks are already full"

const LOOT_NAMES: Record<ChargeKind, string> = {refill: "Refill", spread: "Spread", enclose: "Enclose", shield: "Shield", virus: "Virus", bomb: "Bomb"}

// What a box gave you, in a word: what it held, or that the stack was full.
function lootNote(loot: Loot): string {
    const name = LOOT_NAMES[loot.kind]
    return loot.gained === 0 ? `${name} full` : `+${loot.gained} ${name}`
}

// ClickPlanet's chat line for a knock-out, with its whole names.
function knockOutNote(nations: readonly Nation[], knockOut: KnockOut): string | undefined {
    const by = nations.find((nation) => nation.index === knockOut.by)
    const lost = nations.find((nation) => nation.index === knockOut.nation)
    if (by === undefined || lost === undefined) return undefined
    return `${fullCountryName(by.flag)} knocked out ${fullCountryName(lost.flag)}`
}

function bombNote(bombing: Bombing): string | undefined {
    if (bombing.kind === "dropped") return undefined
    return bombing.far ? BOMB_REFUSALS.far : BOMB_REFUSALS.other
}

// A short note, shown beside the control that caused it.
type Place = "home" | "flag" | "link" | "leave" | "room" | "start" | "rematch" | "click"
type Note = {text: string, at: Place}

type Screen = {kind: "home"} | {kind: "joining"} | {kind: "match", id: string}

export function App({backends}: {backends: Backends}) {
    const changes = useMemo(
        () => new BoardChanges({reload: () => window.location.reload(), carries: (name) => boardNamed(name) !== undefined}),
        [],
    )
    const board = boardOf(changes.board)
    const container = useRef<HTMLDivElement>(null)
    const playSound = useSound()
    const {globe, status: globeStatus} = useGlobe(container, board, playSound)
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
    // The clicks your seat holds, as the server last told them, and how many of your clicks found none left.
    const [budget, setBudget] = useState<ClickStock>()
    const [refusals, setRefusals] = useState(0)
    // What your clicks in flight take from the meter until the server answers each, as ClickPlanet's.
    const [inFlight, setInFlight] = useState(0)
    // The result of the room's match that ended, and that match's last state, painted while the result shows.
    const [result, setResult] = useState<Result>()
    const [looted, setLooted] = useState<Loot>()
    const [knockedOut, setKnockedOut] = useState<KnockOut>()
    const [final, setFinal] = useState<Match>()
    const [note, setNote] = useState<Note>()
    // The charge switched on (see `armed`).
    const [chosen, setChosen] = useState<ChargeKind>()
    // The room whose Settings tab the owner opened.
    const [hosting, setHosting] = useState<string>()
    const now = useNow(screen.kind === "match" || screen.kind === "home")
    const visible = usePageVisible()
    const rooms = useRooms(backends, guest, screen.kind === "home" && visible)
    const connection = useConnection(backends.connection)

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
            case "limited":
                setNote({text: TOO_MANY_TRIES, at: "home"})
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
    const paintedNations = painted?.nations
    const paintedOwners = painted?.owners
    const paintedShields = painted?.shields
    const paintedVersion = painted?.version
    useEffect(() => {
        if (paintedNations) globe?.nations(paintedNations)
    }, [globe, paintedNations])
    useEffect(() => {
        if (paintedOwners && paintedShields && paintedVersion !== undefined) {
            globe?.paint(paintedOwners, paintedShields, paintedVersion)
        }
    }, [globe, paintedOwners, paintedShields, paintedVersion])

    const marked = screen.kind === "match" && painted?.phase === "playing" ? painted : undefined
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

    // Another seat's click, as the stream tells it: its glint, and its name over the tile. Your own played as you click.
    const playedRef = useRef<(tile: number, owner: number, seat: number) => void>(() => {})
    playedRef.current = (tile, owner, seat) => {
        if (globe === undefined || match === undefined || seat === match.you) return
        const by = match.seats.find((each) => each.index === seat)
        globe.played(tile, owner, by === undefined ? undefined : {seat, name: by.name, bot: by.bot})
    }
    // Another seat's shield: its steel glint. Your own glints as you tap.
    const shieldedRef = useRef<(tile: number, seat: number) => void>(() => {})
    shieldedRef.current = (tile, seat) => {
        if (globe === undefined || match === undefined || seat === match.you) return
        globe.shielded(tile)
    }
    // Every seat's bomb, as the stream tells it, before the globe is painted with it: your own shakes your screen.
    const bombedRef = useRef<(blast: Blast) => void>(() => {})
    bombedRef.current = (blast) => {
        if (globe === undefined || match === undefined) return
        globe.bomb(blast, match.bombRadius, blast.seat === match.you)
    }

    const globeRef = useRef(globe)
    globeRef.current = globe

    // The room is gone (closed while the page was away, or lost in a restart): the room the guest is in now, else home.
    const gone = useCallback(async (id: string) => {
        const current = await backends.currentMatch().catch((e: unknown) => {
            console.warn("the current match was not read", e)
            return undefined
        })
        const next = afterGone(id, current)
        setScreen((before) => before.kind === "match" && before.id === id ? next : before)
        if (next.kind === "home") setNote({text: "This room is gone", at: "home"})
    }, [backends])

    // Every seat's spread click, enclosure or virus's use or tick, as the stream tells it, before the globe is painted with it.
    const claimedRef = useRef<(claim: Claim) => void>(() => {})
    claimedRef.current = (claim) => {
        if (globe === undefined || match === undefined || (claim.kind !== "spread" && claim.kind !== "enclose" && claim.kind !== "virus")) return
        const nation = match.seats.find((each) => each.index === claim.seat)?.nation
        if (nation === undefined) return
        globe.claim({kind: claim.kind, tile: claim.tile, version: claim.version, owner: nation + 1, takes: claim.takes, infected: claim.infected, ended: claim.ended}, claim.seat === match.you)
    }

    useEffect(() => {
        if (matchId === undefined) return
        setMatch(undefined)
        setResult(undefined)
        setFinal(undefined)
    }, [matchId])

    // The stream opened again after a gap: the state it sends next is the match as it is now, so what the page held
    // beside that state (the last box opened, the last knock-out, the charge switched on, the note) goes. The match
    // itself stays until that state replaces it, and the camera with it.
    const resumed = useCallback(() => {
        setLooted(undefined)
        setKnockedOut(undefined)
        setChosen(undefined)
        setNote(undefined)
        globeRef.current?.resumed()
    }, [])

    // Each new reading opens the room's stream again: the server sends the match's state whole first.
    const [reading, setReading] = useState(0)
    useEffect(() => {
        if (matchId === undefined) return
        if (reading > 0) resumed()
        return backends.listen(matchId, (update) => {
            switch (update.kind) {
                case "state":
                    if (changes.named(update.match.board)) return
                    globeRef.current?.toldAll()
                    setMatch(update.match)
                    setBudget(update.match.budget)
                    if (update.match.phase === "ended") setFinal(update.match)
                    // Seated in the room's next match: its lobby takes the place of the result.
                    else if (update.match.you !== undefined) setResult(undefined)
                    return
                case "take":
                    globeRef.current?.told([update.take.tile], update.take.version)
                    playedRef.current(update.take.tile, update.take.owner, update.take.seat)
                    setMatch((before) => before === undefined ? before : withTake(before, update.take))
                    return
                case "blast":
                    bombedRef.current(update.blast)
                    setMatch((before) => before === undefined ? before : withBlast(before, update.blast))
                    return
                case "claim": {
                    const {kind, tile, seat, takes} = update.claim
                    globeRef.current?.told(takes.map((take) => take.tile), update.claim.version)
                    const clicked = kind === "spread" || kind === "enclose" ? takes.find((take) => take.tile === tile) : undefined
                    if (clicked !== undefined) playedRef.current(tile, clicked.owner, seat)
                    claimedRef.current(update.claim)
                    setMatch((before) => before === undefined ? before : withClaim(before, update.claim))
                    return
                }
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
                case "placement":
                    shieldedRef.current(update.placement.tile, update.placement.seat)
                    setMatch((before) => before === undefined ? before : withPlacement(before, update.placement))
                    return
                case "refill":
                    setMatch((before) => before === undefined ? before : withRefill(before, update.refill))
                    return
                case "ended":
                    setResult(update.result)
                    return
                case "clock":
                    setMatch((before) => before === undefined ? before : withTimeLeft(before, update.leftMs, Date.now()))
                    return
            }
        }, {onResumed: resumed, onGone: () => void gone(matchId)})
    }, [backends, changes, matchId, gone, resumed, reading])

    // The clock at 0:00 and no end told: the stream missed it. The match is read again, until its end comes.
    const late = match !== undefined && match.id === matchId && overdue(match, now)
    useEffect(() => {
        if (!late) return
        setReading((count) => count + 1)
        const timer = window.setInterval(() => setReading((count) => count + 1), OVERDUE_AGAIN_MS)
        return () => window.clearInterval(timer)
    }, [late])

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

    // ClickPlanet's charges, one at a time: spread, enclose and shield stay on for each click while some are held; the
    // virus goes on the next tile clicked; the bomb is aimed and dropped by a hold on a tile. Put away when none is left, when the
    // nation is out or when the match stops.
    const charges = match === undefined ? undefined : yourCharges(match)
    const armed = chosen !== undefined && playing !== undefined && (charges?.[chosen] ?? 0) > 0 ? chosen : undefined
    useEffect(() => {
        if (phase !== "playing") setChosen(undefined)
    }, [phase])
    const armedRef = useRef(armed)
    armedRef.current = armed
    const matchRef = useRef(match)
    matchRef.current = match
    const budgetRef = useRef(budget)
    budgetRef.current = budget
    const inFlightRef = useRef(inFlight)
    inFlightRef.current = inFlight

    useEffect(() => {
        if (globe === undefined || playing === undefined) return
        return globe.onTileClicked((tile, touch) => {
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
            const now = matchRef.current
            const tap = using === "shield" && now !== undefined ? shieldTapOf(now, tile) : undefined
            if (tap === "full") {
                setNote({text: SHIELD_NOTES.full, at: "click"})
                return
            }
            if (tap === "place") {
                globe.shielded(tile)
                void backends.placeShield(playing, tile).catch((e: unknown) => console.error("the shield was not placed", e))
                return
            }
            const use = using === "spread" || using === "enclose" ? using : undefined
            const owner = now === undefined ? undefined : yourNation(now)?.index
            if (now === undefined || owner === undefined) return
            // What the page knows before the server answers, ClickPlanet's order: the reach, then the clicks held.
            const box = now.boxes.has(tile)
            const reading = globe.read(tile, owner + 1)
            // Your own tile: the server would refuse it, so nothing is sent, but a box on it, which the click opens.
            if (reading === "unchanged" && !box) {
                globe.strike(tile, owner + 1, touch, false)
                return
            }
            if (reading === "far") {
                setNote({text: REFUSALS.reach ?? "", at: "click"})
                globe.refuse()
                return
            }
            // No click left for what this one costs, the clicks in flight counted: the meter shakes, and nothing is
            // sent, as ClickPlanet's.
            const cost = clickCost(now, tile)
            const held = budgetRef.current
            if (held !== undefined && !canClick(withInFlight(held, inFlightRef.current), clock(), cost)) {
                setRefusals((count) => count + 1)
                globe.refuse()
                return
            }
            // Painted now, confirmed by the stream's take, rolled back on a refusal or an answer lost.
            const claim = globe.strike(tile, owner + 1, touch, box)
            inFlightRef.current += cost
            setInFlight(inFlightRef.current)
            void backends.click(playing, tile, use).then(({refusal, budget: left}) => {
                inFlightRef.current -= cost
                setInFlight(inFlightRef.current)
                if (left !== undefined) setBudget(left)
                if (refusal === undefined) {
                    if (tap === "click") setNote({text: reading === "shielded" ? SHIELD_NOTES.notYours : SHIELD_NOTES.taken, at: "click"})
                    return
                }
                globe.rollback(claim)
                // An answer lost rolls back with no sound and no note, as ClickPlanet's: the click may have landed, and
                // the stream then paints it again.
                if (refusal === "lost") return
                globe.refuse()
                if (refusal === "spent") setRefusals((count) => count + 1)
                const text = REFUSALS[refusal]
                if (text !== undefined) setNote({text, at: "click"})
            })
        })
    }, [globe, backends, playing])

    // ClickPlanet's refill: one press fills the clicks, and the meter jumps with the answer. With the clicks full it
    // sends nothing and says so; a refusal says nothing.
    const spendRefill = useCallback((id: string) => {
        const held = budgetRef.current
        if (held !== undefined && tokensAt(withInFlight(held, inFlightRef.current), clock()) >= held.capacity) {
            setNote({text: REFILL_FULL, at: "click"})
            return
        }
        void backends.useRefill(id)
            .then((refilling) => {
                if (refilling.kind === "refilled" && refilling.budget !== undefined) setBudget(refilling.budget)
            })
            .catch((e: unknown) => console.error("the refill was not used", e))
    }, [backends])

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
            if (seating.kind === "full") setNote({text: `${fullCountryName(chosen)} is full here`, at: "flag"})
            if (seating.kind === "limited") setNote({text: TOO_MANY_TRIES, at: "flag"})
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
            if (seating.kind === "limited") setNote({text: TOO_MANY_TRIES, at: "rematch"})
        } catch (e) {
            console.error("the rematch was not joined", e)
        } finally {
            rematchSent.current = false
            setRematching(false)
        }
    }, [backends])

    // Home only once the server freed the seat: a reload stays home.
    const leave = useCallback(async (left: Match) => {
        if (left.you !== undefined) {
            try {
                if ((await backends.leaveRoom(left.id)).kind === "started") return
            } catch (e) {
                console.error("the room was not left", e)
                setNote({text: "That did not go through", at: "leave"})
                return
            }
        }
        setScreen({kind: "home"})
    }, [backends])

    // Home from a result, or from a match your nation is out of: the server takes you out of the room, so a reload stays
    // home. Home shows even when the call fails.
    const walkOut = useCallback(async (id: string) => {
        try {
            await backends.leaveRoom(id)
        } catch (e) {
            console.warn("the room was not left", e)
        }
    }, [backends])
    const goHome = useCallback(async (id: string) => {
        await walkOut(id)
        setScreen({kind: "home"})
    }, [walkOut])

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
        if (ordering.kind === "refused") setNote({text: "Add a bot to play", at: "start"})
    }), [backends, order])

    const saveSettings = useCallback((id: string, settings: Settings) => backends.changeSettings(id, settings), [backends])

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
    const roomSettings = useRoomSettings(roomShown ? match : undefined, saveSettings)
    const roomId = match?.id
    useEffect(() => {
        if (!roomShown) setHosting(undefined)
        else if (roomId !== undefined && hostingKept() === roomId) setHosting(roomId)
    }, [roomShown, roomId])

    return (
        <>
            <div className="globe" ref={container}/>
            {globeStatus === "failed" && <GlobeFailed/>}
            {screen.kind !== "match" && globeStatus !== "failed" && (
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
                    startNote={noteAt(note, "start")}
                    leaveNote={noteAt(note, "leave")}
                    now={now}
                    flags={flags}
                    wanted={flag}
                    onPick={(chosen) => void (match.you === undefined ? join(match.id, chosen) : changeFlag(match.id, chosen))}
                    onCopyLink={() => void copyLink(match.id)}
                    onRename={rename}
                    onLeave={() => void leave(match)}
                    onKick={(guestId) => void kick(match.id, guestId)}
                    onStop={() => void order("stop", () => backends.stopCountdown(match.id))}
                    onRestart={() => void order("restart", () => backends.restartCountdown(match.id))}
                    onStartNow={(bots) => startNow(match.id, bots)}
                    settings={roomSettings}
                    hosting={hosting === match.id}
                    onHost={(shown) => {
                        keepHosting(shown ? match.id : undefined)
                        setHosting(shown ? match.id : undefined)
                    }}
                />
            )}
            {screen.kind === "match" && match !== undefined && match.phase === "playing" && !resulting && (
                <Hud
                    match={match}
                    budget={budget === undefined ? undefined : withInFlight(budget, inFlight)}
                    refusals={refusals}
                    now={now}
                    note={noteAt(note, "click")}
                    armed={armed}
                    onHome={() => void goHome(match.id)}
                    onToggle={(kind) => {
                        if (kind === "refill") {
                            spendRefill(match.id)
                            return
                        }
                        const turnsOn = chosen !== kind
                        setChosen(turnsOn ? kind : undefined)
                        if (turnsOn && kind === "bomb") setNote({text: BOMB_LEARN, at: "click"})
                        if (turnsOn && kind === "shield") setNote({text: SHIELD_LEARN, at: "click"})
                    }}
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
                    onPlay={() => void walkOut(screen.id).then(play)}
                    onHome={() => void goHome(screen.id)}
                />
            )}
            {connection === "down" && <ConnectionLost><strong>Connection lost</strong> Check your network</ConnectionLost>}
            {screen.kind === "match" && match !== undefined && !match.kicked && (
                <Chat
                    backends={backends}
                    matchId={match.id}
                    canPost={match.you !== undefined || (resulting && result?.you !== undefined)}
                    name={nameIn(match, resulting ? result : undefined)}
                    owner={match.owner}
                    onKick={(guestId) => void kick(match.id, guestId)}
                    lobby={roomShown}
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
        .map((code) => ({code, name: fullCountryName(code)}))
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
    const playButton = useRef<HTMLButtonElement>(null)
    return (
        <div className="overlay">
            <h1 className="home-title display">Country Clicker</h1>
            {flag !== undefined && (
                <div className="home-flag">
                    <CountryFlag code={flag}/>
                    {fullCountryName(flag)}
                </div>
            )}
            <button className="button button-action button-play" ref={playButton} disabled={joining || flag === undefined} onClick={onPlay}>
                Play
            </button>
            <NoteLine text={note} anchor={playButton}/>
            {rooms.length > 0 && (
                <div className="rooms panel">
                    <h2 className="rooms-title">Open rooms</h2>
                    <ScrollArea className="rooms-list">{rooms.map((room) => {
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
                                            <span role="img" aria-label={fullCountryName(nation.flag)}><CountryFlag code={nation.flag}/></span>{nation.humans}
                                        </span>
                                    ))}
                                </span>
                                <span className="room-seats">{room.humans}/{room.seatCount}</span>
                                <span className="room-length">{MAP_SIZE_NAMES[room.size]} · {minutesOf(room.lengthMs)}</span>
                                <span className="room-time">{roomTime(room, now)}</span>
                                {open && !room.stopped && <span className="room-join">Join</span>}
                            </button>
                        )
                    })}</ScrollArea>
                </div>
            )}
        </div>
    )
}

function roomTime(room: RoomListing, now: number): string {
    if (room.phase !== "countdown") return "Playing"
    return room.stopped ? "Waiting" : clockOf(secondsLeft(room.countdownEndsAt, now))
}

type HudProps = {
    match: Match
    budget: ClickStock | undefined
    refusals: number
    now: number
    note?: string
    armed: ChargeKind | undefined
    onToggle: (kind: ChargeKind) => void
    onHome: () => void
}

function clicksText(clicks: number): string {
    return clicks.toFixed(1)
}

function clicksLine(count: ReactNode): ReactNode {
    return <>{count}<span className="click-budget-unit">clicks</span></>
}

function Hud({match, budget, refusals, now, note, armed, onToggle, onHome}: HudProps) {
    const yours = yourNation(match)
    const out = youAreOut(match)
    // What a click says shows over the charges, or over the clicks on a phone, where the charges are a column.
    const wide = useWide()
    const slots = useRef<HTMLDivElement>(null)
    const dockBox = useRef<HTMLDivElement | null>(null)
    // ClickPlanet's: the dock tells the page its height, and the chat's peek sits over it.
    const [dock, setDock] = useState<HTMLElement | null>(null)
    const placeDock = useCallback((box: HTMLDivElement | null) => {
        dockBox.current = box
        setDock(box)
    }, [])
    useEdge(dock, "--dock-drawn-height", "height")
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
                            <span role="img" aria-label={fullCountryName(nation.flag)}><CountryFlag code={nation.flag}/></span>
                            {nation.tiles}
                        </div>
                    ))}
                </div>
                {out && <div className="hud-out panel">Your nation is out</div>}
            </div>
            <NoteLine text={note} anchor={wide ? slots : dockBox}/>
            {out && (
                <button type="button" className="icon-button hud-home" aria-label="Home" onClick={onHome}>
                    <HomeIcon size={20}/>
                </button>
            )}
            {!out && <Inventory charges={yourCharges(match)} armed={armed} onToggle={onToggle} bar={slots}/>}
            {!out && budget !== undefined && (
                <div className="click-dock panel" ref={placeDock}>
                    <ClickMeter budget={budget} refusals={refusals} label="Your clicks" number={clicksText} line={clicksLine}/>
                </div>
            )}
        </>
    )
}

// Your name in the room: your seat's in its match, else your line's in the result it shows.
function nameIn(match: Match, result: Result | undefined): string | undefined {
    const seated = match.seats.find((seat) => seat.index === match.you)?.name
    if (seated !== undefined) return seated
    return result?.seats.find((seat) => seat.seat === result.you)?.name
}
