import {useState} from "react"
import type {Match} from "../../domain/match.ts"
import {
    type Difficulty,
    freeSeats,
    MAP_SIZE_NAMES,
    type MapSize,
    minutesOf,
    perNationOf,
    seatCountsOf,
    type Settings,
    settingsOf,
    withSeatCount,
} from "../../domain/roomSettings.ts"
import "./OwnerPanel.css"

const DIFFICULTY_NAMES: Record<Difficulty, string> = {easy: "Easy", normal: "Normal", hard: "Hard"}

type OwnerPanelProps = {
    match: Match
    onStop: () => void
    onRestart: () => void
    onStartNow: (bots: number) => void
    onChange: (settings: Settings) => void
}

// The room owner's controls: the timer, the start with bots, and the next match's settings.
export function OwnerPanel({match, onStop, onRestart, onStartNow, onChange}: OwnerPanelProps) {
    const free = freeSeats(match)
    const [bots, setBots] = useState(free)
    const picked = Math.min(bots, free)
    const offer = match.offer
    if (offer === undefined) return null
    const settings = settingsOf(match)
    return (
        <div className="owner panel-box">
            <div className="owner-row">
                {match.stopped
                    ? <button className="button" onClick={onRestart}>Start timer</button>
                    : <button className="button" onClick={onStop}>Stop timer</button>}
            </div>
            <div className="owner-grid">
                <label className="owner-field">
                    Length
                    <select
                        className="field"
                        value={settings.lengthMs}
                        onChange={(event) => onChange({...settings, lengthMs: Number(event.target.value)})}
                    >
                        {offer.lengthsMs.map((ms) => <option key={ms} value={ms}>{minutesOf(ms)}</option>)}
                    </select>
                </label>
                <label className="owner-field">
                    Seats
                    <select
                        className="field"
                        value={settings.seatCount}
                        onChange={(event) => onChange(withSeatCount(offer, settings, Number(event.target.value)))}
                    >
                        {seatCountsOf(offer).map((count) => <option key={count} value={count}>{count}</option>)}
                    </select>
                </label>
                <label className="owner-field">
                    Per nation
                    <select
                        className="field"
                        value={settings.seatsPerNation}
                        onChange={(event) => onChange({...settings, seatsPerNation: Number(event.target.value)})}
                    >
                        {perNationOf(offer, settings.seatCount).map((count) => <option key={count} value={count}>{count}</option>)}
                    </select>
                </label>
                <label className="owner-field">
                    Map
                    <select
                        className="field"
                        value={settings.size}
                        onChange={(event) => onChange({...settings, size: event.target.value as MapSize})}
                    >
                        {offer.sizes.map((each) => <option key={each} value={each}>{MAP_SIZE_NAMES[each]}</option>)}
                    </select>
                </label>
                <label className="owner-field">
                    Bots
                    <select
                        className="field"
                        value={settings.bots}
                        onChange={(event) => onChange({...settings, bots: event.target.value as Difficulty})}
                    >
                        {offer.difficulties.map((each) => <option key={each} value={each}>{DIFFICULTY_NAMES[each]}</option>)}
                    </select>
                </label>
            </div>
            <div className="owner-row">
                <div className="owner-stepper">
                    <button className="button" aria-label="Fewer bots" disabled={picked <= 0} onClick={() => setBots(picked - 1)}>−</button>
                    <span className="owner-bots" aria-label="Bots to add">{picked} bots</span>
                    <button className="button" aria-label="More bots" disabled={picked >= free} onClick={() => setBots(picked + 1)}>+</button>
                </div>
                <button className="button button-action" onClick={() => onStartNow(picked)}>Start now</button>
            </div>
        </div>
    )
}
