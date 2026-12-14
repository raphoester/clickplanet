import {type ComponentType, lazy, Suspense, useEffect, useId, useMemo, useState} from "react"
import {CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import Choices from "@clickplanet/ui/Choices.tsx"
import {useShallow} from "zustand/react/shallow"
import {type Bet, isOpen, type ClashesBackend, type Clash, ClashRefused} from "../../backends/clashes.ts"
import {organisableRegions, type Region, regionCentre} from "../../domain/clashBets.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import type {BoardGround} from "../viewer/globe.ts"
import BetPicker from "./BetPicker.tsx"
import {Delta} from "./ClashStakes.tsx"
import {Room} from "./ClashRoom.tsx"
import type {PlaySound} from "../sound/soundPlayer.ts"
import {type BattleResult, type ClosedReason, myClash, openClashes, useClashes} from "./clashesStore.ts"
import type {Key} from "../../i18n/translator.ts"
import {regionName, useClashDoor} from "./clashDoor.ts"
import {teamsOf} from "./clashTeams.ts"
import {payoffOf} from "./clashStage.ts"
import {useLoaded} from "./useLoaded.ts"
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
    const unseen = useGuides((guides) => guides.known && !marked(guides.marks, "clash", MODE_CARD))

    if (!backend || !rules) return null
    const moding = asked || (unseen && !mine)
    const closeMode = () => {
        setAsked(false)
        if (unseen) useGuides.getState().mark("clash", MODE_CARD)
    }

    const act = (call: () => Promise<unknown>) => {
        useClashes.getState().refuse(undefined)
        return call().then(() => true, (e: unknown) => {
            if (e instanceof ClashRefused) useClashes.getState().refuse(e.reason)
            else console.error("the clashes did not answer", e)
            return false
        })
    }
    // A change the stream may tell late: the caller's clash is read again at once.
    const reread = () => backend.mine().then(useClashes.getState().setMine, (e: unknown) => console.error("could not read the clash", e))

    return <div className="clashes">
        {moding && <Suspense fallback={null}><ClashModeCard onClose={closeMode}/></Suspense>}
        {refused && <p className="clashes-refused panel-box" role="alert">
            <span>{t(`clashes.refused.${refused}`)}</span>
            <button type="button" className="icon-button" aria-label={t("common.close")}
                    onClick={() => useClashes.getState().refuse(undefined)}><CloseIcon/></button>
        </p>}
        {mine
            ? <Seated {...props} clash={mine} backend={backend} ground={ground} mostBet={rules.mostBet} act={act} reread={reread}/>
            : creating && ground
                ? <Create {...props} backend={backend} ground={ground} act={act} reread={reread} onBack={() => useClashDoor.getState().draw(undefined)}/>
                : <List {...props} backend={backend} ground={ground} act={act} reread={reread} onCreate={() => useClashDoor.getState().draw({seats: 1, count: 0})}
                        onMode={() => setAsked(true)}/>}
    </div>
}

// The stamp over a closed room: the player sent out, the player gone to another flag, or the clash called off.
const CLOSED_HEAD: Partial<Record<ClosedReason, Key>> = {kicked: "clashes.kickedOut", flagChanged: "clashes.youLeft"}

// The mode card's mark: the card shows before a player's first clash, then only when asked.
const MODE_CARD = "mode"

// The card holds the clip: its chunk and its video load only when it shows.
const ClashModeCard = lazy<ComponentType<ClashModeCardProps>>(() => import("./ClashModeCard.tsx").catch((e: unknown) => {
    console.error("could not load the clash's mode card", e)
    return {default: () => null}
}))

type Act = (call: () => Promise<unknown>) => Promise<boolean>

type Shared = Omit<ClashesPlaceProps, "backend"> & {backend: ClashesBackend, act: Act, reread: () => void}

function List({backend, ground, accountId, country, level, act, reread, onCreate, onMode}: Shared & {
    ground?: BoardGround, onCreate: () => void, onMode: () => void
}) {
    const clashes = useClashes(useShallow(openClashes))
    const rules = useClashes((state) => state.rules)!
    const shown = useClashDoor((door) => door.shown)
    const regions = useRegions(backend, ground, level, accountId)
    const ordered = useMemo(() => shown === undefined ? clashes : [
        ...clashes.filter((clash) => clash.id === shown),
        ...clashes.filter((clash) => clash.id !== shown),
    ], [clashes, shown])

    return <>
        <div className="clashes-head">
            {regions && regions.length > 0 && <button type="button" className="button button-action display clashes-open" onClick={onCreate}>
                {t("clashes.open")}
            </button>}
            <button type="button" className="icon-button clashes-mode" aria-label={t("clashes.modeHelp")} onClick={onMode}>?</button>
        </div>
        {ordered.length === 0
            ? <p className="clashes-empty">{t("clashes.empty")}</p>
            : <ul className="clashes-list">
                {ordered.map((clash) => <ListRow key={clash.id}
                                                 clash={clash}
                                                 ground={ground}
                                                 country={country}
                                                 mostCountries={rules.mostCountries}
                                                 shown={clash.id === shown}
                                                 onJoin={accountId === undefined ? undefined : () => {
                                                     void act(() => backend.join(clash.id)).then((joined) => {
                                                         if (joined) reread()
                                                     })
                                                 }}/>)}
            </ul>}
    </>
}

// A clash as a poster, as its room's head is drawn (ClashRoom): the region and the pot on top, the flags facing across
// a VS, the organiser and the way in at the foot. A side with no country yet waits for one.
function ListRow({clash, ground, country, mostCountries, shown, onJoin}: {
    clash: Clash, ground?: BoardGround, country: string, mostCountries: number, shown: boolean, onJoin?: () => void
}) {
    const teams = teamsOf(clash, country)
    const bet = clash.players.reduce((sum, player) => sum + player.bet.count, 0)
    const own = teams.find((team) => team.country === country)
    const full = own ? own.players.length >= clash.teamSize : teams.length >= mostCountries

    return <li className={shown ? "clash-poster panel-box clash-poster--shown" : "clash-poster panel-box"}>
        <div className="clash-poster-top">
            <span className="clash-poster-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</span>
            <span className="clash-poster-pot" role="img" aria-label={t("clashes.tilesBet", {count: bet})}>
                <span className="clash-tile clash-tile--big"/>{translator().number(bet)}
            </span>
        </div>
        <PosterSides clash={clash} country={country}/>
        <div className="clash-poster-foot">
            <span className="clashes-organiser">
                <CrownIcon/>
                <PlayerName accountId={clash.organiser} className="clashes-name"/>
            </span>
            {full
                ? <span className="chip clashes-full">{t("clashes.full")}</span>
                : onJoin && <button type="button" className="button button-action display clash-poster-join" onClick={onJoin}>{t("clashes.join")}</button>}
        </div>
    </li>
}

// The poster's flags, each with its seats taken, facing across a VS.
function PosterSides({clash, country}: {clash: Clash, country: string | undefined}) {
    const [first, ...others] = teamsOf(clash, country)
    const side = (team: typeof first | undefined, at: "home" | "away") => team
        ? <li key={team.country} className={`clash-poster-side clash-poster-side--${at}`}
              aria-label={`${translator().country(team.country)} ${t("clashes.seatsTaken", {taken: team.players.length, seats: clash.teamSize})}`}>
            <CountryFlag code={team.country}/>
            <span className="clash-poster-seats" aria-hidden="true">{t("clashes.seatsTaken", {taken: team.players.length, seats: clash.teamSize})}</span>
        </li>
        : <li key={at} className={`clash-poster-side clash-poster-side--${at}`} aria-label={t("clashes.rival")}>
            <span className="clash-side-unknown" aria-hidden="true">?</span>
        </li>

    return <ul className="clash-poster-sides">
        {side(first, "home")}
        <li className="clash-poster-vs display" aria-hidden="true">{t("clashes.versus")}</li>
        {others.length > 0 ? others.map((team) => side(team, "away")) : side(undefined, "away")}
    </ul>
}

function Create({backend, ground, level, accountId, act, reread, onBack}: Shared & {ground: BoardGround, onBack: () => void}) {
    const rules = useClashes((state) => state.rules)!
    const regions = useRegions(backend, ground, level, accountId)
    // The form lives in the door: a phone turned sideways moves the place, and the form goes with it.
    const draft = useClashDoor((door) => door.draft) ?? {seats: 1, count: 0}
    const draw = (change: Partial<typeof draft>) => useClashDoor.getState().draw({...draft, ...change})
    const seats = draft.seats
    const [busy, setBusy] = useState(false)
    const region = regions?.find((r) => r.province === draft.province) ?? regions?.[0]
    const centre = useMemo(() => region && regionCentre(ground.positions, ground.province, region.province), [ground, region])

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
                       void act(() => backend.create(region.province, seats, bet.count)).then((made) => {
                           setBusy(false)
                           if (!made) return
                           useClashDoor.getState().draw(undefined)
                           reread()
                       })
                   }}/>
        <button type="button" className="button button-secondary" onClick={onBack}>{t("common.back")}</button>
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
    // A closed room is its poster stamped with what happened, then why, then the list back.
    if (closed) return <div className="clash-closed panel-box" role="status">
        <p className="clash-poster-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
        <div className="clash-closed-art">
            <PosterSides clash={clash} country={clash.players.find((player) => player.accountId === accountId)?.country}/>
            <p className="clash-closed-stamp display">{t(CLOSED_HEAD[closed] ?? "clashes.calledOff")}</p>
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
        }}/>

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
    const mine = result.outcomes.find((outcome) => outcome.accountId === accountId)
    const country = clash.players.find((player) => player.accountId === accountId)?.country
    const won = country !== undefined && result.ranking[0] === country
    const outcomes = new Map(result.outcomes.map((outcome) => [outcome.accountId, outcome]))

    return <div className="clash-result">
        <h3 className={won ? "clash-result-head clash-result-head--won display" : "clash-result-head display"}>
            {t(won ? "clashes.won" : "clashes.lost")}
        </h3>
        <p className="clash-room-region">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
        {mine && <p className="clash-result-mine">
            <Delta won={mine.won} lost={mine.lost}/>
        </p>}
        <ol className="clash-result-list">
            {result.ranking.map((team, i) => <li key={team}
                                                 className={team === country ? "clash-result-team panel-box clash-result-team--mine" : "clash-result-team panel-box"}
                                                 aria-current={team === country ? "true" : undefined}>
                <h4 className="clash-team-head">
                    <span className="clash-result-rank display">{translator().number(i + 1)}</span>
                    <CountryFlag code={team}/>
                    <span className="clash-team-name">{translator().country(team)}</span>
                </h4>
                <ul className="clash-result-players">
                    {clash.players.filter((player) => player.country === team).map((player) => {
                        const outcome = outcomes.get(player.accountId)
                        return <li key={player.accountId}>
                            <PlayerName accountId={player.accountId} className="clash-seat-name"/>
                            {outcome && <Delta won={outcome.won} lost={outcome.lost}/>}
                        </li>
                    })}
                </ul>
            </li>)}
        </ol>
        <button type="button" className="button button-action display" onClick={onDone}>{t("common.ok")}</button>
    </div>
}

// The regions the player may open a clash over as cards in a row, as the shop's plans are picked (shop/PlanCards.tsx),
// each with the share the player holds as the titles' track bar (titles/Titles.css).
function RegionCards({regions, picked, ground, onPick}: {
    regions: readonly Region[], picked: number, ground: BoardGround, onPick: (province: number) => void
}) {
    const label = useId()
    return <div className="clash-field">
        <span className="menu-label" id={label}>{t("clashes.region")}</span>
        <div className="clash-regions" role="radiogroup" aria-labelledby={label}>
            {regions.map((region) => {
                const chosen = region.province === picked
                return <button key={region.province}
                               type="button"
                               role="radio"
                               aria-checked={chosen}
                               className={chosen ? "clash-region clash-region--picked" : "clash-region"}
                               ref={chosen ? (button) => button?.scrollIntoView?.({block: "nearest", inline: "nearest"}) : undefined}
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

// The regions the player may open a clash over, from the tiles it holds now: undefined until read.
function useRegions(backend: ClashesBackend, ground: BoardGround | undefined, level: number | undefined, accountId: string | undefined): Region[] | undefined {
    const rules = useClashes((state) => state.rules)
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
