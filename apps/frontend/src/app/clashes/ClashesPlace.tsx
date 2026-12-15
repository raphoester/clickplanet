import {type ComponentType, lazy, Suspense, useEffect, useId, useMemo, useRef, useState} from "react"
import {CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import Choices from "@clickplanet/ui/Choices.tsx"
import {useShallow} from "zustand/react/shallow"
import {type Bet, isOpen, type ClashesBackend, type Clash, ClashRefused, potOf} from "../../backends/clashes.ts"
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
import {useNow} from "../season/useNow.ts"
import {timeLeftTo} from "../../domain/seasonClock.ts"
import {marked} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import type {ClashModeCardProps} from "./ClashModeCard.tsx"
import "./Clashes.css"

export type ClashesPlaceProps = {
    backend: Promise<ClashesBackend>
    accountId?: string
    // The flag the player plays for: its seat's country.
    country: string
    level?: number
    play?: PlaySound
}

export default function ClashesPlace(props: ClashesPlaceProps) {
    const backend = useLoaded(props.backend)
    const ground = useClashDoor((door) => door.ground)()
    const rules = useClashes((state) => state.rules)
    const mine = useClashes(myClash)
    const refused = useClashes((state) => state.refused)
    const creating = useClashDoor((door) => door.draft !== undefined)
    const [asked, setAsked] = useState(false)
    // The line a refusal for the day's limit shows: the limit of the action refused, as the list names it.
    const [limit, setLimit] = useState<Key>()
    const unseen = useGuides((guides) => guides.known && !marked(guides.marks, "clash", MODE_CARD))
    // Read once while the list or the form shows, for both: the server reads a player's tiles once a second.
    const regions = useRegions(backend, ground, props.level, props.accountId, mine === undefined)
    // The day's clashes left: read when the place opens and after each of the player's own clash actions.
    const [asks, setAsks] = useState(0)
    useAllowance(backend, props.accountId, asks)

    if (!backend || !rules) return null
    const moding = asked || (unseen && !mine)
    const closeMode = () => {
        setAsked(false)
        if (unseen) useGuides.getState().mark("clash", MODE_CARD)
    }

    const act = (call: () => Promise<unknown>, limited?: Key) => {
        useClashes.getState().refuse(undefined)
        return call().then(() => true, (e: unknown) => {
            setLimit(limited)
            if (e instanceof ClashRefused) useClashes.getState().refuse(e.reason)
            else {
                console.error("the clashes did not answer", e)
                useClashes.getState().refuse("failed")
            }
            return false
        }).finally(() => setAsks((was) => was + 1))
    }
    // A change the stream may tell late: the caller's clash is read again at once.
    const reread = () => backend.mine().then(useClashes.getState().setMine, (e: unknown) => console.error("could not read the clash", e))

    return <div className="clashes">
        {moding && <Suspense fallback={null}><ClashModeCard onClose={closeMode}/></Suspense>}
        {refused && <p className="clashes-refused panel-box" role="alert">
            <span>{t(refused === "dailyLimit" && limit ? limit : `clashes.refused.${refused}`)}</span>
            <button type="button" className="icon-button" aria-label={t("common.close")}
                    onClick={() => useClashes.getState().refuse(undefined)}><CloseIcon/></button>
        </p>}
        {mine
            ? <Seated {...props} clash={mine} backend={backend} ground={ground} mostBet={rules.mostBet} act={act} reread={reread}/>
            : creating && ground
                ? <Create {...props} backend={backend} ground={ground} regions={regions} act={act} reread={reread} onBack={() => useClashDoor.getState().draw(undefined)}/>
                : <List {...props} backend={backend} ground={ground} regions={regions} act={act} reread={reread} onCreate={() => useClashDoor.getState().draw({seats: 1, count: 0})}
                        onMode={() => setAsked(true)}/>}
    </div>
}

// The stamp over a closed room: the player sent out, the player gone to another flag, or the clash called off.
// The mode card's mark: the card shows before a player's first clash, then only when asked.
const MODE_CARD = "mode"

// The card holds the clip: its chunk and its video load only when it shows.
const ClashModeCard = lazy<ComponentType<ClashModeCardProps>>(() => import("./ClashModeCard.tsx").catch((e: unknown) => {
    console.error("could not load the clash's mode card", e)
    return {default: () => null}
}))

type Act = (call: () => Promise<unknown>, limited?: Key) => Promise<boolean>

type Shared = Omit<ClashesPlaceProps, "backend"> & {backend: ClashesBackend, act: Act, reread: () => void}

function List({backend, ground, regions, accountId, country, act, reread, onCreate, onMode}: Shared & {
    ground?: BoardGround, regions?: readonly Region[], onCreate: () => void, onMode: () => void
}) {
    const clashes = useClashes(useShallow(listedClashes))
    const rules = useClashes((state) => state.rules)!
    // Until the allowance is read, the server's refusal says it.
    const allowance = useClashes((state) => state.allowance)
    const opensLeft = allowance === undefined || allowance.organised < rules.freeOrganised
    const joinsLeft = allowance === undefined || allowance.joined < rules.freeJoined
    const mayOpen = regions !== undefined && regions.length > 0
    const used = !joinsLeft && !opensLeft ? "clashes.refused.dailyLimit"
        : !joinsLeft ? "clashes.joinsUsed"
            : !opensLeft && mayOpen ? "clashes.opensUsed" : undefined
    // Near the day's limit the list says what is left, so the last free clash is no surprise.
    const left = allowance === undefined || used ? undefined
        : rules.freeJoined - allowance.joined <= FEW_LEFT ? t("clashes.joinsLeft", {count: rules.freeJoined - allowance.joined})
            : mayOpen && rules.freeOrganised - allowance.organised === 1 ? t("clashes.opensLeft", {count: 1}) : undefined
    // A refusal for the day's limit already says it, in the banner over the list.
    const told = useClashes((state) => state.refused === "dailyLimit")
    const shown = useClashDoor((door) => door.shown)
    const ordered = useMemo(() => shown === undefined ? clashes : [
        ...clashes.filter((clash) => clash.id === shown),
        ...clashes.filter((clash) => clash.id !== shown),
    ], [clashes, shown])

    return <>
        {/* With no clash to open, the mode's button says its name rather than stand alone as a "?" over the list. */}
        <div className="clashes-head">
            {mayOpen && opensLeft
                ? <>
                    <button type="button" className="button button-action display clashes-open" onClick={onCreate}>{t("clashes.open")}</button>
                    <button type="button" className="icon-button clashes-mode" aria-label={t("clashes.modeHelp")} onClick={onMode}>?</button>
                </>
                : <button type="button" className="button button-secondary display clashes-how" onClick={onMode}>{t("clashes.modeHelp")}</button>}
        </div>
        {used && !told && <p className="clashes-used" role="status">{t(used)} {allowance && <DayEnd at={allowance.dayEndsAt}/>}</p>}
        {left && <p className="clashes-used" role="status">{left}</p>}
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
                                                 onJoin={accountId === undefined || !joinsLeft ? undefined : () => {
                                                     void act(() => backend.join(clash.id), "clashes.joinsUsed").then((joined) => {
                                                         if (joined) reread()
                                                     })
                                                 }}
                                                 onWatch={!isFighting(clash) || clash.players.some((player) => player.accountId === accountId)
                                                     ? undefined
                                                     : () => useClashDoor.getState().watch({clashId: clash.id, live: clash.phase !== "locked"})}/>)}
            </ul>}
    </>
}

// Joins left in the day before the list says how many.
const FEW_LEFT = 3

// When the day's clashes come back: the game day ends at 21:00 UTC, not at the player's midnight.
function DayEnd({at}: {at: number}) {
    const now = useNow()
    return at > now ? <>{t("clashes.moreIn", {time: translator().countdown(timeLeftTo(at, now))})}</> : null
}

// A clash as a poster, as its room's head is drawn (ClashRoom): the region and the pot on top, every country in one strip,
// the organiser and the way in at the foot. A place no country took yet waits for one.
function ListRow({clash, ground, country, mostCountries, shown, kicked, onJoin, onWatch}: {
    clash: Clash, ground?: BoardGround, country: string, mostCountries: number, shown: boolean, kicked: boolean, onJoin?: () => void,
    onWatch?: () => void
}) {
    const teams = teamsOf(clash, country)
    const bet = potOf(clash)
    // The viewer can join only for its own flag: its country's seats all taken, it sees them; no place left for its
    // country, it sees no way in.
    const own = teams.find((team) => team.country === country)
    const ownFull = own !== undefined && own.players.length >= clash.teamSize
    const noPlace = own === undefined && teams.length >= mostCountries

    return <li className={shown ? "clash-poster panel-box clash-poster--shown" : "clash-poster panel-box"}>
        <div className="clash-poster-top">
            <span className="clash-poster-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</span>
            <span className="clash-poster-pot" role="img" aria-label={t("clashes.tilesBet", {count: bet})}>
                <span className="clash-tile clash-tile--big"/>{translator().number(bet)}
            </span>
        </div>
        <ClashStrip clash={clash} own={country} spots={isOpen(clash) ? Math.max(0, mostCountries - teams.length) : 0} seats/>
        <div className="clash-poster-foot">
            <span className="clashes-organiser">
                <CrownIcon/>
                <PlayerName accountId={clash.organiser} className="clashes-name"/>
            </span>
            {!isOpen(clash)
                ? onWatch && <button type="button" className="button button-secondary display clash-poster-join" onClick={onWatch}>{t("clashes.watch")}</button>
                : kicked
                ? <span className="chip clashes-full">{t("clashes.kickedOut")}</span>
                : ownFull
                ? <span className="chip clashes-full"><CountryFlag code={country}/>{t("clashes.seatsTaken", {taken: own.players.length, seats: clash.teamSize})}</span>
                : !noPlace && onJoin && <button type="button" className="button button-action display clash-poster-join" onClick={onJoin}>{t("clashes.join")}</button>}
        </div>
    </li>
}

function Create({backend, ground, regions, act, reread, onBack}: Shared & {ground: BoardGround, regions?: readonly Region[], onBack: () => void}) {
    const rules = useClashes((state) => state.rules)!
    // The form lives in the door: a phone turned sideways moves the place, and the form goes with it.
    const draft = useClashDoor((door) => door.draft) ?? {seats: 1, count: 0}
    const draw = (change: Partial<typeof draft>) => useClashDoor.getState().draw({...draft, ...change})
    const seats = draft.seats
    const [busy, setBusy] = useState(false)
    const region = regions?.find((r) => r.province === draft.province) ?? regions?.[0]
    const centre = useMemo(() => region && regionCentre(ground.positions, ground.province, region.province), [ground, region])
    // The region the form shows is the draft's, picked or not: the globe frames the draft's region, and with none it
    // kept its idle spin under a form that already showed one.
    const shown = region?.province
    useEffect(() => {
        const door = useClashDoor.getState()
        if (shown !== undefined && door.draft && door.draft.province !== shown) door.draw({...door.draft, province: shown})
    }, [shown])

    if (!regions) return null
    if (!region || centre === undefined) return <>
        <p className="clashes-empty">{t("clashes.refused.mayNotOrganise")}</p>
        <button type="button" className="button button-secondary" onClick={onBack}>{t("common.back")}</button>
    </>

    return <div className="clash-create">
        <RegionCards regions={regions} picked={region.province} ground={ground}
                     onPick={(province) => draw({province, count: 0})}/>
        <Choices label={t("clashes.playersPerCountry")}
                 options={Array.from({length: rules.mostTeamSize}, (_, i) => ({value: String(i + 1), label: t("clashes.seatsVs", {count: i + 1})}))}
                 picked={String(seats)}
                 onPick={(value) => draw({seats: Number(value)})}/>
        <BetPicker key={region.province}
                   backend={backend}
                   ground={ground}
                   mostBet={rules.mostBet}
                   start={centre}
                   fixed
                   bet={{epicentre: centre, count: draft.count}}
                   action={t("clashes.openIt")}
                   busy={busy}
                   onChange={(bet) => {
                       if (bet.count !== draft.count) draw({count: bet.count})
                   }}
                   onBet={(bet) => {
                       setBusy(true)
                       void act(() => backend.create(region.province, seats, bet.count), "clashes.opensUsed").then((made) => {
                           setBusy(false)
                           if (!made) return
                           useClashDoor.getState().draw(undefined)
                           reread()
                       })
                   }}
                   onBack={onBack}
                   under/>
    </div>
}

function Seated({clash, backend, ground, accountId, mostBet, act, reread, play}: Shared & {clash: Clash, ground?: BoardGround, mostBet: number}) {
    const result = useClashes((state) => state.results[clash.id])
    const closed = useClashes((state) => state.closed[clash.id])
    const [betting, setBetting] = useState(false)
    const [busy, setBusy] = useState(false)
    // The globe plays the end once the player is done with the card.
    const done = () => {
        const payoff = result && payoffOf(clash, result, accountId)
        useClashes.getState().dismiss()
        if (payoff) useClashDoor.getState().payOff(payoff)
    }

    if (result) return <Result clash={clash} result={result} ground={ground} accountId={accountId} onDone={done}/>
    const own = clash.players.find((player) => player.accountId === accountId)
    // A closed room is its poster stamped with what happened, then why, then the list back.
    if (closed) return <div className="clash-closed panel-box" role="status">
        <p className="clash-poster-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
        <div className="clash-closed-art">
            {/* The room as it is now: a player sent out of it is no longer in it, and its flags would be the others'. */}
            {own && <ClashStrip clash={clash} own={own.country} spots={0}/>}
            <p className="clash-closed-stamp display">{t(closedHead(closed))}</p>
        </div>
        <p className="clash-closed-why">{t(`clashes.cancelled.${closed}`)}</p>
        <button type="button" className="button button-gold display" onClick={() => useClashes.getState().dismiss()}>{t("common.ok")}</button>
    </div>
    if (clash.phase === "playing" || clash.phase === "settling") return <div className="clash-note-card panel-box" role="status">
        <p className="display">{t(clash.phase === "playing" ? "clashes.fighting" : "clashes.settling")}</p>
    </div>

    const me = clash.players.find((player) => player.accountId === accountId)
    const organising = clash.organiser === accountId
    if (betting && ground && ground.board === clash.board && me && isOpen(clash)) return <BetPicker
        backend={backend}
        ground={ground}
        mostBet={mostBet}
        start={organising ? clash.centre : me.bet.epicentre || clash.centre}
        fixed={organising}
        bet={me.bet}
        action={t("clashes.placeBet")}
        busy={busy}
        onBet={(bet: Bet) => {
            setBusy(true)
            void act(() => backend.setBet(clash.id, bet)).then((placed) => {
                setBusy(false)
                if (placed) setBetting(false)
            })
        }}
        onBack={() => setBetting(false)}/>

    return <Room clash={clash}
                 play={play}
                 ground={ground}
                 accountId={accountId}
                 onReady={() => void act(() => backend.markReady(clash.id))}
                 onBet={() => setBetting(true)}
                 onLeave={() => void act(() => backend.leave(clash.id)).then((left) => {
                     if (left) reread()
                 })}
                 onKick={(player) => void act(() => backend.kick(clash.id, player))}
                 onLock={() => void act(() => backend.lock(clash.id))}/>
}

export function Result({clash, result, ground, accountId, onDone}: {
    clash: Clash, result: BattleResult, ground?: BoardGround, accountId?: string, onDone: () => void
}) {
    const country = clash.players.find((player) => player.accountId === accountId)?.country
    const won = country !== undefined && result.ranking[0] === country

    return <div className="clash-result">
        <h3 className={won ? "clash-result-head clash-result-head--won display" : "clash-result-head display"}>
            {t(won ? "clashes.won" : "clashes.lost")}
        </h3>
        <p className="clash-room-region">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
        <Takings clash={clash} result={result} accountId={accountId}/>
        <button type="button" className="button button-action display" onClick={onDone}>{t("common.ok")}</button>
    </div>
}

// The regions the player may open a clash over as cards in a row, as the shop's plans are picked (shop/PlanCards.tsx),
// each with the share the player holds as the titles' track bar (titles/Titles.css).
function RegionCards({regions, picked, ground, onPick}: {
    regions: readonly Region[], picked: number, ground: BoardGround, onPick: (province: number) => void
}) {
    const label = useId()
    const row = useRef<HTMLDivElement>(null)
    // The picked card is brought into view by scrolling the row only, once per pick: scrollIntoView on each render also
    // scrolled the panel, and undid the bet picker's scroll that shows its whole planet.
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

// The clashes the player organised and joined today, into the store. A read the server refuses for its pace waits and
// asks again (ClashesBackend.allowance); when the game day ends, both counts go back to 0 and it is read again.
function useAllowance(backend: ClashesBackend | undefined, accountId: string | undefined, asks: number) {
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
    }, [backend, accountId, asks])
}

// setTimeout's longest wait, and a second past the day's end so the server's new day has begun.
const MOST_TIMER_MS = 2 ** 31 - 1
const DAY_END_SLACK_MS = 1_000

// The regions the player may open a clash over, from the tiles it holds now: undefined until read. Read once each time
// the list or the form shows (`reading`), whatever renders: the board's ground is one object (globe.ts ground()).
function useRegions(backend: ClashesBackend | undefined, ground: BoardGround | undefined, level: number | undefined, accountId: string | undefined, reading: boolean): Region[] | undefined {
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
    }, [backend, eligible, ground, rules, level, reading])
    return regions
}
