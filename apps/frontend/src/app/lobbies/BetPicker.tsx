import {useEffect, useMemo, useRef, useState} from "react"
import type {Bet, LobbiesBackend} from "../../backends/lobbies.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {betTiles, mostBetOf, nearestFirst} from "../../domain/lobbyBets.ts"
import {t, translator} from "../../i18n/page.ts"
import {type PlanetMarks, SmallPlanet} from "./smallPlanet.ts"

export type BetPickerProps = {
    backend: Pick<LobbiesBackend, "heldTiles">
    ground: BoardGround
    mostBet: number
    // The tile the player's tiles are first read around: the region's centre.
    start: number
    // The organiser's epicentre is the region's centre: the planet only shows it.
    fixed?: boolean
    bet: Bet
    action: string
    busy?: boolean
    onBet: (bet: Bet) => void
    onChange?: (bet: Bet) => void
}

// A server read this long after the last tap: a player tapping around asks once.
const READ_AFTER_MS = 400
// A press that moves this far, in CSS pixels, turns the planet instead of aiming.
const DRAG_PX = 8

export default function BetPicker({backend, ground, mostBet, start, fixed, bet, action, busy, onBet, onChange}: BetPickerProps) {
    const canvas = useRef<HTMLCanvasElement>(null)
    const planet = useRef<SmallPlanet>()
    const [held, setHeld] = useState<readonly number[]>()
    const [epicentre, setEpicentre] = useState<number | undefined>(fixed ? start : bet.epicentre || undefined)
    const [nearest, setNearest] = useState<readonly number[]>([])
    const [count, setCount] = useState(bet.count)
    const asked = useRef(0)

    const first = useRef(fixed ? start : bet.epicentre || start)
    const read = useRef((near: number) => {
        const ask = ++asked.current
        backend.heldTiles(near).then((answer) => {
            if (ask !== asked.current) return
            if (answer.board !== ground.board) {
                setHeld([])
                setNearest([])
                return
            }
            setHeld((was) => was ?? answer.tiles)
            setNearest(answer.tiles)
            setEpicentre((was) => was ?? answer.tiles[0])
        }, (e: unknown) => console.error("could not read the tiles held", e))
    })

    useEffect(() => {
        read.current(first.current)
    }, [])

    const most = mostBetOf(mostBet, held?.length ?? 0)
    const shown = Math.min(count, most)
    const chosen = useMemo(() => betTiles(nearest, shown), [nearest, shown])

    // The planet is built again when the board's ground changes: it takes the marks and the frame known by then.
    const marks = useRef<PlanetMarks>({own: [], chosen: [], epicentre: undefined})
    marks.current = {own: held ?? [], chosen, epicentre}
    const anchored = useRef(fixed)
    const framed = useRef(false)

    useEffect(() => {
        const element = canvas.current
        if (!element) return
        const made = new SmallPlanet(element, ground.positions)
        planet.current = made
        framed.current = framedOn(made, marks.current.own, anchored.current ? first.current : undefined)
        if (!framed.current) made.face(first.current)
        made.show(marks.current)
        return () => {
            made.dispose()
            planet.current = undefined
        }
    }, [ground])

    useEffect(() => {
        if (framed.current || !planet.current) return
        framed.current = framedOn(planet.current, held ?? [], anchored.current ? first.current : undefined)
    }, [held])

    useEffect(() => {
        planet.current?.show(marks.current)
    }, [held, chosen, epicentre])

    useEffect(() => {
        if (epicentre === undefined || fixed) return
        const timer = window.setTimeout(() => read.current(epicentre), READ_AFTER_MS)
        return () => window.clearTimeout(timer)
    }, [epicentre, fixed])

    const placed = shown > 0 ? epicentre ?? 0 : 0
    const changed = useRef(onChange)
    changed.current = onChange
    useEffect(() => {
        changed.current?.({epicentre: placed, count: shown})
    }, [placed, shown])

    const aim = (tile: number) => {
        if (fixed) return
        setEpicentre(tile)
        if (held) setNearest(nearestFirst(ground.positions, tile, held))
    }

    const press = useRef<{x: number, y: number, id: number, dragged: boolean}>()
    const pinch = useRef(new Map<number, {x: number, y: number}>())

    return <div className="lobby-picker">
        <canvas ref={canvas}
                className="lobby-planet"
                role="img"
                aria-label={t("lobbies.yourBet")}
                onWheel={(e) => planet.current?.zoomBy(Math.exp(-e.deltaY * 0.002))}
                onPointerDown={(e) => {
                    e.currentTarget.setPointerCapture(e.pointerId)
                    pinch.current.set(e.pointerId, {x: e.clientX, y: e.clientY})
                    if (pinch.current.size === 1) press.current = {x: e.clientX, y: e.clientY, id: e.pointerId, dragged: false}
                    else if (press.current) press.current.dragged = true
                }}
                onPointerMove={(e) => {
                    const points = pinch.current
                    const was = points.get(e.pointerId)
                    if (!was) return
                    if (points.size === 2) {
                        const [a, b] = [...points.values()]
                        const before = Math.hypot(a.x - b.x, a.y - b.y)
                        points.set(e.pointerId, {x: e.clientX, y: e.clientY})
                        const [c, d] = [...points.values()]
                        const after = Math.hypot(c.x - d.x, c.y - d.y)
                        if (before > 0) planet.current?.zoomBy(after / before)
                        return
                    }
                    points.set(e.pointerId, {x: e.clientX, y: e.clientY})
                    const down = press.current
                    if (!down) return
                    if (!down.dragged && Math.hypot(e.clientX - down.x, e.clientY - down.y) < DRAG_PX) return
                    down.dragged = true
                    planet.current?.turn(e.clientX - was.x, e.clientY - was.y)
                }}
                onPointerUp={(e) => {
                    pinch.current.delete(e.pointerId)
                    const down = press.current
                    if (!down || down.id !== e.pointerId) return
                    press.current = undefined
                    if (down.dragged) return
                    const box = e.currentTarget.getBoundingClientRect()
                    const tile = planet.current?.tileAt(e.clientX - box.left, e.clientY - box.top)
                    if (tile !== undefined) aim(tile)
                }}
                onPointerCancel={(e) => {
                    pinch.current.delete(e.pointerId)
                    press.current = undefined
                }}/>
        {!fixed && <p className="lobby-hint">{t("lobbies.betHint")}</p>}
        <label className="lobby-count">
            <span className="lobby-count-label">{t("lobbies.yourBet")}</span>
            <span className="lobby-count-value display">{t("lobbies.tilesBet", {count: shown})}</span>
            <input type="range"
                   className="lobby-range"
                   min={0}
                   max={most}
                   step={1}
                   value={shown}
                   disabled={held === undefined || most === 0}
                   aria-valuetext={t("lobbies.tilesBet", {count: shown})}
                   onChange={(e) => setCount(Number(e.target.value))}/>
            <span className="lobby-count-ends" aria-hidden="true">
                <span>{translator().number(0)}</span>
                <span>{translator().number(most)}</span>
            </span>
        </label>
        <button type="button"
                className="button button-action display lobby-picker-action"
                disabled={busy || held === undefined || (shown > 0 && epicentre === undefined)}
                onClick={() => onBet({epicentre: placed, count: shown})}>
            {action}
        </button>
    </div>
}

// Frames the player's tiles around the organiser's fixed epicentre, or around a joiner's nearest tile: a joiner's start
// is the lobby's centre, which can lie far from its tiles.
function framedOn(planet: SmallPlanet, tiles: readonly number[], anchor: number | undefined): boolean {
    if (tiles.length === 0) return false
    planet.fit(anchor ?? tiles[0], tiles)
    return true
}
