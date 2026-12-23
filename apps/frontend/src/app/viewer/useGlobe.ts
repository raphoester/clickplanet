import {useCallback, useEffect, useRef, useState} from 'react';
import type {VoidStatus} from "../../domain/worldVoid.ts";
import {BoardGround, ClashStage, createGlobe, FlagShot, Globe} from './globe.ts';
import type {Pin} from '../../domain/flags.ts';
import type {FlagPicture} from '@clickplanet/globe/domain/flagPicture.ts';
import {Halo} from '@clickplanet/globe/atmosphere.ts';
import {CapturedFrame} from '@clickplanet/globe/capture.ts';
import {GraphicsReport, NO_GRAPHICS} from '@clickplanet/globe/graphicsReport.ts';
import {Country} from '../../domain/countries.ts';
import type {MapView, Rendering} from '@clickplanet/globe/domain/display.ts';
import {OwnershipsGetter, TileClicker, UpdatesListener} from '../../backends/backend.ts';
import {useLeaderboardFeed} from './useLeaderboardFeed.ts';
import {firstTakeAhead, FrontGuide} from '../frontGuide.ts';
import {Switches} from '../../domain/bonus.ts';
import {Bomber, BonusListener, BoxCatcher, Infector, Miner, Rallier, Shielder, Trapper} from '../../backends/backend.ts';
import {PlaySound} from '../sound/soundPlayer.ts';
import {AcceptedClick} from '../clicks/acceptedClicks.ts';
import {ClickBudgetSource} from '../../backends/clickBudget.ts';
import {useRefusedClicks} from '../clicks/refusedClicksStore.ts';
import {useBonus} from '../bonus/bonusStore.ts';
import {useNews} from '../news/newsStore.ts';
import {useStanding} from '../knockout/standingStore.ts';
import {useFlagForm} from '../flags/flagFormStore.ts';
import {Peek} from '../../domain/tilePeek.ts';
import {Place, Territory, TerritoryPeek} from '../../domain/territory.ts';
import {Shot} from '../../domain/clip/camera.ts';
import {MissionTarget} from '../../domain/missionTargets.ts';
import {RallyCallers} from './rallyMarks.ts';
import type {Payoff} from './clashPayoff.ts';
import type {ClashPinSpot} from './clashPins.ts';
import {PlayerTagWriter} from './playerTags.ts';
import {playerTagWriter} from '../tags/playerTagWriter.tsx';
import {useNameplates} from '../nameplates/nameplatesStore.ts';
import {nameOf, paintOf} from '../nameplates/nameplate.ts';
import {authorStyle} from '../chat/authorStyle.ts';
import type {BoardAsset} from '@clickplanet/globe/domain/board.ts';
import type {GlobePoint} from '../../backends/backend.ts';

export type GlobeStatus =
    | {state: 'loading', territories?: number}
    | {state: 'ready'}
    | {state: 'failed'}

export type UseGlobeOptions = {
    container: React.RefObject<HTMLElement>
    // The board the page draws, as GetMap names it at the boot: a change reloads the page, never the globe.
    board: Promise<BoardAsset>
    // Must keep its identity: a new one rebuilds the globe.
    linkedShot?: Shot
    // A change rebuilds the globe: a first visit is guided to its front from the load. The globe waits for it.
    front?: Promise<FrontGuide>
    tileClicker: TileClicker
    ownershipsGetter: OwnershipsGetter
    updatesListener: UpdatesListener
    clickBudget?: ClickBudgetSource
    bonusListener?: BonusListener
    boxCatcher?: BoxCatcher
    bomber?: Bomber
    shielder?: Shielder
    infector?: Infector
    miner?: Miner
    trapper?: Trapper
    rallier?: Rallier
    // Must keep its identity: a new one rebuilds the globe.
    playSound?: PlaySound
    // Must keep its identity: a new one rebuilds the globe.
    onClickAccepted?: (click: AcceptedClick) => void
    country: Country
    supportingVoid?: boolean
    // The players online, when known: the ghosts of a first visit raid only while few play.
    crowd?: number
    // A battle runs: its rules are the game, and no ghost raids.
    battle: boolean
    clickHue: number | undefined
    mapView: MapView
    halo: Halo
    // Each change is a scan of every tile: keep its identity while the targets are the same.
    missions: readonly MissionTarget[]
    // A change rebuilds the globe: the earth's shader and the tiles' layout are fixed when it is built.
    rendering: Rendering
    // The page's own account, when known: its clicks get no tag on the map.
    ownAccountId?: string
}

export function useGlobe(options: UseGlobeOptions) {
    const {container, board, linkedShot, front, tileClicker, ownershipsGetter, updatesListener, clickBudget, bonusListener, boxCatcher, bomber, shielder, infector, miner, trapper, rallier, playSound, onClickAccepted, country, crowd, battle, clickHue, mapView, halo, missions, rendering, ownAccountId} = options

    const [status, setStatus] = useState<GlobeStatus>({state: 'loading'})
    const [tilesCount, setTilesCount] = useState(0)
    const [worldVoid, setWorldVoid] = useState<VoidStatus>()
    // The share of the tiles read, until they are all drawn.
    const [tilesLoading, setTilesLoading] = useState<number | undefined>(0)

    const {leaderboard, tileDeltas, recordLeaderboard, publishLeaderboard} = useLeaderboardFeed()

    const [pointing, setPointing] = useState<{peek: Peek, id: number} | undefined>()
    const peekCount = useRef(0)
    const recordPeek = useCallback((peek: Peek) => setPointing({peek, id: ++peekCount.current}), [])
    const endPeek = useCallback(() => setPointing(undefined), [])

    const [pointingTerritory, setPointingTerritory] = useState<{peek: TerritoryPeek, id: number} | undefined>()
    const recordTerritoryPeek = useCallback((peek: TerritoryPeek) => setPointingTerritory({peek, id: ++peekCount.current}), [])
    const endTerritoryPeek = useCallback(() => setPointingTerritory(undefined), [])

    const globeRef = useRef<Globe | null>(null)

    // A rally's flag on the globe carries its caller's name, as the chat shows it: from the nameplates, masked.
    const rallyCallers = useRef<RallyCallers>({
        ask: (accountId) => useNameplates.getState().ask(accountId),
        nameplateOf: (accountId) => {
            const nameplate = useNameplates.getState().nameplates[accountId]
            if (nameplate === undefined) return undefined
            return {
                name: nameOf(nameplate),
                style: authorStyle(paintOf(nameplate)) as Record<string, string | number>,
            }
        },
    })

    // A tag over the tile each other player clicked last: its name and the title it wears, as the chat draws them.
    const latestOwnAccount = useRef(ownAccountId)
    latestOwnAccount.current = ownAccountId
    const playerTags = useRef<PlayerTagWriter>(playerTagWriter(() => latestOwnAccount.current))

    const initialCountry = useRef(country)
    const latestCrowd = useRef(crowd)
    const latestBattle = useRef(battle)
    const latestClickHue = useRef(clickHue)
    const latestMapView = useRef(mapView)
    const latestHalo = useRef(halo)
    const latestMissions = useRef(missions)
    const latestStage = useRef<{stage: ClashStage | undefined, raise: number}>({stage: undefined, raise: 0})
    const latestPins = useRef<readonly ClashPinSpot[]>([])
    const latestCovered = useRef(false)

    useEffect(() => {
        const element = container.current
        if (!element) return

        const abortController = new AbortController()
        let cancelled = false

        setStatus({state: 'loading'})
        setWorldVoid(undefined)
        setTilesLoading(0)

        const refused = useRefusedClicks.getState()
        const bonus = useBonus.getState()
        const news = useNews.getState()
        const standing = useStanding.getState()
        const form = useFlagForm.getState()

        createGlobe({
            board,
            tileClicker,
            ownershipsGetter,
            updatesListener,
            clickBudget,
            container: element,
            linkedShot,
            showFront: front?.then((guide) => guide.guided),
            showTap: front?.then((guide) => guide.tap && firstTakeAhead()),
            country: initialCountry.current,
            mapView: latestMapView.current,
            provinces: true,
            rendering,
            onLeaderboardChange: recordLeaderboard,
            onLoadProgress: (share) => {
                if (!cancelled) setTilesLoading(share < 1 ? share : undefined)
            },
            onRateLimited: refused.refuse,
            onFrozen: refused.refuse,
            onVPNBlocked: refused.blockVPN,
            onBanned: refused.ban,
            onSessionUnavailable: refused.failSession,
            onAllegianceLocked: refused.lockOut,
            onOutOfReach: () => {
                refused.refuseOutOfReach()
                standing.ask()
            },
            onStanding: standing.follow,
            onBonusWon: bonus.win,
            onCharges: bonus.setCharges,
            onRules: bonus.setRules,
            onSwitchesChange: bonus.setSwitches,
            bonusListener,
            boxCatcher,
            bomber,
            onBombDropped: news.tellBomb,
            onArmedChange: bonus.setBombArmed,
            infector,
            onVirusAimChange: bonus.setVirusAimed,
            miner,
            onMineAimChange: bonus.setMineAimed,
            trapper,
            onTrapAimChange: bonus.setTrapAimed,
            rallier,
            onRallyAimChange: bonus.setRallyAimed,
            onPinAimChange: (aimed) => {
                if (!aimed) form.putAway()
            },
            onPinned: form.pinned,
            rallyCallers: rallyCallers.current,
            playerTags: playerTags.current,
            shielder,
            onNotice: bonus.notify,
            onClickAccepted,
            onVoidChange: (status) => {
                if (!cancelled) setWorldVoid(status)
            },
            onFortified: news.tellFortified,
            onPeek: recordPeek,
            onPeekEnd: endPeek,
            onTerritoryPeek: recordTerritoryPeek,
            onTerritoryPeekEnd: endTerritoryPeek,
            playSound,
            signal: abortController.signal,
        }).then((globe) => {
            if (cancelled) {
                globe.dispose()
                return
            }

            globeRef.current = globe
            globe.setCrowd(latestCrowd.current)
            globe.setBattle(latestBattle.current)
            globe.setClickHue(latestClickHue.current)
            globe.setMapView(latestMapView.current)
            globe.setHalo(latestHalo.current)
            globe.setMissions(latestMissions.current)
            globe.setClashStage(latestStage.current.stage, latestStage.current.raise)
            globe.setClashPins(latestPins.current)
            globe.cover(latestCovered.current)
            globe.setPinAimed(useFlagForm.getState().aiming)
            if (import.meta.env.DEV) Object.assign(window, {clickplanetGlobe: globe})
            setTilesCount(globe.tilesCount)
            publishLeaderboard()
            setStatus({state: 'ready'})
        }).catch((error) => {
            if (cancelled) return
            console.error("Failed to initialize the globe", error)
            setStatus({state: 'failed'})
        })

        return () => {
            cancelled = true
            abortController.abort()
            globeRef.current?.dispose()
            globeRef.current = null
        }
    }, [container, board, linkedShot, front, tileClicker, ownershipsGetter, updatesListener, clickBudget, bonusListener, boxCatcher, bomber, shielder, infector, miner, trapper, rallier, playSound, onClickAccepted, rendering, recordLeaderboard, publishLeaderboard, recordPeek, endPeek, recordTerritoryPeek, endTerritoryPeek])

    useEffect(() => () => {
        useRefusedClicks.setState(useRefusedClicks.getInitialState(), true)
        useBonus.setState(useBonus.getInitialState(), true)
        useNews.setState(useNews.getInitialState(), true)
        useStanding.setState(useStanding.getInitialState(), true)
    }, [])

    // The flag form's pin is aimed from the form: the globe follows its store.
    useEffect(() => useFlagForm.subscribe(({aiming}, was) => {
        if (aiming !== was.aiming) globeRef.current?.setPinAimed(aiming)
    }), [])

    useEffect(() => {
        initialCountry.current = country
        globeRef.current?.setCountry(country)
    }, [country])

    useEffect(() => {
        const globe = globeRef.current
        if (!globe || !options.supportingVoid) return
        globe.setArmed(false)
        globe.setVirusAimed(false)
        globe.setMineAimed(false)
        globe.setTrapAimed(false)
        globe.setRallyAimed(false)
        globe.setSwitch("spread", false)
        globe.setSwitch("enclose", false)
        globe.setSwitch("shield", false)
    }, [options.supportingVoid, status.state])

    useEffect(() => {
        latestCrowd.current = crowd
        globeRef.current?.setCrowd(crowd)
    }, [crowd])

    useEffect(() => {
        latestBattle.current = battle
        globeRef.current?.setBattle(battle)
    }, [battle])

    useEffect(() => {
        latestClickHue.current = clickHue
        globeRef.current?.setClickHue(clickHue)
    }, [clickHue])

    useEffect(() => {
        latestMapView.current = mapView
        globeRef.current?.setMapView(mapView)
    }, [mapView])

    useEffect(() => {
        latestHalo.current = halo
        globeRef.current?.setHalo(halo)
    }, [halo])

    useEffect(() => {
        latestMissions.current = missions
        globeRef.current?.setMissions(missions)
    }, [missions])

    const capture = useCallback((): Promise<CapturedFrame> => {
        const globe = globeRef.current
        if (!globe) return Promise.reject(new Error("the globe is not running yet"))
        return globe.capture()
    }, [])

    const previewFlag = useCallback((pin: Pin, picture: FlagPicture): Promise<FlagShot> => {
        const globe = globeRef.current
        if (!globe) return Promise.reject(new Error("the globe is not running yet"))
        return globe.previewFlag(pin, picture)
    }, [])

    const graphics = useCallback((): GraphicsReport => globeRef.current?.graphics() ?? NO_GRAPHICS, [])

    const territoryOf = useCallback((place: Place): Territory | undefined => globeRef.current?.territoryOf(place), [])
    const showTerritory = useCallback((place: Place | undefined) => globeRef.current?.showTerritory(place), [])
    const flyToLastLoss = useCallback(() => globeRef.current?.flyToLastLoss(), [])
    const flyToMission = useCallback((target: MissionTarget) => globeRef.current?.flyToMission(target), [])
    const flyToTile = useCallback((tile: number) => globeRef.current?.flyToTile(tile), [])
    const flyToVoid = useCallback(() => globeRef.current?.flyToVoid(), [])
    const flyToPoint = useCallback((direction: GlobePoint) => globeRef.current?.flyToPoint(direction) ?? 0, [])
    const sleep = useCallback((asleep: boolean) => globeRef.current?.sleep(asleep), [])
    const setClashStage = useCallback((stage: ClashStage | undefined, raise: number) => {
        latestStage.current = {stage, raise}
        globeRef.current?.setClashStage(stage, raise)
    }, [])
    const peekStake = useCallback((account: string) => globeRef.current?.peekStake(account), [])
    const setClashPins = useCallback((spots: readonly ClashPinSpot[]) => {
        latestPins.current = spots
        globeRef.current?.setClashPins(spots)
    }, [])
    const playPayoff = useCallback((payoff: Payoff) => globeRef.current?.playPayoff(payoff), [])
    const ground = useCallback((): BoardGround | undefined => globeRef.current?.ground(), [])
    const cover = useCallback((covered: boolean) => {
        latestCovered.current = covered
        globeRef.current?.cover(covered)
    }, [])

    const toggleBomb = useCallback(() => globeRef.current?.setArmed(!useBonus.getState().bombArmed), [])
    const toggleVirus = useCallback(() => globeRef.current?.setVirusAimed(!useBonus.getState().virusAimed), [])
    const toggleMine = useCallback(() => globeRef.current?.setMineAimed(!useBonus.getState().mineAimed), [])
    const toggleTrap = useCallback(() => globeRef.current?.setTrapAimed(!useBonus.getState().trapAimed), [])
    const toggleRally = useCallback(() => globeRef.current?.setRallyAimed(!useBonus.getState().rallyAimed), [])
    const toggleSwitch = useCallback((name: keyof Switches) => globeRef.current?.setSwitch(name, !useBonus.getState().switches[name]), [])

    return {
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
        worldVoid,
        flyToVoid,
        flyToPoint,
        sleep,
        setClashStage,
        peekStake,
        setClashPins,
        playPayoff,
        ground,
        cover,
    }
}
