import {type ComponentType, lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {schedulePayoff} from "../viewer/clashPayoff.ts";
import {useWorldSleep} from "./useWorldSleep.ts";
import type {MinigamesBackend} from "../../backends/minigames.ts";
import type {MinigameLayerProps} from "../minigames/MinigameLayer.tsx";
import type {FlagLayerProps} from "../minigames/flag/FlagLayer.tsx";
import type {LoopLayerProps} from "../minigames/loop/LoopLayer.tsx";
import {isLobby, type ClashesBackend} from "../../backends/clashes.ts";
import type {ClashesPlaceProps} from "../clashes/ClashesPlace.tsx";
import type {ClashesRuntimeProps} from "../clashes/ClashesRuntime.tsx";
import {pauseClashes, regionName, useClashAccess, useClashDoor} from "../clashes/clashDoor.ts";
import {myClash, useClashes} from "../clashes/clashesStore.ts";
import LobbyChatHint from "../clashes/LobbyChatHint.tsx";
import {useLobbyChatHint} from "../clashes/useLobbyChatHint.ts"
import {
    AllegianceSource,
    MoveOfferSource,
    ArenaFinishSource,
    BankFullError,
    Bomber,
    BonusListener,
    BoxCatcher,
    BonusLostError,
    ChargesRefresher,
    GrantRulesRefresher,
    SessionSource,
    OwnershipsGetter,
    QuizMaster,
    Refiller,
    Shielder,
    Infector,
    Miner,
    Trapper,
    Rallier,
    TileClicker,
    TileHolders,
    LandmassReader,
    ProvinceReader,
    UpdatesListener,
} from "../../backends/backend.ts";
import News from "../news/News.tsx";
import ConnectionLost from "@clickplanet/ui/ConnectionLost.tsx";
import {rich} from "../../i18n/rich.tsx";
import {ConnectionSource} from "@clickplanet/net/connection.ts";
import {useConnection} from "@clickplanet/ui/useConnection.ts";
import Quiz from "../quiz/Quiz.tsx";
import {useQuizMaster} from "../quiz/useQuizMaster.ts";
import {ChatRooms} from "../../backends/chat.ts";
import {GifSearch} from "../../backends/gifs.ts";
import ChatPanel from "../chat/ChatPanel.tsx";
import Menu, {BoardSheet, YouPlace} from "../Menu.tsx";
import {youLabel} from "../youLabel.ts";
import BonusAward from "../bonus/BonusAward.tsx";
import {useBonus} from "../bonus/bonusStore.ts";
import ClickBudgetMeter from "../components/ClickBudgetMeter.tsx";
import ClicksPanel from "../components/ClicksPanel.tsx";
import Inventory from "../bonus/Inventory.tsx";
import {useRefusedClicks} from "../clicks/refusedClicksStore.ts";
import SessionUnavailableModal from "../components/SessionUnavailableModal.tsx";
import VPNBlockedModal from "../components/VPNBlockedModal.tsx";
import BannedModal from "../components/BannedModal.tsx";
import WarningModal from "../components/WarningModal.tsx";
import MoveOfferModal from "../moveOffer/MoveOfferModal.tsx";
import {useMoveOfferFeed} from "../moveOffer/useMoveOfferFeed.ts";
import WelcomeBackModal from "../account/WelcomeBackModal.tsx";
import SharePlace from "../share/SharePlace.tsx";
import SharePreview from "../share/SharePreview.tsx";
import {useSharePicture} from "../share/useSharePicture.ts";
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {shareAddress, shareStats} from "../../domain/shareCard.ts";
import {Country} from "../../domain/countries.ts";
import {Shot} from "../../domain/clip/camera.ts";
import {useAllegiance} from "../useAllegiance.ts";
import {ClickBudgetSource, now as budgetNow, tokensAt} from "../../backends/clickBudget.ts";
import {useClickBudget} from '../clicks/clickBudgetStore.ts';
import {useClickBudgetFeed} from '../clicks/useClickBudgetFeed.ts';
import {useCountry, useKeepCountry, usePlayingCountry} from '../countryStore.ts';
import {GlobeStatus, useGlobe} from '../viewer/useGlobe.ts';
import {screenRoomOf} from '../viewer/screenRoom.ts';
import {useSound} from '../sound/useSound.ts';
import {useDisplaySettings} from '../settings/displaySettingsStore.ts';
import SettingsPlace from "../settings/SettingsPlace.tsx";
import AnthemControls from "../anthem/AnthemControls.tsx";
import {useAnthem} from "../anthem/useAnthem.ts";
import {AccountStore} from "../account/accountStore.ts";
import {useAccount} from "../account/useAccount.ts";
import {hueOf} from "../../domain/authorColor.ts";
import {PlayerInfoBackend, PresenceBackend} from "../../backends/player.ts";
import PlayerCardPlace from "../players/PlayerCardPlace.tsx";
import HolderCardPlace from "../players/HolderCardPlace.tsx";
import TerritoryCardPlace from "../territory/TerritoryCardPlace.tsx";
import {useTerritoryCard} from "../territory/useTerritoryCard.ts";
import {usePresence} from "../players/usePresence.ts";
import {useRosterFeed} from "../players/useRosterFeed.ts";
import {useProgressionEvents} from "../account/useProgressionEvents.ts";
import {LevelReader, ProgressionListener, ProgressReader, TakesReader} from "../../backends/progression.ts";
import {useGatesFeed} from "../bonus/gatesFeed.ts";
import {useLevel, useLevelFeed} from "../level/levelStore.ts";
import LevelLine from "../level/LevelLine.tsx";
import CoinBalance from "../coins/CoinBalance.tsx";
import CollectionShop from "../cosmetics/CollectionShop.tsx";
import {CoinsBackend, useCoinsFeed} from "../coins/coinsStore.ts";
import {WarningAcknowledger, WarningsListener} from "../../backends/antibot.ts";
import {useWarningFeed} from "../warning/useWarningFeed.ts";
import {useBadges} from "../badges/badgesStore.ts";
import {useBadgesFeed} from "../badges/useBadgesFeed.ts";
import {BadgesBackend} from "../../backends/badges.ts";
import {NameplatesBackend} from "../../backends/nameplates.ts";
import {useNameplatesFeed} from "../nameplates/useNameplatesFeed.ts";
import {useOwnNameplate} from "../nameplates/nameplatesStore.ts";
import type {Cosmetics} from "../../backends/cosmetics.ts";
import type {CosmeticVisit} from "../cosmetics/cosmeticReturn.ts";
import {useCosmeticsFeed} from "../cosmetics/cosmeticsStore.ts";
import {onlineCount, useRoster} from "../players/rosterStore.ts";
import SignInPitchModal from "../account/SignInPitchModal.tsx";
import SignInNudgeModal from "../account/SignInNudgeModal.tsx";
import {useSignInNudge} from "../account/useSignInNudge.ts";
import {useSignInRefill} from "../account/useSignInRefill.ts";
import {LeaderboardEntry, rankOf} from "../../domain/leaderboard.ts";
import {HallOfFameSeasons} from "../season/HallOfFame.tsx";
import {useCompact, useLandscape, useStageTall} from "../compact.ts";
import Sheet from "../hud/Sheet.tsx";
import {useMomentsEdge} from "../hud/useMomentsEdge.ts";
import StatusBar from "../hud/StatusBar.tsx";
import VoidBeacon, {VoidHeartTip} from "../hud/VoidBeacon.tsx";
import {VoidChoice, VoidDock} from "../hud/VoidChoice.tsx";
import TabBar from "../hud/TabBar.tsx";
import {useScreen} from "../hud/screenStore.ts";
import MissionsPlace, {MissionsPlaceProps} from "../missions/MissionsPlace.tsx";
import {NO_MISSIONS, useMissions} from "../missions/missionsStore.ts";
import {useMissionsFeed} from "../missions/useMissionsFeed.ts";
import {MissionsBackend} from "../../backends/missions.ts";
import {unseen} from "../../domain/missions.ts";
import MissionsDone from "../missions/MissionsDone.tsx";
import {useSeenMissions} from "../missions/seenMissionsStore.ts";
import {useMissionTargets} from "../missions/useMissionTargets.ts"
import {useMissionProgress} from "../missions/useMissionProgress.ts"
import {boardsOf, StandingsBackend} from "../../backends/standings.ts";
import {SupportBackend} from "../../backends/support.ts";
import {pageContextOf} from "../support/pageContext.ts";
import {BoardStandings, BoardView} from "../standings/BoardViews.tsx";
import {useRaceFeed} from "../standings/useRaceFeed.ts";
import {useRace} from "../standings/raceStore.ts";
import {TurnBackend} from "../../backends/turn.ts";
import {Battle, battleKeyOf} from "../../domain/battle.ts";
import {useAnnouncements} from "../announcements/announcementsStore.ts";
import Moments from "../announcements/Moments.tsx";
import {runningSeason, useSchedule} from "../battle/scheduleStore.ts";
import {useScheduleFeed} from "../battle/useScheduleFeed.ts";
import {useTeaserCardsFeed} from "../battle/useTeaserCardsFeed.ts";
import {FlagLister, FlagStream, FlagSubmitter} from "../../backends/flags.ts";
import {useFlagsFeed} from "../flags/flagsStore.ts";
import {useFlagSubmissionsFeed} from "../flags/submissionsStore.ts";
import FlagSubmissionPlace from "../flags/FlagSubmissionPlace.tsx";
import {flagShooter} from "../flags/mapShot.ts";
import type {Wallet} from "../../backends/wallet.ts";
import WalletLayer from "../wallet/WalletLayer.tsx";
import {useWalletFeed} from "../wallet/walletStore.ts";
import type {WalletVisit} from "../wallet/walletReturn.ts";
import {Shop} from "../../backends/shop.ts";
import {useShopEligibility} from "../shop/useShopEligibility.ts";
import {useShopFeed} from "../shop/shopStore.ts";
import {ShopVisit, useShopReturn} from "../shop/shopReturn.ts";
import {useMailVisit} from "../flags/mailVisit.ts";
import type {MailOpens} from "../../domain/mailLink.ts";
import ScheduleChip, {BattleSheet, SeasonSheet} from "../battle/ScheduleChip.tsx";
import {useMood} from "../battle/useMood.ts";
import {moodOf} from "../../domain/mood.ts";
import {useBattleOver} from "../battle/useBattleOver.ts";
import {useArenaFinishes} from "../battle/useArenaFinishes.ts";
import BattleOver from "../battle/BattleOver.tsx";
import {countryLines, shownOrder} from "../../domain/race.ts";
import {useCountryOrder} from "../countryOrderStore.ts";
import {endedBookOf} from "../../domain/debrief.ts";
import {acceptedClicks} from "../clicks/acceptedClicks.ts";
import {FrontGuide, useFrontGuide, useGuidedTakes} from "../frontGuide.ts";
import {useGuidesFeed} from "../guides/useGuidesFeed.ts";
import {GuidesBackend} from "../../backends/guides.ts";
import {ClipsBackend, ClipsNameBackend} from "../../backends/clips.ts";
import {MarketingEmailsBackend} from "../../backends/emails.ts";
import {PromoBackend} from "../../backends/promo.ts";
import {useFlagMissionDone} from "../missions/useFlagMissionDone.ts";
import OutModal from "../knockout/OutModal.tsx";
import ClosedFlagModal from "../flags/ClosedFlagModal.tsx";
import {useHeldFlagClosings} from "../flags/useHeldFlagClosings.ts";
import {DiscordAlerts} from "../alerts/discordAlerts.ts";
import {useDiscordAlerts} from "../alerts/useDiscordAlerts.ts";
import {useUnderAttack} from "../alerts/useUnderAttack.ts";
import {PUSH_DEVICE, usePushAsk} from "../alerts/usePushAsk.ts";
import {useLossRecap} from "../news/useLossRecap.ts";
import {PushAsks} from "../../backends/pushAsks.ts";
import {WebPush} from "../alerts/webPush.ts";
import {turnPushOn, useWebPush} from "../alerts/pushStore.ts";
import {Halo} from "@clickplanet/globe/atmosphere.ts";
import {RecentHistorySource} from "../../backends/recentHistory.ts";
import {LossRecaps} from "../../backends/lossRecaps.ts";
import {ShownNamesBackend} from "../../backends/clips.ts";
import {LandingStore} from "../../domain/landing.ts";
import {dayOf} from "../../domain/video/dots.ts";
import {movedShare} from "../../domain/video/story.ts";
import {useVideoOffer} from "../video/useVideoOffer.ts";
import {useShownName} from "../video/useShownName.ts";
import {useVideo} from "../video/videoStore.ts";
import VideoMaker from "../video/VideoMaker.tsx";
import {useWelcomeLine} from "../news/useWelcomeLine.ts";
import {t, translator} from "../../i18n/page.ts";
import "./PlayScreen.css"

const NO_LEADERBOARD: readonly LeaderboardEntry[] = []

export type Backends = {
    // The board the page draws, as GetMap names it at the boot (backends/boards.ts).
    board: Promise<BoardAsset>
    tileClicker: TileClicker
    ownershipsGetter: OwnershipsGetter
    updatesListener: UpdatesListener
    clickBudgetSource: ClickBudgetSource
    connection: ConnectionSource
    bonusListener: BonusListener
    boxCatcher: BoxCatcher
    quizMaster: QuizMaster
    bomber: Bomber
    refiller: Refiller
    shielder: Shielder
    infector: Infector
    miner: Miner
    trapper: Trapper
    rallier: Rallier
    allegiance: AllegianceSource
    // The account's seasonal move and optional acquisition prompt.
    moveOffer: MoveOfferSource
    // The arena that plays finished: the battle on it is over before its end.
    arenaFinishes: ArenaFinishSource
    chatBackend: ChatRooms
    account: AccountStore
    presence: PresenceBackend
    playerInfo: PlayerInfoBackend
    // The own account's streak, its best and its freezes, for the streak moment.
    streaks: ProgressReader
    badges: BadgesBackend
    nameplates: NameplatesBackend
    cosmetics: Cosmetics
    titles: ProgressionListener
    warnings: WarningsListener & WarningAcknowledger
    tileHolders: TileHolders
    landmasses: LandmassReader
    provinces: ProvinceReader
    turn: TurnBackend
    standings: StandingsBackend
    support: SupportBackend
    missions: MissionsBackend
    chargesRefresher: ChargesRefresher
    grantRules: GrantRulesRefresher
    sessions: SessionSource
    // The player's level on its bar, and the level each gated bonus opens at.
    levels: LevelReader
    // The player's coins, and what each kind of mission pays in coins.
    coins: CoinsBackend
    clips: ClipsBackend & ClipsNameBackend
    // The player's own yes or no to the marketing emails, in You.
    emails: MarketingEmailsBackend
    // A battle's teaser cards.
    promo: PromoBackend
    alerts: DiscordAlerts
    pushAsks: PushAsks
    // Attack alerts in this browser: the push ask's Yes and the switch in Settings.
    push: WebPush
    gifs: GifSearch | undefined
    // The map's last 24 hours, for the player's video.
    recentHistory: RecentHistorySource
    lossRecaps: LossRecaps
    // Which names a player's video, and its address, may show.
    shownNames: ShownNamesBackend
    landings: LandingStore
    // The list of flags, and the flags module's stream.
    flags: FlagLister & FlagStream
    // The flags the player submits for the operator's review.
    flagSubmissions: FlagSubmitter
    // What the page showed the account once, in any browser.
    guides: GuidesBackend
    // The account's takes: a guided page that signs in to a player's account ends its guide.
    takes: TakesReader
    // Time for a regional flag, paid on Stripe's page.
    shop: Shop
    wallet: Wallet
    // Goes to Stripe's page.
    toCheckout: (url: string) => void
    sleepWorld?: (asleep: boolean) => void
    minigames?: Promise<MinigamesBackend>
    clashes?: Promise<ClashesBackend>
    flagTest?: boolean
    loopTest?: boolean
    planeTest?: boolean
}

export type PlayScreenProps = {
    linkedShot?: Shot
    cosmeticVisit?: CosmeticVisit
    // Whether a first visit is guided to its front: known once the account's takes are read. Must keep its identity.
    front: Promise<FrontGuide>
    // Back from Stripe's page.
    shopReturn?: ShopVisit
    walletVisit?: WalletVisit
    afterSignIn?: boolean
    // What a marketing mail's link opens: a flag's pay page, or the account's flags.
    mailOpens?: MailOpens
    backends: Backends
}

export default function PlayScreen(props: PlayScreenProps) {
    const {backends} = props
    const container = useRef<HTMLDivElement>(null)
    useKeepCountry()
    const handleSetCountry = useCountry((store) => store.choose)
    const allegiance = useAllegiance(backends.allegiance)
    const countryState = usePlayingCountry(allegiance?.countryId)
    const supportingVoid = !!allegiance?.occupation?.supporting
    const {noBonuses = false, noMissions = false, noStakes = false} = allegiance?.policy ?? {}
    const canClash = useClashAccess(noStakes)
    const {chatBackend} = backends
    const heldFlag = allegiance?.countryId
    const flagRoom = useMemo(() => {
        return heldFlag === undefined ? undefined : {country: {code: heldFlag}, backend: chatBackend.flagRoom(heldFlag)}
    }, [chatBackend, heldFlag])
    const clashChat = useMemo(() => ({rooms: chatBackend, reporter: backends.support, gifs: backends.gifs}),
        [chatBackend, backends.support, backends.gifs])
    const pickCountry = async (country: Country) => {
        if (country.code !== countryState.code) await backends.allegiance.pledgeAllegiance(country.code)
        handleSetCountry(country)
    }
    useClickBudgetFeed(backends.clickBudgetSource, countryState.code)
    const linkedMultiplier = useClickBudget((store) => store.budget?.linkedMultiplier)
    const frozen = useClickBudget((store) => store.budget?.frozen === true)
    const fastStart = useClickBudget((store) => store.budget?.fastStart === true)
    const connection = useConnection(backends.connection)
    const sound = useSound()
    const mapView = useDisplaySettings((settings) => settings.mapView)
    const rendering = useDisplaySettings((settings) => settings.rendering)
    const account = useAccount(backends.account)
    const username = account.kind === 'ready' ? account.username : undefined
    const ownAccountId = account.kind === 'ready' ? account.accountId : undefined
    const color = account.kind === 'ready' ? account.color : undefined
    const linked = account.kind === 'ready' && account.me.linked.length > 0
    const discordConnectable = account.kind === 'ready' && account.offered.includes("discord")
    const joiningDiscord = account.kind === 'ready' && account.joiningDiscord === true
    const discord = useDiscordAlerts(backends.alerts, ownAccountId, discordConnectable, joiningDiscord)

    usePresence(backends.presence, {countryCode: countryState.code, username, color})

    useQuizMaster(backends.quizMaster, countryState.code, sound.play, noBonuses)
    const announce = useAnnouncements((announcements) => announcements.announce)
    useBadgesFeed(backends.badges)
    useNameplatesFeed(backends.nameplates)
    useCosmeticsFeed(backends.cosmetics, backends.account, backends.toCheckout, props.cosmeticVisit)
    useOwnNameplate(ownAccountId, username, color)
    useProgressionEvents(backends.titles, linked, {
        titleEarned: (title) => {
            announce({kind: "title", title})
            // The title worn may follow the one earned: the next read of this player's badge says.
            if (ownAccountId) useBadges.getState().expire(ownAccountId)
        },
        levelReached: (level) => {
            const from = useLevel.getState().own?.level
            useLevel.getState().reached(level)
            announce({kind: "level", level, from})
        },
        xpGained: (gained) => {
            useLevel.getState().gained(gained)
            // The day's first take moved the streak: the next read of this player's badge says how far.
            if (ownAccountId && gained.gains.some(({source}) => source === "daysPlayed")) useBadges.getState().expire(ownAccountId)
        },
    })
    useWarningFeed(backends.warnings)
    useMoveOfferFeed(backends.moveOffer)
    const crowd = useRoster(onlineCount)
    useTeaserCardsFeed(backends.promo)
    useFlagsFeed(backends.flags)
    useFlagSubmissionsFeed(backends.flagSubmissions, backends.account)
    useShopFeed(backends.shop, backends.account)
    useWalletFeed(backends.wallet, backends.account, backends.toCheckout, props.walletVisit)
    const flagSignIn = props.afterSignIn && !props.walletVisit && !props.shopReturn?.fromAddress && !props.cosmeticVisit
    useShopReturn(props.shopReturn, backends.shop, backends.account, flagSignIn)
    useMailVisit(props.mailOpens, undefined, flagSignIn)
    useHeldFlagClosings(backends.allegiance, supportingVoid ? undefined : heldFlag)
    const turn = useSchedule((schedule) => schedule.turn)
    const battle = useSchedule((schedule) => schedule.battle)
    const seasons = useSchedule((schedule) => schedule.seasons)
    const debrief = useSchedule((schedule) => schedule.debrief)
    const season = useSchedule(runningSeason)
    const bookId = seasons.current?.bookId ?? endedBookOf(debrief)
    const race = useRace((standings) => standings.race)
    const [accepted] = useState(acceptedClicks)
    useShopEligibility(accepted.listenForClicks, ownAccountId)
    useGuidesFeed(backends.guides)
    const front = useFrontGuide(props.front, backends.takes, ownAccountId)
    useGuidedTakes(front?.guided ?? false, accepted.listenForClicks)
    useLevelFeed(backends.levels, backends.sessions, {accountId: ownAccountId, linked, listenForClicks: accepted.listenForClicks})
    useCoinsFeed(backends.coins, {accountId: ownAccountId, linked}, backends.chargesRefresher)
    useGatesFeed(backends.grantRules)
    const mood = moodOf(turn, frozen)
    useMood(mood)
    useArenaFinishes(backends.arenaFinishes)
    const finished = useSchedule((schedule) => schedule.finished)
    const battleOver = useBattleOver(battle, debrief, finished)
    const countryOrder = useCountryOrder((stored) => stored.order)
    const setCountryOrder = useCountryOrder((stored) => stored.setOrder)
    const [pitchOpen, setPitchOpen] = useState(false)
    const [moments, setMoments] = useState<HTMLDivElement | null>(null)
    useMomentsEdge(moments)
    const guest = account.kind === 'ready' && account.offered.length > 0 && account.me.linked.length === 0

    const compact = useCompact()
    const sheet = useScreen((screen) => screen.sheet)
    const openSheet = useScreen((screen) => screen.openSheet)
    const closeSheet = useScreen((screen) => screen.closeSheet)
    const closePopover = useScreen((screen) => screen.closePopover)
    const closeAll = useScreen((screen) => screen.closeAll)
    const [boardView, setBoardView] = useState<BoardView>("countries")

    useEffect(() => {
        closeAll()
    }, [compact, closeAll])

    useEffect(() => {
        if (noMissions && sheet === "missions") closeSheet()
    }, [noMissions, sheet, closeSheet])
    const missionsState = useMissions((missions) => noMissions ? NO_MISSIONS.state : missions.state)
    // Until the front is known the page holds what a first visit holds back.
    const guided = front?.guided ?? true
    const missionTargets = useMissionTargets(missionsState, guided)
    const missionsShown = !guided && missionsState.kind === "ready" ? missionsState.day : undefined
    const progress = useMissionProgress(missionsState, guided)

    const {
        status,
        tilesLoading,
        leaderboard,
        tileDeltas,
        tilesCount,
        capture,
        previewFlag,
        graphics,
        toggleBomb,
        toggleVirus,
        toggleMine,
        toggleTrap,
        toggleRally,
        toggleSwitch,
        pointing,
        pointingTerritory,
        territoryOf,
        showTerritory,
        flyToLastLoss,
        flyToMission,
        flyToTile,
        flyToVoid,
        worldVoid,
        flyToPoint,
        sleep: sleepGlobe,
        setClashStage,
        peekStake,
        setClashPins,
        playPayoff,
        ground,
        cover,
    } = useGlobe({
        container,
        board: backends.board,
        linkedShot: props.linkedShot,
        front: props.front,
        tileClicker: backends.tileClicker,
        noBonuses,
        ownershipsGetter: backends.ownershipsGetter,
        updatesListener: backends.updatesListener,
        clickBudget: backends.clickBudgetSource,
        bonusListener: backends.bonusListener,
        boxCatcher: backends.boxCatcher,
        bomber: backends.bomber,
        shielder: backends.shielder,
        infector: backends.infector,
        miner: backends.miner,
        trapper: backends.trapper,
        rallier: backends.rallier,
        playSound: sound.play,
        onClickAccepted: accepted.record,
        country: countryState,
        crowd,
        battle: battle !== undefined,
        clickHue: hueOf(color),
        mapView,
        halo: haloOf(battle),
        missions: missionTargets,
        rendering,
        ownAccountId,
    })

    const {sleep, asleep} = useWorldSleep(sleepGlobe, backends.sleepWorld)
    useScheduleFeed(backends.turn, backends.standings, asleep)
    useRosterFeed(backends.presence, asleep)
    useRaceFeed(backends.standings, asleep ? undefined : bookId, seasons.today?.roundId, battle?.roundId)
    useMissionsFeed(backends.missions, ownAccountId, heldFlag, accepted.listenForClicks, asleep, noMissions)

    // An upright phone's chat sheet hides the whole globe: it draws nothing under it while the player reads and types.
    const sideways = useLandscape()
    const chatCovers = compact && !sideways && sheet === "chat"
    useEffect(() => cover(chatCovers), [cover, chatCovers])

    const territoryCard = useTerritoryCard(pointingTerritory, territoryOf, showTerritory)
    const charges = useBonus((bonus) => bonus.charges)
    const rules = useBonus((bonus) => bonus.rules)

    useUnderAttack(countryState.code, tileDeltas, accepted.listenForClicks)
    useWebPush(backends.push, ownAccountId)
    usePushAsk(backends.pushAsks)
    useLossRecap(backends.lossRecaps, status.state === 'ready' && !supportingVoid, countryState.code, backends.board)
    const answerPush = useCallback((yes: boolean) => backends.pushAsks.answer(yes, PUSH_DEVICE), [backends.pushAsks])
    const turnOnPush = useCallback((answered: Promise<void>) => turnPushOn(backends.push, answered), [backends.push])
    // The page cannot tell an arena's map from the world's: a battle that plays the knock-out is taken for one.
    const arena = battle !== undefined && rules?.knockOut === true
    const video = useVideoOffer({
        source: backends.recentHistory,
        ready: status.state === 'ready',
        flag: countryState.code,
        allowed: !arena && !supportingVoid,
        listenForClicks: accepted.listenForClicks,
    })
    const videoOpen = useVideo((store) => store.open)
    const showVideo = useVideo((store) => store.show)
    const closeVideo = useVideo((store) => store.close)
    const lightVideoDots = useVideo((store) => store.light)
    const videoStory = video.story
    const onVideoMoment = useCallback(() => {
        if (videoStory) lightVideoDots("moment", dayOf(Date.now()), movedShare(videoStory))
    }, [videoStory, lightVideoDots])
    useWelcomeLine(backends.shownNames, backends.landings, status.state === 'ready', translator().country(countryState.code))
    const dryTaps = useRefusedClicks((refused) => refused.dryTaps)

    const spendRefill = () => {
        if (noBonuses || useBonus.getState().rules?.refillsOff) return false
        const budget = useClickBudget.getState().budget
        if (budget && tokensAt(budget, budgetNow()) >= budget.capacity) return false
        backends.refiller.useRefill(countryState.code).catch((e) => {
            if (e instanceof BankFullError || e instanceof BonusLostError) return
            console.error("could not use the refill", e)
        })
        return true
    }

    const signInRefill = !noBonuses && rules?.signInRefill === true && !rules.refillsOff
    const nudge = useSignInNudge(
        guest && !noBonuses && linkedMultiplier !== undefined && !frozen && charges.refills === 0 && !pitchOpen,
        dryTaps, fastStart)
    useSignInRefill(account.kind === 'ready' && account.guestLinked === true && signInRefill, charges.refills > 0,
        () => void backends.chargesRefresher.refreshCharges().catch((e) => console.error("could not read the charges held", e)),
        () => void spendRefill())

    const order = shownOrder(race, countryOrder)
    const lines = countryLines(leaderboard, race, order)
    const anthem = useAnthem(status.state === 'ready' ? lines : NO_LEADERBOARD, order)

    const stats = shareStats(lines, countryState, worldVoid?.area)
    const ownShown = useShownName(backends.shownNames, ownAccountId, username)
    const address = shareAddress(countryState.code, username, ownShown)
    const {shot, taking, take, discard} = useSharePicture(capture, stats, address)
    const flagShots = useMemo(() => flagShooter(previewFlag), [previewFlag])

    const openPitch = guest ? () => {
        closeSheet()
        closePopover("clicks")
        setPitchOpen(true)
    } : undefined

    const toll = rules?.toll ?? []
    const held = leaderboard.find((entry) => entry.country.code === countryState.code)?.tiles ?? 0
    const boards = useMemo(() => bookId && !asleep ? boardsOf(backends.standings, bookId) : undefined, [backends.standings, bookId, asleep])
    const standings: BoardStandings | undefined = boards && {
        backend: boards,
        caller: {accountId: ownAccountId, username, linked},
        listenForClicks: accepted.listenForClicks,
        onSignIn: linkedMultiplier ? openPitch : undefined,
        view: boardView,
        onView: setBoardView,
    }
    const teased = season ?? seasons.next
    const hallOfFame: HallOfFameSeasons | undefined = teased || seasons.ended.length > 0
        ? {teased, ended: seasons.ended, standings: backends.standings, turn: backends.turn}
        : undefined

    const clashSeated = useClashDoor((door) => canClash && door.seated)
    const locateVoid = () => {
        closeSheet()
        flyToVoid()
    }
    const offer = worldVoid?.support
    const enlist = backends.allegiance.pledgeVoid
    const choice = (locator?: React.ReactNode) => {
        if (!worldVoid || !offer || !enlist || connection === "down") return locator
        const key = [offer.opening.epoch, offer.opening.seq, supportingVoid].join("-")
        return <VoidChoice key={key} status={worldVoid} allegiance={allegiance} disabled={frozen || clashSeated}
                           choose={async join => {
                               await enlist.call(backends.allegiance, countryState.code, offer.opening, join)
                               if (join) locateVoid()
                               else closeSheet()
                           }}>{locator}</VoidChoice>
    }
    const board = {
        country: countryState,
        setCountry: pickCountry,
        allegiance,
        leaderboard,
        tileDeltas,
        tilesCount,
        anthem: <AnthemControls anthem={anthem}/>,
        standings,
        countryOrder,
        onCountryOrder: setCountryOrder,
        hallOfFame,
        voidChoice: choice(),
        voidLocator: worldVoid && connection !== "down" && choice(<VoidBeacon status={worldVoid} go={locateVoid}/>),
    }
    const missionsPaid = useMissions((missions) => missions.paid !== undefined)
    useFlagMissionDone(missionsState, (mission) => {
        if (allegiance) announce({kind: "flagMission", mission, country: allegiance.countryId})
    })
    const missions: MissionsPlaceProps = {
        onSignIn: guest ? openPitch ?? (() => openSheet("you")) : undefined,
        onGo: (target) => {
            closeSheet()
            flyToMission(target)
        },
    }
    const missionsNews = useSeenMissions(({seen}) => missionsState.kind === "ready" && seen ? unseen(missionsState.day.missions, seen) : 0)

    const you = {
        account: backends.account,
        linkedMultiplier,
        playerInfo: backends.playerInfo,
        listenForClicks: accepted.listenForClicks,
        clips: backends.clips,
        emails: backends.emails,
    }
    const share = {
        address,
        onTakePicture: () => {
            closeSheet()
            take()
        },
        taking,
        video: video.offered ? {
            dot: video.dot,
            onMake: () => {
                closeSheet()
                useVideo.getState().tap()
            },
        } : undefined,
    }
    const settings = {
        sound: {preview: sound.preview},
        support: backends.support,
        account: backends.account,
        pageContext: () => pageContextOf(window, graphics(), connection === "down"),
        discord,
        push: backends.push,
    }
    const clicks = <ClicksPanel share={tilesCount > 0 ? held / tilesCount : undefined}
                                toll={toll}
                                voidCost={supportingVoid ? offer?.cost : undefined}
                                onSignIn={openPitch}/>

    const ready = status.state === 'ready'
    const clashesPaused = !canClash || pauseClashes(turn, frozen)
    const clashesOn = useClashDoor((door) => door.on) && !clashesPaused
    const lobby = useClashes((state) => {
        const clash = myClash(state)
        return clash && !state.closed[clash.id] && !state.results[clash.id] && isLobby(clash) ? clash : undefined
    })
    const lobbySeat = lobby?.players.find((player) => player.accountId === ownAccountId)
    const lobbyId = ready && clashesOn && lobbySeat ? lobby?.id : undefined
    const lobbyBackend = useMemo(() => lobbyId === undefined ? undefined : chatBackend.clashRoom(lobbyId), [chatBackend, lobbyId])
    const lobbyRoom = lobbyId !== undefined && lobbyBackend && lobby && lobbySeat ? {
        id: lobbyId,
        backend: lobbyBackend,
        country: lobbySeat.country,
        name: regionName(ground(), lobby.board, lobby.province),
    } : undefined
    const lobbyHint = useLobbyChatHint(lobbyId)
    const lobbyChatHint = lobbyHint.show ? <LobbyChatHint onDismiss={lobbyHint.dismiss}/> : undefined
    const matchEnd = useClashDoor((door) => door.matchEnd)
    const watching = useClashDoor((door) => door.watching)
    const watched = clashSeated || clashesPaused ? undefined : watching
    const clashStage = useClashDoor((door) => door.stage)
    const landscape = useLandscape()
    const picking = useClashDoor((door) => door.picking)
    const tall = useStageTall()
    const onStage = clashesOn && compact && !landscape && tall && sheet === "clashes" && clashSeated && !picking
    const roomLeft = useRoomLeft()
    useEffect(() => {
        setClashStage(clashStage, onStage ? STAGE_COVER : 0)
    }, [clashStage, onStage, roomLeft, setClashStage])
    const payoff = useClashDoor((door) => door.payoff)
    useEffect(() => {
        if (!payoff) return
        closeSheet()
        const {hold, release} = useAnnouncements.getState()
        hold(PAYOFF_HOLD)
        return schedulePayoff(() => playPayoff(payoff), () => release(PAYOFF_HOLD))
    }, [payoff, playPayoff, closeSheet])
    const clashPins = useClashDoor((door) => door.pins)
    useEffect(() => {
        setClashPins(clashPins)
    }, [clashPins, setClashPins])
    const stakePeek = useClashDoor((door) => door.peek)
    useEffect(() => {
        if (stakePeek) peekStake(stakePeek.accountId)
    }, [stakePeek, peekStake])
    const level = useLevel((levels) => levels.own?.level)
    const clashChatting = useClashDoor((door) => door.chatting !== undefined || door.reading !== undefined)
    useEffect(() => {
        if (compact || !clashChatting) return
        const screen = useScreen.getState()
        screen.setMenuTab("clashes")
        screen.setMenuOpen(true)
    }, [compact, clashChatting])
    const clashes = clashesOn && backends.clashes ? <Suspense fallback={null}>
        <ClashesPlace backend={backends.clashes}
                      play={sound.play}
                      accountId={ownAccountId}
                      country={countryState.code}
                      level={level}
                      chat={clashChat}/>
    </Suspense> : undefined

    return <>
        <div ref={container} className="viewer-canvas"/>

        {!ready && <StatusCard status={status}/>}
        {ready && tilesLoading !== undefined &&<StatusCard status={{state: 'loading', territories: tilesLoading}}/>}

        {ready && !compact && <Menu {...board} {...you} {...share} {...settings}
                                    eventArea={worldVoid?.area}
                                    missions={noMissions ? undefined : missions}
                                    missionsNews={missionsNews}
                                    clashes={clashes}/>}

        {ready && !compact && <ScheduleChip compact={false}/>}

        {ready && compact && <StatusBar rank={supportingVoid ? null : rankOf(lines, countryState)}
                                        trailing={<ScheduleChip compact/>}/>}

        {ready && <ClickBudgetMeter frozen={mood === "frozen" ? {nextSeason: seasons.next, country: countryState, address} : undefined}
                                    discord={discord}
                                    onSignIn={openPitch}
                                    compact={compact}
                                    popover={clicks}
                                    footer={<><LevelLine/><CoinBalance/></>}>
            {supportingVoid ? <VoidDock status={worldVoid} go={locateVoid}/> : !noBonuses && <Inventory onToggle={toggleSwitch}
                       onToggleBomb={toggleBomb}
                       onToggleVirus={toggleVirus}
                       onToggleMine={toggleMine}
                       onToggleTrap={toggleTrap}
                       onToggleRally={toggleRally}
                       onUseRefill={spendRefill}
                       onToggleShield={() => toggleSwitch("shield")}/>}
        </ClickBudgetMeter>}

        {ready && <ChatPanel
            asleep={asleep}
            backend={backends.chatBackend}
            flagRoom={flagRoom}
            lobbyRoom={lobbyRoom}
            onLobbyChatOpened={lobbyHint.dismiss}
            lobbyChatHint={compact ? undefined : lobbyChatHint}
            onSignIn={linkedMultiplier ? openPitch : undefined}
            onLeftRoom={() => void backends.allegiance.refreshAllegiance().catch((e) => console.error("could not read the flag played for", e))}
            country={countryState}
            playSound={sound.play}
            accountId={ownAccountId}
            username={username}
            reporter={backends.support}
            compact={compact}
            open={compact ? sheet === "chat" : undefined}
            onOpenChange={compact ? (open) => open ? openSheet("chat") : closeSheet() : undefined}
            discord={discord}
            gifs={backends.gifs}
        />}

        {ready && compact && <>
            {sheet === "board" && <BoardSheet {...board} onClose={closeSheet}/>}
            {!noMissions && sheet === "missions" && <Sheet title={t("play.missions")} onClose={closeSheet}>
                <MissionsPlace {...missions}/>
            </Sheet>}
            {sheet === "you" && account.kind === 'ready' && <Sheet title={youLabel(linked)} onClose={closeSheet}>
                <YouPlace {...you}/>
            </Sheet>}
            {sheet === "share" && <Sheet title={t("common.share")} onClose={closeSheet}>
                <SharePlace stats={stats} {...share}/>
            </Sheet>}
            {sheet === "settings" && <Sheet title={t("play.settings")} onClose={closeSheet}>
                <SettingsPlace {...settings} share={{dot: video.dot, onOpen: () => openSheet("share")}}/>
            </Sheet>}
            {sheet === "season" && <SeasonSheet onClose={closeSheet}/>}
            {sheet === "battle" && <BattleSheet onClose={closeSheet}/>}
            {sheet === "clicks" && <Sheet title={t("clicks.yours")} onClose={closeSheet}>{clicks}</Sheet>}
            {sheet === "clashes" && clashes && <Sheet title={t("clashes.name")}
                                                     className={onStage ? "sheet--stage" : undefined}
                                                     onClose={closeSheet}>{clashes}</Sheet>}

            <TabBar you={account.kind === 'ready' ? (linked ? "player" : "guest") : undefined}
                    missions={noMissions ? undefined : missionsNews}
                    videoDot={video.dot}
                    clashes={clashesOn}
                    lobbyChatHint={lobbyChatHint}/>
        </>}

        {shot && <SharePreview shot={shot}
                               stats={stats}
                               address={address}
                               onClose={discard}/>}

        {videoOpen && <VideoMaker source={backends.recentHistory}
                                  names={backends.shownNames}
                                  flag={countryState.code}
                                  accountId={ownAccountId}
                                  username={username}
                                  onSignIn={guest ? openPitch ?? (() => openSheet("you")) : undefined}
                                  onClose={closeVideo}/>}

        {pitchOpen && guest && linkedMultiplier && <SignInPitchModal
            state={account}
            store={backends.account}
            multiplier={linkedMultiplier}
            onClose={() => setPitchOpen(false)}/>}

        {nudge.open && guest && linkedMultiplier && <SignInNudgeModal
            state={account}
            store={backends.account}
            nudge={nudge.open}
            multiplier={linkedMultiplier}
            fastStart={fastStart}
            fullBank={signInRefill}
            onClose={nudge.close}/>}

        <OutModal flag={countryState} allegiance={allegiance} onPick={pickCountry}/>
        <ClosedFlagModal allegiance={allegiance} onPick={pickCountry}/>
        {ready && <CollectionShop backend={backends.coins} account={backends.account} country={countryState.code}
                                  afterSignIn={flagSignIn && !props.mailOpens}/>}
        {ready && <FlagSubmissionPlace account={backends.account}
                                        submitter={backends.flagSubmissions}
                                        shooter={flagShots}
                                        shop={backends.shop}
                                        toCheckout={backends.toCheckout}/>}

        {ready && <WalletLayer account={backends.account}/>}

        <HolderCardPlace holders={backends.tileHolders}
                         players={backends.playerInfo}
                         pointing={pointing}
                         accountId={ownAccountId}
                         missions={missionsShown}/>

        <TerritoryCardPlace shown={territoryCard.shown}
                            reader={backends.landmasses}
                            provinces={backends.provinces}
                            players={backends.playerInfo}
                            missions={missionsShown}
                            onHold={territoryCard.hold}
                            onClose={territoryCard.dismiss}/>

        <PlayerCardPlace backend={backends.playerInfo}
                         accountId={ownAccountId}
                         reporter={backends.support}
                         onSignIn={openPitch}/>

        <Moments shown={ready}
                 guided={front?.guided}
                 listenForClicks={accepted.listenForClicks}
                 clips={backends.clips}
                 clipsAccount={linked && username !== undefined ? ownAccountId : undefined}
                 streak={linked && ownAccountId !== undefined ? {accountId: ownAccountId, progress: backends.streaks} : undefined}
                 accountId={ownAccountId}
                 play={sound.play}
                 onWear={backends.account.wearTitle}
                 video={video.offered ? {onMake: showVideo, onMoment: onVideoMoment} : undefined}
                 board={backends.board}/>

        {!noMissions && <MissionsDone/>}

        {!noBonuses && <BonusAward/>}

        {ready && worldVoid?.pressedHeart && connection !== "down" && !asleep && !sheet &&
            <VoidHeartTip status={worldVoid}/>}

        {ready && connection === "down" && (
            <ConnectionLost>{rich("connection.lost", {strong: (words) => <strong>{words}</strong>})}</ConnectionLost>
        )}

        <div ref={setMoments} className="moments">
            <News connect={discord.connect}
                  goThere={flyToLastLoss}
                  strikeBack={flyToTile}
                  answerPush={answerPush}
                  turnOnPush={turnOnPush}
                  progress={missionsPaid ? undefined : progress}/>

            {battleOver.over && <BattleOver key={battleKeyOf(battleOver.over)}
                                            awaiting={battleOver.awaiting}
                                            onDone={battleOver.dismiss}/>}

            {!noBonuses && <Quiz/>}
        </div>

        <VPNBlockedModal/>
        <BannedModal/>
        <WarningModal warnings={backends.warnings}/>
        <MoveOfferModal/>
        {account.kind === 'ready' && account.restored &&
            <WelcomeBackModal onClose={() => backends.account.welcomedBack()}/>}

        <SessionUnavailableModal/>

        {ready && canClash && backends.clashes && <Suspense fallback={null}>
            <ClashesRuntime backend={backends.clashes} accountId={ownAccountId} country={countryState.code} ground={ground} play={sound.play}
                            paused={clashesPaused} onWatch={clashSeated ? undefined : watchClash}/>
        </Suspense>}

        {ready && canClash && backends.minigames && (!backends.clashes || (clashSeated && !clashesPaused)) && <Suspense fallback={null}>
            <MinigameLayer backend={backends.minigames}
                           board={backends.board}
                           country={countryState.code}
                           flyToPoint={flyToPoint}
                           sleep={sleep}
                           practice={!backends.clashes && backends.planeTest === true}
                           flagRoom={!backends.clashes && backends.flagTest === true}
                           loopRoom={!backends.clashes && backends.loopTest === true}
                           stakes={matchEnd && <matchEnd.Stakes/>}
                           title={matchEnd?.title}
                           onClosed={matchEnd && (() => {
                               if (matchEnd.close()) closeSheet()
                           })}/>
        </Suspense>}

        {ready && canClash && backends.flagTest && !clashSeated && !watched && <Suspense fallback={null}>
            <FlagLayer country={countryState.code} sleep={sleep}/>
        </Suspense>}

        {ready && canClash && backends.loopTest && <Suspense fallback={null}>
            <LoopLayer country={countryState.code} sleep={sleep}/>
        </Suspense>}

        {ready && backends.minigames && watched && <Suspense fallback={null}>
            <MinigameLayer key={watched.clashId}
                           backend={backends.minigames}
                           board={backends.board}
                           country={countryState.code}
                           flyToPoint={flyToPoint}
                           sleep={sleep}
                           practice={false}
                           watch={{matchId: watched.clashId, live: watched.live}}
                           stakes={matchEnd && <matchEnd.Watched clashId={watched.clashId}/>}
                           onClosed={() => useClashDoor.getState().watch(undefined)}/>
        </Suspense>}
    </>
}

function watchClash(clashId: string) {
    useClashDoor.getState().watch({clashId, live: false})
}

const STAGE_COVER = 0.67
const PAYOFF_HOLD = "clash-payoff"

const ClashesPlace = lazy<ComponentType<ClashesPlaceProps>>(() => import("../clashes/ClashesPlace.tsx").catch((e: unknown) => {
    console.error("could not load the clashes", e)
    return {default: () => null}
}))

const ClashesRuntime = lazy<ComponentType<ClashesRuntimeProps>>(() => import("../clashes/ClashesRuntime.tsx").catch((e: unknown) => {
    console.error("could not load the clashes", e)
    return {default: () => null}
}))

const FlagLayer = lazy<ComponentType<FlagLayerProps>>(() => import("../minigames/flag/FlagLayer.tsx"))

const LoopLayer = lazy<ComponentType<LoopLayerProps>>(() => import("../minigames/loop/LoopLayer.tsx").catch((e: unknown) => {
    console.error("could not load the loop battle", e)
    return {default: () => null}
}))

const MinigameLayer = lazy<ComponentType<MinigameLayerProps>>(() => import("../minigames/MinigameLayer.tsx").catch((e: unknown) => {
    console.error("could not load the minigames", e)
    return {default: () => null}
}))

function haloOf(battle: Battle | undefined): Halo {
    return battle ? "war" : "calm"
}

function StatusCard({status}: {status: GlobeStatus}) {
    return <div className="viewer-status">
        <div className="viewer-status-card panel" role="status">
            {status.state === 'loading'
                ? <LoadingCard territories={status.territories}/>
                : status.state === 'failed' && <>
                    <h3>{t("play.globeFailed")}</h3>
                    <p>{t("play.globeFailedReload")}</p>
                </>}
        </div>
    </div>
}

function LoadingCard({territories}: {territories: number | undefined}) {
    const percent = Math.round((territories ?? 0) * 100)
    return <>
        <div className="viewer-status-spinner"/>
        <h3>{territories === undefined ? t("play.loadingPlanet") : t("play.loadingTerritories")}</h3>
        <div className="viewer-status-progress"
             role="progressbar"
             aria-label={t("play.territoriesLoaded")}
             aria-valuemin={0}
             aria-valuemax={100}
             aria-valuenow={percent}>
            <div className="viewer-status-progress-fill" style={{width: `${percent}%`}}/>
        </div>
    </>
}

function useRoomLeft(): number {
    const read = () => screenRoomOf({width: window.innerWidth, height: window.innerHeight}, 0).left
    const [left, setLeft] = useState(read)
    useEffect(() => {
        if (typeof MutationObserver === "undefined") return
        const observer = new MutationObserver(() => setLeft(read()))
        observer.observe(document.documentElement, {attributes: true, attributeFilter: ["style"]})
        return () => observer.disconnect()
    }, [])
    return left
}
