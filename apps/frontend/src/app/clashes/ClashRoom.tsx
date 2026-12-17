import {type CSSProperties, type ReactNode, useEffect, useLayoutEffect, useRef, useState} from "react"
import {CheckIcon, CloseIcon, CrownIcon} from "@clickplanet/ui/icons.tsx"
import {isOpen, type Clash, type ClashPlayer, potOf} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import Modal from "../components/Modal.tsx"
import LevelChip from "../level/LevelChip.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import {nameOf} from "../nameplates/nameplate.ts"
import {useNameplate} from "../nameplates/nameplatesStore.ts"
import type {PlaySound} from "../sound/soundPlayer.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {flashKey, rulesFlashKey, useClashes} from "./clashesStore.ts"
import {regionName, useClashDoor} from "./clashDoor.ts"
import ClashGameTag from "./ClashGameTag.tsx"
import ClashBuyIn from "./ClashBuyIn.tsx"
import ClashTestChip from "./ClashTestChip.tsx"
import {WinnerIcon} from "./ClashIcons.tsx"
import ClashStrip from "./ClashStrip.tsx"
import {teamsOf} from "./clashTeams.ts"
import "./ClashRoom.css"

export type RoomProps = {
    clash: Clash
    ground?: BoardGround
    accountId?: string
    play?: PlaySound
    onReady: () => void
    onBet?: () => void
    onLeave: () => void
    onKick: (accountId: string) => void
    onLock: () => void
    onChange?: () => void
    chatButton?: ReactNode
}

export const FLASH_MS = 1_600
const COUNT_MS = 700
const MOST_FLYING = 6

export function Room({clash, ground, accountId, play, onReady, onBet, onLeave, onKick, onLock, onChange, chatButton}: RoomProps) {
    const me = clash.players.find((player) => player.accountId === accountId)
    const organising = clash.organiser === accountId
    const open = isOpen(clash)
    const custom = clash.buyIn === undefined
    const teams = teamsOf(clash, me?.country)
    const allReady = clash.players.length > 0 && clash.players.every((player) => player.ready)
    const full = teams.length >= 2 && teams.every((team) => team.players.length === clash.teamSize)
    const set = allReady && full && open
    const mostCountries = useClashes((state) => state.rules?.mostCountries ?? 2)
    const short = useClashes((state) => accountId === undefined ? undefined : state.shorts[flashKey(clash.id, accountId)])
    const stop = useClashes((state) => state.stops[clash.id])
    const pot = potOf(clash)
    const room = useRef<HTMLDivElement>(null)
    const potRef = useRef<HTMLParagraphElement>(null)
    const [leaving, setLeaving] = useState(false)

    useRoomSounds(clash, set, play)
    useTileFlights(clash, room, potRef)

    const spots = open ? Math.max(0, mostCountries - teams.length) : 0
    const crowded = teams.length > 2

    return <div ref={room} className={set ? "clash-room clash-room--set" : "clash-room"}>
        <header className="clash-pot">
            <h3 className="clash-pot-region display">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</h3>
            <div className="clash-pot-rules">
                <ClashRules clash={clash}/>
                {clash.buyIn !== undefined && <ClashBuyIn count={clash.buyIn}/>}
                {custom && organising && open && onChange &&
                    <button type="button" className="button button-secondary clash-rules-edit" onClick={onChange}>{t("clashes.changeRules")}</button>}
            </div>
            <div className="clash-pot-line">
                <Pot count={pot} potRef={potRef}/>
                <p className="clash-pot-label">{t("clashes.potLabel", {count: pot})}</p>
            </div>
            <p className="clash-pot-rule"><WinnerIcon className="clash-pot-rule-icon"/>{t("clashes.firstTakesAll")}</p>
            <ClashStrip clash={clash} own={me?.country} spots={spots}/>
            {chatButton}
            {clash.phase === "locking" && <p className="clash-note" role="status">{t("clashes.locking")}</p>}
            {(clash.phase === "reopening" || clash.phase === "cancelling") &&
                <p className="clash-note" role="status">{t("clashes.givingBack")}</p>}
        </header>
        {stop === "mapBusy" && (open || clash.phase === "reopening") &&
            <p className="clash-short panel-box" role="status">{t("clashes.mapBusy")}</p>}
        {me?.short && (open || clash.phase === "reopening" || short) && <p className="clash-short panel-box" role="status">
            {short
                ? t("clashes.shortHeld", {held: translator().number(short.held), count: short.count})
                : t("clashes.shortMine")}
        </p>}
        {(open || clash.phase === "reopening") && clash.players
            .filter((player) => player.short && player.accountId !== accountId)
            .map((player) => <ShortNote key={player.accountId} accountId={player.accountId}/>)}
        <div className={crowded ? "clash-sides clash-sides--four" : "clash-sides"} style={{"--seats": clash.teamSize} as CSSProperties}>
            {teams.map((team, i) => <Side key={team.country}
                                          clash={clash}
                                          country={team.country}
                                          players={team.players}
                                          at={i % 2 === 0 ? "home" : "away"}
                                          accountId={accountId}
                                          onBet={open && custom ? onBet : undefined}
                                          onKick={organising && open ? onKick : undefined}/>)}
        </div>
        {open && me && <div className="clash-actions">
            {custom && <button type="button"
                              className={me.ready ? "button display clash-ready clash-ready--on" : "button button-action display clash-ready"}
                              aria-pressed={me.ready}
                              onClick={me.ready ? undefined : onReady}>
                {me.ready && <CheckIcon/>}
                {t("clashes.ready")}
            </button>}
            {!custom && me.short && <button type="button" className="button button-action display" onClick={onReady}>
                {t("clashes.checkTiles")}
            </button>}
            {organising && <button type="button"
                                   className={set ? "button button-gold display clash-start clash-start--set" : "button button-gold display clash-start"}
                                   disabled={!set}
                                   onClick={onLock}>
                {t("clashes.start")}
            </button>}
            <button type="button" className="button button-secondary display clash-leave"
                    onClick={organising ? () => setLeaving(true) : onLeave}>{t("clashes.leave")}</button>
        </div>}
        {open && organising && leaving && <Modal title={t("clashes.leaveTitle")}
                                                 footer={<div className="clash-confirm">
                                                     <button type="button" className="button" onClick={() => setLeaving(false)}>{t("common.cancel")}</button>
                                                     <button type="button" className="button button-action display" onClick={() => {
                                                         setLeaving(false)
                                                         onLeave()
                                                     }}>{t("clashes.leave")}</button>
                                                 </div>}
                                                 onClose={() => setLeaving(false)}>
            <p className="clash-confirm-text">{t("clashes.leaveFinal")}</p>
        </Modal>}
    </div>
}

function ClashRules({clash}: {clash: Clash}) {
    const flashing = useFlashing(useClashes((state) => state.flashes[rulesFlashKey(clash.id)]))
    return <span className={flashing ? "clash-rules clash-rules--flash" : "clash-rules"}>
        <ClashTestChip clash={clash}/>
        <ClashGameTag game={clash.game}/>
        <span className="chip clash-rules-seats">{t("clashes.seatsVs", {count: clash.teamSize})}</span>
    </span>
}

function ShortNote({accountId}: {accountId: string}) {
    const name = nameOf(useNameplate(accountId))
    return <p className="clash-short panel-box" role="status">{t("clashes.shortOther", {player: name})}</p>
}

type SideProps = {
    clash: Clash
    country: string
    players: ClashPlayer[]
    at: "home" | "away"
    accountId?: string
    onBet?: () => void
    onKick?: (accountId: string) => void
}

function Side({clash, country, players, at, accountId, onBet, onKick}: SideProps) {
    return <section className={`clash-side clash-side--${at}`}>
        <h4 className="clash-side-head">
            <CountryFlag code={country}/>
            <span className="clash-side-name display">{translator().country(country)}</span>
        </h4>
        <ul className="clash-slots">
            {players.map((player) => <Slot key={player.accountId}
                                           clash={clash}
                                           player={player}
                                           mine={player.accountId === accountId}
                                           onBet={player.accountId === accountId ? onBet : undefined}
                                           onKick={onKick && player.accountId !== accountId ? onKick : undefined}/>)}
            {Array.from({length: Math.max(0, clash.teamSize - players.length)}, (_, i) =>
                <li key={`empty-${i}`} className="clash-slot clash-slot--empty">
                    <span className="clash-slot-name">{t("clashes.emptySeat")}</span>
                </li>)}
        </ul>
    </section>
}

function Slot({clash, player, mine, onBet, onKick}: {
    clash: Clash, player: ClashPlayer, mine: boolean, onBet?: () => void, onKick?: (accountId: string) => void
}) {
    const flashed = useClashes((state) => state.flashes[flashKey(clash.id, player.accountId)])
    const flashing = useFlashing(flashed)
    const name = nameOf(useNameplate(player.accountId))
    const [kicking, setKicking] = useState(false)
    const classes = ["clash-slot", mine && "clash-slot--mine", player.ready && "clash-slot--ready", flashing && "clash-slot--flash",
        player.short && "clash-slot--short"]
    const bet = player.stake.length < player.bet.count
        ? t("clashes.stakeOfBet", {stake: translator().number(player.stake.length), bet: translator().number(player.bet.count)})
        : translator().number(player.bet.count)
    const betAmount = <><span className="clash-tile" aria-hidden="true"/>{bet}</>
    const betLabel = `${t("clashes.changeBet")} (${t("clashes.tilesBet", {count: player.bet.count})})`

    return <li className={classes.filter(Boolean).join(" ")} data-account={player.accountId}>
        <span className="clash-slot-light"
              role="img"
              aria-label={player.ready ? t("clashes.ready") : undefined}
              aria-hidden={player.ready ? undefined : true}/>
        <span className="clash-slot-who">
            {player.accountId === clash.organiser && <CrownIcon/>}
            <PlayerName accountId={player.accountId} className="clash-slot-name" ownDirection/>
        </span>
        <span className="clash-slot-meta">
            {player.level !== undefined && <LevelChip level={player.level}/>}
            {onBet
                ? <button type="button" className="chip clash-slot-bet clash-slot-bet--edit"
                          aria-label={betLabel} title={betLabel} onClick={onBet}>
                    {betAmount}
                    <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor"
                         strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                        <path d="m3 10-.7 3.7L6 13l7.2-7.2a1.2 1.2 0 0 0 0-1.7L11.9 2.8a1.2 1.2 0 0 0-1.7 0L3 10Zm5.6-5.6 3 3"/>
                    </svg>
                </button>
                : <span className="chip clash-slot-bet">{betAmount}</span>}
        </span>
        {player.short && <span className="chip chip-loss clash-slot-short">{t("clashes.short")}</span>}
        {player.bet.count > 0 && <button type="button" className="clash-slot-peek" aria-label={t("clashes.showStake", {player: name})}
                                         onClick={() => useClashDoor.getState().peekAt(player.accountId)}/>}
        {onKick && <button type="button" className="icon-button clash-kick" aria-label={t("clashes.kick", {player: name})}
                           onClick={() => setKicking(true)}><CloseIcon/></button>}
        {onKick && kicking && <Modal title={t("clashes.kickTitle", {player: name})}
                                     footer={<div className="clash-confirm">
                                         <button type="button" className="button" onClick={() => setKicking(false)}>{t("common.cancel")}</button>
                                         <button type="button" className="button button-action display" onClick={() => {
                                             setKicking(false)
                                             onKick(player.accountId)
                                         }}>{t("clashes.kickConfirm")}</button>
                                     </div>}
                                     onClose={() => setKicking(false)}>
            <p className="clash-confirm-text">{t("clashes.kickFinal", {player: name})}</p>
        </Modal>}
    </li>
}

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

function useTileFlights(clash: Clash, room: React.RefObject<HTMLDivElement>, pot: React.RefObject<HTMLParagraphElement>) {
    const bets = useRef<Map<string, number>>()
    useLayoutEffect(() => {
        const was = bets.current
        bets.current = new Map(clash.players.map((player) => [player.accountId, player.stake.length]))
        if (!was || !room.current || !pot.current) return
        if (window.matchMedia?.("(prefers-reduced-motion: reduce)").matches) return
        const to = pot.current.getBoundingClientRect()
        for (const player of clash.players) {
            const grew = player.stake.length - (was.get(player.accountId) ?? 0)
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
    }, [clash, room, pot])
}

function useRoomSounds(clash: Clash, set: boolean, play: PlaySound | undefined) {
    const was = useRef<{players: number, ready: number, bets: string, set: boolean}>()
    useEffect(() => {
        const now = {
            players: clash.players.length,
            ready: clash.players.filter((player) => player.ready).length,
            bets: clash.players.map((player) => `${player.accountId}:${player.bet.count}`).join(),
            set,
        }
        const before = was.current
        was.current = now
        if (!before || !play) return
        if (now.set && !before.set) play("clashAllReady")
        else if (now.ready > before.ready) play("clashReady")
        else if (now.players > before.players) play("clashJoin")
        else if (now.bets !== before.bets) play("clashBet")
    }, [clash, set, play])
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
