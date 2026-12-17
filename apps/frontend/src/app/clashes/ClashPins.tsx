import {useEffect, useId, useLayoutEffect, useMemo, useRef, useState} from "react"
import {createPortal} from "react-dom"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import {type Clash, type ClashesBackend, ClashRefused, isOver, potOf} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import type {BoardGround} from "../viewer/globe.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import {useClashes} from "./clashesStore.ts"
import {regionName, useClashDoor} from "./clashDoor.ts"
import ClashGameTag from "./ClashGameTag.tsx"
import ClashBuyIn from "./ClashBuyIn.tsx"
import ClashTestChip from "./ClashTestChip.tsx"
import {BURST_MS, burstPlays, type ClashPin, joinable, type PinLook, pinsOf} from "./clashPins.ts"
import {teamsOf} from "./clashTeams.ts"
import {type Box, type PinBoxes, placeCard, type Side, type When, whenOf} from "./pinCard.ts"
import {freeArea} from "./freeArea.ts"
import {WinnerIcon} from "./ClashIcons.tsx"
import ClashPinMarker from "./ClashPinMarker.tsx"
import ClashModeGate from "./ClashModeGate.tsx"
import {freeLeft, leftToday} from "./dayLeft.ts"
import "./ClashRoom.css"
import "./ClashPins.css"

export type ClashPinsProps = {
    backend: ClashesBackend
    accountId?: string
    country: string
    ground: () => BoardGround | undefined
    onWatch?: (clashId: string) => void
}

type Open = {id: string, kept: boolean}

export const HOVER_GRACE_MS = 400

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

    const spots = pins.map((pin) => `${pin.clash.id}:${pin.clash.centre}`).join(" ")
    useEffect(() => {
        const listed = new Set(pins.map((pin) => pin.clash.id))
        for (const id of anchors.current.keys()) if (!listed.has(id)) anchors.current.delete(id)
        useClashDoor.getState().setPins(pins.map((pin) => ({key: pin.clash.id, tile: pin.clash.centre, element: anchorOf(pin.clash.id)})))
        // eslint-disable-next-line react-hooks/exhaustive-deps -- the spots say every change the globe needs
    }, [spots])
    useEffect(() => () => useClashDoor.getState().setPins([]), [])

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
        void backend.join(clash.id, clash.buyIn).then(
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

    return <><ClashModeGate door="pin"/>{pins.map((pin) => createPortal(<Pin key={pin.clash.id}
                                                    pin={pin}
                                                    ground={ground()}
                                                    now={now}
                                                    open={open?.id === pin.clash.id}
                                                    onHover={(on) => setOpen((was) => on
                                                        ? was?.kept ? was : {id: pin.clash.id, kept: false}
                                                        : was?.id === pin.clash.id && !was.kept ? undefined : was)}
                                                    onTap={() => setOpen((was) => was?.id === pin.clash.id && was.kept ? undefined : {id: pin.clash.id, kept: true})}
                                                    canJoin={joinable(pin.clash, {me: accountId, country, mostCountries, freeJoined, allowance, seated})}
                                                    cost={allowance && freeLeft(leftToday({freeOrganised: 0, freeJoined}, allowance).joins, freeJoined)}
                                                    onJoin={() => {
                                                        setOpen(undefined)
                                                        useClashDoor.getState().first("pin", pin.clash.game, () => join(pin.clash))
                                                    }}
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
    cost?: string
    onJoin: () => void
    onWatch?: () => void
}

function Pin({pin, ground, now, open, onHover, onTap, canJoin, cost, onJoin, onWatch}: PinProps) {
    const {clash, look} = pin
    const region = regionName(ground, clash.board, clash.province) ?? t("clashes.name")
    const bursting = look.kind === "ending" && look.tiles !== undefined && look.endedAt !== undefined && burstPlays(look, now)
    const mouse = useRef(false)
    const burst = useRef<HTMLSpanElement>(null)
    const leaving = useRef<ReturnType<typeof setTimeout>>()
    useEffect(() => () => clearTimeout(leaving.current), [])

    useLayoutEffect(() => {
        if (!bursting) return
        let frame = 0
        const fit = () => {
            frame = requestAnimationFrame(fit)
            const element = burst.current
            const pin = element?.parentElement
            if (!element || !pin) return
            const width = element.offsetWidth
            const left = pin.getBoundingClientRect().left - width / 2
            const free = freeArea(element)
            const shift = Math.round(Math.min(Math.max(left, free.left), Math.max(free.left, free.right - width)) - left)
            element.style.setProperty("--clash-pin-burst-shift", `${shift}px`)
            const body = pin.querySelector(".clash-pin-body")?.getBoundingClientRect()
            if (!body) return
            const above = {left: left + shift, right: left + shift + width, top: body.top - element.offsetHeight, bottom: body.top}
            element.classList.toggle("clash-pin-burst--below", othersIn(pin, above))
        }
        fit()
        return () => cancelAnimationFrame(frame)
    }, [bursting])

    // The swallow stops a drag that starts on a pin from turning the globe.
    const swallow = (event: {stopPropagation: () => void}) => event.stopPropagation()

    return <div className={`clash-pin clash-pin--${look.kind}${open ? " clash-pin--open" : ""}`}
                onPointerDown={swallow} onPointerUp={swallow} onPointerMove={swallow} onWheel={swallow}
                onPointerEnter={(event) => {
                    mouse.current = event.pointerType === "mouse"
                    clearTimeout(leaving.current)
                    if (mouse.current) onHover(true)
                }}
                onPointerLeave={(event) => {
                    if (event.pointerType !== "mouse") return
                    clearTimeout(leaving.current)
                    leaving.current = setTimeout(() => onHover(false), HOVER_GRACE_MS)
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
        {bursting && look.kind === "ending" && <span ref={burst} className="clash-pin-burst" role="status" key={look.endedAt}>
            <CountryFlag code={look.winner}/>
            <span className="clash-pin-burst-line display">
                {clash.test
                    ? t("clashes.pin.won", {country: translator().country(look.winner)})
                    : t("clashes.pin.wins", {country: translator().country(look.winner), count: look.tiles ?? 0})}
            </span>
        </span>}
        {open && <Card clash={clash} look={look} region={region} now={now} canJoin={canJoin} cost={cost} onJoin={onJoin} onWatch={onWatch}/>}
    </div>
}

function othersIn(own: Element, box: Box): boolean {
    return [...document.querySelectorAll(".clash-pin-spot:not([hidden]) .clash-pin-head > *")]
        .filter((part) => !own.contains(part))
        .map((part) => part.getBoundingClientRect())
        .some((part) => part.left < box.right && part.right > box.left && part.top < box.bottom && part.bottom > box.top)
}

function Head({look}: {look: PinLook}) {
    return <>
        <ClashPinMarker winner={look.kind === "ending" ? look.winner : undefined}/>
        {look.kind === "waiting" && <span className="clash-pin-seats display">
            <bdi>{t("clashes.seatsTaken", {taken: translator().number(look.taken), seats: translator().number(look.seats)})}</bdi>
        </span>}
    </>
}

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

type CardProps = {clash: Clash, look: PinLook, region: string, now: number, canJoin: boolean, cost?: string, onJoin: () => void, onWatch?: () => void}

function Card({clash, look, region, now, canJoin, cost, onJoin, onWatch}: CardProps) {
    const card = useRef<HTMLDivElement>(null)
    const terms = useId()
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
            const free = freeArea(element)
            element.style.maxHeight = `${Math.max(0, free.bottom - free.top)}px`
            const placed = placeCard(pinBoxes(pin), {width: element.offsetWidth, height: element.offsetHeight}, free)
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
        <ScrollArea className="clash-pin-card-details">
            <span className="clash-pin-card-region display">{region}</span>
            <ClashGameTag game={clash.game}/>
            <ClashTestChip clash={clash}/>
            <span className={`clash-pin-card-state clash-pin-card-state--${look.kind}`}>
                {look.kind === "ending" && <WinnerIcon className="clash-pin-card-trophy"/>}
                {stateLine(look)}
            </span>
            <ul className="clash-pin-card-teams">
                {teams.map((team) => <li key={team.country} className="clash-pin-card-team">
                    <CountryFlag code={team.country}/>
                    <span className="clash-pin-card-names">
                        {team.players.map((player) => <PlayerName key={player.accountId} accountId={player.accountId} className="clash-pin-card-name" ownDirection/>)}
                    </span>
                </li>)}
            </ul>
            <span className="clash-pin-card-pot">
                <span className="clash-tile"/>
                {t("clashes.pin.atStake", {count: pot})}
            </span>
            <span className="clash-pin-card-when">{when}</span>
        </ScrollArea>
        {look.kind === "waiting" && clash.buyIn !== undefined && <ClashBuyIn count={clash.buyIn} joinDescriptionId={canJoin ? terms : undefined}/>}
        {(canJoin || onWatch) && <span className="clash-pin-card-foot">
            {canJoin && <button type="button" className="button button-action button-mini display"
                               aria-describedby={clash.buyIn !== undefined ? terms : undefined} onClick={onJoin}>{t("clashes.join")}</button>}
            {onWatch && <button type="button" className="button button-secondary button-mini display" onClick={onWatch}>{t("clashes.pin.watch")}</button>}
        </span>}
        {canJoin && cost && <span className="clash-cost">{cost}</span>}
    </div>
}

function pinBoxes(body: Element): PinBoxes {
    const head = body.getBoundingClientRect()
    const whole = [...body.querySelectorAll(".clash-pin-head > *")]
        .map((part) => part.getBoundingClientRect())
        .reduce<Box>((all, part) => ({
            left: Math.min(all.left, part.left),
            top: Math.min(all.top, part.top),
            right: Math.max(all.right, part.right),
            bottom: Math.max(all.bottom, part.bottom),
        }), {left: head.left, top: head.top, right: head.right, bottom: head.bottom})
    return {head, whole}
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

function useClock(now: number): number {
    const [tick, setTick] = useState(Date.now)
    useEffect(() => {
        const timer = setInterval(() => setTick(Date.now()), 1_000)
        return () => clearInterval(timer)
    }, [])
    return Math.max(now, tick)
}
