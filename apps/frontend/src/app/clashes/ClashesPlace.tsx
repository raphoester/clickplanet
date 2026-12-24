import {type ReactNode, useEffect, useId, useMemo, useRef, useState} from "react"
import {CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import Choices from "@clickplanet/ui/Choices.tsx"
import {useShallow} from "zustand/react/shallow"
import {type Bet, isLobby, isOpen, type ClashesBackend, type Clash, type ClashGame, type ClashPhase, ClashRefused, potOf} from "../../backends/clashes.ts"
import {organisableRegions, type Region, regionCentre} from "../../domain/clashBets.ts"
import {t, translator} from "../../i18n/page.ts"
import type {Key} from "../../i18n/translator.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import type {BoardGround} from "../viewer/globe.ts"
import BetPicker from "./BetPicker.tsx"
import {Takings} from "./ClashStakes.tsx"
import {Room} from "./ClashRoom.tsx"
import ClashStrip from "./ClashStrip.tsx"
import type {PlaySound} from "../sound/soundPlayer.ts"
import {type BattleResult, closedHead, isFighting, listedClashes, myClash, useClashes} from "./clashesStore.ts"
import {regionName, useClashDoor} from "./clashDoor.ts"
import {teamsOf} from "./clashTeams.ts"
import {payoffOf} from "./clashStage.ts"
import {useLoaded} from "./useLoaded.ts"
import {ClashDay, RegionRule} from "./ClashDay.tsx"
import {freeLeft, leftToday} from "./dayLeft.ts"
import ClashModeGate from "./ClashModeGate.tsx"
import ClashGameCards from "./ClashGameCards.tsx"
import ClashGameTag from "./ClashGameTag.tsx"
import ClashBuyIn from "./ClashBuyIn.tsx"
import ClashTestChip from "./ClashTestChip.tsx"
import ClashChat, {ClashChatButton} from "./ClashChat.tsx"
import {type ClashChatRooms, useClashChat} from "./useClashChat.ts"
import "./Clashes.css"

export type ClashesPlaceProps = {
    backend: Promise<ClashesBackend>
    accountId?: string
    country: string
    level?: number
    play?: PlaySound
    chat?: ClashChatRooms
}

export default function ClashesPlace(props: ClashesPlaceProps) {
    const backend = useLoaded(props.backend)
    const ground = useClashDoor((door) => door.ground)()
    const rules = useClashes((state) => state.rules)
    const mine = useClashes(myClash)
    const refused = useClashes((state) => state.refused)
    const creating = useClashDoor((door) => door.draft !== undefined)
    const [limit, setLimit] = useState<Key>()
    const regions = useRegions(backend, ground, props.level, props.accountId, props.country, mine === undefined)
    const mineId = mine?.id
    useEffect(() => {
        if (useClashDoor.getState().chatting !== mineId) useClashDoor.getState().chatIn(undefined)
    }, [mineId])
    const [asks, setAsks] = useState(0)
    useAllowance(backend, props.accountId, asks, mine?.phase)

    if (!backend || !rules) return null
    const act = (call: () => Promise<unknown>, limited?: Key) => {
        useClashes.getState().refuse(undefined)
        return call().then(() => true, (e: unknown) => {
            setLimit(limited)
            if (e instanceof ClashRefused) {
                useClashes.getState().refuse(e.reason)
                if (e.reason === "gameNotOffered") void backend.rules().then(useClashes.getState().setRules, (e: unknown) => console.error("could not read the clash rules", e))
            } else {
                console.error("the clashes did not answer", e)
                useClashes.getState().refuse("failed")
            }
            return false
        }).finally(() => setAsks((was) => was + 1))
    }
    const reread = () => backend.mine().then(useClashes.getState().setMine, (e: unknown) => console.error("could not read the clash", e))

    return <div className="clashes">
        <ClashModeGate door="place"/>
        {refused && <p className="clashes-refused panel-box" role="alert">
            <span>{t(refused === "dailyLimit" && limit ? limit : `clashes.refused.${refused}`)}</span>
            <button type="button" className="icon-button" aria-label={t("common.close")}
                    onClick={() => useClashes.getState().refuse(undefined)}><CloseIcon/></button>
        </p>}
        {mine
            ? <Seated {...props} clash={mine} backend={backend} ground={ground} mostBet={rules.mostBet} act={act} reread={reread}/>
            : creating && ground
                ? <Create {...props} backend={backend} ground={ground} regions={regions} act={act} reread={reread} onBack={() => useClashDoor.getState().draw(undefined)}/>
                : <List {...props} backend={backend} ground={ground} regions={regions} act={act} reread={reread}
                        onCreate={() => useClashDoor.getState().draw({seats: 1, count: 0})}/>}
    </div>
}

type Act = (call: () => Promise<unknown>, limited?: Key) => Promise<boolean>

type Shared = Omit<ClashesPlaceProps, "backend"> & {backend: ClashesBackend, act: Act, reread: () => void}

function List({backend, ground, regions, accountId, country, level, act, reread, onCreate, chat}: Shared & {
    ground?: BoardGround, regions?: readonly Region[], onCreate: () => void
}) {
    const reading = useClashDoor((door) => door.reading)
    const setReading = useClashDoor((door) => door.readIn)
    const first = (game: ClashGame, then: () => void) => useClashDoor.getState().first("place", game, then)
    const clashes = useClashes(useShallow(listedClashes))
    const rules = useClashes((state) => state.rules)!
    const onMode = () => useClashDoor.getState().explain(rules.games)
    const allowance = useClashes((state) => state.allowance)
    const opensLeft = allowance === undefined || allowance.organised < rules.freeOrganised
    const joinsLeft = allowance === undefined || allowance.joined < rules.freeJoined
    const mayOpen = regions !== undefined && regions.length > 0
    const used = !joinsLeft && !opensLeft ? "clashes.refused.dailyLimit"
        : !joinsLeft ? "clashes.joinsUsed"
            : !opensLeft && mayOpen ? "clashes.opensUsed" : undefined
    const left = allowance && leftToday(rules, allowance)
    const told = useClashes((state) => state.refused === "dailyLimit")
    const shown = useClashDoor((door) => door.shown)
    const ordered = useMemo(() => shown === undefined ? clashes : [
        ...clashes.filter((clash) => clash.id === shown),
        ...clashes.filter((clash) => clash.id !== shown),
    ], [clashes, shown])

    if (reading && chat && accountId) return <ReaderChat chat={chat} clashId={reading} accountId={accountId} country={country}
                                                         over={!clashes.some((clash) => clash.id === reading)}
                                                         onBack={() => setReading(undefined)}/>

    return <>
        <div className="clashes-head">
            {mayOpen && opensLeft
                ? <>
                    <button type="button" className="button button-action display clashes-open" onClick={onCreate}>{t("clashes.open")}</button>
                    <button type="button" className="icon-button clashes-mode" aria-label={t("clashes.modeHelp")} onClick={onMode}>?</button>
                </>
                : <button type="button" className="button button-secondary display clashes-how" onClick={onMode}>{t("clashes.modeHelp")}</button>}
        </div>
        {accountId !== undefined && regions !== undefined && !mayOpen && <RegionRule rules={rules} level={level}/>}
        {accountId !== undefined && allowance && <ClashDay rules={rules} allowance={allowance}/>}
        {used && !told && <p className="clashes-used" role="status">{t(used)}</p>}
        {ordered.length === 0
            ? <p className="clashes-empty">{t("clashes.empty")}</p>
            : <ul className="clashes-list">
                {ordered.map((clash) => <ListRow key={clash.id}
                                                 clash={clash}
                                                 ground={ground}
                                                 country={country}
                                                 mostCountries={rules.mostCountries}
                                                 shown={clash.id === shown}
                                                 kicked={accountId !== undefined && clash.kicked.includes(accountId)}
                                                 cost={left && freeLeft(left.joins, rules.freeJoined)}
                                                 onJoin={accountId === undefined || !joinsLeft ? undefined : () => first(clash.game, () => {
                                                     void act(() => backend.join(clash.id, clash.buyIn), "clashes.joinsUsed").then((joined) => {
                                                         if (joined) reread()
                                                     })
                                                 })}
                                                 onChat={chat && accountId ? () => setReading(clash.id) : undefined}
                                                 onWatch={!isFighting(clash) || clash.players.some((player) => player.accountId === accountId)
                                                     ? undefined
                                                     : () => useClashDoor.getState().watch({clashId: clash.id, live: clash.phase !== "locked"})}/>)}
            </ul>}
    </>
}

// Anyone signed in reads a clash's room; it writes there once seated.
function ReaderChat({chat, clashId, accountId, country, over, onBack}: {
    chat: ClashChatRooms, clashId: string, accountId: string, country: string, over: boolean, onBack: () => void
}) {
    const room = useClashChat(chat, clashId, accountId, true)
    return <ClashChat room={room} chat={chat} seated={false} over={over} country={country} accountId={accountId} onBack={onBack}/>
}

function ListRow({clash, ground, country, mostCountries, shown, kicked, cost, onJoin, onWatch, onChat}: {
    clash: Clash, ground?: BoardGround, country: string, mostCountries: number, shown: boolean, kicked: boolean, cost?: string, onJoin?: () => void,
    onWatch?: () => void, onChat?: () => void
}) {
    const teams = teamsOf(clash, country)
    const bet = potOf(clash)
    const own = teams.find((team) => team.country === country)
    const ownFull = own !== undefined && own.players.length >= clash.teamSize
    const noPlace = own === undefined && teams.length >= mostCountries
    const joining = isOpen(clash) && !kicked && !ownFull && !noPlace && onJoin !== undefined
    const terms = useId()

    return <li className={shown ? "clash-poster panel-box clash-poster--shown" : "clash-poster panel-box"}>
        <div className="clash-poster-top">
            <span className="clash-poster-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</span>
            <span className="clash-poster-tags">
                <ClashGameTag game={clash.game}/>
                <ClashTestChip clash={clash}/>
            </span>
            <span className="clash-poster-pot" role="img" aria-label={t("clashes.tilesBet", {count: bet})}>
                <span className="clash-tile clash-tile--big"/>{translator().number(bet)}
            </span>
        </div>
        <ClashStrip clash={clash} own={country} spots={isOpen(clash) ? Math.max(0, mostCountries - teams.length) : 0} seats/>
        {isOpen(clash) && clash.buyIn !== undefined && <ClashBuyIn count={clash.buyIn} joinDescriptionId={joining ? terms : undefined}/>}
        <div className="clash-poster-foot">
            <span className="clashes-organiser">
                <CrownIcon/>
                <PlayerName accountId={clash.organiser} className="clashes-name" ownDirection/>
            </span>
            {onChat && <button type="button" className="button button-secondary display clash-poster-chat" onClick={onChat}>{t("clashes.chat")}</button>}
            {!isOpen(clash)
                ? onWatch && <button type="button" className="button button-secondary display clash-poster-join" onClick={onWatch}>{t("clashes.watch")}</button>
                : kicked
                ? <span className="chip clashes-full">{t("clashes.kickedOut")}</span>
                : ownFull
                ? <span className="chip clashes-full"><CountryFlag code={country}/><span className="clashes-full-count">{t("clashes.seatsTaken", {taken: own.players.length, seats: clash.teamSize})}</span></span>
                : joining && <button type="button" className="button button-action display clash-poster-join"
                                     aria-describedby={clash.buyIn !== undefined ? terms : undefined} onClick={onJoin}>{t("common.join")}</button>}
        </div>
        {joining && cost && <p className="clash-cost">{cost}</p>}
    </li>
}

function Create({backend, ground, regions, level, act, reread, onBack}: Shared & {ground: BoardGround, regions?: readonly Region[], onBack: () => void}) {
    const rules = useClashes((state) => state.rules)!
    const allowance = useClashes((state) => state.allowance)
    const draft = useClashDoor((door) => door.draft) ?? {seats: 1, count: 0}
    const draw = (change: Partial<typeof draft>) => useClashDoor.getState().draw({...draft, ...change})
    const seats = draft.seats
    const mode = draft.betMode ?? "simple"
    const game = draft.game !== undefined && rules.games.includes(draft.game) ? draft.game : rules.games[0] ?? "plane"
    const [busy, setBusy] = useState(false)
    const region = regions?.find((r) => r.province === draft.province) ?? regions?.[0]
    const centre = useMemo(() => region && regionCentre(ground.positions, ground.province, region.province), [ground, region])
    const shown = region?.province
    useEffect(() => {
        const door = useClashDoor.getState()
        if (shown !== undefined && door.draft && door.draft.province !== shown) door.draw({...door.draft, province: shown})
    }, [shown])

    if (!regions) return null
    if (!region || centre === undefined) return <>
        <p className="clashes-empty">{t("clashes.refused.mayNotOrganise")}</p>
        <RegionRule rules={rules} level={level}/>
        <button type="button" className="button button-secondary" onClick={onBack}>{t("common.back")}</button>
    </>

    return <div className="clash-create">
        {rules.games.length > 1 && <ClashGameCards games={rules.games} picked={game} onPick={(picked) => draw({game: picked})}/>}
        <RegionCards regions={regions} picked={region.province} ground={ground}
                     onPick={(province) => draw({province, count: 0})}/>
        <RegionRule rules={rules} level={level}/>
        <div className="clash-options">
            <Choices label={t("clashes.playersPerCountry")}
                     options={Array.from({length: rules.mostTeamSize}, (_, i) => ({value: String(i + 1), label: t("clashes.seatsVs", {count: i + 1})}))}
                     picked={String(seats)}
                     onPick={(value) => draw({seats: Number(value)})}/>
            <Choices label={t("clashes.betMode")}
                     options={[{value: "simple", label: t("clashes.simple")}, {value: "custom", label: t("clashes.custom")}]}
                     picked={mode}
                     onPick={(betMode) => draw({betMode})}/>
            <p className="clash-hint">{t(mode === "simple" ? "clashes.simpleHint" : "clashes.customHint")}</p>
        </div>
        <BetPicker key={region.province}
                   backend={backend}
                   ground={ground}
                   mostBet={rules.mostBet}
                   start={centre}
                   fixed
                   buyIn={mode === "simple"}
                   bet={{epicentre: centre, count: draft.count}}
                   action={t("clashes.openIt")}
                   note={<>
                       <p className="clash-hint">{t("clashes.betRisk")}</p>
                       {allowance && <p className="clash-cost">{freeLeft(leftToday(rules, allowance).opens, rules.freeOrganised)}</p>}
                   </>}
                   busy={busy}
                   onChange={(bet) => {
                       if (bet.count !== draft.count) draw({count: bet.count})
                   }}
                   onBet={(bet) => useClashDoor.getState().first("place", game, () => {
                       setBusy(true)
                       void act(() => backend.create(region.province, game, seats, bet.count, mode), "clashes.opensUsed").then((made) => {
                           setBusy(false)
                           if (!made) return
                           useClashDoor.getState().draw(undefined)
                           reread()
                       })
                   })}
                   onBack={onBack}
                   under/>
    </div>
}

function Seated({clash, backend, ground, accountId, country, mostBet, act, reread, play, chat}: Shared & {clash: Clash, ground?: BoardGround, mostBet: number}) {
    const result = useClashes((state) => state.results[clash.id])
    const closed = useClashes((state) => state.closed[clash.id])
    const [betting, setBetting] = useState(false)
    const [changing, setChanging] = useState(false)
    const [busy, setBusy] = useState(false)
    const own = clash.players.find((player) => player.accountId === accountId)
    const lobby = own !== undefined && result === undefined && closed === undefined && isLobby(clash)
    const chatting = useClashDoor((door) => !lobby && door.chatting === clash.id)
    const setChatting = (open: boolean) => useClashDoor.getState().chatIn(open ? clash.id : undefined)
    const room = useClashChat(lobby ? undefined : chat, clash.id, accountId, chatting)
    const chatButton = !lobby && chat && <ClashChatButton room={room} onOpen={() => setChatting(true)}/>
    const done = () => {
        const payoff = result && payoffOf(clash, result, accountId)
        useClashes.getState().dismiss()
        if (payoff) useClashDoor.getState().payOff(payoff)
    }

    if (chatting && chat) return <ClashChat room={room}
                                            chat={chat}
                                            seated={own !== undefined}
                                            over={result !== undefined || (closed !== undefined && closed !== "kicked" && closed !== "flagChanged") || clash.phase === "finished" || clash.phase === "cancelled"}
                                            country={own?.country ?? country}
                                            accountId={accountId}
                                            onBack={() => setChatting(false)}/>
    if (result) return <Result clash={clash} result={result} ground={ground} accountId={accountId} onDone={done} chatButton={chatButton}/>
    if (closed) return <div className="clash-closed panel-box" role="status">
        <p className="clash-poster-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
        <div className="clash-closed-art">
            {own && <ClashStrip clash={clash} own={own.country} spots={0}/>}
            <p className="clash-closed-stamp display">{t(closedHead(closed))}</p>
        </div>
        <p className="clash-closed-why">{t(`clashes.cancelled.${closed}`)}</p>
        {chatButton}
        <button type="button" className="button button-gold display" onClick={() => useClashes.getState().dismiss()}>{t("common.ok")}</button>
    </div>
    if (clash.phase === "playing" || clash.phase === "settling") return <div className="clash-note-card panel-box" role="status">
        <p className="display">{t(clash.phase === "playing" ? "clashes.fighting" : clash.test ? "common.loading" : "clashes.settling")}</p>
        {chatButton}
    </div>

    const me = own
    const organising = clash.organiser === accountId
    if (betting && clash.buyIn === undefined && ground && ground.board === clash.board && me && isOpen(clash)) return <BetPicker
        backend={backend}
        ground={ground}
        mostBet={mostBet}
        start={organising ? clash.centre : me.bet.epicentre || clash.centre}
        fixed={organising}
        bet={me.bet}
        action={t("clashes.placeBet")}
        note={<p className="clash-hint">{t("clashes.betRisk")}</p>}
        busy={busy}
        onBet={(bet: Bet) => {
            setBusy(true)
            void act(() => backend.setBet(clash.id, bet)).then((placed) => {
                setBusy(false)
                if (placed) setBetting(false)
            })
        }}
        onBack={() => setBetting(false)}/>

    if (changing && clash.buyIn === undefined && organising && isOpen(clash)) return <Change clash={clash}
                                                              busy={busy}
                                                              onSave={(game, teamSize) => {
                                                                  setBusy(true)
                                                                  void act(() => backend.change(clash.id, game, teamSize)).then((changed) => {
                                                                      setBusy(false)
                                                                      if (changed) setChanging(false)
                                                                  })
                                                              }}
                                                              onBack={() => setChanging(false)}/>

    return <Room clash={clash}
                 chatButton={chatButton}
                 play={play}
                 ground={ground}
                 accountId={accountId}
                 onReady={() => useClashDoor.getState().first("place", clash.game, () => void act(() => backend.markReady(clash.id)))}
                 onBet={ground?.board === clash.board ? () => setBetting(true) : undefined}
                 onLeave={() => void act(() => backend.leave(clash.id)).then((left) => {
                     if (left) reread()
                 })}
                 onKick={(player) => void act(() => backend.kick(clash.id, player))}
                 onLock={() => void act(() => backend.lock(clash.id))}
                 onChange={() => setChanging(true)}/>
}

function Change({clash, busy, onSave, onBack}: {
    clash: Clash, busy: boolean, onSave: (game: ClashGame, teamSize: number) => void, onBack: () => void
}) {
    const rules = useClashes((state) => state.rules)!
    const [game, setGame] = useState(clash.game)
    const [seats, setSeats] = useState(clash.teamSize)
    const same = game === clash.game && seats === clash.teamSize

    return <div className="clash-create clash-change">
        {rules.games.length > 1 && <ClashGameCards games={rules.games} picked={game} onPick={setGame}/>}
        <Choices label={t("clashes.playersPerCountry")}
                 options={Array.from({length: rules.mostTeamSize}, (_, i) => ({value: String(i + 1), label: t("clashes.seatsVs", {count: i + 1})}))}
                 picked={String(seats)}
                 onPick={(value) => setSeats(Number(value))}/>
        <div className="clash-actions">
            <button type="button" className="button button-secondary display" onClick={onBack}>{t("common.back")}</button>
            <button type="button" className="button button-action display" disabled={busy || same} onClick={() => onSave(game, seats)}>
                {t("common.save")}
            </button>
        </div>
    </div>
}

export function Result({clash, result, ground, accountId, onDone, chatButton}: {
    clash: Clash, result: BattleResult, ground?: BoardGround, accountId?: string, onDone: () => void, chatButton?: ReactNode
}) {
    const country = clash.players.find((player) => player.accountId === accountId)?.country
    const won = country !== undefined && result.ranking[0] === country

    return <div className="clash-result">
        <h3 className={won ? "clash-result-head clash-result-head--won display" : "clash-result-head display"}>
            {t(won ? "clashes.won" : "clashes.lost")}
        </h3>
        <ClashTestChip clash={clash}/>
        <p className="clash-room-region">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
        <Takings clash={clash} result={result} accountId={accountId}/>
        {chatButton}
        <button type="button" className="button button-action display" onClick={onDone}>{t("common.ok")}</button>
    </div>
}

function RegionCards({regions, picked, ground, onPick}: {
    regions: readonly Region[], picked: number, ground: BoardGround, onPick: (province: number) => void
}) {
    const label = useId()
    const row = useRef<HTMLDivElement>(null)
    // Scroll the row only: scrollIntoView also scrolled the panel and undid the bet picker's scroll.
    useEffect(() => {
        const card = row.current?.querySelector<HTMLElement>("[aria-checked=true]")
        if (!row.current || !card) return
        const box = row.current.getBoundingClientRect(), at = card.getBoundingClientRect()
        if (at.left < box.left) row.current.scrollLeft += at.left - box.left
        else if (at.right > box.right) row.current.scrollLeft += at.right - box.right
    }, [picked, regions])
    return <div className="clash-field">
        <span className="menu-label" id={label}>{t("clashes.region")}</span>
        <div className="clash-regions" role="radiogroup" aria-labelledby={label} ref={row}>
            {regions.map((region) => {
                const chosen = region.province === picked
                return <button key={region.province}
                               type="button"
                               role="radio"
                               aria-checked={chosen}
                               className={chosen ? "clash-region clash-region--picked" : "clash-region"}
                               onClick={() => onPick(region.province)}>
                    <span className="clash-region-name display">{regionName(ground, ground.board, region.province) ?? t("clashes.name")}</span>
                    <span className="clash-region-bar" aria-hidden="true">
                        <span className="clash-region-held" style={{width: `${Math.round(region.held / region.tiles * 100)}%`}}/>
                    </span>
                    <span className="clash-region-count">{t("clashes.heldOf", {held: translator().number(region.held), tiles: translator().number(region.tiles)})}</span>
                </button>
            })}
        </div>
    </div>
}

function useAllowance(backend: ClashesBackend | undefined, accountId: string | undefined, asks: number, minePhase: ClashPhase | undefined) {
    useEffect(() => {
        if (!backend || accountId === undefined) return
        const stop = new AbortController()
        let dayEnd: ReturnType<typeof setTimeout> | undefined
        const read = () => backend.allowance(stop.signal).then((allowance) => {
            if (stop.signal.aborted) return
            useClashes.getState().setAllowance(allowance)
            const left = allowance.dayEndsAt - Date.now()
            if (left > 0 && left < MOST_TIMER_MS) dayEnd = setTimeout(() => void read(), left + DAY_END_SLACK_MS)
        }, (e: unknown) => {
            if (!stop.signal.aborted) console.error("could not read the day's clashes", e)
        })
        void read()
        return () => {
            stop.abort()
            clearTimeout(dayEnd)
        }
    }, [backend, accountId, asks, minePhase])
}

// setTimeout's longest wait.
const MOST_TIMER_MS = 2 ** 31 - 1
const DAY_END_SLACK_MS = 1_000

function useRegions(backend: ClashesBackend | undefined, ground: BoardGround | undefined, level: number | undefined, accountId: string | undefined, country: string, reading: boolean): Region[] | undefined {
    const rules = useClashes((state) => state.rules)
    const [regions, setRegions] = useState<Region[]>()
    const eligible = rules !== undefined && ground !== undefined && accountId !== undefined && (level ?? 0) >= rules.organiserLevel
    useEffect(() => {
        if (!reading || !backend) return
        if (!eligible || !rules || !ground) {
            setRegions([])
            return
        }
        const stop = new AbortController()
        backend.heldTiles(1, stop.signal).then((held) => {
            if (stop.signal.aborted) return
            setRegions(held.board === ground.board ? organisableRegions(held.tiles, ground, rules, level ?? 0) : [])
        }, (e: unknown) => {
            if (stop.signal.aborted) return
            console.error("could not read the tiles held", e)
            setRegions([])
        })
        return () => stop.abort()
    }, [backend, eligible, ground, rules, level, accountId, country, reading])
    return regions
}
