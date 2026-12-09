import {useMemo, useState} from "react"
import {useEdge} from "@clickplanet/ui/useEdge.ts"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {clockOf, secondsLeft} from "../../domain/clock.ts"
import {countryName} from "../../domain/countries.ts"
import type {Match, Seat} from "../../domain/match.ts"
import {isValidName, MAX_INPUT_LENGTH, nameOf} from "../../domain/names.ts"
import {freeSeats, type Settings} from "../../domain/roomSettings.ts"
import {hasSeat, nationPicks, players, roomLink, yourFlag} from "../../domain/rooms.ts"
import {FlagList} from "../components/FlagList.tsx"
import {BotIcon, CopyIcon, CrownIcon} from "../components/icons.tsx"
import {RoomSettings, StartNow} from "../components/RoomSettings.tsx"
import type {Value} from "../components/visibleOptions.ts"
import {NoteLine} from "../NoteLine.tsx"
import {useWide} from "../useWide.ts"
import "./Room.css"

export type RoomProps = {
    match: Match
    flagNote?: string
    linkNote?: string
    // A refusal of the owner's settings or timer.
    roomNote?: string
    // A refusal of the owner's Start now.
    startNote?: string
    leaveNote?: string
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
    // The owner's Settings tab is open, on a phone.
    hosting: boolean
    onHost: (shown: boolean) => void
}

// The lobby: on a wide screen the link over the chat on the left, the countdown and the nation pick over the globe,
// the players and the settings on the right. On a phone one panel at the bottom, the owner's settings in a tab.
export function Room(props: RoomProps) {
    const {match, now} = props
    const wide = useWide()
    const [picking, setPicking] = useState(false)
    // The phone's sheet tells the page its height: the chat's peek sits over it, as ClickPlanet's sits over its dock.
    const [sheet, setSheet] = useState<HTMLElement | null>(null)
    useEdge(sheet, "--lobby-sheet-height", "height")
    const unseated = match.you === undefined
    const listing = unseated || picking
    const pick = (flag: string) => {
        setPicking(false)
        props.onPick(flag)
    }
    const count = (
        <div className="lobby-count panel">
            {match.stopped ? "Waiting" : `Starting in ${clockOf(secondsLeft(match.countdownEndsAt, now))}`}
        </div>
    )
    const choosing = (
        <>
            {unseated && props.wanted !== undefined && (
                <div className="room-line">{countryName(props.wanted)} is full here. Pick another flag.</div>
            )}
            <NationPick match={match} onPick={pick}/>
            {listing && <FlagChoice match={match} flags={props.flags} wanted={props.wanted} onPick={pick}/>}
            <NoteLine text={props.flagNote}/>
        </>
    )
    const flagButton = !unseated && (
        <button className="button" onClick={() => setPicking((before) => !before)}>Change flag</button>
    )
    const leaveButton = <button className="button" onClick={props.onLeave}>Leave</button>
    const roster = <Players match={match} onKick={props.onKick} onRename={props.onRename}/>
    const settings = (
        <RoomSettings match={match} onStop={props.onStop} onRestart={props.onRestart} onChange={props.onChangeSettings}/>
    )
    const hosts = match.owner && match.offer !== undefined

    if (wide) {
        return (
            <div className="lobby lobby-wide">
                <RoomLink match={match} note={props.linkNote} onCopy={props.onCopyLink}/>
                {count}
                <div className="lobby-pick panel">
                    {choosing}
                    <div className="room-actions">
                        {flagButton}
                        {hosts && <StartNow match={match} onStartNow={props.onStartNow}/>}
                        {leaveButton}
                    </div>
                    <NoteLine text={props.startNote}/>
                    <NoteLine text={props.leaveNote}/>
                </div>
                <div className="lobby-right">
                    <div className="lobby-players panel">{roster}</div>
                    <div className="lobby-settings panel">
                        {settings}
                        <NoteLine text={props.roomNote}/>
                    </div>
                </div>
            </div>
        )
    }

    const hosting = hosts && props.hosting
    return (
        <div className="lobby lobby-phone">
            {count}
            <div className="lobby-sheet panel" ref={setSheet}>
                {hosts && <RoomTabs settings={hosting} onSettings={props.onHost}/>}
                {hosting
                    ? (
                        <>
                            {settings}
                            <NoteLine text={props.roomNote}/>
                            <StartNow match={match} onStartNow={props.onStartNow}/>
                            <NoteLine text={props.startNote}/>
                        </>
                    )
                    : (
                        <>
                            {choosing}
                            {!listing && roster}
                        </>
                    )}
                <div className="room-actions">
                    {!hosting && flagButton}
                    <button className="button" onClick={props.onCopyLink}>Copy link</button>
                    {leaveButton}
                </div>
                <NoteLine text={props.linkNote}/>
                <NoteLine text={props.leaveNote}/>
            </div>
        </div>
    )
}

function RoomTabs({settings, onSettings}: {settings: boolean, onSettings: (shown: boolean) => void}) {
    return (
        <div className="room-tabs" role="tablist" aria-label="Room">
            <button
                type="button"
                role="tab"
                aria-selected={!settings}
                className={settings ? "room-tab" : "room-tab room-tab--on"}
                onClick={() => onSettings(false)}
            >
                Players
            </button>
            <button
                type="button"
                role="tab"
                aria-selected={settings}
                className={settings ? "room-tab room-tab--on" : "room-tab"}
                onClick={() => onSettings(true)}
            >
                Settings
            </button>
        </div>
    )
}

function RoomLink({match, note, onCopy}: {match: Match, note?: string, onCopy: () => void}) {
    const link = roomLink(new URL(window.location.href), match.id)
    return (
        <div className="lobby-link panel">
            <input
                className="field lobby-link-field"
                value={link}
                readOnly
                aria-label="Room link"
                onFocus={(event) => event.currentTarget.select()}
            />
            <button className="button lobby-link-copy" onClick={onCopy}>
                <CopyIcon size={16}/>Copy
            </button>
            <NoteLine text={note}/>
        </div>
    )
}

// The flags in play: a tap moves you to one with a seat, a full one is greyed.
function NationPick({match, onPick}: {match: Match, onPick: (flag: string) => void}) {
    const picks = nationPicks(match)
    const yours = yourFlag(match)
    if (picks.length === 0) return null
    return (
        <div className="picks">
            {picks.map((pick) => {
                const mine = pick.flag === yours
                return (
                    <button
                        key={pick.flag}
                        type="button"
                        className={`pick panel-box${mine ? " nation-yours" : ""}`}
                        aria-label={countryName(pick.flag)}
                        aria-pressed={mine}
                        disabled={!mine && !pick.open}
                        onClick={() => {
                            if (!mine) onPick(pick.flag)
                        }}
                    >
                        <span className="pick-flag"><CountryFlag code={pick.flag}/></span>
                        <span className="pick-seats">{pick.seated}/{match.seatsPerNation}</span>
                    </button>
                )
            })}
        </div>
    )
}

type FlagChoiceProps = {match: Match, flags: Value[], wanted?: string, onPick: (flag: string) => void}

function FlagChoice({match, flags, wanted, onPick}: FlagChoiceProps) {
    const full = useMemo(
        () => new Set(flags.filter((value) => !hasSeat(match, value.code)).map((value) => value.code)),
        [flags, match],
    )
    const mine = match.you === undefined ? wanted : yourFlag(match)
    return (
        <FlagList
            values={flags}
            selected={flags.find((value) => value.code === mine)}
            full={full}
            onChange={(value) => onPick(value.code)}
        />
    )
}

type PlayersProps = {
    match: Match
    onKick: (guest: string) => void
    onRename: (name: string) => Promise<boolean>
}

// Every seat by nation, with your name's field over it, then the seats the bots take at the start.
function Players({match, onKick, onRename}: PlayersProps) {
    const yourName = match.seats.find((seat) => seat.index === match.you)?.name
    const empty = freeSeats(match)
    return (
        <>
            {yourName !== undefined && <NameField key={yourName} current={yourName} onSave={onRename}/>}
            <ul className="players" aria-label="Players">
                {players(match).map((seat) => <PlayerRow key={seat.index} match={match} seat={seat} onKick={onKick}/>)}
                {Array.from({length: empty}, (_, i) => (
                    <li key={`empty-${i}`} className="player player-empty">
                        <span className="player-icon"><BotIcon size={16}/></span>
                        <span className="player-name">bot</span>
                    </li>
                ))}
            </ul>
        </>
    )
}

function PlayerRow({match, seat, onKick}: {match: Match, seat: Seat, onKick: (guest: string) => void}) {
    const flag = match.nations.find((nation) => nation.index === seat.nation)?.flag
    const yours = seat.index === match.you
    return (
        <li className={`player panel-box${yours ? " nation-yours" : ""}`}>
            {flag === undefined
                ? <span className="player-icon"/>
                : <span className="player-icon" role="img" aria-label={countryName(flag)} title={countryName(flag)}><CountryFlag code={flag}/></span>}
            <span className="player-name">{seat.name}</span>
            {seat.owner && <span className="player-crown" role="img" aria-label="Owner" title="Owner"><CrownIcon size={15}/></span>}
            {seat.bot && <span className="player-bot"><BotIcon size={15}/>bot</span>}
            {match.owner && !seat.bot && !yours && <KickSeat name={seat.name} onKick={() => onKick(seat.guest)}/>}
        </li>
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
