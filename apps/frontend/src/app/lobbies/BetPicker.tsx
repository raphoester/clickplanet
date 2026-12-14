import {useEffect, useMemo, useRef, useState} from "react"
import type {Bet, LobbiesBackend} from "../../backends/lobbies.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {betTiles, mostBetOf, nearestFirst} from "../../domain/lobbyBets.ts"
import {t, translator} from "../../i18n/page.ts"
import {type PlanetMarks, SmallPlanet} from "./smallPlanet.ts"
import {useLobbyDoor} from "./lobbyDoor.ts"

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

    // The planet is built again when the board's ground changes: it takes the marks known by then, and frames the bet
    // once its tiles are known.
    const marks = useRef<PlanetMarks>({own: [], chosen: [], epicentre: undefined})
    marks.current = {own: held ?? [], chosen, epicentre}
    const framed = useRef(false)
    const tapped = useRef<(tile: number) => void>(() => undefined)

    useEffect(() => {
        const element = canvas.current
        if (!element) return
        const made = new SmallPlanet(element, ground, (tile) => tapped.current(tile))
        planet.current = made
        framed.current = false
        made.show(marks.current)
        return () => {
            made.dispose()
            planet.current = undefined
        }
    }, [ground])

    useEffect(() => {
        if (framed.current || !planet.current || held === undefined || epicentre === undefined) return
        framed.current = true
        planet.current.fit(epicentre, chosen)
    }, [ground, held, chosen, epicentre])

    useEffect(() => {
        planet.current?.show(marks.current)
    }, [held, chosen, epicentre])

    useEffect(() => {
        if (epicentre === undefined || fixed) return
        const timer = window.setTimeout(() => read.current(epicentre), READ_AFTER_MS)
        return () => window.clearTimeout(timer)
    }, [epicentre, fixed])

    // The globe paints the bet as it is chosen.
    useEffect(() => {
        useLobbyDoor.getState().previewBet(epicentre === undefined ? undefined : {epicentre, tiles: chosen})
    }, [epicentre, chosen])
    useEffect(() => () => useLobbyDoor.getState().previewBet(undefined), [])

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

    tapped.current = aim

    return <div className="lobby-picker">
        <div className="lobby-planet-frame">
            <canvas ref={canvas}
                    className="lobby-planet"
                    role="img"
                    aria-label={t("lobbies.yourBet")}/>
        </div>
        {!fixed && <p className="lobby-hint">{t("lobbies.betHint")}</p>}
        <div className="lobby-picker-foot">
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
    </div>
}
