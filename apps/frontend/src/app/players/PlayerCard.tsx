import {useCallback, useEffect, useId, useRef, useState} from "react"
import {PastName, PlayerInfo, PlayerInfoBackend, PlayerLine} from "../../backends/player.ts"
import {PlayerTitle} from "../../backends/progression.ts"
import {PlayerReporter} from "../../backends/support.ts"
import {useBadge, useBadges} from "../badges/badgesStore.ts"
import {authorStyle} from "../chat/authorStyle.ts"
import {refreshWornIdentity} from "../cosmetics/useWornIdentity.ts"
import WornLook from "../cosmetics/WornLook.tsx"
import AdminCrown from "../components/AdminCrown.tsx"
import Bubble, {BUBBLE_MS} from "@clickplanet/ui/Bubble.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import {ClockIcon} from "@clickplanet/ui/icons.tsx"
import Modal from "../components/Modal.tsx"
import {StatTile, StatTiles} from "@clickplanet/ui/StatTiles.tsx"
import ReportPlayerModal from "../support/ReportPlayerModal.tsx"
import LevelChip from "../level/LevelChip.tsx"
import OgStamp from "../titles/OgStamp.tsx"
import TitleBanner from "../titles/TitleBanner.tsx"
import TitleEmblem from "../titles/TitleEmblem.tsx"
import TitleName from "../titles/TitleName.tsx"
import {metalOf, OG} from "../titles/titleArt.ts"
import {truncate} from "../truncate.ts"
import {daysSince, sinceSeen} from "../../domain/lastActive.ts"
import GuestMedal from "./GuestMedal.tsx"
import PlayerTakesByCountry from "./PlayerTakesByCountry.tsx"
import {rosterEntries, useRoster} from "./rosterStore.ts"
import {usePlayerInfo} from "./usePlayerInfo.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import "./PlayerCard.css"

const NAME_MAX_LENGTH = 24

export type PlayerCardProps = {
    player: PlayerLine
    entry?: "tag" | "profile"
    backend: PlayerInfoBackend
    // With it the card offers to report the player.
    reporter?: PlayerReporter
    // Given on the viewer's own card while it plays as a guest: the card ends on the sign-in door.
    onSignIn?: () => void
    onClose: () => void
}

export default function PlayerCard({player, entry, backend, reporter, onSignIn, onClose}: PlayerCardProps) {
    const [reporting, setReporting] = useState(false)
    const state = usePlayerInfo(backend, player)
    const badge = useBadge(player.accountId)
    // A card can be opened from an old chat message, then stay open while
    // the player changes sides. The live roster has the current emblem.
    const active = useRoster((roster) => rosterEntries(roster).find((entry) => entry.accountId === player.accountId)?.countryCode)
    const code = active || player.countryCode
    const country = translator().country(code)

    const admin = player.admin || (state.kind === "ready" && state.info.admin)
    const color = state.kind === "ready" ? state.info.color : player.color
    const info = state.kind === "ready" ? state.info : undefined
    const title = <span className="player-card-title" style={authorStyle({...player, color})}>
        {info?.level && <LevelChip level={info.level.level}/>}
        <bdi>{truncate(player.name, NAME_MAX_LENGTH)}</bdi>
        {admin && <AdminCrown size={26}/>}
        {info?.titles.some((held) => held.id === OG) && <OgStamp/>}
    </span>
    // The card reads the player afresh, and its badge with it, so the title worn agrees with the titles held.
    useEffect(() => {
        useBadges.getState().expire(player.accountId)
        if (player.accountId && !player.guest) refreshWornIdentity(player.accountId)
    }, [player.accountId, player.guest])
    const worn = info && badge?.wornTitle
    const frame = worn ? ` title-frame-${metalOf(worn)}` : ""

    if (reporting && reporter) {
        return <ReportPlayerModal accountId={player.accountId}
                                  name={player.name}
                                  reporter={reporter}
                                  onClose={() => setReporting(false)}/>
    }

    const guest = state.kind === "guest"
    const signIn = guest && onSignIn && <button type="button"
                                                className="button button-action player-card-sign-in"
                                                onClick={onSignIn}>
        {t("common.signIn")}
    </button>
    const report = reporter && player.accountId !== "" && <button type="button"
                                                                  className="button button-secondary button-mini player-card-report"
                                                                  onClick={() => setReporting(true)}>
        {t("player.report")}
    </button>

    return <Modal title={title} className={`player-card${frame}`} footer={signIn || report} onClose={onClose}>
        <div className="player-card-who">
            <span className="player-card-country" role="img" aria-label={country} title={country}>
                <CountryFlag code={code}/>
            </span>
            <span className="player-card-country-name">{country}</span>
            {active !== undefined ? <Online/> : info && <LastActive info={info}/>}
        </div>
        {info && <PastNames names={info.pastNames}/>}
        {player.accountId && !player.guest && !info?.guest && state.kind !== "missing" &&
            <WornLook accountId={player.accountId} countryId={code}
                      name={player.name} color={color} entry={entry} onClose={onClose}/>}

        {state.kind === "loading" && <p className="player-card-note" role="status">{t("common.loading")}</p>}
        {state.kind === "missing" && <p className="player-card-note">{t("player.gone")}</p>}
        {state.kind === "failed" && <p className="player-card-note">{t("player.statsFailed")}</p>}
        {guest && <GuestRank/>}
        {worn && <TitleBanner title={worn}/>}
        {info && <PlayerTitles titles={info.titles}/>}
        {info && <PlayerStats info={info}/>}
        {info && <PlayerTakesByCountry playsFor={info.playsFor} playsAgainst={info.playsAgainst}/>}
    </Modal>
}

// A guest has no titles yet: the plate a title would wear, locked, and an empty rack for the medals to come.
const RACK = 3

function GuestRank() {
    return <>
        <div className="panel-box title-banner player-card-guest-rank">
            <GuestMedal size={72}/>
            <div className="title-banner-text">
                <div className="title-banner-name">{t("player.guest")}</div>
            </div>
        </div>
        <ul className="player-card-titles player-card-rack" aria-hidden="true">
            {Array.from({length: RACK}, (_, i) => <li key={i}><GuestMedal size={48}/></li>)}
        </ul>
    </>
}

// The names the player went by before, so the others know who it was.
function PastNames({names}: {names: PastName[]}) {
    if (names.length === 0) return null

    const list = translator().list(names.map((past) => past.name), "unit")
    return <p className="player-card-past-names">
        {rich("player.pastNames", {names: <span className="player-card-past-names-list">{list}</span>})}
    </p>
}

type Shown = "pressed" | "hovered"

function PlayerTitles({titles}: {titles: PlayerTitle[]}) {
    const [shown, setShown] = useState<{id: string, mode: Shown}>()
    const hide = useCallback(() => setShown(undefined), [])

    useEffect(() => {
        if (shown?.mode !== "pressed") return
        const timer = setTimeout(hide, BUBBLE_MS)
        return () => clearTimeout(timer)
    }, [shown, hide])

    if (titles.length === 0) return null

    return <ul className="player-card-titles" aria-label={t("player.titles")}>
        {titles.map((title) => <li key={title.id}>
            <HeldTitle title={title}
                       shown={shown?.id === title.id ? shown.mode : undefined}
                       onShow={(mode) => setShown({id: title.id, mode})}
                       onHide={hide}/>
        </li>)}
    </ul>
}

type HeldTitleProps = {
    title: PlayerTitle
    shown?: Shown
    onShow: (mode: Shown) => void
    onHide: () => void
}

function HeldTitle({title, shown, onShow, onHide}: HeldTitleProps) {
    const button = useRef<HTMLButtonElement>(null)
    const described = useId()
    const medal = <>
        <TitleEmblem title={title} size={48}/>
        <TitleName className="player-card-held-name" title={title}/>
    </>
    if (!title.feat) return <div className="player-card-held">{medal}</div>

    return <>
        <button type="button"
                ref={button}
                className="player-card-held"
                aria-describedby={described}
                onClick={() => shown === "pressed" ? onHide() : onShow("pressed")}
                onPointerEnter={(event) => event.pointerType === "mouse" && !shown && onShow("hovered")}
                onPointerLeave={(event) => event.pointerType === "mouse" && shown === "hovered" && onHide()}>
            {medal}
            <span id={described} hidden>{title.feat}</span>
        </button>
        {shown && <Bubble anchor={button} onLost={onHide}>{title.feat}</Bubble>}
    </>
}

// The streak freezes held are the own account's alone: another player's card passes none.
export function PlayerStats({info, freezes}: {info: PlayerInfo, freezes?: number}) {
    return <StatTiles>
        <StatTile label={t("player.tilesTaken")} value={translator().number(info.tilesTaken)}/>
        <StatTile label={t("player.streak")} value={t("common.days", {count: info.streakCurrent})}/>
        <StatTile label={t("player.bestStreak")} value={t("common.days", {count: info.streakBest})}/>
        {freezes !== undefined && freezes > 0 && <StatTile label={t("player.freezes")} value={translator().number(freezes)}/>}
        {info.createdAt !== undefined && <StatTile label={t("player.playingSince")}
                                                   value={translator().dateTime(info.createdAt, {dateStyle: "medium"})}/>}
    </StatTiles>
}

// The player is on the roster now, beside its flag.
function Online() {
    return <span className="player-card-seen">
        <span className="player-card-seen-separator" aria-hidden="true">·</span>
        <span className="player-card-online-dot" aria-hidden="true"/>
        {t("player.online")}
    </span>
}

// When a page of the player was last open, beside its flag; before it was kept, the day it last took a tile.
function LastActive({info}: {info: PlayerInfo}) {
    const now = Date.now()
    const when = info.lastSeenAt !== undefined ? seenAgo(info.lastSeenAt, now)
        : info.lastPlayedDay !== undefined ? playedAgo(info.lastPlayedDay, now)
            : undefined
    if (when === undefined) return null

    const label = t("player.lastActive")
    return <span className="player-card-seen" title={label} aria-label={`${label}: ${when}`} role="note">
        <span className="player-card-seen-separator" aria-hidden="true">·</span>
        <ClockIcon size={14}/>
        <span aria-hidden="true">{when}</span>
    </span>
}

function seenAgo(at: number, now: number): string {
    const since = sinceSeen(at, now)
    return since.unit === "now" ? t("player.seenJustNow") : translator().before(since.count, since.unit)
}

function playedAgo(day: string, now: number): string {
    const days = daysSince(day, now)
    return days === 0 ? t("player.activeToday")
        : days === 1 ? t("player.activeYesterday")
            : t("player.activeDaysAgo", {count: days})
}
