import {type ReactNode, useRef, useState} from "react"
import Choices, {type ChoicesProps} from "@clickplanet/ui/Choices.tsx"
import type {Match} from "../../domain/match.ts"
import {
    type Difficulty,
    freeSeats,
    KNOCK_OUT_NAMES,
    MAP_SIZE_NAMES,
    minutesOf,
    perNationOf,
    seatCountsOf,
    type Settings,
    settingsOf,
    withSeatCount,
} from "../../domain/roomSettings.ts"
import {NoteLine} from "../NoteLine.tsx"
import "./RoomSettings.css"

const DIFFICULTY_NAMES: Record<Difficulty, string> = {easy: "Easy", normal: "Normal", hard: "Hard"}

type RoomSettingsProps = {
    match: Match
    // A refusal of the owner's settings or timer.
    note?: string
    onStop: () => void
    onRestart: () => void
    onChange: (settings: Settings) => void
}

// The room's settings: the owner edits them while the room counts down, everyone else reads them.
export function RoomSettings({match, note, onStop, onRestart, onChange}: RoomSettingsProps) {
    const timer = useRef<HTMLButtonElement>(null)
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
    const counts = seatCountsOf(offer)
    const perNation = perNationOf(offer, settings.seatCount)
    return (
        <div className="settings">
            <Pick
                label="Map"
                options={offer.sizes.map((each) => ({value: each, label: MAP_SIZE_NAMES[each]}))}
                picked={settings.size}
                onPick={(size) => onChange({...settings, size})}
            />
            <Pick
                label="Seats"
                options={counts.map((count) => ({value: String(count), label: String(count)}))}
                picked={String(settings.seatCount)}
                onPick={(count) => onChange(withSeatCount(offer, settings, Number(count)))}
            />
            <Pick
                label="Per nation"
                options={perNation.map((count) => ({value: String(count), label: String(count)}))}
                picked={String(settings.seatsPerNation)}
                onPick={(count) => onChange({...settings, seatsPerNation: Number(count)})}
            />
            <Pick
                label="Length"
                options={offer.lengthsMs.map((ms) => ({value: String(ms), label: minutesOf(ms)}))}
                picked={String(settings.lengthMs)}
                onPick={(ms) => onChange({...settings, lengthMs: Number(ms)})}
            />
            <Pick
                label="Bots"
                options={offer.difficulties.map((each) => ({value: each, label: DIFFICULTY_NAMES[each]}))}
                picked={settings.bots}
                onPick={(bots) => onChange({...settings, bots})}
            />
            <Pick
                label="Knock-out"
                options={offer.knockOuts.map((each) => ({value: each, label: KNOCK_OUT_NAMES[each]}))}
                picked={settings.knockOut}
                onPick={(knockOut) => onChange({...settings, knockOut})}
            />
            {match.stopped
                ? <button className="button settings-timer" ref={timer} onClick={onRestart}>Start timer</button>
                : <button className="button settings-timer" ref={timer} onClick={onStop}>Stop timer</button>}
            <NoteLine text={note} anchor={timer}/>
        </div>
    )
}

// ClickPlanet's Choices for a setting with 2 to 5 values, each a button; a select past that, and the value alone when
// the offer has one.
const MOST_CHOICES = 5

function Pick<Value extends string>(props: ChoicesProps<Value>) {
    if (props.options.length >= 2 && props.options.length <= MOST_CHOICES) return <Choices {...props}/>
    if (props.options.length < 2) return <Setting label={props.label}>{props.options[0]?.label}</Setting>
    return (
        <label className="setting">
            <span className="setting-label">{props.label}</span>
            <select className="field setting-field" value={props.picked} onChange={(event) => props.onPick(event.target.value as Value)}>
                {props.options.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
            </select>
        </label>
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

type StartNowProps = {
    match: Match
    // A refusal of the start.
    note?: string
    onStartNow: (bots: number) => void
}

// The owner's start: the guests seated, and bots more, every free seat at first.
export function StartNow({match, note, onStartNow}: StartNowProps) {
    const start = useRef<HTMLButtonElement>(null)
    const free = freeSeats(match)
    const [bots, setBots] = useState(free)
    const picked = Math.min(bots, free)
    return (
        <div className="start-now">
            <div className="start-now-bots">
                <button className="button" aria-label="Fewer bots" disabled={picked <= 0} onClick={() => setBots(picked - 1)}>−</button>
                <span className="start-now-count" aria-label="Bots to add">{picked} {picked === 1 ? "bot" : "bots"}</span>
                <button className="button" aria-label="More bots" disabled={picked >= free} onClick={() => setBots(picked + 1)}>+</button>
            </div>
            <button className="button button-action" ref={start} onClick={() => onStartNow(picked)}>Start now</button>
            <NoteLine text={note} anchor={start}/>
        </div>
    )
}
