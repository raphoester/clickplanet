import {ReactNode, useEffect, useId, useRef, useState} from "react";
import {Country} from "../domain/countries.ts";
import {LeaderboardEntry, rankOf} from "../domain/leaderboard.ts";
import {countryLines, CountryOrder, shownOrder} from "../domain/race.ts";
import {NO_TILE_DELTAS, TileDeltas} from "../domain/tileDeltas.ts";
import {Race} from "../backends/standings.ts";
import {Allegiance, Lock, lockOf, minutesLeftOf} from "../domain/allegiance.ts";
import {describeEnd} from "./endTime.ts";
import Leaderboard from "./Leaderboard.tsx";
import CountryPicker from "./CountryPicker.tsx";
import {useStanding} from "./knockout/standingStore.ts";
import {useClashDoor} from "./clashes/clashDoor.ts";
import MenuPanel from "./components/MenuPanel.tsx";
import {useMoreBelow} from "@clickplanet/ui/useMoreBelow.ts";
import {useEdge} from "./components/useEdge.ts";
import {usePanelSound} from "./sound/interfaceSounds.ts";
import HomeLogo from "./components/HomeLogo.tsx";
import CountryFlag from "./components/CountryFlag.tsx";
import {HideIcon, LockIcon, SwapIcon} from "@clickplanet/ui/icons.tsx"
import Art from "./art/Art.tsx"
;
import SettingsPlace, {SettingsPlaceProps} from "./settings/SettingsPlace.tsx";
import {AccountStore} from "./account/accountStore.ts";
import {useAccount} from "./account/useAccount.ts";
import AccountPanel from "./account/AccountPanel.tsx";
import ProfileModal from "./account/ProfileModal.tsx";
import MissionsPlace, {MissionsPlaceProps} from "./missions/MissionsPlace.tsx";
import DeleteAccountModal from "./account/DeleteAccountModal.tsx";
import {PlayerInfoBackend} from "../backends/player.ts";
import {ClipsNameBackend} from "../backends/clips.ts";
import {MarketingEmailsBackend} from "../backends/emails.ts";
import {shareStats} from "../domain/shareCard.ts";
import SharePlace, {SharePlaceProps} from "./share/SharePlace.tsx";
import {VideoDot} from "./video/VideoTile.tsx";
import {youLabel} from "./youLabel.ts"
import {useSmallFrame} from "./compact.ts"
import BoardViews, {BoardHeading, BoardStandings} from "./standings/BoardViews.tsx"
import Sheet from "./hud/Sheet.tsx"
import {useFitText} from "./hud/useFitText.ts"
import {ListenForClicks} from "./clicks/acceptedClicks.ts"
import {useNow} from "./season/useNow.ts"
import {HallOfFameButton, HallOfFameSeasons} from "./season/HallOfFame.tsx"
import {MenuTab, useScreen} from "./hud/screenStore.ts"
import SaleTag from "./shop/SaleTag.tsx"
import {openShopDoor} from "./shop/shopPanelStore.ts"
import {useShopDoor} from "./shop/flagOffers.ts"
import {useShopDisplay} from "./shop/useShopDisplay.ts"
import {useRace} from "./standings/raceStore.ts"
import {t, translator} from "../i18n/page.ts"
import "./Menu.css"

export type BoardPlaceProps = {
    country: Country,
    setCountry: (country: Country) => Promise<void> | void,
    allegiance?: Allegiance,
    leaderboard: LeaderboardEntry[],
    tileDeltas?: TileDeltas,
    tilesCount: number,
    anthem?: ReactNode,
    standings?: BoardStandings,
    countryOrder?: CountryOrder,
    onCountryOrder?: (order: CountryOrder) => void,
    hallOfFame?: HallOfFameSeasons,
    voidLocator?: ReactNode,
    voidChoice?: ReactNode,
}

export type YouPlaceProps = {
    account: AccountStore,
    linkedMultiplier?: number,
    playerInfo: PlayerInfoBackend,
    listenForClicks?: ListenForClicks,
    clips: ClipsNameBackend,
    emails: MarketingEmailsBackend,
}

export type MenuProps = BoardPlaceProps & YouPlaceProps & SettingsPlaceProps & Omit<SharePlaceProps, "stats"> & {
    eventArea?: number,
    missions?: MissionsPlaceProps,
    missionsNews?: number,
    clashes?: ReactNode,
}

// Where the menu ends: what is centred at the top centres in the room right of it.
export const MENU_RIGHT = "--menu-right"

type Place = {id: MenuTab, label: string, title: string, icon: ReactNode, news?: number, newsName?: string, dot?: boolean, under?: MenuTab}

const RAIL_ICON = 32

export default function Menu(props: MenuProps) {
    const tab = useScreen((screen) => screen.menuTab)
    const setTab = useScreen((screen) => screen.setMenuTab)
    const race = useRace((standings) => standings.race)
    const account = useAccount(props.account)
    const tabsId = useId()
    const panelId = useId()
    const chosen = useScreen((screen) => screen.menuOpen)
    const setOpen = useScreen((screen) => screen.setMenuOpen)
    const small = useSmallFrame()
    const open = chosen ?? !small
    usePanelSound(open)
    const [profileOpen, setProfileOpen] = useState(false)
    const [body, setBody] = useState<HTMLDivElement | null>(null)
    const more = useMoreBelow(body)
    const {selling, promo} = useShopDoor()
    const shopDoor = useShopDisplay<HTMLSpanElement>("exposure", {entry: "menu", promo}, selling)
    const picker = usePicker(!!props.allegiance?.occupation?.supporting)
    const [shell, setShell] = useState<HTMLElement | null>(null)
    useEdge(shell, MENU_RIGHT, "right")

    const places: Place[] = [
        {id: "board", label: t("menu.board"), title: t("board.leaderboard"), icon: <Art name="trophy" size={RAIL_ICON}/>},
        ...props.missions ? [{
            id: "missions" as const,
            label: t("menu.missions"),
            title: t("menu.missions"),
            icon: <Art name="target" size={RAIL_ICON}/>,
            news: props.missionsNews,
            newsName: props.missionsNews ? t("menu.missionsNews", {count: props.missionsNews}) : undefined,
        }] : [],
        ...props.clashes ? [{id: "clashes" as const, label: t("clashes.name"), title: t("clashes.name"), icon: <Art name="swords" size={RAIL_ICON}/>}] : [],
        {id: "share", label: t("menu.share"), title: t("menu.share"), icon: <Art name="share" size={RAIL_ICON}/>, under: "settings"},
        {id: "settings", label: t("menu.settings"), title: t("menu.settings"), icon: <Art name="gear" size={RAIL_ICON}/>, dot: props.video?.dot},
    ]
    const shown = places.find((p) => p.id === tab) ?? places[0]
    const railed = shown.under ?? shown.id
    const linked = account.kind === "ready" && account.me.linked.length > 0

    // A place pressed again folds the panel away, as a tab does on a phone.
    const pickPlace = (next: MenuTab) => {
        picker.close()
        if (open && next === shown.id) {
            setOpen(false)
            return
        }
        setTab(next)
        setOpen(true)
    }
    const change = () => {
        setOpen(true)
        picker.open()
    }

    return <div ref={setShell} className="menu-shell">
        <nav className="menu-rail panel" aria-label={t("menu.places")}>
            <h1 className="sr-only">ClickPlanet</h1>
            <HomeLogo size={40} className="menu-rail-logo"/>
            <div className="menu-rail-tabs" role="tablist" aria-label={t("menu.menu")} aria-orientation="vertical">
                {places.filter((p) => p.under === undefined).map((p) => <button key={p.id}
                                           type="button"
                                           role="tab"
                                           id={`${tabsId}-${p.id}`}
                                           aria-selected={open && railed === p.id}
                                           aria-controls={open ? panelId : undefined}
                                           className={open && railed === p.id ? "menu-rail-item menu-rail-item--on" : "menu-rail-item"}
                                           aria-label={p.newsName}
                                           onClick={() => pickPlace(p.id)}>
                    {p.icon}
                    <span className="menu-rail-label">{p.label}</span>
                    {!!p.news && <span className="chip menu-tab-badge" key={p.news} aria-hidden="true">{p.news}</span>}
                    {p.dot && <VideoDot/>}
                </button>)}
            </div>
            {(selling || account.kind === "ready") && <div className="menu-rail-modals">
                {selling && <span ref={shopDoor} className="shop-door">
                    <button type="button"
                            className="menu-rail-item menu-rail-shop"
                            aria-haspopup="dialog"
                            onClick={openShopDoor}>
                        <span className="icon-button icon-button-gold menu-rail-shop-door shop-shine" aria-hidden="true"><Art name="shop" size={28}/></span>
                        <span className="menu-rail-label">{t("menu.shop")}</span>
                    </button>
                    <SaleTag/>
                </span>}
                {account.kind === "ready" && <button type="button"
                                                     className="menu-rail-item"
                                                     aria-haspopup="dialog"
                                                     onClick={() => setProfileOpen(true)}>
                    <Art name="person" size={RAIL_ICON}/>
                    <span className="menu-rail-label">{youLabel(linked)}</span>
                </button>}
            </div>}
        </nav>

        {open
            ? <aside className="menu panel" id={panelId} aria-label={shown.title}>
                {picker.picking
                    ? <MenuPanel title={t("picker.changeCountry")} onClose={picker.close}>
                        <CountryPicker country={props.country} allegiance={props.allegiance} voidChoice={props.voidChoice} setCountry={async (country) => {
                            await props.setCountry(country)
                            picker.close()
                        }}/>
                    </MenuPanel>
                    : <>
                        <div className="menu-header">
                            {shown.id === "board" && props.standings
                                ? <BoardHeading view={props.standings.view}
                                                onView={props.standings.onView}
                                                country={props.country}/>
                                : <h2 className="menu-title">{shown.title}</h2>}
                            {shown.id === "board" && props.hallOfFame && <HallOfFameButton {...props.hallOfFame} icon/>}
                            <button type="button"
                                    className="icon-button menu-hide"
                                    aria-label={t("menu.hidePanel")}
                                    aria-expanded={true}
                                    aria-controls={panelId}
                                    onClick={() => setOpen(false)}>
                                <HideIcon/>
                            </button>
                        </div>

                        <PlayingFor country={props.country}
                                    allegiance={props.allegiance}
                                    voidChoice={props.voidChoice}
                                    voidLocator={shown.id === "board" && props.voidLocator}
                                    rank={rankShown(props, race)}
                                    changeRef={picker.opener}
                                    onChange={change}/>

                        <div key={shown.id} className={more ? "menu-body menu-body--more" : "menu-body"}
                             ref={setBody}
                             role="tabpanel"
                             aria-labelledby={`${tabsId}-${railed}`}>
                            {shown.id === "board" && <BoardPlace {...props} hallOfFame={undefined} headless={props.standings !== undefined}/>}
                            {shown.id === "missions" && props.missions && <MissionsPlace {...props.missions}/>}
                            {shown.id === "clashes" && props.clashes}
                            {shown.id === "share" && <SharePlace stats={shareStats(linesShown(props, race), props.country, props.eventArea)}
                                                                 address={props.address}
                                                                 onTakePicture={props.onTakePicture}
                                                                 taking={props.taking}
                                                                 video={props.video}/>}
                            {shown.id === "settings" && <SettingsPlace {...props} share={{dot: props.video?.dot, onOpen: () => setTab("share")}}/>}
                        </div>
                    </>}
            </aside>
            : <PlayingFor country={props.country}
                          allegiance={props.allegiance}
                          voidChoice={props.voidChoice}
                          rank={rankShown(props, race)}
                          changeRef={picker.opener}
                          onChange={change}
                          pill/>}

        {profileOpen && <ProfileModal account={props.account}
                                      linkedMultiplier={props.linkedMultiplier}
                                      playerInfo={props.playerInfo}
                                      listenForClicks={props.listenForClicks}
                                      clips={props.clips}
                                      emails={props.emails}
                                      country={props.country}
                                      onClose={() => setProfileOpen(false)}/>}
    </div>
}

function usePicker(supporting: boolean) {
    const [picking, setPicking] = useState(false)
    const opener = useRef<HTMLButtonElement>(null)
    const cameFrom = useRef(false)

    useEffect(() => setPicking(false), [supporting])

    useEffect(() => {
        if (picking || !cameFrom.current) return
        cameFrom.current = false
        opener.current?.focus()
    }, [picking])

    return {
        picking: picking && !supporting,
        opener,
        open: () => {
            cameFrom.current = true
            setPicking(true)
        },
        close: () => setPicking(false),
    }
}

type PlayingForProps = Pick<BoardPlaceProps, "country" | "allegiance" | "voidChoice" | "voidLocator"> & {
    rank: number | null,
    changeRef: React.Ref<HTMLButtonElement>,
    onChange: () => void,
    slim?: boolean,
    // The panel folded away: the flag stays in sight, beside the rail.
    pill?: boolean,
}

const COUNTRY_STEPS = ["menu-playing-country--down"] as const

function PlayingCountry({country}: {country: Country}) {
    const name = useRef<HTMLSpanElement>(null)
    useFitText(name, COUNTRY_STEPS)
    return <span className="menu-playing-country" ref={name}>{translator().country(country.code)}</span>
}

function PlayingFor({country, allegiance, rank, changeRef, onChange, slim, pill, voidChoice, voidLocator}: PlayingForProps) {
    const supporting = allegiance?.occupation?.supporting
    const label = slim || pill ? t("menu.playingFor") : t("menu.youArePlayingFor")
    // On the board the live locator already names the flag and offers the
    // return action. A supporter can't pick a different country directly.
    if (supporting && voidLocator) return <div className="menu-playing-event">
        <span className="menu-label">{label}</span>
        {voidLocator}
    </div>
    const className = slim ? "menu-playing menu-playing--slim"
        : pill ? "menu-playing menu-playing--pill panel"
            : "menu-playing panel-box"
    return <div className={className}>
        <div className="menu-playing-what">
            <span className="menu-label">{label}</span>
            <span className="menu-playing-name">
                <CountryFlag code={country.code}/>
                <PlayingCountry country={country}/>
                {!supporting && <span className="menu-rank-value" aria-label={rank === null ? t("menu.noRankYet") : t("menu.rank", {rank})}>
                    {rank === null ? "—" : t("board.rankNumber", {rank})}
                </span>}
            </span>
        </div>
        {supporting ? voidChoice : <ChangeButton allegiance={allegiance} changeRef={changeRef} onChange={onChange}/>}
    </div>
}

function ChangeButton({allegiance, changeRef, onChange}: Pick<PlayingForProps, "allegiance" | "changeRef" | "onChange">) {
    useNow()
    const now = Date.now()
    const standing = useStanding((store) => store.standing)
    const seated = useClashDoor((door) => door.seated)
    const lock: Lock | undefined = seated ? {kind: "rules"} : lockOf(allegiance, now, standing)

    return <button ref={changeRef}
                   type="button"
                   className={lock === undefined ? "button button-mini button-secondary menu-change" : "button button-mini button-secondary menu-change menu-change--locked"}
                   aria-label={lock === undefined ? undefined : lockedChangeLabelOf(lock, now)}
                   disabled={seated}
                   onClick={onChange}>
        {lock === undefined
            ? <><SwapIcon/><span>{t("menu.change")}</span></>
            : <><LockIcon/><span>{lockedChangeTextOf(lock, now)}</span></>}
    </button>
}

function lockedChangeLabelOf(lock: Lock, now: number): string {
    switch (lock.kind) {
        case "rules":
            return t("menu.changeLocked")
        case "wait":
            return t("menu.changeAt", {time: describeEnd(lock.until, now)})
    }
}

function lockedChangeTextOf(lock: Lock, now: number): string {
    switch (lock.kind) {
        case "rules":
            return t("menu.locked")
        case "wait":
            return t("menu.minutesLeft", {minutes: minutesLeftOf(lock.until, now)})
    }
}

export function BoardPlace(props: BoardPlaceProps & {headless?: boolean}) {
    const countries = <Leaderboard data={props.leaderboard}
                                   deltas={props.tileDeltas ?? NO_TILE_DELTAS}
                                   tilesCount={props.tilesCount}
                                   highlight={props.country}
                                   anthem={props.anthem}
                                   order={props.countryOrder}
                                   onOrder={props.onCountryOrder}/>

    const hallOfFame = props.hallOfFame && <HallOfFameButton {...props.hallOfFame}/>
    const locator = !props.allegiance?.occupation?.supporting && props.voidLocator

    if (props.standings) {
        return <>
            {hallOfFame}
            {locator}
            <BoardViews {...props.standings}
                        country={props.country}
                        countries={countries}
                        headless={props.headless}/>
        </>
    }
    return <>
        {hallOfFame}
        {locator}
        {countries}
    </>
}

export function BoardSheet({onClose, ...props}: BoardPlaceProps & {onClose: () => void}) {
    const picker = usePicker(!!props.allegiance?.occupation?.supporting)
    const race = useRace((standings) => standings.race)
    const standings = props.standings
    const head = standings && !picker.picking
        ? <BoardHeading view={standings.view} onView={standings.onView} country={props.country}/>
        : undefined

    return <Sheet title={picker.picking ? t("picker.changeCountry") : t("board.leaderboard")}
                  head={head}
                  back={picker.picking ? picker.close : undefined}
                  className="board-sheet"
                  onClose={onClose}>
        {picker.picking
            ? <CountryPicker country={props.country} allegiance={props.allegiance} voidChoice={props.voidChoice} setCountry={async (country) => {
                await props.setCountry(country)
                picker.close()
            }}/>
            : <>
                <PlayingFor country={props.country}
                            allegiance={props.allegiance}
                            voidChoice={props.voidChoice}
                            voidLocator={props.voidLocator}
                            rank={rankShown(props, race)}
                            changeRef={picker.opener}
                            onChange={picker.open}
                            slim/>
                <BoardPlace {...props} headless={head !== undefined}/>
            </>}
    </Sheet>
}

function linesShown(props: BoardPlaceProps, race: Race | undefined) {
    return countryLines(props.leaderboard, race, shownOrder(race, props.countryOrder))
}

function rankShown(props: BoardPlaceProps, race: Race | undefined): number | null {
    return rankOf(linesShown(props, race), props.country)
}

export function YouPlace({account: store, linkedMultiplier, playerInfo, listenForClicks, clips, emails}: YouPlaceProps) {
    const account = useAccount(store)
    const [confirmingDelete, setConfirmingDelete] = useState(false)

    if (account.kind !== "ready") return null

    const deleteAccount = async () => {
        await store.deleteAccount()
        setConfirmingDelete(false)
    }

    return <>
        <AccountPanel state={account}
                      store={store}
                      linkedMultiplier={linkedMultiplier}
                      playerInfo={playerInfo}
                      listenForClicks={listenForClicks}
                      clips={clips}
                      emails={emails}
                      onDelete={() => setConfirmingDelete(true)}/>

        {confirmingDelete && <DeleteAccountModal
            linked={account.me.linked}
            busy={account.busy === "deleteAccount"}
            onConfirm={() => void deleteAccount()}
            onClose={() => setConfirmingDelete(false)}/>}
    </>
}
