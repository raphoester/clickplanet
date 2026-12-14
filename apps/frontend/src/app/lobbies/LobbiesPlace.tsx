import {type ComponentType, lazy, Suspense, useEffect, useMemo, useState} from "react"
import {CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import {useShallow} from "zustand/react/shallow"
import {type Bet, isOpen, type LobbiesBackend, type Lobby, LobbyRefused} from "../../backends/lobbies.ts"
import {organisableRegions, type Region, regionCentre} from "../../domain/lobbyBets.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import type {BoardGround} from "../viewer/globe.ts"
import BetPicker from "./BetPicker.tsx"
import {Delta} from "./LobbyStakes.tsx"
import {Room} from "./ClashRoom.tsx"
import type {PlaySound} from "../sound/soundPlayer.ts"
import {type BattleResult, myLobby, openLobbies, useLobbies} from "./lobbiesStore.ts"
import {regionName, useLobbyDoor} from "./lobbyDoor.ts"
import {teamsOf} from "./lobbyTeams.ts"
import {useLoaded} from "./useLoaded.ts"
import {marked} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import type {ClashModeCardProps} from "./ClashModeCard.tsx"
import "./Lobbies.css"

export type LobbiesPlaceProps = {
    backend: Promise<LobbiesBackend>
    accountId?: string
    // The flag the player plays for: its seat's country.
    country: string
    level?: number
    play?: PlaySound
    // The battle's region, shown on the globe once the player is done with its end.
    onRegion: (tile: number) => void
}

export default function LobbiesPlace(props: LobbiesPlaceProps) {
    const backend = useLoaded(props.backend)
    const ground = useLobbyDoor((door) => door.ground)()
    const rules = useLobbies((state) => state.rules)
    const mine = useLobbies(myLobby)
    const refused = useLobbies((state) => state.refused)
    const creating = useLobbyDoor((door) => door.draft !== undefined)
    const [asked, setAsked] = useState(false)
    const unseen = useGuides((guides) => guides.known && !marked(guides.marks, "clash", MODE_CARD))

    if (!backend || !rules) return null
    const moding = asked || (unseen && !mine)
    const closeMode = () => {
        setAsked(false)
        if (unseen) useGuides.getState().mark("clash", MODE_CARD)
    }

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
        {moding && <Suspense fallback={null}><ClashModeCard onClose={closeMode}/></Suspense>}
        {refused && <p className="lobbies-refused panel-box" role="alert">
            <span>{t(`lobbies.refused.${refused}`)}</span>
            <button type="button" className="icon-button" aria-label={t("common.close")}
                    onClick={() => useLobbies.getState().refuse(undefined)}><CloseIcon/></button>
        </p>}
        {mine
            ? <Seated {...props} lobby={mine} backend={backend} ground={ground} mostBet={rules.mostBet} act={act} reread={reread}/>
            : creating && ground
                ? <Create {...props} backend={backend} ground={ground} act={act} reread={reread} onBack={() => useLobbyDoor.getState().draw(undefined)}/>
                : <List {...props} backend={backend} ground={ground} act={act} reread={reread} onCreate={() => useLobbyDoor.getState().draw({seats: 1, count: 0})}
                        onMode={() => setAsked(true)}/>}
    </div>
}

// The mode card's mark: the card shows before a player's first clash, then only when asked.
const MODE_CARD = "mode"

// The card holds the clip: its chunk and its video load only when it shows.
const ClashModeCard = lazy<ComponentType<ClashModeCardProps>>(() => import("./ClashModeCard.tsx").catch((e: unknown) => {
    console.error("could not load the clash's mode card", e)
    return {default: () => null}
}))

type Act = (call: () => Promise<unknown>) => Promise<boolean>

type Shared = Omit<LobbiesPlaceProps, "backend"> & {backend: LobbiesBackend, act: Act, reread: () => void}

function List({backend, ground, accountId, country, level, act, reread, onCreate, onMode}: Shared & {
    ground?: BoardGround, onCreate: () => void, onMode: () => void
}) {
    const lobbies = useLobbies(useShallow(openLobbies))
    const rules = useLobbies((state) => state.rules)!
    const shown = useLobbyDoor((door) => door.shown)
    const regions = useRegions(backend, ground, level, accountId)
    const ordered = useMemo(() => shown === undefined ? lobbies : [
        ...lobbies.filter((lobby) => lobby.id === shown),
        ...lobbies.filter((lobby) => lobby.id !== shown),
    ], [lobbies, shown])

    return <>
        <div className="lobbies-head">
            {regions && regions.length > 0 && <button type="button" className="button button-action display lobbies-open" onClick={onCreate}>
                {t("lobbies.open")}
            </button>}
            <button type="button" className="icon-button lobbies-mode" aria-label={t("lobbies.modeHelp")} onClick={onMode}>?</button>
        </div>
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

function Seated({lobby, backend, ground, accountId, mostBet, act, reread, onRegion, play}: Shared & {lobby: Lobby, ground?: BoardGround, mostBet: number}) {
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
                 play={play}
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
