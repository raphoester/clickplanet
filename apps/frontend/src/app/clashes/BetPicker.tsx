import {type ReactNode, useEffect, useId, useMemo, useRef, useState} from "react"
import type {Bet, ClashesBackend} from "../../backends/clashes.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {betTiles, mostBetOf, nearestFirst} from "../../domain/clashBets.ts"
import {t, translator} from "../../i18n/page.ts"
import {type PlanetMarks, SmallPlanet} from "./smallPlanet.ts"
import {useClashDoor} from "./clashDoor.ts"

export type BetPickerProps = {
    backend: Pick<ClashesBackend, "heldTiles">
    ground: BoardGround
    mostBet: number
    start: number
    fixed?: boolean
    buyIn?: boolean
    bet: Bet
    action: string
    note?: ReactNode
    busy?: boolean
    onBet: (bet: Bet) => void
    onChange?: (bet: Bet) => void
    onBack?: () => void
    under?: boolean
}

const READ_AFTER_MS = 400
const BET_STEPS = [-1, -10, -100, 1, 10, 100]

export default function BetPicker({backend, ground, mostBet, start, fixed, buyIn, bet, action, note, busy, onBet, onChange, onBack, under}: BetPickerProps) {
    const label = t(buyIn ? "clashes.buyIn" : "clashes.yourBet")
    const canvas = useRef<HTMLCanvasElement>(null)
    const foot = useRef<HTMLDivElement>(null)
    const planet = useRef<SmallPlanet>()
    const [held, setHeld] = useState<readonly number[]>()
    const [epicentre, setEpicentre] = useState<number | undefined>(fixed ? start : bet.epicentre || undefined)
    const [nearest, setNearest] = useState<readonly number[]>([])
    const [count, setCount] = useState(bet.count)
    const rangeId = useId()
    const labelId = useId()
    const asked = useRef(0)

    const first = useRef(fixed ? start : bet.epicentre || start)
    const reading = useRef<AbortController>()
    const read = useRef((near: number) => {
        const ask = ++asked.current
        reading.current?.abort()
        const signal = (reading.current = new AbortController()).signal
        backend.heldTiles(near, signal).then((answer) => {
            if (ask !== asked.current) return
            if (answer.board !== ground.board) {
                setHeld([])
                setNearest([])
                return
            }
            setHeld((was) => was ?? answer.tiles)
            setNearest(answer.tiles)
            setEpicentre((was) => was ?? answer.tiles[0])
        }, (e: unknown) => {
            if (!signal.aborted) console.error("could not read the tiles held", e)
        })
    })

    useEffect(() => {
        read.current(first.current)
        return () => reading.current?.abort()
    }, [])

    const most = mostBetOf(mostBet, held?.length ?? 0)
    const shown = Math.min(count, most)
    const chosen = useMemo(() => betTiles(nearest, shown), [nearest, shown])
    const amountDisabled = busy || held === undefined || most === 0
    const adjust = (amount: number) => setCount((current) => {
        const next = Math.min(current, most) + amount
        return Math.max(0, Math.min(most, next))
    })

    // Keyed on the ground's arrays, not the object: a planet built again undoes the player's drag.
    const {positions, cells, chunks, scale} = ground
    const marks = useRef<PlanetMarks>({own: [], chosen: [], epicentre: undefined})
    marks.current = {own: held ?? [], chosen, epicentre}
    const framed = useRef(false)
    const tapped = useRef<(tile: number) => void>(() => undefined)

    useEffect(() => {
        const element = canvas.current
        if (!element) return
        const made = new SmallPlanet(element, {positions, cells, chunks, scale}, (tile) => tapped.current(tile))
        planet.current = made
        framed.current = false
        made.show(marks.current)
        return () => {
            made.dispose()
            planet.current = undefined
        }
    }, [positions, cells, chunks, scale])

    useEffect(() => {
        if (framed.current || !planet.current || held === undefined || epicentre === undefined) return
        framed.current = true
        planet.current.fit(epicentre, chosen)
        const lens = canvas.current
        if (lens && foot.current && !under) {
            const below = foot.current.getBoundingClientRect().top >= lens.getBoundingClientRect().bottom
            lens.style.scrollMarginBottom = below ? `${foot.current.offsetHeight}px` : "0px"
            lens.scrollIntoView?.({block: "nearest"})
        }
    }, [positions, held, chosen, epicentre, under])

    useEffect(() => {
        planet.current?.show(marks.current)
    }, [held, chosen, epicentre])

    useEffect(() => {
        if (epicentre === undefined || fixed) return
        const timer = window.setTimeout(() => read.current(epicentre), READ_AFTER_MS)
        return () => window.clearTimeout(timer)
    }, [epicentre, fixed])

    useEffect(() => {
        useClashDoor.getState().previewBet(epicentre === undefined ? undefined : {epicentre, tiles: chosen})
    }, [epicentre, chosen])
    useEffect(() => {
        useClashDoor.getState().pick(true)
        return () => {
            useClashDoor.getState().previewBet(undefined)
            useClashDoor.getState().pick(false)
        }
    }, [])

    const placed = shown > 0 ? epicentre ?? 0 : 0
    const changed = useRef(onChange)
    changed.current = onChange
    useEffect(() => {
        if (held !== undefined) changed.current?.({epicentre: placed, count: shown})
    }, [held, placed, shown])

    const aim = (tile: number) => {
        if (fixed) return
        setEpicentre(tile)
        if (held) setNearest(nearestFirst(ground.positions, tile, held))
    }

    tapped.current = aim

    return <div className={under ? "clash-picker" : "clash-picker clash-picker--edit"}>
        {!under && <h3 className="clash-picker-title display">{t("clashes.changeBet")}</h3>}
        <div className="clash-planet-frame">
            <canvas ref={canvas}
                    className="clash-planet"
                    role="img"
                    aria-label={label}/>
        </div>
        <ul className="clash-legend">
            <li><span className="clash-legend-dot clash-legend-dot--bet"/>{t("clashes.legendBet")}</li>
            <li><span className="clash-legend-dot clash-legend-dot--own"/>{t("clashes.legendOwn")}</li>
        </ul>
        {!fixed && <p className="clash-hint">{t("clashes.betHint")}</p>}
        <div className="clash-picker-foot" ref={foot}>
        <div className="clash-count">
            <label id={labelId} htmlFor={rangeId} className="clash-count-label">{label}</label>
            <output className="clash-count-value" htmlFor={rangeId} aria-labelledby={labelId}>
                <span className="clash-tile clash-tile--big" aria-hidden="true"/>{translator().number(shown)}
            </output>
            <div className="clash-count-steps" role="group" aria-labelledby={labelId}>
                {BET_STEPS.map((amount) => <button key={amount} type="button" className="button clash-count-step"
                                                  data-decrease={amount < 0 || undefined}
                                                  disabled={amountDisabled || (amount < 0 ? shown === 0 : shown === most)}
                                                  onClick={() => adjust(amount)}>
                    {translator().number(amount, {signDisplay: "always"})}
                </button>)}
            </div>
            <input type="range"
                   id={rangeId}
                   className="clash-range"
                   min={0}
                   max={most}
                   step={1}
                   value={shown}
                   disabled={amountDisabled}
                   aria-valuetext={t("clashes.tilesBet", {count: shown})}
                   onChange={(e) => setCount(Number(e.target.value))}/>
            <span className="clash-count-ends" aria-hidden="true">
                <span>{translator().number(0)}</span>
                <span>{translator().number(most)}</span>
            </span>
        </div>
        {note}
        <div className="clash-picker-actions">
            {onBack && <button type="button" className="button button-secondary" onClick={onBack}>{t("common.back")}</button>}
            <button type="button"
                    className="button button-action display clash-picker-action"
                    aria-label={buyIn ? `${action} (${t("clashes.tilesBet", {count: shown})})` : undefined}
                    disabled={busy || held === undefined || (shown > 0 && epicentre === undefined)}
                    onClick={() => onBet({epicentre: placed, count: shown})}>
                {action}
                {buyIn && <span className="clash-picker-buy-in">
                    <span className="clash-tile" aria-hidden="true"/>{translator().number(shown)}
                </span>}
            </button>
        </div>
        </div>
    </div>
}
