import {type RefObject, useId, useMemo, useRef, useState} from "react"
import {useEdge} from "@clickplanet/ui/useEdge.ts"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import HoldButton from "@clickplanet/ui/HoldButton.tsx"
import {BotIcon, CloseIcon, CopyIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import Modal from "@clickplanet/ui/Modal.tsx"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import SelectWithSearch from "@clickplanet/ui/SelectWithSearch.tsx"
import Tabs, {TabPanel} from "@clickplanet/ui/Tabs.tsx"
import type {Value} from "@clickplanet/ui/visibleOptions.ts"
import {clockOf, secondsLeft} from "../../domain/clock.ts"
import {fullCountryName} from "../../domain/countries.ts"
import type {Match, Seat} from "../../domain/match.ts"
import {isValidName, MAX_INPUT_LENGTH, nameOf} from "../../domain/names.ts"
import {freeSeats} from "../../domain/roomSettings.ts"
import type {RoomSettingsView} from "./useRoomSettings.ts"
import {hasSeat, nationPicks, players, roomLink, yourFlag} from "../../domain/rooms.ts"
import {RoomSettings, StartNow} from "../components/RoomSettings.tsx"
import {NoteLine} from "../NoteLine.tsx"
import {useWide} from "../useWide.ts"
import "./Room.css"

export type RoomProps = {
    match: Match
    flagNote?: string
    linkNote?: string
    // A refusal of the owner's timer.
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
    // The owner's view of the settings, each pick shown at once.
    settings?: RoomSettingsView
    // The owner's Settings tab is open, on a phone.
    hosting: boolean
    onHost: (shown: boolean) => void
}

// The lobby: on a wide screen the link over the chat on the left, the countdown and the nation pick over the globe,
// the players and the settings on the right. On a phone one panel at the bottom, the owner's settings in a tab.
export function Room(props: RoomProps) {
    const {match, now} = props
    const wide = useWide()
    const tabsId = useId()
    const choice = useRef<HTMLDivElement>(null)
    const copy = useRef<HTMLButtonElement>(null)
    const leaving = useRef<HTMLButtonElement>(null)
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
                <div className="room-line">{fullCountryName(props.wanted)} is full here. Pick another flag.</div>
            )}
            <div className="lobby-choice" ref={choice}>
                <NationPick match={match} onPick={pick}/>
                {listing && <FlagChoice match={match} flags={props.flags} wanted={props.wanted} onPick={pick}/>}
            </div>
            <NoteLine text={props.flagNote} anchor={choice}/>
        </>
    )
    const flagButton = !unseated && (
        <button className="button button-secondary" onClick={() => setPicking((before) => !before)}>Change flag</button>
    )
    const leaveButton = <button className="button button-secondary" ref={leaving} onClick={props.onLeave}>Leave</button>
    const roster = <Players match={match} onKick={props.onKick} onRename={props.onRename}/>
    const settings = (
        <RoomSettings
            match={match}
            note={props.roomNote}
            onStop={props.onStop}
            onRestart={props.onRestart}
            view={props.settings}
        />
    )
    const start = <StartNow match={match} note={props.startNote} onStartNow={props.onStartNow}/>
    const hosts = match.owner && match.offer !== undefined

    if (wide) {
        return (
            <div className="lobby lobby-wide">
                <RoomLink match={match} note={props.linkNote} copy={copy} onCopy={props.onCopyLink}/>
                {count}
                <div className="lobby-pick panel">
                    {choosing}
                    <div className="room-actions">
                        {flagButton}
                        {hosts && start}
                        {leaveButton}
                    </div>
                    <NoteLine text={props.leaveNote} anchor={leaving}/>
                </div>
                <div className="lobby-right">
                    <div className="lobby-players panel"><ScrollArea className="lobby-scroll">{roster}</ScrollArea></div>
                    <div className="lobby-settings panel"><ScrollArea className="lobby-scroll">{settings}</ScrollArea></div>
                </div>
            </div>
        )
    }

    const hosting = hosts && props.hosting
    const phonePlayers = <>{choosing}{!listing && roster}</>
    return (
        <div className="lobby lobby-phone">
            {count}
            <div className="lobby-sheet panel" ref={setSheet}>
                {hosts && (
                    <Tabs
                        label="Room"
                        id={tabsId}
                        tabs={ROOM_TABS}
                        picked={hosting ? "settings" : "players"}
                        onPick={(tab) => props.onHost(tab === "settings")}
                    />
                )}
                {hosts
                    ? <TabPanel id={tabsId} picked={hosting ? "settings" : "players"} className="lobby-tab">{hosting ? <>{settings}{start}</> : phonePlayers}</TabPanel>
                    : phonePlayers}
                <div className="room-actions">
                    {!hosting && flagButton}
                    <button className="button button-secondary" ref={copy} onClick={props.onCopyLink}>Copy link</button>
                    {leaveButton}
                </div>
                <NoteLine text={props.linkNote} anchor={copy}/>
                <NoteLine text={props.leaveNote} anchor={leaving}/>
            </div>
        </div>
    )
}

const ROOM_TABS = [{value: "players", label: "Players"}, {value: "settings", label: "Settings"}] as const

type RoomLinkProps = {match: Match, note?: string, copy: RefObject<HTMLButtonElement>, onCopy: () => void}

function RoomLink({match, note, copy, onCopy}: RoomLinkProps) {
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
            <button className="button button-secondary lobby-link-copy" ref={copy} onClick={onCopy}>
                <CopyIcon size={16}/>Copy
            </button>
            <NoteLine text={note} anchor={copy}/>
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
                        aria-label={fullCountryName(pick.flag)}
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

const PICKER_LABELS = {search: "Search a country", country: "Country"}

type FlagChoiceProps = {match: Match, flags: Value[], wanted?: string, onPick: (flag: string) => void}

function FlagChoice({match, flags, wanted, onPick}: FlagChoiceProps) {
    const full = useMemo(
        () => new Set(flags.filter((value) => !hasSeat(match, value.code)).map((value) => value.code)),
        [flags, match],
    )
    const mine = match.you === undefined ? wanted : yourFlag(match)
    return (
        <div className="flag-choice">
            <SelectWithSearch
                values={flags}
                selected={flags.find((value) => value.code === mine)}
                disabled={full}
                note={(value) => full.has(value.code) && "Full"}
                labels={PICKER_LABELS}
                locale="en"
                onChange={(value) => onPick(value.code)}
            />
        </div>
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
                : <span className="player-icon" role="img" aria-label={fullCountryName(flag)} title={fullCountryName(flag)}><CountryFlag code={flag}/></span>}
            <span className="player-name">{seat.name}</span>
            {seat.owner && <span className="player-crown ink-drop" role="img" aria-label="Owner" title="Owner"><CrownIcon size={15}/><CrownIcon size={15}/></span>}
            {seat.bot && <span className="player-bot"><BotIcon size={15}/>bot</span>}
            {match.owner && !seat.bot && !yours && <KickSeat name={seat.name} onKick={() => onKick(seat.guest)}/>}
        </li>
    )
}

export const KICK_HOLD_MS = 1_000

// The owner's kick of a seat in the lobby: ClickPlanet's window with its button to hold, so a slip kicks nobody.
function KickSeat({name, onKick}: {name: string, onKick: () => void}) {
    const [asking, setAsking] = useState(false)
    return (
        <>
            <button type="button"
                    className="button button-mini button-secondary seat-kick"
                    aria-label={`Kick ${name} from the room`}
                    onClick={() => setAsking(true)}>
                <CloseIcon size={14}/>
            </button>
            {asking && (
                <Modal
                    title={`Kick ${name}?`}
                    closeLabel="Keep them"
                    onClose={() => setAsking(false)}
                    footer={<HoldButton label="Hold to kick" holdMs={KICK_HOLD_MS} onHeld={() => {
                        setAsking(false)
                        onKick()
                    }}/>}
                >
                    <p>They leave the room and cannot come back to it.</p>
                </Modal>
            )}
        </>
    )
}

// The guest's name, prefilled with the one its seat shows. Enter and the button save it alike: a name the rules or the
// server refuse says so under the field.
function NameField({current, onSave}: {current: string, onSave: (name: string) => Promise<boolean>}) {
    const [draft, setDraft] = useState(current)
    const [refused, setRefused] = useState(false)
    const field = useRef<HTMLInputElement>(null)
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
                    ref={field}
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
                <button type="submit" className="button button-secondary" disabled={!changed}>Save</button>
            </div>
            <NoteLine text={refused ? "Pick another name" : undefined} anchor={field}/>
        </form>
    )
}
