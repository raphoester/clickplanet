import {type ReactNode, useState} from "react"
import type {Match} from "../../domain/match.ts"
import {
    type Difficulty,
    freeSeats,
    KNOCK_OUT_NAMES,
    type KnockOutLand,
    MAP_SIZE_NAMES,
    type MapSize,
    minutesOf,
    perNationOf,
    seatCountsOf,
    type Settings,
    settingsOf,
    withSeatCount,
} from "../../domain/roomSettings.ts"
import "./RoomSettings.css"

const DIFFICULTY_NAMES: Record<Difficulty, string> = {easy: "Easy", normal: "Normal", hard: "Hard"}

type RoomSettingsProps = {
    match: Match
    onStop: () => void
    onRestart: () => void
    onChange: (settings: Settings) => void
}

// The room's settings: the owner edits them while the room counts down, everyone else reads them.
export function RoomSettings({match, onStop, onRestart, onChange}: RoomSettingsProps) {
    const offer = match.offer
    const settings = settingsOf(match)
    if (offer === undefined) {
        return (
            <div className="settings">
                <Setting label="Map">{MAP_SIZE_NAMES[settings.size]}</Setting>
                <Setting label="Seats">{settings.seatCount}</Setting>
                <Setting label="Per nation">{settings.seatsPerNation}</Setting>
                <Setting label="Length">{minutesOf(settings.lengthMs)}</Setting>
                <Setting label="Bots">{DIFFICULTY_NAMES[settings.bots]}</Setting>
                <Setting label="Knock-out">{KNOCK_OUT_NAMES[settings.knockOut]}</Setting>
            </div>
        )
    }
    return (
        <div className="settings">
            <Choice label="Map" value={settings.size} onChange={(value) => onChange({...settings, size: value as MapSize})}>
                {offer.sizes.map((each) => <option key={each} value={each}>{MAP_SIZE_NAMES[each]}</option>)}
            </Choice>
            <Choice
                label="Seats"
                value={settings.seatCount}
                onChange={(value) => onChange(withSeatCount(offer, settings, Number(value)))}
            >
                {seatCountsOf(offer).map((count) => <option key={count} value={count}>{count}</option>)}
            </Choice>
            <Choice
                label="Per nation"
                value={settings.seatsPerNation}
                onChange={(value) => onChange({...settings, seatsPerNation: Number(value)})}
            >
                {perNationOf(offer, settings.seatCount).map((count) => <option key={count} value={count}>{count}</option>)}
            </Choice>
            <Choice label="Length" value={settings.lengthMs} onChange={(value) => onChange({...settings, lengthMs: Number(value)})}>
                {offer.lengthsMs.map((ms) => <option key={ms} value={ms}>{minutesOf(ms)}</option>)}
            </Choice>
            <Choice label="Bots" value={settings.bots} onChange={(value) => onChange({...settings, bots: value as Difficulty})}>
                {offer.difficulties.map((each) => <option key={each} value={each}>{DIFFICULTY_NAMES[each]}</option>)}
            </Choice>
            <Choice
                label="Knock-out"
                value={settings.knockOut}
                onChange={(value) => onChange({...settings, knockOut: value as KnockOutLand})}
            >
                {offer.knockOuts.map((each) => <option key={each} value={each}>{KNOCK_OUT_NAMES[each]}</option>)}
            </Choice>
            {match.stopped
                ? <button className="button settings-timer" onClick={onRestart}>Start timer</button>
                : <button className="button settings-timer" onClick={onStop}>Stop timer</button>}
        </div>
    )
}

function Setting({label, children}: {label: string, children: ReactNode}) {
    return (
        <div className="setting">
            <span className="setting-label">{label}</span>
            <span className="setting-value">{children}</span>
        </div>
    )
}

type ChoiceProps = {label: string, value: string | number, onChange: (value: string) => void, children: ReactNode}

function Choice({label, value, onChange, children}: ChoiceProps) {
    return (
        <label className="setting">
            <span className="setting-label">{label}</span>
            <select className="field setting-field" value={value} onChange={(event) => onChange(event.target.value)}>
                {children}
            </select>
        </label>
    )
}

type StartNowProps = {
    match: Match
    onStartNow: (bots: number) => void
}

// The owner's start: the guests seated, and bots more, every free seat at first.
export function StartNow({match, onStartNow}: StartNowProps) {
    const free = freeSeats(match)
    const [bots, setBots] = useState(free)
    const picked = Math.min(bots, free)
    return (
        <div className="start-now">
            <div className="start-now-bots">
                <button className="button" aria-label="Fewer bots" disabled={picked <= 0} onClick={() => setBots(picked - 1)}>−</button>
                <span className="start-now-count" aria-label="Bots to add">{picked} bots</span>
                <button className="button" aria-label="More bots" disabled={picked >= free} onClick={() => setBots(picked + 1)}>+</button>
            </div>
            <button className="button button-action" onClick={() => onStartNow(picked)}>Start now</button>
        </div>
    )
}
