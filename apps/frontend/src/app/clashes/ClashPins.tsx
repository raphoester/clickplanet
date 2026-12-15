import {useEffect, useLayoutEffect, useMemo, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {type Clash, type ClashesBackend, ClashRefused, isOver, potOf} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import type {BoardGround} from "../viewer/globe.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import {useClashes} from "./clashesStore.ts"
import {regionName, useClashDoor} from "./clashDoor.ts"
import {BURST_MS, burstPlays, type ClashPin, joinable, type PinLook, pinsOf} from "./clashPins.ts"
import {teamsOf} from "./clashTeams.ts"
import {placeCard, type Side, type When, whenOf} from "./pinCard.ts"
import {freeArea} from "./freeArea.ts"
import {WinnerIcon} from "./ClashIcons.tsx"
import ClashPinMarker from "./ClashPinMarker.tsx"
import "./ClashRoom.css"
import "./ClashPins.css"

export type ClashPinsProps = {
    backend: ClashesBackend
    accountId?: string
    // The page's flag: a Join seats the player under it.
    country: string
    ground: () => BoardGround | undefined
    // Opens the watch of a clash being fought: given, a fighting clash's card shows Watch.
    onWatch?: (clashId: string) => void
}

// Open: the clash whose card shows, and whether a click or a tap keeps it open; a hover alone does not.
type Open = {id: string, kept: boolean}

// Every clash on the map as a pin standing on its region's centre, for every player whose page has the clashes on. The
// page draws each pin in an element of its own, which the globe places (viewer/clashPins.ts). Nothing shows while the
// player plays a match.
export default function ClashPins({backend, accountId, country, ground, onWatch}: ClashPinsProps) {
    const clashes = useClashes((state) => state.clashes)
    const endings = useClashes((state) => state.endings)
    const mine = useClashes((state) => state.mine)
    const mostCountries = useClashes((state) => state.rules?.mostCountries ?? 0)
    const inMatch = useMinigames((state) => state.match !== undefined)
    const board = ground()?.board
    const [now, setNow] = useState(Date.now)
    const [open, setOpen] = useState<Open>()
    const anchors = useRef(new Map<string, HTMLElement>())

    const pins = useMemo(() => inMatch || mostCountries === 0 ? [] : pinsOf({clashes, endings, mine}, board, mostCountries, now),
        [inMatch, clashes, endings, mine, board, mostCountries, now])

    // An ended clash's pin goes when its burst is over; the clock moves on then, and every 30 s for the cards' times.
    useEffect(() => {
        const ends = Object.entries(endings).flatMap(([id, ending]) => ending.endedAt === undefined ? [] : [{id, at: ending.endedAt + BURST_MS}])
        const next = Math.min(...ends.map((end) => end.at), Date.now() + 30_000)
        const timer = setTimeout(() => {
            const at = Date.now()
            for (const end of ends) if (end.at <= at) useClashes.getState().forget(end.id)
            setNow(at)
        }, Math.max(0, next - Date.now()))
        return () => clearTimeout(timer)
    }, [endings, now])

    const anchorOf = (id: string) => {
        let anchor = anchors.current.get(id)
        if (!anchor) {
            anchor = document.createElement("div")
            anchor.className = "clash-pin-spot"
            anchors.current.set(id, anchor)
        }
        return anchor
    }

    // The globe stands each pin on its clash's centre tile.
    const spots = pins.map((pin) => `${pin.clash.id}:${pin.clash.centre}`).join(" ")
    useEffect(() => {
        const listed = new Set(pins.map((pin) => pin.clash.id))
        for (const id of anchors.current.keys()) if (!listed.has(id)) anchors.current.delete(id)
        useClashDoor.getState().setPins(pins.map((pin) => ({key: pin.clash.id, tile: pin.clash.centre, element: anchorOf(pin.clash.id)})))
        // eslint-disable-next-line react-hooks/exhaustive-deps -- the spots say every change the globe needs
    }, [spots])
    useEffect(() => () => useClashDoor.getState().setPins([]), [])

    // A tap outside the open card closes it, on a phone as with a mouse.
    useEffect(() => {
        if (!open) return
        const away = (event: PointerEvent) => {
            const anchor = anchors.current.get(open.id)
            if (anchor && event.target instanceof Node && anchor.contains(event.target)) return
            setOpen(undefined)
        }
        window.addEventListener("pointerdown", away, true)
        return () => window.removeEventListener("pointerdown", away, true)
    }, [open])

    const seated = mine !== undefined && clashes[mine] !== undefined && !isOver(clashes[mine])
    const allowance = useClashes((state) => state.allowance)
    const freeJoined = useClashes((state) => state.rules?.freeJoined ?? 0)
    const opened = open && pins.find((pin) => pin.clash.id === open.id)

    // The day's joins are read when a card opens on a clash that waits for players, as the list reads them when it shows.
    useEffect(() => {
        if (!opened || opened.look.kind !== "waiting" || allowance !== undefined || accountId === undefined) return
        const stop = new AbortController()
        backend.allowance(stop.signal).then(useClashes.getState().setAllowance, (e: unknown) => {
            if (!stop.signal.aborted) console.error("could not read the day's clashes", e)
        })
        return () => stop.abort()
    }, [opened, allowance, accountId, backend])

    const join = (clash: Clash) => {
        setOpen(undefined)
        useClashes.getState().refuse(undefined)
        void backend.join(clash.id).then(
            () => backend.mine().then(useClashes.getState().setMine),
            (e: unknown) => {
                if (e instanceof ClashRefused) useClashes.getState().refuse(e.reason)
                else {
                    console.error("the clashes did not answer", e)
                    useClashes.getState().refuse("failed")
                }
            },
        ).finally(() => useClashDoor.getState().show(clash.id))
    }

    return <>{pins.map((pin) => createPortal(<Pin key={pin.clash.id}
                                                    pin={pin}
                                                    ground={ground()}
                                                    now={now}
                                                    open={open?.id === pin.clash.id}
                                                    onHover={(on) => setOpen((was) => on
                                                        ? was?.kept ? was : {id: pin.clash.id, kept: false}
                                                        : was?.id === pin.clash.id && !was.kept ? undefined : was)}
                                                    onTap={() => setOpen((was) => was?.id === pin.clash.id && was.kept ? undefined : {id: pin.clash.id, kept: true})}
                                                    canJoin={joinable(pin.clash, {me: accountId, country, mostCountries, freeJoined, allowance, seated})}
                                                    onJoin={() => join(pin.clash)}
                                                    onWatch={onWatch && pin.look.kind === "fighting" ? () => {
                                                        setOpen(undefined)
                                                        onWatch(pin.clash.id)
                                                    } : undefined}/>, anchorOf(pin.clash.id), pin.clash.id))}</>
}

type PinProps = {
    pin: ClashPin
    ground: BoardGround | undefined
    now: number
    open: boolean
    onHover: (on: boolean) => void
    onTap: () => void
    canJoin: boolean
    onJoin: () => void
    onWatch?: () => void
}

// The pin: a marker whose tip stands on the region's centre, over its shadow on the ground. Its head says the state: the
// crossed swords in gold with the seats taken while it waits, in red with a pulse ring on the ground while it is fought,
// the winner's flag once it ends; the card shows over it.
function Pin({pin, ground, now, open, onHover, onTap, canJoin, onJoin, onWatch}: PinProps) {
    const {clash, look} = pin
    const region = regionName(ground, clash.board, clash.province) ?? t("clashes.name")
    const bursting = look.kind === "ending" && look.tiles !== undefined && look.endedAt !== undefined && burstPlays(look, now)
    const mouse = useRef(false)

    // The globe under the pin hears none of its pointer: a drag that starts on it does not turn the globe.
    const swallow = (event: {stopPropagation: () => void}) => event.stopPropagation()

    return <div className={`clash-pin clash-pin--${look.kind}${open ? " clash-pin--open" : ""}`}
                onPointerDown={swallow} onPointerUp={swallow} onPointerMove={swallow} onWheel={swallow}
                onPointerEnter={(event) => {
                    mouse.current = event.pointerType === "mouse"
                    if (mouse.current) onHover(true)
                }}
                onPointerLeave={(event) => {
                    if (event.pointerType === "mouse") onHover(false)
                }}>
        <span className="clash-pin-ground" aria-hidden="true"/>
        <span className="clash-pin-body">
            <button type="button" className="clash-pin-head" aria-expanded={open}
                    aria-label={`${region}: ${stateLine(look)}`}
                    onClick={(event) => {
                        event.stopPropagation()
                        onTap()
                    }}>
                <Head look={look}/>
            </button>
        </span>
        {bursting && look.kind === "ending" && <span className="clash-pin-burst" role="status" key={look.endedAt}>
            <CountryFlag code={look.winner}/>
            <span className="clash-pin-burst-line display">
                {t("clashes.pin.wins", {country: translator().country(look.winner), count: look.tiles ?? 0})}
            </span>
        </span>}
        {open && <Card clash={clash} look={look} region={region} now={now} canJoin={canJoin} onJoin={onJoin} onWatch={onWatch}/>}
    </div>
}

// The marker, and while the clash waits, its seats taken in a badge beside the head.
function Head({look}: {look: PinLook}) {
    return <>
        <ClashPinMarker winner={look.kind === "ending" ? look.winner : undefined}/>
        {look.kind === "waiting" && <span className="clash-pin-seats display">
            <bdi>{t("clashes.seatsTaken", {taken: translator().number(look.taken), seats: translator().number(look.seats)})}</bdi>
        </span>}
    </>
}

// The state in a few words: waiting with the seats taken, fighting, or who won.
function stateLine(look: PinLook): string {
    switch (look.kind) {
        case "waiting":
            return t("clashes.pin.waiting", {taken: translator().number(look.taken), seats: translator().number(look.seats)})
        case "fighting":
            return t("clashes.pin.fighting")
        case "ending":
            return t("clashes.pin.won", {country: translator().country(look.winner)})
    }
}

type CardProps = {clash: Clash, look: PinLook, region: string, now: number, canJoin: boolean, onJoin: () => void, onWatch?: () => void}

// The card over a pin: the region, the state, each country with its flag and its players, the tiles at stake, and when
// the clash opened or started. Join when the server would take it, Watch while it is fought and a watch is given.
function Card({clash, look, region, now, canJoin, onJoin, onWatch}: CardProps) {
    const card = useRef<HTMLDivElement>(null)
    const [spot, setSpot] = useState<{side: Side, left: number, top: number}>()
    const clock = useClock(now)
    const startDelayMs = useClashes((state) => state.rules?.startDelayMs)
    const teams = teamsOf(clash, undefined)
    const pot = potOf(clash)
    const when = whenLine(whenOf(clash, look, startDelayMs, clock), clock)

    useLayoutEffect(() => {
        let frame = 0
        const place = () => {
            frame = requestAnimationFrame(place)
            const element = card.current
            const pin = element?.parentElement?.querySelector(".clash-pin-body")
            const parent = element?.offsetParent
            if (!element || !pin || !parent) return
            const origin = parent.getBoundingClientRect()
            const placed = placeCard(pin.getBoundingClientRect(), {width: element.offsetWidth, height: element.offsetHeight}, freeArea(element))
            const left = Math.round(placed.x - origin.left)
            const top = Math.round(placed.y - origin.top)
            setSpot((was) => was?.left === left && was.top === top && was.side === placed.side ? was : {side: placed.side, left, top})
        }
        place()
        return () => cancelAnimationFrame(frame)
    }, [])

    return <div ref={card}
                className={`clash-pin-card clash-pin-card--${spot?.side ?? "above"} panel`}
                style={{left: `${spot?.left ?? 0}px`, top: `${spot?.top ?? 0}px`, visibility: spot ? undefined : "hidden"}}>
        <span className="clash-pin-card-region display">{region}</span>
        <span className={`clash-pin-card-state clash-pin-card-state--${look.kind}`}>
            {look.kind === "ending" && <WinnerIcon className="clash-pin-card-trophy"/>}
            {stateLine(look)}
        </span>
        <ul className="clash-pin-card-teams">
            {teams.map((team) => <li key={team.country} className="clash-pin-card-team">
                <CountryFlag code={team.country}/>
                <span className="clash-pin-card-names">
                    {team.players.map((player) => <PlayerName key={player.accountId} accountId={player.accountId} className="clash-pin-card-name"/>)}
                </span>
            </li>)}
        </ul>
        <span className="clash-pin-card-pot">
            <span className="clash-tile"/>
            {t("clashes.pin.atStake", {count: pot})}
        </span>
        <span className="clash-pin-card-when">{when}</span>
        {(canJoin || onWatch) && <span className="clash-pin-card-foot">
            {canJoin && <button type="button" className="button button-action button-mini display" onClick={onJoin}>{t("clashes.join")}</button>}
            {onWatch && <button type="button" className="button button-secondary button-mini display" onClick={onWatch}>{t("clashes.pin.watch")}</button>}
        </span>}
    </div>
}

function whenLine(when: When, now: number): string {
    switch (when.kind) {
        case "opened":
            return t("clashes.pin.opened", {ago: translator().ago(when.at, now)})
        case "started":
            return t("clashes.pin.started", {ago: translator().ago(when.at, now)})
        case "startUnknown":
            return t("clashes.pin.startUnknown")
    }
}

// The pins' clock ticks every 30 s; an open card says "2 min ago" to the second.
function useClock(now: number): number {
    const [tick, setTick] = useState(Date.now)
    useEffect(() => {
        const timer = setInterval(() => setTick(Date.now()), 1_000)
        return () => clearInterval(timer)
    }, [])
    return Math.max(now, tick)
}
