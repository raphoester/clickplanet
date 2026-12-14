import {useEffect, useLayoutEffect, useRef, useState} from "react"
import {CheckIcon, CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import {isOpen, type Lobby, type LobbyPlayer} from "../../backends/lobbies.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import LevelChip from "../level/LevelChip.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import {nameOf} from "../nameplates/nameplate.ts"
import {useNameplate} from "../nameplates/nameplatesStore.ts"
import type {PlaySound} from "../sound/soundPlayer.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {flashKey, useLobbies} from "./lobbiesStore.ts"
import {regionName} from "./lobbyDoor.ts"
import {teamsOf} from "./lobbyTeams.ts"
import "./ClashRoom.css"

export type RoomProps = {
    lobby: Lobby
    ground?: BoardGround
    accountId?: string
    play?: PlaySound
    onReady: () => void
    onBet: () => void
    onLeave: () => void
    onKick: (accountId: string) => void
    onLock: () => void
}

// How long a changed bet flashes its slot.
export const FLASH_MS = 1_600
// The pot counts up to a new total in this long.
const COUNT_MS = 700
// At most this many tiles fly from a slot to the pot for one bet.
const MOST_FLYING = 6

// The room as a stake screen: the pot on top, the countries facing each other across a VS, each player a slot.
export function Room({lobby, ground, accountId, play, onReady, onBet, onLeave, onKick, onLock}: RoomProps) {
    const me = lobby.players.find((player) => player.accountId === accountId)
    const organising = lobby.organiser === accountId
    const open = isOpen(lobby)
    const [first, ...others] = teamsOf(lobby, me?.country)
    const allReady = lobby.players.length > 0 && lobby.players.every((player) => player.ready)
    const full = first !== undefined && others.length >= 1 && [first, ...others].every((team) => team.players.length === lobby.teamSize)
    const set = allReady && full && open
    const short = useLobbies((state) => accountId === undefined ? undefined : state.shorts[flashKey(lobby.id, accountId)])
    const stop = useLobbies((state) => state.stops[lobby.id])
    const pot = lobby.players.reduce((sum, player) => sum + player.bet.count, 0)
    const room = useRef<HTMLDivElement>(null)
    const potRef = useRef<HTMLParagraphElement>(null)

    useRoomSounds(lobby, set, play)
    useTileFlights(lobby, room, potRef)

    const side = (team: typeof first | undefined, at: "home" | "away") => <Side key={team?.country ?? at}
                                                                                 lobby={lobby}
                                                                                 country={team?.country}
                                                                                 players={team?.players ?? []}
                                                                                 at={at}
                                                                                 accountId={accountId}
                                                                                 onKick={organising && open ? onKick : undefined}/>

    return <div ref={room} className={set ? "clash-room clash-room--set" : "clash-room"}>
        <header className="clash-pot">
            <h3 className="clash-pot-region display">{regionName(ground, lobby.board, lobby.province) ?? t("lobbies.name")}</h3>
            <Pot count={pot} potRef={potRef}/>
            <p className="clash-pot-label">{t("lobbies.potLabel", {count: pot})}</p>
            {lobby.phase === "locking" && <p className="clash-note" role="status">{t("lobbies.locking")}</p>}
            {(lobby.phase === "reopening" || lobby.phase === "cancelling") &&
                <p className="clash-note" role="status">{t("lobbies.givingBack")}</p>}
        </header>
        {stop === "mapBusy" && (open || lobby.phase === "reopening") &&
            <p className="clash-short panel-box" role="status">{t("lobbies.mapBusy")}</p>}
        {me?.short && short && <p className="clash-short panel-box" role="status">
            {t("lobbies.shortHeld", {held: translator().number(short.held), count: short.count})}
        </p>}
        <div className="clash-sides">
            {side(first, "home")}
            <span className="clash-vs display" aria-hidden="true">{t("lobbies.versus")}</span>
            <div className="clash-away">
                {others.length > 0 ? others.map((team) => side(team, "away")) : side(undefined, "away")}
            </div>
        </div>
        {open && me && <div className="clash-actions">
            <button type="button"
                    className={me.ready ? "button display lobby-ready lobby-ready--on" : "button button-action display lobby-ready"}
                    aria-pressed={me.ready}
                    onClick={me.ready ? undefined : onReady}>
                {me.ready && <CheckIcon/>}
                {t("lobbies.ready")}
            </button>
            <button type="button" className="button button-secondary" onClick={onBet}>{t("lobbies.changeBet")}</button>
            {organising && <button type="button"
                                   className={set ? "button button-gold display clash-start clash-start--set" : "button button-gold display clash-start"}
                                   disabled={!set}
                                   onClick={onLock}>
                {t("lobbies.start")}
            </button>}
            <button type="button" className="button button-mini clash-leave" onClick={onLeave}>{t("lobbies.leave")}</button>
        </div>}
    </div>
}

type SideProps = {
    lobby: Lobby
    country: string | undefined
    players: LobbyPlayer[]
    at: "home" | "away"
    accountId?: string
    onKick?: (accountId: string) => void
}

// One country's column: its flag and name, its players, its empty seats. A side with no country yet waits for one.
function Side({lobby, country, players, at, accountId, onKick}: SideProps) {
    return <section className={`clash-side clash-side--${at}`}>
        <h4 className="clash-side-head">
            {country ? <CountryFlag code={country}/> : <span className="clash-side-unknown" aria-hidden="true">?</span>}
            <span className="clash-side-name display">{country ? translator().country(country) : t("lobbies.rival")}</span>
        </h4>
        <ul className="clash-slots">
            {players.map((player) => <Slot key={player.accountId}
                                           lobby={lobby}
                                           player={player}
                                           mine={player.accountId === accountId}
                                           onKick={onKick && player.accountId !== accountId ? onKick : undefined}/>)}
            {Array.from({length: Math.max(0, lobby.teamSize - players.length)}, (_, i) =>
                <li key={`empty-${i}`} className="clash-slot clash-slot--empty">
                    <span className="clash-slot-name">{t("lobbies.emptySeat")}</span>
                </li>)}
        </ul>
    </section>
}

function Slot({lobby, player, mine, onKick}: {lobby: Lobby, player: LobbyPlayer, mine: boolean, onKick?: (accountId: string) => void}) {
    const flashed = useLobbies((state) => state.flashes[flashKey(lobby.id, player.accountId)])
    const flashing = useFlashing(flashed)
    const name = nameOf(useNameplate(player.accountId))
    const classes = ["clash-slot", mine && "clash-slot--mine", player.ready && "clash-slot--ready", flashing && "clash-slot--flash",
        player.short && "clash-slot--short"]

    return <li className={classes.filter(Boolean).join(" ")} data-account={player.accountId}>
        <span className="clash-slot-light"
              role="img"
              aria-label={player.ready ? t("lobbies.ready") : undefined}
              aria-hidden={player.ready ? undefined : true}/>
        <span className="clash-slot-who">
            {player.accountId === lobby.organiser && <CrownIcon/>}
            <PlayerName accountId={player.accountId} className="clash-slot-name"/>
        </span>
        <span className="clash-slot-meta">
            {player.level !== undefined && <LevelChip level={player.level}/>}
            <span className="chip clash-slot-bet"><span className="clash-tile" aria-hidden="true"/>{translator().number(player.bet.count)}</span>
        </span>
        {player.short && <span className="chip chip-loss clash-slot-short">{t("lobbies.short")}</span>}
        {onKick && <button type="button" className="icon-button clash-kick" aria-label={t("lobbies.kick", {player: name})}
                           onClick={() => onKick(player.accountId)}><CloseIcon/></button>}
    </li>
}

// The pot's number counts to a new total and shakes, as the quiz's countdown is drawn: text and a transform.
function Pot({count, potRef}: {count: number, potRef: React.RefObject<HTMLParagraphElement>}) {
    const [shown, setShown] = useState(count)
    const [shakes, setShakes] = useState(0)
    const from = useRef(count)
    useEffect(() => {
        const start = from.current
        if (start === count) return
        from.current = count
        setShakes((was) => was + 1)
        if (window.matchMedia?.("(prefers-reduced-motion: reduce)").matches) {
            setShown(count)
            return
        }
        const began = performance.now()
        let frame = 0
        const step = (now: number) => {
            const done = Math.min(1, (now - began) / COUNT_MS)
            setShown(Math.round(start + (count - start) * (1 - (1 - done) ** 3)))
            if (done < 1) frame = requestAnimationFrame(step)
        }
        frame = requestAnimationFrame(step)
        return () => cancelAnimationFrame(frame)
    }, [count])

    return <p ref={potRef} className="clash-pot-count display" key={shakes} data-shake={shakes > 0 ? "" : undefined}>
        <span className="clash-tile clash-tile--big" aria-hidden="true"/>
        {translator().number(shown)}
    </p>
}

// A bet that grew sends its tiles flying from its slot to the pot: DOM squares that move by transform alone.
function useTileFlights(lobby: Lobby, room: React.RefObject<HTMLDivElement>, pot: React.RefObject<HTMLParagraphElement>) {
    const bets = useRef<Map<string, number>>()
    useLayoutEffect(() => {
        const was = bets.current
        bets.current = new Map(lobby.players.map((player) => [player.accountId, player.bet.count]))
        if (!was || !room.current || !pot.current) return
        if (window.matchMedia?.("(prefers-reduced-motion: reduce)").matches) return
        const to = pot.current.getBoundingClientRect()
        for (const player of lobby.players) {
            const grew = player.bet.count - (was.get(player.accountId) ?? 0)
            if (grew <= 0) continue
            const slot = room.current.querySelector(`[data-account="${CSS.escape(player.accountId)}"]`)
            if (!slot) continue
            const from = slot.getBoundingClientRect()
            for (let i = 0; i < Math.min(MOST_FLYING, grew); i++) {
                const tile = document.createElement("span")
                tile.className = "clash-tile clash-tile--flying"
                tile.style.left = `${from.left + from.width / 2}px`
                tile.style.top = `${from.top + from.height / 2}px`
                document.body.append(tile)
                const dx = to.left + to.width / 2 - (from.left + from.width / 2)
                const dy = to.top + to.height / 2 - (from.top + from.height / 2)
                const spread = (i - MOST_FLYING / 2) * 6
                tile.animate([
                    {transform: `translate(${spread}px, 0) scale(1)`, opacity: 1},
                    {transform: `translate(${dx * 0.5 + spread}px, ${dy * 0.5 - 40}px) scale(1.3)`, opacity: 1, offset: 0.5},
                    {transform: `translate(${dx}px, ${dy}px) scale(0.6)`, opacity: 0.2},
                ], {duration: 600, delay: i * 60, easing: "ease-in", fill: "both"}).finished.finally(() => tile.remove())
            }
        }
    }, [lobby, room, pot])
}

// Short sounds for the room's moments: a player sat down, a bet changed, a player is ready, everyone is.
function useRoomSounds(lobby: Lobby, set: boolean, play: PlaySound | undefined) {
    const was = useRef<{players: number, ready: number, bets: string, set: boolean}>()
    useEffect(() => {
        const now = {
            players: lobby.players.length,
            ready: lobby.players.filter((player) => player.ready).length,
            bets: lobby.players.map((player) => `${player.accountId}:${player.bet.count}`).join(),
            set,
        }
        const before = was.current
        was.current = now
        if (!before || !play) return
        if (now.set && !before.set) play("clashAllReady")
        else if (now.ready > before.ready) play("clashReady")
        else if (now.players > before.players) play("clashJoin")
        else if (now.bets !== before.bets) play("clashBet")
    }, [lobby, set, play])
}

function useFlashing(at: number | undefined): boolean {
    const [now, setNow] = useState(() => Date.now())
    useEffect(() => {
        if (at === undefined) return
        setNow(Date.now())
        const left = at + FLASH_MS - Date.now()
        if (left <= 0) return
        const timer = window.setTimeout(() => setNow(Date.now()), left)
        return () => window.clearTimeout(timer)
    }, [at])
    return at !== undefined && now - at < FLASH_MS
}
