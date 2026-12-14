import {useEffect, useMemo, useState} from "react"
import {useShallow} from "zustand/react/shallow"
import {CheckIcon, CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import {type Bet, isOpen, type LobbiesBackend, type Lobby, type LobbyPlayer, LobbyRefused} from "../../backends/lobbies.ts"
import {organisableRegions, type Region, regionCentre} from "../../domain/lobbyBets.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import {nameOf} from "../nameplates/nameplate.ts"
import {useNameplate} from "../nameplates/nameplatesStore.ts"
import type {BoardGround} from "../viewer/globe.ts"
import BetPicker from "./BetPicker.tsx"
import {Delta} from "./LobbyStakes.tsx"
import {type BattleResult, flashKey, myLobby, openLobbies, useLobbies} from "./lobbiesStore.ts"
import {regionName, useLobbyDoor} from "./lobbyDoor.ts"
import {teamsOf} from "./lobbyTeams.ts"
import {useLoaded} from "./useLoaded.ts"
import "./Lobbies.css"

export type LobbiesPlaceProps = {
    backend: Promise<LobbiesBackend>
    accountId?: string
    // The flag the player plays for: its seat's country.
    country: string
    level?: number
    // The battle's region, shown on the globe once the player is done with its end.
    onRegion: (tile: number) => void
}

// How long a changed bet flashes in the room.
const FLASH_MS = 1_600

export default function LobbiesPlace(props: LobbiesPlaceProps) {
    const backend = useLoaded(props.backend)
    const ground = useLobbyDoor((door) => door.ground)()
    const rules = useLobbies((state) => state.rules)
    const mine = useLobbies(myLobby)
    const refused = useLobbies((state) => state.refused)
    const creating = useLobbyDoor((door) => door.draft !== undefined)

    if (!backend || !rules) return null

    const act = (call: () => Promise<unknown>) => {
        useLobbies.getState().refuse(undefined)
        return call().then(() => true, (e: unknown) => {
            if (e instanceof LobbyRefused) useLobbies.getState().refuse(e.reason)
            else console.error("the lobbies did not answer", e)
            return false
        })
    }
    // A change the stream may tell late: the caller's lobby is read again at once.
    const reread = () => backend.mine().then(useLobbies.getState().setMine, (e: unknown) => console.error("could not read the lobby", e))

    return <div className="lobbies">
        {refused && <p className="lobbies-refused panel-box" role="alert">
            <span>{t(`lobbies.refused.${refused}`)}</span>
            <button type="button" className="icon-button" aria-label={t("common.close")}
                    onClick={() => useLobbies.getState().refuse(undefined)}><CloseIcon/></button>
        </p>}
        {mine
            ? <Seated {...props} lobby={mine} backend={backend} ground={ground} mostBet={rules.mostBet} act={act} reread={reread}/>
            : creating && ground
                ? <Create {...props} backend={backend} ground={ground} act={act} reread={reread} onBack={() => useLobbyDoor.getState().draw(undefined)}/>
                : <List {...props} backend={backend} ground={ground} act={act} reread={reread} onCreate={() => useLobbyDoor.getState().draw({seats: 1, count: 0})}/>}
    </div>
}

type Act = (call: () => Promise<unknown>) => Promise<boolean>

type Shared = Omit<LobbiesPlaceProps, "backend"> & {backend: LobbiesBackend, act: Act, reread: () => void}

function List({backend, ground, accountId, country, level, act, reread, onCreate}: Shared & {ground?: BoardGround, onCreate: () => void}) {
    const lobbies = useLobbies(useShallow(openLobbies))
    const rules = useLobbies((state) => state.rules)!
    const shown = useLobbyDoor((door) => door.shown)
    const regions = useRegions(backend, ground, level, accountId)
    const ordered = useMemo(() => shown === undefined ? lobbies : [
        ...lobbies.filter((lobby) => lobby.id === shown),
        ...lobbies.filter((lobby) => lobby.id !== shown),
    ], [lobbies, shown])

    return <>
        {regions && regions.length > 0 && <button type="button" className="button button-action display lobbies-open" onClick={onCreate}>
            {t("lobbies.open")}
        </button>}
        {ordered.length === 0
            ? <p className="lobbies-empty">{t("lobbies.empty")}</p>
            : <ul className="lobbies-list">
                {ordered.map((lobby) => <ListRow key={lobby.id}
                                                 lobby={lobby}
                                                 ground={ground}
                                                 country={country}
                                                 mostCountries={rules.mostCountries}
                                                 shown={lobby.id === shown}
                                                 onJoin={accountId === undefined ? undefined : () => {
                                                     void act(() => backend.join(lobby.id)).then((joined) => {
                                                         if (joined) reread()
                                                     })
                                                 }}/>)}
            </ul>}
    </>
}

function ListRow({lobby, ground, country, mostCountries, shown, onJoin}: {
    lobby: Lobby, ground?: BoardGround, country: string, mostCountries: number, shown: boolean, onJoin?: () => void
}) {
    const teams = teamsOf(lobby, country)
    const bet = lobby.players.reduce((sum, player) => sum + player.bet.count, 0)
    const own = teams.find((team) => team.country === country)
    const full = own ? own.players.length >= lobby.teamSize : teams.length >= mostCountries

    return <li className={shown ? "lobbies-row panel-box lobbies-row--shown" : "lobbies-row panel-box"}>
        <div className="lobbies-row-head">
            <span className="lobbies-region display">{regionName(ground, lobby.board, lobby.province) ?? t("lobbies.name")}</span>
            <span className="chip lobbies-bet">{t("lobbies.tilesBet", {count: bet})}</span>
        </div>
        <span className="lobbies-organiser">
            <CrownIcon/>
            <PlayerName accountId={lobby.organiser} className="lobbies-name"/>
        </span>
        <div className="lobbies-row-foot">
            <ul className="lobbies-teams">
                {teams.map((team) => <li key={team.country} className="lobbies-team-chip"
                                         aria-label={`${translator().country(team.country)} ${t("lobbies.seatsTaken", {taken: team.players.length, seats: lobby.teamSize})}`}>
                    <CountryFlag code={team.country}/>
                    <span aria-hidden="true">{t("lobbies.seatsTaken", {taken: team.players.length, seats: lobby.teamSize})}</span>
                </li>)}
            </ul>
            {full
                ? <span className="chip lobbies-full">{t("lobbies.full")}</span>
                : onJoin && <button type="button" className="button button-mini" onClick={onJoin}>{t("lobbies.join")}</button>}
        </div>
    </li>
}

function Create({backend, ground, level, accountId, act, reread, onBack}: Shared & {ground: BoardGround, onBack: () => void}) {
    const rules = useLobbies((state) => state.rules)!
    const regions = useRegions(backend, ground, level, accountId)
    // The form lives in the door: a phone turned sideways moves the place, and the form goes with it.
    const draft = useLobbyDoor((door) => door.draft) ?? {seats: 1, count: 0}
    const draw = (change: Partial<typeof draft>) => useLobbyDoor.getState().draw({...draft, ...change})
    const seats = draft.seats
    const [busy, setBusy] = useState(false)
    const region = regions?.find((r) => r.province === draft.province) ?? regions?.[0]
    const centre = useMemo(() => region && regionCentre(ground.positions, ground.province, region.province), [ground, region])

    if (!regions) return null
    if (!region || centre === undefined) return <>
        <p className="lobbies-empty">{t("lobbies.refused.mayNotOrganise")}</p>
        <button type="button" className="button button-secondary" onClick={onBack}>{t("common.back")}</button>
    </>

    return <div className="lobby-create">
        <label className="lobby-field">
            <span className="lobby-field-label">{t("lobbies.region")}</span>
            <select className="field" value={region.province} onChange={(e) => draw({province: Number(e.target.value), count: 0})}>
                {regions.map((r) => <option key={r.province} value={r.province}>
                    {`${regionName(ground, ground.board, r.province) ?? r.province} · ${t("lobbies.heldOf", {held: translator().number(r.held), tiles: translator().number(r.tiles)})}`}
                </option>)}
            </select>
        </label>
        <div className="lobby-field">
            <span className="lobby-field-label" id="lobby-seats">{t("lobbies.playersPerCountry")}</span>
            <div className="lobby-stepper" role="group" aria-labelledby="lobby-seats">
                <button type="button" className="icon-button" aria-label={t("lobbies.fewer")} disabled={seats <= 1}
                        onClick={() => draw({seats: seats - 1})}>−</button>
                <span className="lobby-stepper-value display" aria-live="polite">{translator().number(seats)}</span>
                <button type="button" className="icon-button" aria-label={t("lobbies.more")} disabled={seats >= rules.mostTeamSize}
                        onClick={() => draw({seats: seats + 1})}>+</button>
            </div>
        </div>
        <BetPicker key={region.province}
                   backend={backend}
                   ground={ground}
                   mostBet={rules.mostBet}
                   start={centre}
                   fixed
                   bet={{epicentre: centre, count: draft.count}}
                   action={t("lobbies.openIt")}
                   busy={busy}
                   onChange={(bet) => {
                       if (bet.count !== draft.count) draw({count: bet.count})
                   }}
                   onBet={(bet) => {
                       setBusy(true)
                       void act(() => backend.create(region.province, seats, bet.count)).then((made) => {
                           setBusy(false)
                           if (!made) return
                           useLobbyDoor.getState().draw(undefined)
                           reread()
                       })
                   }}/>
        <button type="button" className="button button-secondary" onClick={onBack}>{t("common.back")}</button>
    </div>
}

function Seated({lobby, backend, ground, accountId, mostBet, act, reread, onRegion}: Shared & {lobby: Lobby, ground?: BoardGround, mostBet: number}) {
    const result = useLobbies((state) => state.results[lobby.id])
    const closed = useLobbies((state) => state.closed[lobby.id])
    const [betting, setBetting] = useState(false)
    const [busy, setBusy] = useState(false)
    const done = () => {
        useLobbies.getState().dismiss()
        onRegion(lobby.centre)
    }

    if (result) return <Result lobby={lobby} result={result} ground={ground} accountId={accountId} onDone={done}/>
    // A closed room says why, then gives the list back.
    if (closed) return <div className="lobby-note-card panel-box" role="status">
        <p className="lobby-room-region display">{regionName(ground, lobby.board, lobby.province) ?? t("lobbies.name")}</p>
        <p>{t(`lobbies.cancelled.${closed}`)}</p>
        <button type="button" className="button button-action" onClick={() => useLobbies.getState().dismiss()}>{t("common.ok")}</button>
    </div>
    if (lobby.phase === "locked" && lobby.startsAt !== undefined) return <Count lobby={lobby} ground={ground}/>
    if (lobby.phase === "playing" || lobby.phase === "settling") return <div className="lobby-note-card panel-box" role="status">
        <p className="display">{t(lobby.phase === "playing" ? "lobbies.fighting" : "lobbies.settling")}</p>
    </div>

    const me = lobby.players.find((player) => player.accountId === accountId)
    const organising = lobby.organiser === accountId
    if (betting && ground && ground.board === lobby.board && me && isOpen(lobby)) return <BetPicker
        backend={backend}
        ground={ground}
        mostBet={mostBet}
        start={organising ? lobby.centre : me.bet.epicentre || lobby.centre}
        fixed={organising}
        bet={me.bet}
        action={t("lobbies.placeBet")}
        busy={busy}
        onBet={(bet: Bet) => {
            setBusy(true)
            void act(() => backend.setBet(lobby.id, bet)).then((placed) => {
                setBusy(false)
                if (placed) setBetting(false)
            })
        }}/>

    return <Room lobby={lobby}
                 ground={ground}
                 accountId={accountId}
                 onReady={() => void act(() => backend.markReady(lobby.id))}
                 onBet={() => setBetting(true)}
                 onLeave={() => void act(() => backend.leave(lobby.id)).then((left) => {
                     if (left) reread()
                 })}
                 onKick={(player) => void act(() => backend.kick(lobby.id, player))}
                 onLock={() => void act(() => backend.lock(lobby.id))}/>
}

type RoomProps = {
    lobby: Lobby
    ground?: BoardGround
    accountId?: string
    onReady: () => void
    onBet: () => void
    onLeave: () => void
    onKick: (accountId: string) => void
    onLock: () => void
}

export function Room({lobby, ground, accountId, onReady, onBet, onLeave, onKick, onLock}: RoomProps) {
    const me = lobby.players.find((player) => player.accountId === accountId)
    const organising = lobby.organiser === accountId
    const open = isOpen(lobby)
    const teams = teamsOf(lobby, me?.country)
    const allReady = lobby.players.length > 0 && lobby.players.every((player) => player.ready)
    const full = teams.length >= 2 && teams.every((team) => team.players.length === lobby.teamSize)
    const short = useLobbies((state) => accountId === undefined ? undefined : state.shorts[flashKey(lobby.id, accountId)])
    const stop = useLobbies((state) => state.stops[lobby.id])

    return <div className="lobby-room">
        <div className="lobby-room-head">
            <h3 className="lobby-room-region display">{regionName(ground, lobby.board, lobby.province) ?? t("lobbies.name")}</h3>
            {lobby.phase === "locking" && <p className="lobby-room-phase" role="status">{t("lobbies.locking")}</p>}
            {(lobby.phase === "reopening" || lobby.phase === "cancelling") &&
                <p className="lobby-room-phase" role="status">{t("lobbies.givingBack")}</p>}
        </div>
        {stop === "mapBusy" && (open || lobby.phase === "reopening") &&
            <p className="lobby-room-short panel-box" role="status">{t("lobbies.mapBusy")}</p>}
        {me?.short && short && <p className="lobby-room-short panel-box" role="status">
            {t("lobbies.shortHeld", {held: translator().number(short.held), count: short.count})}
        </p>}
        {teams.map((team) => <section key={team.country} className="lobby-team">
            <h4 className="lobby-team-head">
                <CountryFlag code={team.country}/>
                <span className="lobby-team-name">{translator().country(team.country)}</span>
                <span className="lobby-team-seats">{t("lobbies.seatsTaken", {taken: team.players.length, seats: lobby.teamSize})}</span>
            </h4>
            <ul className="lobby-seats">
                {team.players.map((player) => <Seat key={player.accountId}
                                                    lobby={lobby}
                                                    player={player}
                                                    mine={player.accountId === accountId}
                                                    onKick={organising && open && player.accountId !== accountId ? onKick : undefined}/>)}
                {Array.from({length: Math.max(0, lobby.teamSize - team.players.length)}, (_, i) =>
                    <li key={`empty-${i}`} className="lobby-seat lobby-seat--empty">{t("lobbies.emptySeat")}</li>)}
            </ul>
        </section>)}
        {open && me && <div className="lobby-actions">
            <button type="button"
                    className={me.ready ? "button display lobby-ready lobby-ready--on" : "button button-action display lobby-ready"}
                    aria-pressed={me.ready}
                    onClick={me.ready ? undefined : onReady}>
                {me.ready && <CheckIcon/>}
                {t("lobbies.ready")}
            </button>
            <button type="button" className="button button-secondary" onClick={onBet}>{t("lobbies.changeBet")}</button>
            {organising && <button type="button" className="button button-gold display" disabled={!allReady || !full} onClick={onLock}>
                {t("lobbies.start")}
            </button>}
            <button type="button" className="button button-mini lobby-leave" onClick={onLeave}>{t("lobbies.leave")}</button>
        </div>}
    </div>
}

function Seat({lobby, player, mine, onKick}: {lobby: Lobby, player: LobbyPlayer, mine: boolean, onKick?: (accountId: string) => void}) {
    const flashed = useLobbies((state) => state.flashes[flashKey(lobby.id, player.accountId)])
    const flashing = useFlashing(flashed)
    const name = nameOf(useNameplate(player.accountId))
    const classes = ["lobby-seat", mine && "lobby-seat--mine", flashing && "lobby-seat--flash", player.short && "lobby-seat--short"]

    return <li className={classes.filter(Boolean).join(" ")}>
        <PlayerName accountId={player.accountId} className="lobby-seat-name"/>
        {player.accountId === lobby.organiser && <CrownIcon/>}
        <span className="lobby-seat-bet">{t("lobbies.tilesBet", {count: player.bet.count})}</span>
        {player.short && <span className="chip chip-loss lobby-seat-short">{t("lobbies.short")}</span>}
        <span className={player.ready ? "lobby-seat-ready lobby-seat-ready--on" : "lobby-seat-ready"}
              role="img"
              aria-label={player.ready ? t("lobbies.ready") : undefined}
              aria-hidden={player.ready ? undefined : true}>
            <CheckIcon/>
        </span>
        {onKick && <button type="button" className="icon-button lobby-kick" aria-label={t("lobbies.kick", {player: name})}
                           onClick={() => onKick(player.accountId)}><CloseIcon/></button>}
    </li>
}

function Count({lobby, ground}: {lobby: Lobby, ground?: BoardGround}) {
    const [now, setNow] = useState(() => Date.now())
    useEffect(() => {
        const timer = window.setInterval(() => setNow(Date.now()), 250)
        return () => window.clearInterval(timer)
    }, [])
    const seconds = Math.max(0, Math.ceil(((lobby.startsAt ?? now) - now) / 1000))

    return <div className="lobby-count-card panel-box" role="status">
        <p className="lobby-room-region display">{regionName(ground, lobby.board, lobby.province) ?? t("lobbies.name")}</p>
        <p className="lobby-count-label">{t("lobbies.startsIn")}</p>
        <p className="lobby-count-seconds display" key={seconds}>{translator().number(seconds)}</p>
    </div>
}

export function Result({lobby, result, ground, accountId, onDone}: {
    lobby: Lobby, result: BattleResult, ground?: BoardGround, accountId?: string, onDone: () => void
}) {
    const mine = result.outcomes.find((outcome) => outcome.accountId === accountId)
    const country = lobby.players.find((player) => player.accountId === accountId)?.country
    const won = country !== undefined && result.ranking[0] === country
    const outcomes = new Map(result.outcomes.map((outcome) => [outcome.accountId, outcome]))

    return <div className="lobby-result">
        <h3 className={won ? "lobby-result-head lobby-result-head--won display" : "lobby-result-head display"}>
            {t(won ? "lobbies.won" : "lobbies.lost")}
        </h3>
        <p className="lobby-room-region">{regionName(ground, lobby.board, lobby.province) ?? t("lobbies.name")}</p>
        {mine && <p className="lobby-result-mine">
            <Delta won={mine.won} lost={mine.lost}/>
        </p>}
        <ol className="lobby-result-list">
            {result.ranking.map((team, i) => <li key={team}
                                                 className={team === country ? "lobby-result-team panel-box lobby-result-team--mine" : "lobby-result-team panel-box"}
                                                 aria-current={team === country ? "true" : undefined}>
                <h4 className="lobby-team-head">
                    <span className="lobby-result-rank display">{translator().number(i + 1)}</span>
                    <CountryFlag code={team}/>
                    <span className="lobby-team-name">{translator().country(team)}</span>
                </h4>
                <ul className="lobby-result-players">
                    {lobby.players.filter((player) => player.country === team).map((player) => {
                        const outcome = outcomes.get(player.accountId)
                        return <li key={player.accountId}>
                            <PlayerName accountId={player.accountId} className="lobby-seat-name"/>
                            {outcome && <Delta won={outcome.won} lost={outcome.lost}/>}
                        </li>
                    })}
                </ul>
            </li>)}
        </ol>
        <button type="button" className="button button-action display" onClick={onDone}>{t("common.ok")}</button>
    </div>
}

// The regions the player may open a battle over, from the tiles it holds now: undefined until read.
function useRegions(backend: LobbiesBackend, ground: BoardGround | undefined, level: number | undefined, accountId: string | undefined): Region[] | undefined {
    const rules = useLobbies((state) => state.rules)
    const [regions, setRegions] = useState<Region[]>()
    const eligible = rules !== undefined && ground !== undefined && accountId !== undefined && (level ?? 0) >= rules.organiserLevel
    useEffect(() => {
        if (!eligible || !rules || !ground) {
            setRegions([])
            return
        }
        let stopped = false
        backend.heldTiles(1).then((held) => {
            if (stopped) return
            setRegions(held.board === ground.board ? organisableRegions(held.tiles, ground, rules, level ?? 0) : [])
        }, (e: unknown) => {
            console.error("could not read the tiles held", e)
            if (!stopped) setRegions([])
        })
        return () => {
            stopped = true
        }
    }, [backend, eligible, ground, rules, level])
    return regions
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
