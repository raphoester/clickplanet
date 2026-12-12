import {useId, useState} from "react"
import {PlayerInfoBackend} from "../../backends/player.ts"
import {CountryTiles, PlayerTitle} from "../../backends/progression.ts"
import {Reaction} from "../../backends/chat.ts"
import {Country} from "../../domain/countries.ts"
import {takenCount} from "../../domain/standings.ts"
import Modal from "../components/Modal.tsx"
import WornLook from "../cosmetics/WornLook.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import {ChevronIcon} from "@clickplanet/ui/icons.tsx"
import {authorStyle} from "../chat/authorStyle.ts"
import {REACTION_IMAGES} from "../chat/reactionsAsset.ts"
import {CountryList} from "../players/PlayerTakesByCountry.tsx"
import {usePlayerInfo} from "../players/usePlayerInfo.ts"
import {useOwnStreak} from "../badges/badgesStore.ts"
import TitleEmblem from "../titles/TitleEmblem.tsx"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useOwnTakes} from "../clicks/useAcceptedClicks.ts"
import {youLabel} from "../youLabel.ts"
import type {YouPlaceProps} from "../Menu.tsx"
import {AccountState, AccountStore} from "./accountStore.ts"
import {useAccount} from "./useAccount.ts"
import {AccountSettings} from "./AccountPanel.tsx"
import ProfileAccount from "./ProfileAccount.tsx"
import ProfileTracks from "./ProfileTracks.tsx"
import {useTakesByCountry, useTitles} from "./useProgress.ts"
import DeleteAccountModal from "./DeleteAccountModal.tsx"
import {t, translator} from "../../i18n/page.ts"
import LevelProgress from "../level/LevelProgress.tsx"
import FreezeIcon from "../streak/FreezeIcon.tsx"
import FreezeOffer from "../streak/FreezeOffer.tsx"
import {sellsFreeze, useFreezeRevision} from "../streak/freezeStore.ts"
import {useWallet} from "../wallet/walletStore.ts"
import "./ProfileModal.css"

type Ready = Extract<AccountState, {kind: "ready"}>

const FIRE = REACTION_IMAGES.get(Reaction.FIRE)?.url
const COUNTRIES_SHOWN = 3

const DAY: Intl.DateTimeFormatOptions = {dateStyle: "medium"}

export type ProfileModalProps = YouPlaceProps & {
    country?: Country
    onClose: () => void
}

// The desktop's "You". A signed-in player sees its own card at full width: the worn title and the stats on top,
// the medals, the tracks and the countries fought for and against under them, and the account beside. What is long
// (every rank of a track, every country fought) opens on demand, so the card reads at a glance. A guest sees only the
// sign-in.
export default function ProfileModal({account: store, linkedMultiplier, playerInfo, listenForClicks, clips, emails, country, onClose}: ProfileModalProps) {
    const account = useAccount(store)
    const [confirmingDelete, setConfirmingDelete] = useState(false)

    if (account.kind !== "ready") return null

    // One dialog at a time: the confirmation takes the profile's place, as a report takes a player card's.
    if (confirmingDelete) {
        return <DeleteAccountModal linked={account.me.linked}
                                   busy={account.busy === "deleteAccount"}
                                   onConfirm={() => void store.deleteAccount().then(() => setConfirmingDelete(false))}
                                   onClose={() => setConfirmingDelete(false)}/>
    }

    if (account.me.linked.length === 0) {
        return <Modal title={youLabel(false)} className="profile-modal profile-modal--guest" onClose={onClose}>
            <AccountSettings state={account}
                             store={store}
                             linkedMultiplier={linkedMultiplier}
                             clips={clips}
                             emails={emails}
                             onDelete={() => setConfirmingDelete(true)}/>
        </Modal>
    }

    const name = account.username
    const title = name
        ? <span className="profile-modal-name" style={authorStyle({color: account.color, guest: false})}><bdi>{name}</bdi></span>
        : youLabel(true)

    return <Modal title={title} className="profile-modal" onClose={onClose}>
        <Profile account={account}
                 store={store}
                 country={country}
                 onClose={onClose}
                 stats={name && account.accountId ? {backend: playerInfo, accountId: account.accountId} : undefined}
                 listenForClicks={listenForClicks}
                 aside={<ProfileAccount state={account}
                                        store={store}
                                        clips={clips}
                                        emails={emails}
                                        onDelete={() => setConfirmingDelete(true)}/>}/>
    </Modal>
}

type ProfileProps = {
    account: Ready
    store: AccountStore
    country?: Country
    stats?: {backend: PlayerInfoBackend, accountId: string}
    listenForClicks?: ListenForClicks
    onClose: () => void
    aside: React.ReactNode
}

function Profile({account, store, country, stats, listenForClicks, onClose, aside}: ProfileProps) {
    const [titles, reread] = useTitles(store, account.me, listenForClicks)
    const taken = useTakesByCountry(store, account.me, listenForClicks)
    const dashboard = titles.kind === "ready" ? titles.dashboard : undefined
    const revision = useFreezeRevision()

    return <div className="profile">
        <div className="panel-box profile-hero">
            {dashboard?.worn && <span className="profile-hero-medal"><TitleEmblem title={dashboard.worn} size={112} ribbon/></span>}
            <div className="profile-hero-who">
                {dashboard?.worn && <WornTitle title={dashboard.worn}/>}
                {country && <span className="profile-hero-country">
                    <CountryFlag code={country.code}/>{t("profile.playsFor", {country: translator().country(country.code)})}
                </span>}
                <LevelProgress/>
            </div>
            {stats && <OwnStats key={stats.accountId + revision} {...stats} listenForClicks={listenForClicks}/>}
        </div>

        <div className="profile-columns">
            <div className="profile-main">
                {account.accountId && <WornLook accountId={account.accountId}
                                                countryId={country?.code ?? ""}
                                                name={account.username ?? youLabel(true)}
                                                color={account.color}
                                                own onClose={onClose}/>}
                {titles.kind === "loading" && <p className="account-text" role="status">{t("common.loading")}</p>}
                {titles.kind === "failed" && <p className="account-failure" role="alert">{t("profile.titlesFailed")}</p>}
                {dashboard && <Medals worn={dashboard.worn} wearable={dashboard.wearable} store={store} onWorn={reread}/>}
                {dashboard && dashboard.tracks.length > 0 && <ProfileTracks tracks={dashboard.tracks}/>}
                {taken && (taken.playsFor.length > 0 || taken.playsAgainst.length > 0) && <div className="profile-takes-by-country">
                    <Countries title={t("profile.foughtFor")} countries={taken.playsFor}/>
                    <Countries title={t("profile.foughtAgainst")} countries={taken.playsAgainst}/>
                </div>}
            </div>
            {aside}
        </div>
    </div>
}

function WornTitle({title}: {title: PlayerTitle}) {
    return <>
        <span className="profile-hero-title">{title.name}</span>
        {title.rank && <span className="profile-hero-rank">
            {t("profile.wornRank", {track: title.rank.trackName, rank: title.rank.number, ranks: title.rank.count})}
        </span>}
    </>
}

function OwnStats({backend, accountId, listenForClicks}: {backend: PlayerInfoBackend, accountId: string, listenForClicks?: ListenForClicks}) {
    const freeze = useWallet(sellsFreeze)
    const state = usePlayerInfo(backend, {accountId, guest: false}, freeze)
    const takes = useOwnTakes(listenForClicks)
    useOwnStreak(accountId, state.kind === "ready" ? state.info.streakCurrent : undefined)
    if (state.kind !== "ready") return null

    const info = state.info
    const stats = <dl className="profile-stats">
        <Stat label={t("profile.tilesTaken")} value={translator().number(info.tilesTaken + takenCount(takes))}/>
        <Stat label={t("profile.streak")} value={t("common.days", {count: info.streakCurrent})} flame/>
        <Stat label={t("profile.bestStreak")} value={t("common.days", {count: info.streakBest})} flame faded/>
        {!freeze && info.freezesHeld > 0 && <Stat label={t("profile.freezes")} value={translator().number(info.freezesHeld)} freeze/>}
        {info.createdAt !== undefined && <Stat label={t("profile.playingSince")} value={translator().dateTime(info.createdAt, DAY)}/>}
    </dl>
    return freeze ? <div className="profile-freezes">{stats}<FreezeOffer stock={info}/></div> : stats
}

function Stat({label, value, flame, faded, freeze}: {label: string, value: string, flame?: boolean, faded?: boolean, freeze?: boolean}) {
    return <div className="profile-stat">
        <dt>{label}</dt>
        <dd>
            {flame && FIRE && <img src={FIRE}
                                   alt=""
                                   width={28}
                                   height={28}
                                   draggable={false}
                                   className={faded ? "profile-stat-flame profile-stat-flame--faded" : "profile-stat-flame"}/>}
            {freeze && <FreezeIcon size={28}/>}
            {value}
        </dd>
    </div>
}

function Medals({worn, wearable, store, onWorn}: {worn?: PlayerTitle, wearable: PlayerTitle[], store: AccountStore, onWorn: () => void}) {
    const [wearing, setWearing] = useState<string>()
    const titleId = useId()

    const wear = (id: string) => {
        setWearing(id)
        store.wearTitle(id)
            .then(onWorn, (e) => console.error("Could not wear the title", e))
            .finally(() => setWearing(undefined))
    }

    return <section className="profile-section" aria-labelledby={titleId}>
        <div className="profile-section-head">
            <h3 className="profile-section-title" id={titleId}>{t("profile.titles")}</h3>
            {wearable.length > 0 && <span className="menu-label">{t("profile.pressMedal")}</span>}
        </div>
        {wearable.length === 0
            ? <p className="account-text">{t("profile.noTitle")}</p>
            : <div className="profile-medals" role="radiogroup" aria-label={t("profile.wearTitle")}>
                {wearable.map((title) => {
                    const checked = title.id === worn?.id
                    return <button key={title.id}
                                   type="button"
                                   role="radio"
                                   aria-checked={checked}
                                   aria-label={title.name}
                                   title={title.feat}
                                   className="panel-box profile-medal"
                                   disabled={wearing !== undefined}
                                   onClick={() => {
                                       if (!checked) wear(title.id)
                                   }}>
                        {checked && <span className="chip profile-medal-worn" aria-hidden="true">{t("profile.worn")}</span>}
                        <TitleEmblem title={title} size={76} ribbon/>
                        <span className="profile-medal-name">{title.name}</span>
                    </button>
                })}
            </div>}
    </section>
}

function Countries({title, countries}: {title: string, countries: CountryTiles[]}) {
    const [all, setAll] = useState(false)
    const headingId = useId()
    if (countries.length === 0) return null

    const shown = all ? countries : countries.slice(0, COUNTRIES_SHOWN)
    return <section className="panel-box profile-countries" aria-labelledby={headingId}>
        <div className="profile-section-head">
            <h3 className="profile-list-title" id={headingId}>{title}</h3>
            <span className="menu-label">{t("profile.countries", {count: countries.length})}</span>
        </div>
        <CountryList countries={shown}/>
        {countries.length > COUNTRIES_SHOWN && <button type="button"
                                                    className="account-text-button profile-more"
                                                    aria-expanded={all}
                                                    onClick={() => setAll((was) => !was)}>
            {all ? t("profile.showFewer") : t("profile.seeAll", {count: countries.length})}<ChevronIcon size={14}/>
        </button>}
    </section>
}
