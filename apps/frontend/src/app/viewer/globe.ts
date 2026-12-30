import {pause} from "@clickplanet/net/pause.ts"
import * as THREE from "three";
import {OrbitControls} from "three/addons/controls/OrbitControls.js";
import {addDisplayObjects, setupScene} from "@clickplanet/globe/scene.ts";
import {Sharpness} from "@clickplanet/globe/sharpness.ts";
import {GestureRatio} from "./gestureRatio.ts";
import {FrameLoop} from "@clickplanet/globe/frameLoop.ts";
import {createBlastShake, DISTANT_BOMB_VOLUME} from "@clickplanet/globe/blastShake.ts";
import {beatClock, drawsFrame, INPUTS, INTERACTION_GRACE_MS, spins, SPIN_TURNS_PER_MINUTE, spinStep, ticksOn, UNWATCHED_ATTRIBUTE, watched} from "@clickplanet/globe/frameRules.ts";
import {endStrayFingers} from "@clickplanet/globe/strayFingers.ts";
import {Halo, paintHalo} from "@clickplanet/globe/atmosphere.ts";
import {graphicsOf} from "@clickplanet/globe/graphics.ts";
import {loadPointGeometryData} from "@clickplanet/globe/points.ts";
import {TilePicker} from "@clickplanet/globe/tilePicker.ts";
import {innerSphere} from "@clickplanet/globe/sphere.ts";
import {CapturedFrame, readDrawingBuffer} from "@clickplanet/globe/capture.ts";
import {GraphicsReport, graphicsReportOf} from "@clickplanet/globe/graphicsReport.ts";
import {TileField} from "@clickplanet/globe/tileField.ts";
import {BorderField, leastPaintedTiles, loadBorders, loadProvinces} from "@clickplanet/globe/borderField.ts";
import {coarseTolerancesOf, createBorderLines, loadBorderLines, loadProvinceLines} from "@clickplanet/globe/borderLines.ts";
import {FlagAtlas} from "@clickplanet/globe/flagAtlas.ts";
import {useFlags} from "../flags/flagsStore.ts";
import type {PinnedPlace} from "../flags/flagFormStore.ts";
import {pinAt, pointOfPin} from "../../domain/flagSubmissions.ts";
import type {Pin} from "../../domain/flags.ts";
import type {FlagPicture} from "@clickplanet/globe/domain/flagPicture.ts";
import {groundAround, seaZoom} from "../../domain/flagShot.ts";
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts";
import {BoardScale, scaleOf} from "@clickplanet/globe/domain/boardScale.ts";
import {Capitals, loadCapitals, withSeats} from "@clickplanet/globe/capitals.ts";
import {loadBridges} from "@clickplanet/globe/bridges.ts";
import {type BridgeArcs, createBridgeArcs} from "@clickplanet/globe/bridgeArcs.ts";
import {
    Divisions,
    divisionsAt,
    flagPaint,
    flownZoomsOf,
    inOrbit,
    leastFlagRadiusOf,
    provinceShareAfter,
    tilePointSize,
    virusLiftOf,
} from "@clickplanet/globe/pointSize.ts";
import {createTerritoryLayer} from "@clickplanet/globe/territoryLayer.ts";
import {GestureSurface} from "@clickplanet/globe/gestureSurface.ts";
import {loadTerrain} from "@clickplanet/globe/terrain.ts";
import {regions} from "@clickplanet/globe/atlas.ts";
import {FlagSlots} from "@clickplanet/globe/flagSlots.ts";
import {slotBudgetOf} from "@clickplanet/globe/slotCells.ts";
import {LandmassSight, type ScreenView, tileAreaOf} from "@clickplanet/globe/slotNeed.ts";
import {joinedNeeds} from "@clickplanet/globe/slotRanking.ts";
import {Settling, type Viewpoint} from "@clickplanet/globe/settling.ts";
import {Country} from "../../domain/countries.ts";
import {Allegiance} from "../../domain/allegiance.ts";
import type {MapView, Rendering} from "@clickplanet/globe/domain/display.ts";
import {
    AllegianceLockedError,
    BannedError,
    BombDrop,
    Bomber,
    GlobePoint,
    Counts,
    MapVersion,
    BonusListener,
    BombRefusedError,
    BonusLostError,
    BoxCatcher,
    BoxOffer,
    ClaimedBonus,
    ShieldRefusedError,
    Ownerships,
    OwnershipsGetter,
    VoidAdvance,
    VoidPatch,
    VoidTarget,
    RateLimitedError,
    Shielder,
    TileClicker,
    TileRange,
    Update,
    UpdatesListener,
    VPNBlockedError,
    FrozenError,
    OutOfReachError,
    OccupationChangedError,
    Infector,
    VirusRefusedError,
    Miner,
    MineRefusedError,
    Trapper,
    TrapRefusedError,
    Rallier,
    RallyRefusedError,
    VirusSpread,
} from "../../backends/backend.ts";
import {clickCostOf, Rallies, WHOLE_CLICK} from "../../domain/rallies.ts";
import {createRallyMarks, RallyCallers} from "./rallyMarks.ts";
import {createRallyPops} from "./rallyPops.ts";
import {VoidAdvances} from "./voidAdvances.ts"
import {createTrapSnaps} from "./trapSnaps.ts";
import {createClickJuice} from "@clickplanet/globe/clickJuice.ts";
import {useCosmetics} from "../cosmetics/cosmeticsStore.ts";
import {captureEffect} from "../cosmetics/effects/captureEffect.ts";
import {flagPictureColours} from "../flags/flagPicture.ts";
import {createPlayerTags, PlayerTagWriter, TagPoint} from "./playerTags.ts";
import {createStakeArrows, type ScreenBox} from "./stakeArrows.ts";
import {type ClashPinSpot, createClashPins} from "./clashPins.ts";
import {screenRoomOf} from "./screenRoom.ts";
import {createPayoffWave, type Payoff, payoffLegs, POP_MS} from "./clashPayoff.ts";
import {FORTIFY_WAVE_SECONDS} from "@clickplanet/globe/domain/fortifyWave.ts";
import {createClickBuzz, isTouch} from "@clickplanet/globe/clickBuzz.ts";
import {useDisplaySettings} from "../settings/displaySettingsStore.ts";
import {streakPitch} from "@clickplanet/globe/domain/clickStreak.ts";
import {InfectionChange, infectionMarksOf} from "../../domain/infections.ts";
import {layingOf} from "../../domain/mines.ts";
import {marksOf} from "../../domain/flagMarks.ts";
import {type SessionFailureReason, SessionUnavailableError} from "../../backends/session.ts";
import {LeaderboardEntry, rankCountries} from "../../domain/leaderboard.ts";
import type {OwnerChange} from "@clickplanet/globe/domain/tileChanges.ts";
import {MapTiles, noTileChanges, TileChanges} from "../../domain/mapTiles.ts";
import {MapClock} from "../../domain/mapClock.ts";
import {type AdvanceBlock, eruptionZoom, sameVoidStatus, WorldVoid, type VoidStatus} from "../../domain/worldVoid.ts";
import {createVoidLayer} from "./voidLayer.ts";
import {Holdings, Recount} from "../../domain/holdings.ts";
import {layoutViewport} from "@clickplanet/globe/viewport.ts";
import {createStarfield} from "@clickplanet/globe/stars.ts";
import {maxZoomOf, MIN_ZOOM} from "@clickplanet/globe/zoom.ts";
import {createBonusBox} from "@clickplanet/globe/bonusBox.ts";
import {createBonusPointer} from "./bonusPointer.ts";
import {createEnclosureEffects} from "@clickplanet/globe/enclosureEffect.ts";
import {createClickEffects} from "@clickplanet/globe/spreadEffect.ts";
import {createClickGlints, type Glints} from "@clickplanet/globe/clickGlints.ts";
import {createVirusSlime, SLIME_IMPACT} from "@clickplanet/globe/virusSlime.ts";
import {ALL_OFF, atRest, BonusNotice, BonusReward, BonusRules, Charges, NO_CHARGES, restingSwitch, sameSwitches, Switches, switched, switchesHeld} from "../../domain/bonus.ts";
import {canClick, ClickBudget, ClickBudgetSource, now as monotonicNow} from "../../backends/clickBudget.ts";
import {BlastUniforms, blastUniforms, createBlasts} from "@clickplanet/globe/blasts.ts";
import {aimedAtSea, BLAST_TIMELINE, groundsHit, IMPACT_DELAY, landingsOf, mineBlastRadius} from "@clickplanet/globe/domain/blast.ts";
import {latticeFaces, tileAt, type TileCells} from "@clickplanet/globe/domain/latticeCells.ts";
import type {TileChunks} from "@clickplanet/globe/domain/tileChunks.ts";
import {HoldToDrop} from "@clickplanet/globe/domain/holdToDrop.ts";
import {ClickOrDrag} from "@clickplanet/globe/domain/clickOrDrag.ts";
import {Peek, Peeked, Point, TilePeek} from "../../domain/tilePeek.ts";
import {type Place, placeKey, rankHoldings, Territory, TerritoryPeek} from "../../domain/territory.ts";
import {FLIGHT_SECONDS, flightAt, INTRO_SECONDS, orbitOf, territoryShotOf} from "../../domain/flight.ts";
import {pointOf} from "../../domain/clip/geometry.ts";
import {Front, FrontChanges} from "../../domain/front.ts";
import {OpenGround, openTileNear, opensOn} from "../../domain/openTiles.ts";
import {createTapPointer} from "./tapPointer.ts";
import {CapitalMarks} from "../../domain/capitalMarks.ts";
import {Standing, standingOf} from "../../domain/standing.ts";
import {acrossBridges, type Bridges} from "@clickplanet/globe/domain/bridges.ts";
import {MissionGround, MissionMarks, MissionTarget, groundsOf, nearestPlayable} from "../../domain/missionTargets.ts";
import type {Neighbours} from "../../domain/neighbours.ts";
import {neighbourhoodOf} from "./neighbourhood.ts";
import {GhostTake, Ghosts, QuietProvinces} from "../../domain/ghosts.ts";
import {GhostArmy, Ground, Sight} from "../../domain/ghostArmy.ts";
import {saveGhostTakes, savedGhostTakes, saveQuietProvinces, savedQuietProvinces} from "./ghostStore.ts";
import {OwnClicks} from "../../domain/ownClicks.ts";
import {outcomeOf, placementOf} from "../../domain/shields.ts";
import type {ShieldChange} from "@clickplanet/globe/domain/tileChanges.ts";
import {Landmasses} from "@clickplanet/globe/domain/landmasses.ts";
import {translator} from "../../i18n/page.ts";
import {Fortified, isNews} from "../../domain/fortify.ts";
import {FortifyTargets} from "../../domain/fortifyTargets.ts";
import {createFortifyWaves, FortifyUniforms, fortifyUniforms} from "@clickplanet/globe/fortifyWaves.ts";
import {PlaySound} from "../sound/soundPlayer.ts";
import {drawShieldMarks, shieldCellsOf} from "@clickplanet/globe/shieldMarks.ts";
import {AcceptedClick} from "../clicks/acceptedClicks.ts";
import {fileHashOf} from "@clickplanet/globe/domain/provinceLinesFile.ts";
import {NO_PROVINCES, ProvinceSpans} from "@clickplanet/globe/domain/provinces.ts";

type Uniforms = BlastUniforms & FortifyUniforms & {
    pointSize: THREE.IUniform
    // How far an infected tile is drawn nearer the camera, and the least half-height of a painted flag: in the board's
    // own spacings.
    virusLift: THREE.IUniform<number>
    leastFlagRadius: THREE.IUniform<number>
    atlasTexture: THREE.IUniform
    atlasTextureSize: THREE.IUniform
    // The rows of the grounds the flags are painted over, the landmasses' and the provinces', and how far the provinces
    // divide the map: 0 or 1, and in between while the one fades into the other.
    landmassData: THREE.IUniform<THREE.DataTexture>
    landmassCount: THREE.IUniform<number>
    provinceData: THREE.IUniform<THREE.DataTexture>
    provinceCount: THREE.IUniform<number>
    provinceShare: THREE.IUniform<number>
    pixelsPerRadian: THREE.IUniform<number>
    pixelRatio: THREE.IUniform<number>
    flagPaint: THREE.IUniform
    splitFlags: THREE.IUniform<number>
    shieldMost: THREE.IUniform<number>
    shieldMarks: THREE.IUniform<THREE.Texture>
    shieldCells: THREE.IUniform<THREE.Vector2>
    // The provinces lit, first and last.
    highlight: THREE.IUniform<THREE.Vector2>
    slotTexture: THREE.IUniform<THREE.Texture | null>
    slotFrames: THREE.IUniform<THREE.DataTexture>
    pulseTime: THREE.IUniform<number>
}

const HOLD_TO_DROP_SECONDS = 0.7
const STAKE_LOOK_MS = 1_500
const PAYOFF_REST_SECONDS = 0.8
const PAYOFF_LEAD_SECONDS = 0.15
// A share of the screen's half.
const MARKS_FRAME = 0.8

const HOLD_TOLERANCE_PX = 6

const CLICK_TOLERANCE = {mousePx: 6, touchPx: 12}

const PEEK_RULES = {restSeconds: 0.5, holdSeconds: 0.5, tolerancePx: CLICK_TOLERANCE.touchPx}

const OWN_DROP_WINDOW_SECONDS = 5

const OWN_CLICK_WINDOW_SECONDS = 3

const ENCLOSURE_WAIT_MS = 1500
// A world reset must not allocate a mesh for every tile on the planet.
const MAX_FINAL_RETRACTIONS = 256

const SHIELD_MOST_UNTIL_READ = 10

const TILES_PER_BATCH = 10_000

// GetMap's and GetHoldings' max-age: a read any sooner can be the same old copy.
const READ_AGAIN_MS = 5_000

const READS_AT_MOST = 4

const CLAIM_MARGIN_MS = 2_000

// The ghosts raid only while fewer play than this.
const GHOSTS_BELOW = 7

const GHOSTS_EVERY_SECONDS = 0.2

// The share of the screen's shorter half, around its middle, that the ghosts raid: clear of the zones on its edges.
const GHOSTS_SIGHT = 0.7

const TAP_AIM_EVERY_SECONDS = 1

// A new flag shown before it is in the game: on its capital and the rings of tiles around it, under a code no flag has.
const PREVIEW_RINGS = 3
const PREVIEW_CODE = "preview-"

export type Shot = {
    direction: GlobePoint
    zoom: number
}

export type Director = (seconds: number) => Shot

// Flies the camera now and then, and lets go as soon as the player takes the globe.
type Pilot = {
    shotAt(seconds: number): Shot | undefined
    cancel(): void
}

// A flight with no start yet starts on the first frame that draws it: the first frames of a page come late.
type Flight = {from: Shot, to: Shot, since: number | undefined, seconds: number}

export type GlobeOptions = {
    // The board the globe draws: every tile id the backends hand it is a tile of it. The game page's is the one GetMap
    // names, read as the page loads.
    board: BoardAsset | Promise<BoardAsset>
    tileClicker: TileClicker
    ownershipsGetter: OwnershipsGetter
    updatesListener: UpdatesListener
    clickBudget?: ClickBudgetSource
    container: HTMLElement
    linkedShot?: Shot
    // A first visit: the camera starts on the flag's own country, flies to its front once the tiles are read, and the front is lit.
    // The page may know it only once the account's takes are read: the globe waits for it with its board.
    showFront?: boolean | Promise<boolean>
    // A first visit before its first take: a hand taps a tile one click takes, until a take is accepted.
    showTap?: boolean | Promise<boolean>
    country: Country
    mapView: MapView
    // The provinces divide the map once zoomed in close enough (divisionsAt in pointSize.ts), on a board that has them:
    // the play page. The video, the archive and the clips keep the countries at every zoom.
    provinces: boolean
    rendering: Rendering
    onLeaderboardChange: (entries: LeaderboardEntry[], live: boolean) => void
    // The share of the tiles read, and 1 once the frame that draws them all is drawn: a tile is clicked only then.
    onLoadProgress: (share: number) => void
    onRateLimited: () => void
    // A click on a frozen map, refused here or by the server.
    onFrozen: () => void
    onVPNBlocked: () => void
    onBanned: (until: number) => void
    onSessionUnavailable: (reason: SessionFailureReason) => void
    onAllegianceLocked: (allegiance: Allegiance) => void
    // A click on a tile the flag cannot reach while the reach plays, refused here or by the server.
    onOutOfReach: () => void
    // The flags while the knock-out plays, each time the rules, a map read or a knock-out may change them; undefined
    // while it does not.
    onStanding?: (standing: Standing | undefined) => void
    onBonusWon: (reward: BonusReward) => void
    onCharges: (charges: Charges) => void
    onRules: (rules: BonusRules) => void
    onSwitchesChange: (switches: Switches) => void
    bonusListener?: BonusListener
    boxCatcher?: BoxCatcher
    bomber?: Bomber
    onBombDropped: (drop: BombDrop, land: string | undefined, grounds: string[]) => void
    onArmedChange: (armed: boolean) => void
    infector?: Infector
    onVirusAimChange?: (aimed: boolean) => void
    miner?: Miner
    onMineAimChange?: (aimed: boolean) => void
    trapper?: Trapper
    onTrapAimChange?: (aimed: boolean) => void
    rallier?: Rallier
    onRallyAimChange?: (aimed: boolean) => void
    // A flag's pin is aimed from its form: a tap anywhere on the globe puts it there.
    onPinAimChange?: (aimed: boolean) => void
    onPinned?: (pinned: PinnedPlace) => void
    // Who called each rally: the name its flag on the globe carries.
    rallyCallers?: RallyCallers
    // How a player's tag is drawn over the tile it clicked last. None draws no tag: a clip, a replay, the archive.
    playerTags?: PlayerTagWriter
    shielder?: Shielder
    onNotice?: (notice: BonusNotice) => void
    onClickAccepted?: (click: AcceptedClick) => void
    onVoidChange?: (status?: VoidStatus) => void
    onFortified?: (fortified: Fortified) => void
    onPeek?: (peek: Peek) => void
    onPeekEnd?: () => void
    onTerritoryPeek?: (peek: TerritoryPeek) => void
    onTerritoryPeekEnd?: () => void
    playSound?: PlaySound
    director?: Director
    signal: AbortSignal
}

// A tile's index in each array is its id minus 1.
export type BoardGround = {
    board: string
    positions: Float32Array
    province: Uint16Array
    provinceTiles: Uint32Array
    provinceLandmass: Uint16Array
    landmassCodes: readonly string[]
    cells: TileCells
    chunks: TileChunks
    scale: BoardScale
}

export type StakedBet = {account: string, country: string, epicentre: number, count: number, tiles: readonly number[]}

export type ClashStage = {province: number, bets: readonly StakedBet[]}

export type Globe = {
    readonly tilesCount: number
    ground(): BoardGround
    // Every tile read once: a tile can be clicked from then on.
    readonly tilesRead: Promise<void>
    setCountry(country: Country): void
    setBonusesAllowed(allowed: boolean): void
    setCrowd(count: number | undefined): void
    // A battle runs: no ghost raid, and the ghost tiles go back.
    setBattle(on: boolean): void
    setMapView(view: MapView): void
    setHalo(halo: Halo): void
    takeReward(claimed: ClaimedBonus): void
    setArmed(armed: boolean): void
    setVirusAimed(aimed: boolean): void
    setMineAimed(aimed: boolean): void
    setTrapAimed(aimed: boolean): void
    setRallyAimed(aimed: boolean): void
    setPinAimed(aimed: boolean): void
    setSwitch(name: keyof Switches, on: boolean): void
    setClickHue(hue: number | undefined): void
    // A territory seen from orbit, and the place it is given in it.
    territoryOf(place: Place): Territory
    showTerritory(place: Place | undefined): void
    flyToLastLoss(): void
    flyToTile(tile: number): void
    flyToVoid(): void
    flyToPoint(direction: GlobePoint): number
    sleep(asleep: boolean): void
    // A sheet hides all of it: it draws only a frame that something waits for, as a capture's.
    cover(covered: boolean): void
    setMissions(targets: readonly MissionTarget[]): void
    setClashStage(stage: ClashStage | undefined, raise: number): void
    peekStake(account: string): void
    setClashPins(spots: readonly ClashPinSpot[]): void
    playPayoff(payoff: Payoff): number | undefined
    flyToMission(target: MissionTarget): void
    capture(): Promise<CapturedFrame>
    // The map at a new flag's capital, at a tile's playing size, its picture on the tiles around it for one frame.
    previewFlag(pin: Pin, picture: FlagPicture): Promise<FlagShot>
    graphics(): GraphicsReport
    dispose(): void
}

// The frame, and the capital's pixel in it.
export type FlagShot = {frame: CapturedFrame, at: {x: number, y: number}, atSea?: boolean}

type CaptureRequest = {
    resolve: (frame: CapturedFrame) => void
    reject: (reason: Error) => void
}

export async function createGlobe(options: GlobeOptions): Promise<Globe> {
    const {
        tileClicker,
        ownershipsGetter,
        updatesListener,
        clickBudget,
        container: eventTarget,
        linkedShot,
        showFront: frontAsked = false,
        showTap: tapAsked = false,
        country: initialCountry,
        mapView: initialMapView,
        provinces: byZoom,
        rendering,
        onLeaderboardChange: updateLeaderboard,
        onLoadProgress,
        onRateLimited,
        onFrozen,
        onVPNBlocked,
        onBanned,
        onSessionUnavailable,
        onAllegianceLocked,
        onOutOfReach,
        onStanding = () => {},
        onBonusWon,
        onCharges,
        onRules,
        onSwitchesChange,
        bonusListener,
        boxCatcher,
        bomber,
        onBombDropped,
        onArmedChange,
        infector,
        onVirusAimChange = () => {},
        miner,
        onMineAimChange = () => {},
        trapper,
        onTrapAimChange = () => {},
        rallier,
        onRallyAimChange = () => {},
        onPinAimChange = () => {},
        onPinned = () => {},
        rallyCallers,
        playerTags,
        shielder,
        onNotice = () => {},
        onClickAccepted = () => {},
        onVoidChange = () => {},
        onFortified = () => {},
        onPeek = () => {},
        onPeekEnd = () => {},
        onTerritoryPeek = () => {},
        onTerritoryPeekEnd = () => {},
        playSound = () => {},
        director,
        signal,
    } = options

    const graphics = graphicsOf(window.location.search, rendering);
    const sharpness = new Sharpness(graphics, director === undefined, signal);
    const board = await options.board;
    if (signal.aborted) throw new DOMException("globe load aborted", "AbortError");
    const bordersRead = loadBorders(board.urls.borders, signal)
    const [geometryData, borders, provinces, borderLines, terrain, showFront, showTap] = await Promise.all([
        loadPointGeometryData(board, signal),
        bordersRead,
        loadProvinces(board, bordersRead, signal),
        loadBorderLines(board.urls.borderLines, coarseTolerancesOf(scaleOf(board)), signal),
        loadTerrain(board.urls.terrain, board.lattice.cols, signal),
        frontAsked,
        tapAsked,
    ]);
    if (signal.aborted) throw new DOMException("globe load aborted", "AbortError");

    const lifetime = new AbortController();
    const listenerOptions = {signal: lifetime.signal};
    const scale = scaleOf(board);
    const maxZoom = maxZoomOf(scale);

    let budget: ClickBudget | undefined
    const stopWatchingBudget = clickBudget?.watchClickBudget((reading) => {
        budget = reading
    })

    let loaded = false
    let drawingWhole = false

    const gestureRatio = new GestureRatio(sharpness.ratio(), window.location.search, director !== undefined)
    const {scene, camera, cameraSize, renderer, cleanup} = setupScene(eventTarget, graphics, gestureRatio.resting);
    endStrayFingers(renderer.domElement, lifetime.signal)
    if (linkedShot) aim(camera, {...linkedShot, zoom: Math.min(maxZoom, Math.max(MIN_ZOOM, linkedShot.zoom))})
    let mapView: MapView = initialMapView
    const divides = byZoom && board.files.provinces !== undefined
    const divisionsNow = (shown: Divisions): Divisions => divides
        ? divisionsAt(camera.zoom, renderer.domElement.width / renderer.getPixelRatio(), renderer.domElement.height / renderer.getPixelRatio(), shown)
        : "countries"
    let divisions: Divisions = divisionsNow("countries")

    const frames = new FrameLoop()
    let dirty = true
    const invalidate = () => {
        dirty = true
        frames.wake()
    }
    // A still globe might otherwise have no frame left to rebuild the restored context.
    renderer.domElement.addEventListener("webglcontextrestored", invalidate, listenerOptions)

    const slots = new FlagSlots(invalidate, () => frames.wake())
    const shownPictures = new Set<string>()
    // A sold flag's picture reached the atlas: the tiles, the grounds it leads and the slots take it.
    const atlas = new FlagAtlas(invalidate, (code, number) => {
        shownPictures.add(code)
        field.showFlag(number)
        territories.showFlag(code)
        provinceFrames.showFlag(code)
        arrangeSlots()
        invalidate()
    })

    // The flags painted in each landmass's frame, and in each province's.
    const territories = new BorderField(borders, undefined, leastPaintedTiles(scale))
    const provinceFrames = new BorderField({frames: provinces.frames, totals: provinces.tiles}, undefined, leastPaintedTiles(scale))
    const framesOf = (by: Divisions) => by === "provinces" ? provinceFrames : territories
    const spans = new ProvinceSpans(provinces, borders.codes.length)

    const uniforms: Uniforms = {
        pointSize: {value: tilePointSize(camera.zoom, layoutViewport().height, scale) * renderer.getPixelRatio()},
        virusLift: {value: virusLiftOf(scale)},
        leastFlagRadius: {value: leastFlagRadiusOf(scale)},
        atlasTexture: atlas.texture,
        atlasTextureSize: atlas.size,
        landmassData: {value: territories.texture},
        landmassCount: {value: territories.count},
        provinceData: {value: provinceFrames.texture},
        provinceCount: {value: provinceFrames.count},
        provinceShare: {value: divisions === "provinces" ? 1 : 0},
        pixelsPerRadian: {value: 1},
        pixelRatio: {value: renderer.getPixelRatio()},
        flagPaint: {value: flagPaint(camera.zoom, layoutViewport().height, mapView, scale)},
        splitFlags: {value: splitFlagsOf(mapView)},
        shieldMost: {value: SHIELD_MOST_UNTIL_READ},
        shieldMarks: {value: drawShieldMarks(SHIELD_MOST_UNTIL_READ, invalidate)},
        shieldCells: {value: shieldCellsOf(SHIELD_MOST_UNTIL_READ)},
        highlight: {value: new THREE.Vector2(NO_PROVINCES.first, NO_PROVINCES.last)},
        slotTexture: slots.texture,
        slotFrames: slots.frames,
        pulseTime: {value: 0},
        ...blastUniforms(prefersReducedMotion(), board.spacing),
        ...fortifyUniforms(),
    };

    const field = new TileField(uniforms, geometryData, graphics);

    const landmasses = new Landmasses(borders.assignment, borders.codes.length)
    const provinceName = (province: number) => {
        const landmass = provinces.landmass[province] ?? 0
        return translator().province(province, landmass, borders.codes[landmass])
    }
    field.setProvinces(provinces.province, provinces.landmass)
    // Every sold flag's picture, as the list of flags says it, closed ones too: they still hold land.
    atlas.want(useFlags.getState().catalog.pictures())
    const stopPictures = useFlags.subscribe((store, before) => {
        if (store.catalog !== before.catalog) atlas.want(store.catalog.pictures())
    })

    // The tiles of each province, and how much of each is on screen, made the first time provinces divide the map.
    let provinceTiles: Landmasses | undefined
    const tilesOfProvince = (province: number) => (provinceTiles ??= new Landmasses(provinces.province, provinces.landmass.length)).tilesOf(province)
    const tileArea = tileAreaOf(board.lattice.cols)
    const sight = new LandmassSight((landmass) => landmasses.tilesOf(landmass), borders.codes.length, geometryData.positions, tileArea)
    let provinceSight: LandmassSight | undefined
    const sightOf = (by: Divisions) => by === "countries"
        ? sight
        : provinceSight ??= new LandmassSight(tilesOfProvince, provinces.landmass.length, geometryData.positions, tileArea)
    const settling = new Settling()
    // The view the flags were last ranked for: a recount ranks them for it too, never for a camera in motion.
    let settled: {view: ScreenView, areas: Float32Array} | undefined
    const settle = () => {
        const view = screenViewOf(camera, renderer.domElement)
        settled = {view, areas: sightOf(divisions).areasOnScreen(view)}
        return settled
    }
    const viewSize = new THREE.Vector2()

    const arrangeSlots = () => {
        // Keep the HD allocation through a gesture. A recount or a new flag can wait for
        // the next calm view at the resting pixel ratio.
        if (gestureRatio.reduced) {
            settling.rankAgain()
            return
        }
        if (flagPaint(camera.zoom, renderer.getSize(viewSize).y, mapView, scale) <= 0) return
        const {view, areas} = settled ?? settle()
        const grounds = framesOf(divisions)
        const leaders = grounds.flagNeeds(view, areas)
        // In Split, every other flag is painted too, over its own footprint.
        const needs = mapView === "split"
            ? joinedNeeds(leaders, field.footprints.flagNeeds(divisions, view, tileArea, grounds, uniforms.leastFlagRadius.value))
            : leaders
        slots.arrange(needs, slotBudgetOf(renderer.domElement.width, renderer.domElement.height))
    }

    const sphere = innerSphere()
    const picker = new TilePicker(renderer.domElement, geometryData.cells);
    const territoryLayer = createTerritoryLayer({
        sphere,
        cells: geometryData.cells,
        terrain,
        tileData: field.tileData,
        footprintData: field.footprints.tileData,
        footprintFrames: field.footprints.frames,
        provinceLandmass: provinces.landmass,
        flagRectangles: field.flagRectangles,
        uniforms,
    })
    scene.add(territoryLayer)
    let surface: GestureSurface | undefined
    if (import.meta.env.VITE_GESTURE_TEXTURE === "on" && gestureRatio.enabled && gestureRatio.resting > 1.5 && navigator.maxTouchPoints) {
        surface = new GestureSurface(territoryLayer)
        renderer.domElement.addEventListener("webglcontextlost", () => surface?.release(), listenerOptions)
        renderer.domElement.addEventListener("webglcontextrestored", () => surface?.prepare(renderer, camera), listenerOptions)
    }
    const clock = new MapClock()
    const tiles = new MapTiles(field.size, TILES_PER_BATCH, clock)
    const invasion = new WorldVoid(clock, TILES_PER_BATCH)
    const advances = new VoidAdvances(invasion)
    let voidLayer: ReturnType<typeof createVoidLayer> | undefined
    let redrawVoid = false
    let announced: VoidStatus | undefined
    const showVoid = (press?: Peeked) => {
        const status = invasion.inspect(press)
        // The tendril pass already maintains the exact supplied areas. Never
        // report a partial count while a range read is still catching up.
        if (status?.pressedHeart && !redrawVoid && invasion.cells.size === status.area) {
            status.supplied = voidLayer?.supplied(status.pressedHeart.spot)
        }
        // A player can watch the whole countdown. A tap elsewhere,
        // pan, zoom, resize, move or death still clears the selection.
        if (announced?.pressedHeart !== status?.pressedHeart) {
            voidLayer?.inspect(status?.pressedHeart?.spot)
            invalidate()
        }
        if (sameVoidStatus(announced, status)) return
        if (status?.pressedHeart && status.aid) {
            // Panning dismisses the tip. Reuse its screen anchor across
            // energy updates until the connection or selection changes.
            if (announced?.pressedHeart === status.pressedHeart && announced.aid?.from === status.aid.from) {
                status.aid.point = announced.aid.point
            } else {
                const donor = pointAt(status.aid.from).project(camera)
                const rect = renderer.domElement.getBoundingClientRect()
                status.aid.point = {x: rect.left + (1 + donor.x) * rect.width / 2, y: rect.top + (1 - donor.y) * rect.height / 2}
            }
        }
        announced = status
        onVoidChange(status)
    }
    const ownership = tiles.ownership
    const shielded = tiles.shields
    const holdings = new Holdings()

    // Kept painted over the reads and the server's counts: a reload shows them until they run out.
    const quietProvinces = new QuietProvinces(savedQuietProvinces(), Date.now())
    const provinceOfTile = (tile: number) => provinces.province[tile - 1] ?? 0
    const savedTakes = savedGhostTakes(field.size)
    const ghosts = new Ghosts(savedTakes.filter(({tile}) => !quietProvinces.has(provinceOfTile(tile), Date.now())), Date.now())
    if (ghosts.size < savedTakes.length) saveGhostTakes(ghosts.snapshot())
    field.setOwners(ghosts.snapshot().map(({tile, flag}) => ({tile, country: flag})))
    const shownOwnerOf = (tile: number) => ghosts.flagOf(tile) ?? ownership.ownerOf(tile)

    let country: Country = initialCountry;
    let crowd: number | undefined
    let inBattle = false

    const bonusBox = createBonusBox()
    scene.add(bonusBox.object)

    const bonusPointer = createBonusPointer(eventTarget)

    const enclosures = createEnclosureEffects(geometryData.positions, scale)
    scene.add(enclosures.object)

    const bonusClicks = createClickEffects(geometryData.positions, scale)
    scene.add(bonusClicks.object)

    const plainClicks = createClickGlints(geometryData.positions, scale)
    scene.add(plainClicks.object)

    const slime = createVirusSlime(geometryData.positions, scale, uniforms.virusLift)
    scene.add(slime.object)

    const outline = createBorderLines(borderLines, scale)
    scene.add(outline.object)
    // Read once the globe is up: nothing is drawn with them in the landing view of the countries' divisions.
    const {provinceLines} = board.urls
    if (provinceLines && board.files.provinces) {
        loadProvinceLines(provinceLines, coarseTolerancesOf(scale), lifetime.signal).then((read) => {
            if (lifetime.signal.aborted) return
            if (read.countryLines !== fileHashOf(board.page.borderLines) || read.provinces !== fileHashOf(board.files.provinces!)) {
                throw new Error(`${provinceLines} was traced on other countries' lines or provinces`)
            }
            outline.takeProvinces(read)
            invalidate()
        }).catch((e) => {
            if (!lifetime.signal.aborted) console.error("could not read the province lines", e)
        })
    }

    let offered: BoxOffer | undefined
    let bonusesAllowed = true

    const ownClicks = new OwnClicks(OWN_CLICK_WINDOW_SECONDS)
    const ownHits = new OwnClicks(OWN_CLICK_WINDOW_SECONDS)
    const ownPlacements = new OwnClicks(OWN_CLICK_WINDOW_SECONDS)
    const ownEnclosures = new OwnClicks(OWN_CLICK_WINDOW_SECONDS)

    const driveBonusBox = (seconds: number) => {
        const enclosing = enclosures.update(seconds, camera, renderer.domElement.height, renderer.getPixelRatio())
        const spreading = bonusClicks.update(seconds, camera, renderer.domElement.height, renderer.getPixelRatio())
        const landed = flushInfections(seconds)
        const sliming = slime.update(seconds, camera, renderer.domElement.height, renderer.getPixelRatio())
        const boxed = bonusBox.update(seconds, camera)
        bonusPointer.update(bonusBox.flying ? bonusBox.object.position : undefined, camera)
        return enclosing || spreading || landed || sliming || boxed
    }

    const driveGlints = (seconds: number) =>
        plainClicks.update(seconds, camera, renderer.domElement.height, renderer.getPixelRatio())

    const targets = new FortifyTargets({
        sizeOf: (province) => provinces.tiles[province] ?? 0,
        leaderOf: (province) => holdings.leaderOfProvince(province),
        ownerOf: (tile) => ownership.ownerOf(tile),
        known: (tile) => tiles.known(tile),
        tilesOf: tilesOfProvince,
        provinceOf: (tile) => provinces.province[tile - 1] ?? 0,
    }, (tiles, on) => {
        field.setPulses(tiles, on)
        invalidate()
    })
    // Off until the locks are read: without them a pulse would show for the flag that fortified last.
    let tracking = false

    const readFortresses = async (signal = lifetime.signal) => {
        try {
            const locks = await ownershipsGetter.getFortresses(signal)
            if (signal.aborted) return
            targets.lockAll(locks, provinces.landmass.length)
            tracking = true
        } catch (e) {
            if (!signal.aborted) console.error("could not read the fortresses", e)
        }
    }

    let front: Front | undefined

    const lightFront = ({on, off}: FrontChanges) => {
        if (on.length === 0 && off.length === 0) return
        field.setFront(off, false)
        field.setFront(on, true)
        invalidate()
    }

    const missionGround: MissionGround = {
        ownerOf: (tile) => ownership.ownerOf(tile),
        shieldsOf: (tile) => shielded.shieldsOf(tile),
        groundOf: (tile) => borders.codes[borders.assignment[tile - 1]] || undefined,
    }
    const missionMarks = new MissionMarks(missionGround, field.size)

    const markMissions = ({on, off}: FrontChanges) => {
        if (on.length === 0 && off.length === 0) return
        field.setMissionMarks(off, false)
        field.setMissionMarks(on, true)
        invalidate()
    }

    let clash: {province: number, raise: number, left: number, staked: number[], epicentres: number[], bets: readonly StakedBet[]} | undefined

    const pulsing = (camera: THREE.Camera) => {
        if (!invasion.head?.paused && uniforms.motion.value && voidLayer?.lookingAt(camera)) return true
        if (tiles.infections.count() > 0) return true
        if (clash) {
            const at = clash.province * 5
            if (camera.position.x * provinces.frames[at] + camera.position.y * provinces.frames[at + 1] + camera.position.z * provinces.frames[at + 2] > 0) return true
        }
        for (const province of targets.provinces()) {
            const at = province * 5
            const along = camera.position.x * provinces.frames[at] + camera.position.y * provinces.frames[at + 1] + camera.position.z * provinces.frames[at + 2]
            if (along > 0) return true
        }
        return front?.facing(camera.position) ?? false
    }

    const publishBoard = (live: boolean) => {
        updateLeaderboard(rankCountries(ghosts.countsOver(holdings.counts(), (tile) => ownership.ownerOf(tile))), live)
    }

    const repaint = (tiles: readonly number[]) => {
        field.setOwners(tiles.map((tile) => ({tile, country: shownOwnerOf(tile)})))
        if (front) lightFront(front.touch(tiles))
        invalidate()
    }

    // The flag's last tile taken by someone else: the under-attack moment flies there.
    let lost: number | undefined

    const ghostTook = (take: GhostTake) => {
        if (shownOwnerOf(take.tile) === country.code) lost = take.tile
        ghosts.take(take)
        saveGhostTakes(ghosts.snapshot())
        repaint([take.tile])
        plainClicks.playClick(take.tile, camera)
        publishBoard(true)
    }

    const releaseGhosts = (tiles: Iterable<number>) => {
        const freed = ghosts.release(tiles)
        if (freed.length === 0) return
        saveGhostTakes(ghosts.snapshot())
        repaint(freed)
        publishBoard(true)
    }

    const quietTile = (tile: number) => {
        const province = provinceOfTile(tile)
        return province > 0 && (province === clash?.province || quietProvinces.has(province, Date.now()))
    }
    const quietGhosts = () => {
        saveQuietProvinces(quietProvinces.snapshot(Date.now()))
        if (ghosts.size > 0) releaseGhosts(ghosts.snapshot().filter(({tile}) => quietTile(tile)).map(({tile}) => tile))
    }

    // A read paints under a ghost; anything else that changes a tile is the server's, and wins over it.
    const applyChanges = (changes: OwnerChange[], live = true) => {
        if (changes.length === 0) return
        const tiles = changes.map(({tile}) => tile)
        if (live) releaseGhosts(tiles)
        field.setOwners(ghosts.size === 0 ? changes : changes.filter(({tile}) => ghosts.flagOf(tile) === undefined))
        if (front) lightFront(front.touch(tiles))
        markMissions(missionMarks.touch(tiles))
        if (capitalMarks) markCapitals(capitalMarks.touch(tiles))
        if (tracking) targets.touch(tiles)
        invalidate()
    }

    // The badges count up to the most a tile holds on the map: `tileShields`, or what a seed laid past it, as a capital's
    // 100 in an arena. The sheet grows to it, by tens, and falls back to `tileShields` once no tile holds more: a hit
    // redraws it only when it crosses one of those.
    const drawMarks = (most: number) => {
        if (most === uniforms.shieldMost.value) return
        uniforms.shieldMost.value = most
        uniforms.shieldMarks.value.dispose()
        uniforms.shieldMarks.value = drawShieldMarks(most, invalidate)
        uniforms.shieldCells.value = shieldCellsOf(most)
    }
    const marksFor = (held: number) => held <= tileShieldsMost() ? tileShieldsMost() : Math.ceil(held / 10) * 10
    const fitMarks = (changes: readonly ShieldChange[]) => {
        const floor = tileShieldsMost()
        let highest = 0
        let fell = false
        for (const {shields, was} of changes) {
            highest = Math.max(highest, shields)
            if (was > floor && shields <= floor) fell = true
        }
        if (highest > uniforms.shieldMost.value) drawMarks(marksFor(highest))
        else if (fell && uniforms.shieldMost.value > floor) drawMarks(marksFor(shielded.most()))
    }

    const showShields = (changes: ShieldChange[]) => {
        if (changes.length === 0) return
        field.setShields(changes)
        fitMarks(changes)
        markMissions(missionMarks.touch(changes.map(({tile}) => tile)))
        invalidate()
    }

    const noChanges = noTileChanges

    // Every cure bursts the tile's goo, whatever cured it: a take, a blast, the virus's end.
    const markInfections = (changes: readonly InfectionChange[]) => {
        if (changes.length === 0) return
        const {on, off} = infectionMarksOf(changes)
        field.setInfectedMarks(off, false)
        field.setInfectedMarks(on, true)
        slime.cure(off)
        invalidate()
    }

    // A virus's use or tick waits for its goo to land, as a bomb's clear waits for its blast: a later change of a tile
    // wins over it by its version, and they land in the order they came.
    let pendingInfections: {at: number, spread: VirusSpread}[] = []

    const infectNow = (spread: VirusSpread) => {
        const changes = noChanges()
        tiles.applyInfection(spread, changes)
        applyChanges(changes.owners)
        showShields(changes.shields)
        playShields(changes.shields)
        markInfections(changes.infections)
        markArmed(changes)
    }

    const flushInfections = (upTo: number) => {
        let landed = false
        while (pendingInfections.length > 0 && pendingInfections[0].at <= upTo) {
            infectNow(pendingInfections.shift()!.spread)
            landed = true
        }
        return landed
    }

    // The virus's tiles, with those its ticks still in flight took: a tendril sets out from the nearest of them.
    const virusHolding = (virus: string) => [
        ...tiles.infections.tilesOf(virus),
        ...pendingInfections.filter(({spread}) => spread.virus === virus).flatMap(({spread}) => spread.taken),
    ]

    // The page's flag's mines and traps, which only its players see.
    const markArmed = ({mines, traps}: TileChanges) => {
        if (mines.length === 0 && traps.length === 0) return
        const mined = marksOf(mines)
        field.setMineMarks(mined.off, false)
        field.setMineMarks(mined.on, true)
        const trapped = marksOf(traps)
        field.setTrapMarks(trapped.off, false)
        field.setTrapMarks(trapped.on, true)
        invalidate()
    }

    // A tile of the page's flag with a mine or a trap: no ghost takes it.
    const armedTile = (tile: number) => tiles.mines.has(tile) || tiles.traps.has(tile)

    const recount = ({countries, landmasses, provinces: moved}: Recount, live: boolean) => {
        if (landmasses.length > 0) territories.setRows(landmasses, (landmass) => holdings.leaderOf(landmass))
        if (moved.length > 0) {
            provinceFrames.setRows(moved, (province) => holdings.leaderOfProvince(province))
            if (tracking) targets.recount(moved)
        }
        if (landmasses.length > 0 || moved.length > 0) {
            arrangeSlots()
            invalidate()
        }
        if (countries) publishBoard(live)
    }

    let holdingsAt: MapVersion | undefined

    const takeHoldings = (read: Counts) => {
        if (!clock.counts(read.version)) return
        if (!holdingsAt || holdingsAt.epoch !== read.version.epoch || holdingsAt.seq < read.version.seq) holdingsAt = read.version
        recount(holdings.read(read), false)
    }

    const holdingsCurrent = () => holdingsAt !== undefined && clock.current(holdingsAt)

    const playShields = (changes: ShieldChange[]) => {
        const seconds = performance.now() / 1000
        for (const {tile, shields, was} of changes) {
            if (shields < was && !ownHits.has(tile, country.code, seconds)) plainClicks.playHit(tile, camera)
            if (shields > was && !ownPlacements.has(tile, country.code, seconds)) plainClicks.playShielded(tile, camera)
        }
    }

    const blasts = createBlasts(uniforms, uniforms.pixelsPerRadian, uniforms.pixelRatio)
    scene.add(blasts.object)
    const blastPointer = createBonusPointer(eventTarget, "blast")
    const wavePointer = createBonusPointer(eventTarget, "wave")

    // Every rally on, of every flag; the page's flag's rings in the rally's colour, with an arrow to the newest.
    const rallies = new Rallies()
    const rallyMarks = createRallyMarks(eventTarget, rallyCallers, () => rules)
    scene.add(rallyMarks.object)
    // In CSS pixels, read off the canvas, so a frame lays nothing out.
    const canvasSize = () => ({
        width: renderer.domElement.width / renderer.getPixelRatio(),
        height: renderer.domElement.height / renderer.getPixelRatio(),
    })
    const rallyPops = createRallyPops(eventTarget)
    const advancePops = createRallyPops(eventTarget, {className: "rally-pop void-advance-pop", ms: 1350, single: true})
    const showAdvance = (tile: number, result: VoidAdvance["result"] | AdvanceBlock | "unconfirmed") => {
        if (result === "placed") {
            advancePops.dispose()
            return
        }
        advancePops.pop(pointAt(tile), camera, translator().t(`worldVoid.${result}`))
    }
    const trapSnaps = createTrapSnaps(eventTarget)
    const juice = createClickJuice(eventTarget, {
        reducedMotion: prefersReducedMotion,
        colours: flagPictureColours,
        number: (count) => translator().number(count),
        takeEffect: streak => captureEffect(useCosmetics.getState().worn.effect, streak),
    })
    // A tag per player over the point it clicked last, each bonus one click at its origin. Only what a player did live:
    // nothing is read at the load, and a write with no player (a revert, a reset, a move) names nobody.
    const tags = playerTags && createPlayerTags(eventTarget, playerTags)
    const stakeArrows = createStakeArrows(eventTarget, (key) => peekStake(key))
    const clashPins = createClashPins(eventTarget)
    let tagsFading = false
    const buzz = createClickBuzz({isOn: () => useDisplaySettings.getState().clickEffects})
    const pointAt = (tile: number) => {
        const at = (tile - 1) * 3
        return new THREE.Vector3(geometryData.positions[at], geometryData.positions[at + 1], geometryData.positions[at + 2])
    }
    const middleOf = (tiles: readonly number[]) => {
        if (tiles.length === 0) return undefined
        const sum = new THREE.Vector3()
        for (const tile of tiles) sum.add(pointAt(tile))
        return sum.lengthSq() > 0 ? sum.normalize() : pointAt(tiles[0]).normalize()
    }

    const showRallies = () => {
        rallyMarks.show(rallies.on(monotonicNow()), country.code)
        invalidate()
    }

    let charges: Charges = NO_CHARGES

    let switches: Switches = ALL_OFF

    let rules: BonusRules | undefined

    let armed: {radius: number} | undefined

    let virusAimed = false
    let mineAimed = false
    let trapAimed = false
    let rallyAimed = false
    let pinAimed = false
    const aiming = () => armed !== undefined || virusAimed || mineAimed || trapAimed || rallyAimed || pinAimed

    // A position on the canvas, as canvasPosition gives it, in the CSS pixels the tags are placed in.
    const tagPointOf = (at: Point): TagPoint => ({x: at.x / renderer.getPixelRatio(), y: at.y / renderer.getPixelRatio()})
    // A tag covers the tiles under it: a tap there opens its player's card, and a hold or a hover finds no tile. While
    // something is aimed, every tap aims and the tags take none.
    const onTag = (at: Point) => !aiming() && (tags?.covers(tagPointOf(at)) ?? false)

    let restSwitchedOff = false

    const enclosuresUnlimited = () => rules?.enclosuresUnlimited ?? false

    const switchTo = (next: Switches) => {
        const settled = !bonusesAllowed ? ALL_OFF : atRest(next, restSwitchedOff || armed || virusAimed || mineAimed || trapAimed || rallyAimed
            ? undefined : restingSwitch(rules))
        if (sameSwitches(settled, switches)) return
        switches = settled
        onSwitchesChange(settled)
    }

    const hold = new HoldToDrop<THREE.Vector3>({holdSeconds: HOLD_TO_DROP_SECONDS, tolerancePx: HOLD_TOLERANCE_PX})

    let swallowClick = false

    const press = new ClickOrDrag(CLICK_TOLERANCE)

    const peek = new TilePeek(PEEK_RULES)
    const territoryPeek = new TilePeek(PEEK_RULES)
    let mouse = false
    let pointerAt: Point = {x: 0, y: 0}
    let peeking: number | undefined
    // The territory under the pointer, and the one peeked: a landmass's id, or a province's while provinces divide the map.
    let peekingTerritory: number | undefined
    let hoveredTerritory: number | undefined
    let shownTerritory: Place | undefined

    const landmassOf = (tile: number | undefined) => (tile === undefined ? 0 : borders.assignment[tile - 1]) || undefined
    // The province under the pointer in orbit: a landmass's card's fortify is that province's.
    let pointedProvince: number | undefined
    const notePointed = (tile: number | undefined) => {
        if (tile !== undefined) pointedProvince = provinces.province[tile - 1] || undefined
    }
    const fortifiedIn = (landmass: number) => pointedProvince !== undefined && provinces.landmass[pointedProvince] === landmass
        ? pointedProvince
        : provinces.province[(landmasses.tilesOf(landmass)[0] ?? 0) - 1] ?? 0
    const territoryAt = (tile: number | undefined) =>
        (tile === undefined ? 0 : (divisions === "provinces" ? provinces.province : borders.assignment)[tile - 1]) || undefined
    const placeOf = (territory: number): Place => divisions === "provinces"
        ? {kind: "province", province: territory, landmass: provinces.landmass[territory]}
        : {kind: "landmass", landmass: territory}
    const tilesOfPlace = (place: Place) => place.kind === "landmass" ? landmasses.tilesOf(place.landmass) : tilesOfProvince(place.province)

    const orbiting = () => inOrbit(camera.zoom, renderer.domElement.height / renderer.getPixelRatio(), scale)

    const peekAt = ({spot: tile, point, touch}: Peeked) => {
        if (invasion.cells.has(tile)) {
            if (touch) showVoid({spot: tile, point, touch})
            return
        }
        const owner = ownership.ownerOf(tile)
        if (!owner || ghosts.flagOf(tile) !== undefined) return
        peeking = tile
        onPeek({tile, countryCode: owner, ground: missionGround.groundOf(tile), shields: shielded.shieldsOf(tile), point, touch})
    }

    const endPeek = () => {
        if (peeking === undefined) return
        peeking = undefined
        onPeekEnd()
    }

    const peekTerritoryAt = ({spot: territory, point, touch}: Peeked) => {
        peekingTerritory = territory
        onTerritoryPeek({place: placeOf(territory), point, touch})
    }

    const endTerritoryPeek = () => {
        if (peekingTerritory === undefined) return
        peekingTerritory = undefined
        onTerritoryPeekEnd()
    }

    let flight: Flight | undefined
    // The flight that follows the one under way.
    let then: Shot | undefined
    let taken = false

    const territoryShot = (tiles: ArrayLike<number>) => {
        const {width, height} = renderer.domElement
        const {least, most} = flownZoomsOf(height / renderer.getPixelRatio(), scale)
        const points = Array.from(tiles, (tile) => pointOf(geometryData.positions, tile))
        return territoryShotOf(points, width / height, least, Math.min(most, maxZoom))
    }

    const fly = (to: Shot) => {
        const {x, y, z} = camera.position.clone().normalize()
        flight = {
            from: {direction: {x, y, z}, zoom: camera.zoom},
            to,
            since: performance.now() / 1000,
            seconds: prefersReducedMotion() ? 0 : FLIGHT_SECONDS,
        }
    }

    const flyTo = (territory: number | undefined) => {
        if (territory === undefined) return
        const to = territoryShot(tilesOfPlace(placeOf(territory)))
        if (to) fly(to)
    }

    const downTo = (tile: number): Shot => {
        const {most} = flownZoomsOf(renderer.domElement.height / renderer.getPixelRatio(), scale)
        return {direction: pointOf(geometryData.positions, tile), zoom: Math.min(most, maxZoom)}
    }

    const flyDown = (tile: number) => fly(downTo(tile))

    const marksZoomFrom = (zoom: number): number => {
        const {most} = flownZoomsOf(renderer.domElement.height / renderer.getPixelRatio(), scale)
        const top = Math.min(most, maxZoom)
        const viewHeight = renderer.getSize(viewSize).y
        while (zoom < top && flagPaint(zoom, viewHeight, mapView, scale) > 0) zoom = Math.min(top, zoom * 1.15)
        return zoom
    }

    const marksSpread = (): number => {
        const {width, height} = renderer.domElement
        const {least} = flownZoomsOf(height / renderer.getPixelRatio(), scale)
        return Math.asin(Math.min(1, MARKS_FRAME * Math.min(1, width / height) / marksZoomFrom(least)))
    }

    const stageShot = (province: number, raise: number): Shot | undefined => tilesShot(tilesOfProvince(province), raise, screenRoomOf(canvasSize(), raise))

    const tilesShot = (tiles: ArrayLike<number>, raise: number, room?: ScreenBox): Shot | undefined => {
        const shot = territoryShot(tiles)
        if (!shot) return undefined
        const {width, height} = canvasSize()
        const box = room ?? {left: 0, top: 0, right: width, bottom: height * (1 - raise)}
        const zoom = marksZoomFrom(shot.zoom * Math.min((box.right - box.left) / width, (box.bottom - box.top) / height))
        const to = new THREE.Vector3(shot.direction.x, shot.direction.y, shot.direction.z).normalize()
        const up = new THREE.Vector3(0, 1, 0).addScaledVector(to, -to.y).normalize()
        const right = new THREE.Vector3().crossVectors(up, to).normalize()
        const rise = (height - box.top - box.bottom) / height * (camera.top - camera.bottom) / 2 / zoom
        const aside = (box.left + box.right - width) / width * (camera.right - camera.left) / 2 / zoom
        const lift = Math.asin(THREE.MathUtils.clamp(rise, -0.8, 0.8))
        const shift = Math.asin(THREE.MathUtils.clamp(aside, -0.8, 0.8))
        to.multiplyScalar(Math.cos(lift) * Math.cos(shift)).addScaledVector(up, -Math.sin(lift)).addScaledVector(right, -Math.sin(shift)).normalize()
        return {direction: {x: to.x, y: to.y, z: to.z}, zoom}
    }

    const flyToStage = (province: number, raise: number) => {
        const shot = stageShot(province, raise)
        if (shot) fly(shot)
    }

    let stakeReturn: ReturnType<typeof setTimeout> | undefined
    let givenGround: BoardGround | undefined
    let payoffFlights: ReturnType<typeof setTimeout>[] = []
    // Seconds, on performance.now's clock.
    let payoffUntil = 0
    const clashTiles = new Set<number>()
    const peekStake = (account: string) => {
        const bet = clash?.bets.find((each) => each.account === account)
        const shot = bet && territoryShot(bet.tiles.length > 0 ? bet.tiles : [bet.epicentre].filter((tile) => tile > 0))
        if (!clash || !shot) return
        const from = clash
        pilot.cancel()
        taken = false
        fly(shot)
        invalidate()
        clearTimeout(stakeReturn)
        stakeReturn = setTimeout(() => {
            if (taken || clash !== from) return
            flyToStage(from.province, from.raise)
            invalidate()
        }, (prefersReducedMotion() ? 0 : FLIGHT_SECONDS * 1000) + STAKE_LOOK_MS)
    }

    const pilot: Pilot = {
        shotAt: (seconds) => {
            if (!flight) return undefined
            flight.since ??= seconds
            const share = flight.seconds > 0 ? (seconds - flight.since) / flight.seconds : 1
            const shot = flightAt(flight.from, flight.to, share)
            if (share >= 1) {
                flight = then ? {from: flight.to, to: then, since: seconds, seconds: prefersReducedMotion() ? 0 : FLIGHT_SECONDS} : undefined
                then = undefined
            }
            return shot
        },
        cancel: () => {
            flight = undefined
            then = undefined
            taken = true
        },
    }

    // The flag's own country is its biggest landmass.
    const homeOf = (code: string) => {
        let home: number | undefined
        for (let landmass = 1; landmass < borders.codes.length; landmass++) {
            if (borders.codes[landmass] !== code) continue
            if (home === undefined || landmasses.tilesOf(landmass).length > landmasses.tilesOf(home).length) home = landmass
        }
        return home
    }

    const home = showFront && !linkedShot ? homeOf(country.code) : undefined
    const homeShot = home === undefined ? undefined : territoryShot(landmasses.tilesOf(home))
    // A first visit opens in orbit, a quarter turn away, and turns and zooms in on its country: the planet is the fight.
    if (homeShot) {
        const {width, height} = renderer.domElement
        const orbit = orbitOf(homeShot.direction, width / height, MIN_ZOOM)
        aim(camera, orbit)
        flight = {from: orbit, to: homeShot, since: undefined, seconds: prefersReducedMotion() ? 0 : INTRO_SECONDS}
    }

    let army: GhostArmy | undefined

    const guide = neighbourhoodOf(geometryData.positions, scale, showFront, lifetime.signal)
    const neighbourhood = guide.get

    const ghostGround = (neighbours: Neighbours): Ground => ({
        positions: geometryData.positions,
        neighboursOf: (tile) => neighbours.of(tile),
        ownerOf: (tile) => ownership.ownerOf(tile),
        shieldsOf: (tile) => shielded.shieldsOf(tile),
        groundOf: (tile) => {
            const code = borders.codes[borders.assignment[tile - 1]]
            return code && regions.get(code) ? code : undefined
        },
        countOf: (flag) => holdings.tilesOf(flag),
    })

    const openGround: OpenGround = {
        get flag() {
            return country.code
        },
        positions: geometryData.positions,
        ownerOf: (tile) => ownership.ownerOf(tile),
        shieldsOf: (tile) => shielded.shieldsOf(tile),
        covered: (tile) => invasion.cells.has(tile),
        get reach() {
            return reach !== undefined
        },
    }
    const opens = opensOn(openGround)

    const tapPointer = showTap ? createTapPointer(eventTarget) : undefined
    const tapAt = new THREE.Vector3()
    let tapping = showTap && showFront
    let tapped: number | undefined
    let aimedAt = -Infinity

    const aimTap = (from: GlobePoint) => {
        tapped = front ? openTileNear(front, from, openGround) : undefined
    }

    const goToFront = () => {
        const prepared = guide.finish()
        if (!front) {
            front = new Front(neighbourhood(), shownOwnerOf, geometryData.positions)
            lightFront(front.follow(country.code, prepared))
        }
        army = new GhostArmy(ghostGround(neighbourhood()), ghosts, Math.random, Date.now())
        if (taken || !homeShot) return
        const open = openTileNear(front, homeShot.direction, openGround)
        const target = open ?? front.nearestTo(homeShot.direction)
        if (target !== undefined && flight) then = downTo(target)
        else if (target !== undefined) flyDown(target)
        tapped = open
        aimedAt = performance.now() / 1000
    }

    const driveTap = (seconds: number) => {
        if (!tapPointer || !tapping || !loaded) return
        if (flight || armed || budget?.frozen || orbiting()) {
            tapPointer.update(undefined, camera)
            return
        }
        if (tapped !== undefined && !opens(tapped)) tapped = undefined
        if (tapped === undefined && seconds >= aimedAt + TAP_AIM_EVERY_SECONDS) {
            aimedAt = seconds
            const {x, y, z} = camera.position.clone().normalize()
            aimTap({x, y, z})
        }
        if (tapped === undefined) {
            tapPointer.update(undefined, camera)
            return
        }
        const at = (tapped - 1) * 3
        tapPointer.update(tapAt.set(geometryData.positions[at], geometryData.positions[at + 1], geometryData.positions[at + 2]), camera)
    }

    const endTap = () => {
        tapping = false
        tapped = undefined
        tapPointer?.update(undefined, camera)
    }

    // The reach and the capitals rules, each followed as the rules in force say: the reach draws the bridges and rings
    // what the flag can take, across them too; the capitals rules mark each capital still standing and keep shields off
    // a fixed one.
    let capitalsFile: Promise<Capitals> | undefined
    let bridgesFile: Promise<Bridges> | undefined
    let arcs: BridgeArcs | undefined
    // The board's capitals, read from its file, and the capitals in play: those and the arena's seats.
    let boardCapitals: Capitals | undefined
    let capitals: Capitals | undefined
    let capitalMarks: CapitalMarks | undefined
    let reach: Front | undefined

    const capitalRules = (read: BonusRules | undefined) => (read?.knockOut || read?.capitalShieldsFixed) ?? false
    const tileShieldsMost = () => rules && rules.tileShields > 0 ? rules.tileShields : SHIELD_MOST_UNTIL_READ
    const fixedCapitals = () => rules?.capitalShieldsFixed ? capitals : undefined

    const publishStanding = () => {
        onStanding(rules?.knockOut && capitals ? standingOf(capitals, tiles.knockedOut) : undefined)
    }

    const markCapitals = ({on, off}: FrontChanges) => {
        if (on.length === 0 && off.length === 0) return
        field.setCapitalMarks(off, false)
        field.setCapitalMarks(on, true)
        invalidate()
    }

    const playReach = (bridges: Bridges) => {
        if (front) lightFront(front.drop())
        reach = new Front(acrossBridges(neighbourhood(), bridges), shownOwnerOf, geometryData.positions)
        front = reach
        lightFront(reach.follow(country.code))
        arcs = createBridgeArcs(bridges.all, geometryData.positions)
        scene.add(arcs.object)
        invalidate()
    }

    const dropArcs = () => {
        if (!arcs) return
        scene.remove(arcs.object)
        arcs.dispose()
        arcs = undefined
        invalidate()
    }

    const leaveReach = () => {
        if (!reach) return
        lightFront(reach.drop())
        dropArcs()
        reach = undefined
        front = showFront && loaded ? new Front(neighbourhood(), shownOwnerOf, geometryData.positions) : undefined
        if (front) lightFront(front.follow(country.code))
    }

    const followReach = (on: boolean) => {
        if (!on) {
            leaveReach()
            return
        }
        bridgesFile ??= loadBridges(board.urls.bridges, field.size, lifetime.signal)
        bridgesFile.then((bridges) => {
            if (rules?.reach && !reach && !lifetime.signal.aborted) playReach(bridges)
        }, (e) => {
            bridgesFile = undefined
            if (!lifetime.signal.aborted) console.error("could not read the map's bridges", e)
        })
    }

    const playCapitals = (read: Capitals) => {
        boardCapitals = read
        seatCapitals()
    }

    const seatCapitals = () => {
        if (!boardCapitals) return
        if (capitalMarks) markCapitals(capitalMarks.drop())
        capitals = withSeats(boardCapitals, tiles.seats)
        capitalMarks = new CapitalMarks(capitals, (tile) => ownership.ownerOf(tile))
        markCapitals(capitalMarks.follow())
        publishStanding()
    }

    const leaveCapitals = () => {
        if (capitalMarks) markCapitals(capitalMarks.drop())
        capitalMarks = undefined
        boardCapitals = undefined
        capitals = undefined
        publishStanding()
    }

    const followCapitals = (on: boolean) => {
        if (!on) {
            if (capitals) leaveCapitals()
            return
        }
        if (capitals) {
            publishStanding()
            return
        }
        capitalsFile ??= loadCapitals(board.urls.capitals, field.size, lifetime.signal)
        capitalsFile.then((read) => {
            if (capitalRules(rules) && !capitals && !lifetime.signal.aborted) playCapitals(read)
        }, (e) => {
            capitalsFile = undefined
            if (!lifetime.signal.aborted) console.error("could not read the map's capitals", e)
        })
    }

    const followRules = (read: BonusRules) => {
        followReach(read.reach)
        followCapitals(capitalRules(read))
    }

    // The territory under the pointer, else the one whose card is open, lit in orbit: its tiles and its outline.
    let lit = ""
    const highlight = (orbit: boolean) => {
        const place = !orbit ? undefined : hoveredTerritory !== undefined ? placeOf(hoveredTerritory) : shownTerritory
        const staged = place === undefined ? clash?.province : undefined
        const key = place ? placeKey(place) : staged !== undefined ? `clash ${staged}` : ""
        if (key === lit) return false
        lit = key
        const span = place === undefined ? NO_PROVINCES : place.kind === "province" ? {first: place.province, last: place.province} : spans.of(place.landmass)
        uniforms.highlight.value.set(span.first, span.last)
        if (place?.kind === "province") outline.setHighlight("provinces", place.province)
        else if (staged !== undefined) outline.setHighlight("provinces", staged)
        else outline.setHighlight("countries", place?.landmass ?? 0)
        return true
    }

    const cancelCharge = () => {
        hold.cancel()
        blasts.setCharge(0)
    }

    const disarm = () => {
        if (!armed) return
        armed = undefined
        cancelCharge()
        blasts.setAim(undefined, 0)
        eventTarget.classList.remove("viewer-canvas--armed")
        onArmedChange(false)
    }

    const putAway = () => {
        disarm()
        switchTo(switches)
    }

    const stopAimingVirus = () => {
        if (!virusAimed) return
        virusAimed = false
        eventTarget.classList.remove("viewer-canvas--infecting")
        onVirusAimChange(false)
    }

    const putVirusAway = () => {
        stopAimingVirus()
        switchTo(switches)
    }

    const stopAimingMine = () => {
        if (!mineAimed) return
        mineAimed = false
        eventTarget.classList.remove("viewer-canvas--mining")
        onMineAimChange(false)
    }

    const putMineAway = () => {
        stopAimingMine()
        switchTo(switches)
    }

    const stopAimingTrap = () => {
        if (!trapAimed) return
        trapAimed = false
        eventTarget.classList.remove("viewer-canvas--trapping")
        onTrapAimChange(false)
    }

    const putTrapAway = () => {
        stopAimingTrap()
        switchTo(switches)
    }

    const stopAimingRally = () => {
        if (!rallyAimed) return
        rallyAimed = false
        eventTarget.classList.remove("viewer-canvas--rallying")
        onRallyAimChange(false)
    }

    const putRallyAway = () => {
        stopAimingRally()
        switchTo(switches)
    }

    const aimRally = () => {
        if (rallyAimed || charges.rallies === 0 || !rallier || rules?.ralliesOff) return
        disarm()
        stopAimingPin()
        stopAimingVirus()
        stopAimingMine()
        stopAimingTrap()
        rallyAimed = true
        eventTarget.classList.add("viewer-canvas--rallying")
        onRallyAimChange(true)
        switchTo(ALL_OFF)
    }

    const stopAimingPin = () => {
        if (!pinAimed) return
        pinAimed = false
        eventTarget.classList.remove("viewer-canvas--pinning")
        onPinAimChange(false)
    }

    const aimPin = () => {
        if (pinAimed) return
        putAway()
        putVirusAway()
        putMineAway()
        putTrapAway()
        putRallyAway()
        pinAimed = true
        eventTarget.classList.add("viewer-canvas--pinning")
        onPinAimChange(true)
    }

    const aimMine = () => {
        if (mineAimed || charges.mines === 0 || !miner || rules?.minesOff) return
        disarm()
        stopAimingPin()
        stopAimingVirus()
        stopAimingTrap()
        stopAimingRally()
        mineAimed = true
        eventTarget.classList.add("viewer-canvas--mining")
        onMineAimChange(true)
        switchTo(ALL_OFF)
    }

    const aimTrap = () => {
        if (trapAimed || charges.traps === 0 || !trapper || rules?.trapsOff) return
        disarm()
        stopAimingPin()
        stopAimingVirus()
        stopAimingMine()
        stopAimingRally()
        trapAimed = true
        eventTarget.classList.add("viewer-canvas--trapping")
        onTrapAimChange(true)
        switchTo(ALL_OFF)
    }

    const aimVirus = () => {
        if (virusAimed || charges.viruses === 0 || !infector || rules?.virusesOff) return
        disarm()
        stopAimingPin()
        stopAimingMine()
        stopAimingTrap()
        stopAimingRally()
        virusAimed = true
        eventTarget.classList.add("viewer-canvas--infecting")
        onVirusAimChange(true)
        switchTo(ALL_OFF)
    }

    const arm = () => {
        if (armed || charges.bombs === 0 || !bomber || !rules || rules.bombsOff) return
        stopAimingPin()
        stopAimingVirus()
        stopAimingMine()
        stopAimingTrap()
        stopAimingRally()
        armed = {radius: rules.blastRadius}
        eventTarget.classList.add("viewer-canvas--armed")
        onArmedChange(true)
        switchTo(ALL_OFF)
    }

    const takeCharges = (held: Charges) => {
        charges = held
        if (held.bombs === 0) disarm()
        if (held.viruses === 0) stopAimingVirus()
        if (held.mines === 0) stopAimingMine()
        if (held.traps === 0) stopAimingTrap()
        if (held.rallies === 0) stopAimingRally()
        switchTo(switchesHeld(switches, held, rules))
        onCharges(held)
    }

    const aimFaces = latticeFaces(geometryData.cells.lattice)
    const cellTile = (x: number, y: number, z: number) => tileAt(geometryData.cells, aimFaces, x, y, z)
    const aimAt = (point: THREE.Vector3 | undefined) => {
        if (!armed) return
        if (point && rules && !rules.wavesOff && aimedAtSea(point, board.spacing, cellTile, geometryData.positions)) {
            blasts.setAim(point, rules.waveReach, rules.waveDepth)
        } else {
            blasts.setAim(point, armed.radius)
        }
    }

    const takeReward = ({reward, charges: held}: ClaimedBonus) => {
        takeCharges(held)
        if (bonusesAllowed) onBonusWon(reward)
    }

    // Subscribe only once everything it calls exists: a feed may answer at once.
    const stopBoxes = boxCatcher?.listenForBoxes((offer) => {
        if (!bonusesAllowed) return
        offered = offer
        bonusBox.spawn(offer.seed, (offer.expiresAt - CLAIM_MARGIN_MS) / 1000)
        playSound("bonusSpawn")
    })
    const stopBonuses = bonusListener?.listenForBonuses({
        onEnclosed: (enclosure) => {
            tiles.heard(enclosure.version)
            const struck = new Set(enclosure.struck.map(({tile}) => tile))
            const taken = enclosure.filled.filter((tile) => !struck.has(tile))
            releaseGhosts(enclosure.filled)
            if (enclosure.countryId !== country.code) lost = taken.find((tile) => ownership.ownerOf(tile) === country.code) ?? lost
            const changes = noChanges()
            tiles.applyEnclosure(enclosure.countryId, taken, enclosure.struck, enclosure.version, changes)
            applyChanges(changes.owners)
            showShields(changes.shields)
            markInfections(changes.infections)
            markArmed(changes)
            playShields(changes.shields)
            enclosures.play(enclosure)
            if (!enclosure.yours) return
            playSound("enclose")
            ownEnclosures.record(enclosure.closingTile, enclosure.countryId, performance.now() / 1000)
        },
        onVirusSpread: (spread) => {
            tiles.heard(spread.version)
            releaseGhosts([...spread.taken, ...spread.struck.map(({tile}) => tile)])
            lost = spread.taken.find((tile) => ownership.ownerOf(tile) === country.code) ?? lost
            // A hidden tab draws no frame: its tiles turn at once.
            if (document.hidden) {
                flushInfections(Infinity)
                infectNow(spread)
                return
            }
            if (spread.by !== undefined && spread.taken.length > 0) {
                tags?.show(spread.by, spread.countryId, pointAt(spread.taken[0]), performance.now() / 1000)
            }
            slime.spread(spread, virusHolding(spread.virus))
            pendingInfections.push({at: performance.now() / 1000 + SLIME_IMPACT, spread})
            invalidate()
        },
        onMines: (read) => {
            const changes = noChanges()
            if (read.countryId === country.code) tiles.readMines(read, changes)
            else tiles.forgetMarks(changes)
            markArmed(changes)
        },
        onTraps: (read) => {
            const changes = noChanges()
            if (read.countryId === country.code) tiles.readTraps(read, changes)
            else tiles.forgetMarks(changes)
            markArmed(changes)
        },
        onTrapLaid: (laid) => {
            if (laid.countryId !== country.code) return
            const changes = noChanges()
            tiles.applyTrapLaid(laid, changes)
            markArmed(changes)
        },
        // Every page that sees the tile sees the jaws shut; the take that sprang them landed before. The page's own flag's
        // trap and the page's own take sound full.
        onTrapSprung: (sprung) => {
            const clicks = sprung.clicks > 0 ? translator().number(-sprung.clicks, {maximumFractionDigits: 1}) : undefined
            trapSnaps.snap(pointAt(sprung.tile), camera, clicks)
            const near = sprung.yours || sprung.countryId === country.code
            playSound("trap", {volume: near ? 1 : 0.4})
        },
        onMineLaid: (laid) => {
            if (laid.countryId !== country.code) return
            const changes = noChanges()
            tiles.applyMineLaid(laid, changes)
            markArmed(changes)
        },
        onRallies: (read) => {
            rallies.replace(read)
            showRallies()
        },
        onRallyCalled: (rally) => {
            rallies.keep(rally)
            showRallies()
        },
        onMinesExploded: (explosion) => {
            releaseGhosts(explosion.blasts.flatMap((blast) => [...blast.taken, ...blast.struck.map(({tile}) => tile)]))
            lost = explosion.blasts.filter((blast) => blast.countryId !== country.code)
                .flatMap((blast) => blast.taken).find((tile) => ownership.ownerOf(tile) === country.code) ?? lost
            const changes = noChanges()
            tiles.applyExplosion(explosion, changes)
            applyChanges(changes.owners)
            showShields(changes.shields)
            playShields(changes.shields)
            markInfections(changes.infections)
            markArmed(changes)
            explode(explosion.blasts.map((blast) => blast.tile), explosion.blasts.some((blast) => blast.countryId === country.code))
        },
        onSpread: (spread) => {
            bonusClicks.playSpread(spread)
            if (ownClicks.has(spread.tile, spread.countryId, performance.now() / 1000)) playSound("spread")
        },
        onCharges: (held) => takeCharges(held),
        onRules: (read) => {
            const spreadChanged = read.spreadUnlimited !== (rules?.spreadUnlimited ?? false) ||
                read.spreadOff !== (rules?.spreadOff ?? false)
            const encloseChanged = read.enclosuresUnlimited !== enclosuresUnlimited() ||
                read.enclosuresOff !== (rules?.enclosuresOff ?? false)
            rules = read
            if (spreadChanged || encloseChanged) restSwitchedOff = false
            drawMarks(marksFor(shielded.most()))
            followRules(read)
            if (read.bombsOff) disarm()
            if (read.virusesOff) stopAimingVirus()
            if (read.minesOff) stopAimingMine()
            if (read.trapsOff) stopAimingTrap()
            if (read.ralliesOff) stopAimingRally()
            const held = {...switches, spread: switches.spread && !spreadChanged, enclose: switches.enclose && !encloseChanged}
            switchTo(switchesHeld(held, charges, read))
            invalidate()
            onRules(read)
        },
    })

    let ownDropAt: number | undefined

    const dropBomb = (point: THREE.Vector3) => {
        if (!bomber) return
        putAway()
        ownDropAt = performance.now() / 1000
        bomber.dropBomb({x: point.x, y: point.y, z: point.z}, country.code).catch((e) => {
            if (lifetime.signal.aborted) return
            ownDropAt = undefined
            if (e instanceof AllegianceLockedError) onAllegianceLocked(e.allegiance)
            else reportClaimFailure(e, {onSessionUnavailable, onBanned})
        })
    }

    // A wave's are one a moment its water reaches tiles; dams is the clang's volume when the water strikes shields.
    let pendingClears: {at: number, drop: BombDrop, dams?: number}[] = []

    // A later change of a tile wins over the clear, by its version, however long the clear waited.
    const land = ({cleared, struck, version}: BombDrop) => {
        releaseGhosts([...cleared, ...struck.map(({tile}) => tile)])
        lost = cleared.find((tile) => ownership.ownerOf(tile) === country.code) ?? lost
        const changes = noChanges()
        tiles.applyBlast(cleared, struck, version, changes)
        applyChanges(changes.owners)
        showShields(changes.shields)
        markInfections(changes.infections)
        markArmed(changes)
        playShields(changes.shields)
    }

    const flushClears = (upTo: number) => {
        if (pendingClears.length === 0) return false
        const due = pendingClears.filter((clear) => clear.at <= upTo)
        if (due.length === 0) return false
        pendingClears = pendingClears.filter((clear) => clear.at > upTo)
        for (const {drop, dams} of due) {
            land(drop)
            if (dams !== undefined && drop.struck.length > 0) playSound("clang", {volume: dams})
        }
        return true
    }

    const shake = createBlastShake()

    const stopBombs = bomber?.listenForBombs((drop) => {
        tiles.heard(drop.version)
        const seconds = performance.now() / 1000
        const centre = new THREE.Vector3(drop.point.x, drop.point.y, drop.point.z)
        blasts.start(centre, drop.radius, seconds, drop.tile === undefined, drop.wave?.reach)

        const own = ownDropAt !== undefined && drop.countryId === country.code && seconds - ownDropAt < OWN_DROP_WINDOW_SECONDS
        if (!own && drop.by !== undefined) tags?.show(drop.by, drop.countryId, drop.point, seconds)
        const volume = own ? 1 : DISTANT_BOMB_VOLUME
        if (document.hidden) {
            land(drop)
        } else {
            for (const {afterMs, cleared, struck} of landingsOf(drop)) {
                if (cleared.length === 0 && struck.length === 0) continue
                const dams = drop.wave ? volume : undefined
                pendingClears.push({at: seconds + IMPACT_DELAY + afterMs / 1000, drop: {...drop, cleared, struck}, dams})
            }
        }

        if (own) {
            ownDropAt = undefined
            shake.startAt(seconds + IMPACT_DELAY)
        }
        playSound(drop.wave ? "wave" : "bomb", {volume, onWater: drop.tile === undefined})
        const landmass = landmassOf(drop.tile)
        const grounds = drop.wave ? groundsHit(drop.wave, (tile) => borders.codes[landmassOf(tile) ?? 0]) : []
        onBombDropped(drop, landmass === undefined ? undefined : translator().landmass(landmass, borders.codes[landmass]), grounds)
    })

    // Each blast drawn as a bomb's at its impact, with no fall: the take that set it off was the fall.
    const explode = (mines: readonly number[], ours: boolean) => {
        const seconds = performance.now() / 1000
        const radius = mineBlastRadius(rules?.mineRings ?? 0, scale)
        for (const tile of mines) {
            const {x, y, z} = pointOf(geometryData.positions, tile)
            blasts.start(new THREE.Vector3(x, y, z), radius, seconds - BLAST_TIMELINE.fall)
        }
        invalidate()
        playSound("mine", {volume: ours ? 1 : DISTANT_BOMB_VOLUME})
    }

    const placeNameAt = (tile: number | undefined): string | undefined => {
        if (tile === undefined) return undefined
        const province = provinces.province[tile - 1]
        if (province) return provinceName(province)
        const landmass = landmassOf(tile)
        return landmass === undefined ? undefined : translator().landmass(landmass, borders.codes[landmass])
    }

    // The pin first: the form takes a pin only while it is aimed.
    const putPin = (point: THREE.Vector3, tile: number | undefined) => {
        playSound("click")
        onPinned({pin: pinAt(point), place: placeNameAt(tile)})
        stopAimingPin()
    }

    // Any point of the globe takes a rally, on land or sea. A rally of the caller still on is refused by the server
    // alone: the rally stays held.
    const callRally = (point: THREE.Vector3) => {
        if (!rallier) return
        putRallyAway()
        playSound("click")
        rallier.callRally({x: point.x, y: point.y, z: point.z}, country.code).catch((e) => {
            if (lifetime.signal.aborted) return
            if (e instanceof RallyRefusedError) onNotice("rallyOn")
            else if (e instanceof AllegianceLockedError) onAllegianceLocked(e.allegiance)
            else reportClaimFailure(e, {onSessionUnavailable, onBanned})
        })
    }

    // The tap decides the tile first (`layingOf`); the server checks again. The mine stays aimed while one is held, so
    // mines are laid together.
    const layMine = (tile: number) => {
        if (!miner) return
        playSound("click")
        plainClicks.playOwnClick(tile, camera)
        miner.layMine(tile, country.code).catch((e) => {
            if (lifetime.signal.aborted) return
            if (e instanceof MineRefusedError) onNotice("mineNotYours")
            else if (e instanceof AllegianceLockedError) onAllegianceLocked(e.allegiance)
            else reportClaimFailure(e, {onSessionUnavailable, onBanned})
        })
    }

    // The tap decides the tile first (`layingOf`); the server checks again. The trap stays aimed while one is held, as the
    // mine does.
    const layTrap = (tile: number) => {
        if (!trapper) return
        playSound("click")
        plainClicks.playOwnClick(tile, camera)
        trapper.layTrap(tile, country.code).catch((e) => {
            if (lifetime.signal.aborted) return
            if (e instanceof TrapRefusedError) onNotice("trapNotYours")
            else if (e instanceof AllegianceLockedError) onAllegianceLocked(e.allegiance)
            else reportClaimFailure(e, {onSessionUnavailable, onBanned})
        })
    }

    // A tile of the player's flag, or with a shield, is refused here before the virus leaves the hand; the server checks
    // again.
    const infect = (tile: number, owner: string | undefined, shields: number, target?: VoidTarget) => {
        if (!infector) return
        if (owner === country.code || shields > 0) {
            onNotice("virusRefused")
            playSound("refused")
            return
        }
        putVirusAway()
        playSound("click")
        infector.useVirus(tile, country.code, target).catch((e) => {
            if (lifetime.signal.aborted) return
            if (e instanceof VirusRefusedError) onNotice(target ? "voidVirusRefused" : "virusRefused")
            else if (e instanceof OutOfReachError) onOutOfReach()
            else if (e instanceof AllegianceLockedError) onAllegianceLocked(e.allegiance)
            else reportClaimFailure(e, {onSessionUnavailable, onBanned})
        })
    }

    const placeShield = (tile: number) => {
        if (!shielder) return
        ownPlacements.record(tile, country.code, performance.now() / 1000)
        plainClicks.playShielded(tile, camera)
        playSound("click")

        shielder.placeShield(tile, country.code).catch((e) => {
            if (lifetime.signal.aborted || e instanceof ShieldRefusedError) return
            if (e instanceof AllegianceLockedError) onAllegianceLocked(e.allegiance)
            else reportClaimFailure(e, {onSessionUnavailable, onBanned})
        })
    }

    const driveBlasts = (seconds: number) => {
        let drawing = blasts.update(seconds, camera)
        blastPointer.update(blasts.newest(seconds), camera)
        wavePointer.update(blasts.newest(seconds, true), camera)
        if (rallyMarks.update(monotonicNow(), camera, canvasSize())) drawing = true
        juice.update(camera)
        if (tags) {
            const {width, height} = canvasSize()
            // A mouse lights the tag it is on; a finger has no hover.
            const pointer = mouse && mouseOnCanvas && !aiming() ? tagPointOf(mouseOnCanvas) : undefined
            tagsFading = tags.update(seconds, camera, width, height, pointer)
        }
        if (clash) stakeArrows.update(camera, canvasSize(), clash.raise)
        clashPins.update(camera, orbiting())
        if (flushClears(seconds)) drawing = true

        if (armed) {
            const {progress, drop} = hold.tick(seconds)
            if (drop) dropBomb(drop)
            else blasts.setCharge(progress)
        }

        if (shake.apply(seconds, camera, uniforms.motion.value)) drawing = true

        return drawing
    }

    const undoShake = () => shake.undo(camera)

    const canvasPosition = (at: Pick<MouseEvent, "clientX" | "clientY">) => {
        const canvas = renderer.domElement
        const rect = canvas.getBoundingClientRect()
        return {
            x: (at.clientX - rect.left) * (canvas.width / rect.width),
            y: (at.clientY - rect.top) * (canvas.height / rect.height),
        }
    }

    const pointerNdc = new THREE.Vector2()
    const deviceCoordinates = (x: number, y: number) => {
        const canvas = renderer.domElement
        return pointerNdc.set((x / canvas.width) * 2 - 1, -(y / canvas.height) * 2 + 1)
    }

    const raycaster = new THREE.Raycaster()
    const globeSurface = new THREE.Sphere(new THREE.Vector3(), 1)

    const surfacePoint = (x: number, y: number) => {
        raycaster.setFromCamera(deviceCoordinates(x, y), camera)
        return raycaster.ray.intersectSphere(globeSurface, new THREE.Vector3()) ?? undefined
    }

    let pendingPointer: {x: number, y: number} | undefined
    let mouseOnCanvas: {x: number, y: number} | undefined
    let wasInOrbit = orbiting()

    const leave = () => {
        pendingPointer = mouseOnCanvas = undefined
        field.setHover(undefined)
        peek.hover(undefined, 0, pointerAt)
        territoryPeek.hover(undefined, 0, pointerAt)
        hoveredTerritory = undefined
        endPeek()
        endTerritoryPeek()
        if (armed && !hold.holding) aimAt(undefined)
    }

    eventTarget.addEventListener('mousemove', (event: MouseEvent) => {
        if (clashPins.holds(event.target)) {
            if (mouseOnCanvas) leave()
            return
        }
        pendingPointer = mouseOnCanvas = canvasPosition(event)
        pointerAt = {x: event.clientX, y: event.clientY}
    }, listenerOptions);

    eventTarget.addEventListener('mouseleave', leave, listenerOptions);
    const dismissHeart = () => {
        if (announced?.pressedHeart) showVoid()
    }
    eventTarget.addEventListener('wheel', dismissHeart, listenerOptions)
    window.addEventListener('pointerdown', (event) => {
        if (announced?.pressedHeart && !(event.target instanceof Node && eventTarget.contains(event.target))) dismissHeart()
    }, listenerOptions)

    eventTarget.addEventListener('pointerdown', (event: PointerEvent) => {
        if (clashPins.holds(event.target)) return
        // A touch press that ends in a drag or a long press sends no click to swallow.
        if (event.isPrimary) swallowClick = false
        press.begin(event)
        endPeek()
        endTerritoryPeek()
        const pressed = !armed && event.pointerType !== "mouse" ? canvasPosition(event) : undefined
        const pressedTile = pressed && !onTag(pressed) ? picker.pick(camera, pressed.x, pressed.y) : undefined
        const orbit = orbiting()
        peek.begin(event, orbit || !loaded ? undefined : pressedTile, performance.now() / 1000)
        if (orbit) notePointed(pressedTile || undefined)
        territoryPeek.begin(event, orbit ? territoryAt(pressedTile) : undefined, performance.now() / 1000)
        if (!loaded || !armed || !event.isTrusted || !event.isPrimary || event.button !== 0) return

        const {x, y} = canvasPosition(event)
        const point = surfacePoint(x, y)
        if (!point) return

        hold.begin(event.pointerId, event.clientX, event.clientY, performance.now() / 1000, point)
        swallowClick = true
        aimAt(point)
    }, listenerOptions);

    window.addEventListener('keydown', (event: KeyboardEvent) => {
        if (event.key !== "Escape") return
        dismissHeart()
        putAway()
        putVirusAway()
        putMineAway()
        putRallyAway()
        stopAimingPin()
    }, listenerOptions);

    eventTarget.addEventListener('pointermove', (event: PointerEvent) => {
        if (clashPins.holds(event.target)) return
        press.move(event)
        if (event.buttons && !press.spotOf(event)) {
            dismissHeart()
            if (event.pointerType === "touch") gestureRatio.drag(performance.now())
        }
        hold.move(event.pointerId, event.clientX, event.clientY)
        peek.move(event)
        territoryPeek.move(event)
        mouse = event.pointerType === "mouse"
    }, listenerOptions);

    for (const ending of ['pointerup', 'pointercancel'] as const) {
        eventTarget.addEventListener(ending, (event: PointerEvent) => {
            hold.end(event.pointerId)
            peek.end(event.pointerId)
            territoryPeek.end(event.pointerId)
        }, listenerOptions);
    }

    eventTarget.addEventListener('pointerup', (event: PointerEvent) => {
        if (!clashPins.holds(event.target)) press.end(event)
    }, listenerOptions);

    eventTarget.addEventListener('click', (event: MouseEvent) => {
        if (!event.isTrusted || clashPins.holds(event.target)) return;

        if (swallowClick) {
            swallowClick = false
            return
        }

        if (peek.peeked || territoryPeek.peeked) return

        const spot = press.spotOf(event)
        if (!spot) return

        const {x, y} = canvasPosition(spot)

        // A pin goes on the point tapped, at any zoom, land or sea.
        if (pinAimed) {
            const point = surfacePoint(x, y)
            if (point) putPin(point, picker.pick(camera, x, y))
            return
        }

        if (offered && monotonicNow() >= offered.expiresAt - CLAIM_MARGIN_MS) {
            offered = undefined
            bonusBox.hide()
            invalidate()
        }

        if (bonusBox.hitTest(camera, deviceCoordinates(x, y)) && bonusBox.take()) {
            const claimed = offered
            offered = undefined
            if (!claimed) return
            playSound("bonusCaught")

            boxCatcher?.claimBox(claimed.token)
                .then((reward) => {
                    if (lifetime.signal.aborted) return
                    if (reward && bonusesAllowed) onBonusWon(reward)
                })
                .catch((e) => {
                    if (lifetime.signal.aborted) return
                    reportClaimFailure(e, {onSessionUnavailable, onBanned})
                })
            return
        }

        if (armed) return

        // A rally goes on the point tapped, a tile or not; from orbit, a tap flies down first.
        if (rallyAimed && loaded && !orbiting()) {
            const point = surfacePoint(x, y)
            if (point) {
                if (budget?.frozen) {
                    onFrozen()
                    playSound("refused")
                } else {
                    callRally(point)
                }
                return
            }
        }

        if (!aiming() && tags?.open(tagPointOf({x, y}))) return

        const tile = picker.pick(camera, x, y)
        if (tile !== announced?.pressedHeart?.spot) dismissHeart()
        if (tile === undefined) return
        peek.clicked()
        territoryPeek.clicked()

        if (orbiting()) {
            if (invasion.cells.has(tile)) flyDown(tile)
            else flyTo(territoryAt(tile))
            return
        }

        if (!loaded) return

        if (invasion.cells.get(tile)?.core === tile) {
            showVoid({spot: tile, point: {x: spot.clientX, y: spot.clientY}, touch: isTouch(event)})
            if (tileClicker.supportingVoid?.() || !invasion.target(tile)) return
        }

        if (budget?.frozen) {
            onFrozen()
            playSound("refused")
            juice.break()
            return
        }

        // Never paint a flag or attack friendly tissue while supporting
        // an occupation. Use physical neighbours only, without sea links.
        const supporting = tileClicker.supportingVoid?.()
        if (supporting) {
            endTap()
            const touch = isTouch(event)
            const receive = (advance: VoidAdvance) => {
                // A reply describes a few cells, not every event up to its
                // version. Only the public stream can advance tiles.heard.
                const patch = advance.patch
                if (patch && invasion.acceptAdvance(patch)) updateVoid(patch)
                showAdvance(tile, advance.result)
            }
            void advances.tap(tile, supporting, neighbourhood().of(tile), async () => {
                const side = tileClicker.supportingVoid?.()
                if (lifetime.signal.aborted || side?.epoch !== supporting.epoch || side.seq !== supporting.seq) return
                if (!tileClicker.advanceWorldVoid) throw new OccupationChangedError()
                if (budget?.frozen) throw new FrozenError()
                if (!canClick(budget, monotonicNow(), WHOLE_CLICK)) throw new RateLimitedError()
                const advance = await tileClicker.advanceWorldVoid(tile, country.code, supporting)
                if (lifetime.signal.aborted) return
                if (advance) receive(advance)
                buzz("tick", touch)
                playSound("click")
                if (useDisplaySettings.getState().clickEffects) juice.hit(pointAt(tile), camera, false)
                invalidate()
            }).then(block => {
                if (!block || lifetime.signal.aborted) return
                showAdvance(tile, block)
                playSound("refused")
                juice.break()
            }, e => {
                if (lifetime.signal.aborted) return
                if (e instanceof OccupationChangedError) {
                    if (e.advance) receive(e.advance)
                    else showAdvance(tile, "wait")
                } else if (!reportClickFailure(e, {onRateLimited, onFrozen, onVPNBlocked, onBanned, onSessionUnavailable, onAllegianceLocked, onOutOfReach})) {
                    showAdvance(tile, "unconfirmed")
                }
                playSound("refused")
                juice.break()
            })
            return
        }

        // The same rally covers ordinary clicks and strikes on tissue.
        const cost = clickCostOf(tile, country.code, rallies.on(monotonicNow()), geometryData.positions, rules?.rallyCost)
        // Never optimistically claim a player's flag under the Void. The
        // server validates this exact outbreak and generation before debit.
        if (invasion.cells.has(tile)) {
            endTap()
            const target = invasion.target(tile)
            if (target && virusAimed) {
                infect(tile, undefined, 0, target)
                return
            }
            if (!target || !tileClicker.strikeWorldVoid || aiming()) {
                playSound("refused")
                juice.break()
                return
            }
            if (!canClick(budget, monotonicNow(), cost)) {
                onRateLimited()
                playSound("refused")
                juice.break()
                return
            }
            const clicked = country.code
            const last = invasion.status(tile)?.hits === 1
            if (useDisplaySettings.getState().clickEffects) juice.hit(pointAt(tile), camera, last)
            plainClicks.playHit(tile, camera)
            buzz(last ? "shatter" : "tick", isTouch(event))
            playSound(last ? "shatter" : "click")
            ownClicks.record(tile, clicked, performance.now() / 1000)
            if (cost < WHOLE_CLICK) rallyPops.pop(pointAt(tile), camera, translator().number(-cost, {maximumFractionDigits: 2}))
            tileClicker.strikeWorldVoid(tile, clicked, target, switches, cost).then(() => {
                if (!lifetime.signal.aborted) onClickAccepted({country: clicked, took: false})
            }, (e) => {
                if (lifetime.signal.aborted) return
                if (!reportClickFailure(e, {onRateLimited, onFrozen, onVPNBlocked, onBanned, onSessionUnavailable, onAllegianceLocked, onOutOfReach})) return
                playSound("refused")
                juice.break()
            })
            return
        }
        if (reach && !reach.reaches(tile)) {
            onOutOfReach()
            playSound("refused")
            juice.break()
            return
        }

        const owner = ownership.ownerOf(tile)
        const shields = shielded.shieldsOf(tile)
        const ghost = ghosts.flagOf(tile)

        if (ghost !== undefined && owner === country.code) {
            if (!canClick(budget, monotonicNow(), cost)) {
                onRateLimited()
                playSound("refused")
                return
            }
            releaseGhosts([tile])
            playSound("click")
            plainClicks.playOwnClick(tile, camera)
            return
        }

        if (virusAimed) {
            infect(tile, owner, shields)
            return
        }

        if (mineAimed && miner) {
            const laying = layingOf(owner, country.code, tiles.mines.has(tile), (rules?.knockOut && capitals?.has(tile)) ?? false)
            if (laying === "refused") {
                onNotice("mineNotYours")
                playSound("refused")
                return
            }
            if (laying === "lay") {
                layMine(tile)
                return
            }
        }

        if (trapAimed && trapper) {
            const laying = layingOf(owner, country.code, tiles.traps.has(tile), false)
            if (laying === "refused") {
                onNotice("trapNotYours")
                playSound("refused")
                return
            }
            if (laying === "lay") {
                layTrap(tile)
                return
            }
        }

        if (switches.shield && shielder) {
            const placement = placementOf(owner, country.code, shields, rules?.tileShields, fixedCapitals()?.has(tile) ?? false)
            if (placement === "full") {
                onNotice("shieldFull")
                return
            }
            if (placement === "capital") {
                onNotice("shieldCapital")
                return
            }
            if (placement === "place") {
                placeShield(tile)
                return
            }
        }

        if (!canClick(budget, monotonicNow(), cost)) {
            onRateLimited()
            playSound("refused")
            juice.break()
            return
        }

        if (ghost !== undefined) releaseGhosts([tile])
        const outcome = outcomeOf(owner, country.code, shields)
        const {changes, claim} = outcome === "shielded"
            ? {changes: [], claim: undefined}
            : ownership.applyOptimistic(tile, country.code)
        applyChanges(changes)
        // Read at the click, so the switch needs no new globe.
        const streak = !useDisplaySettings.getState().clickEffects || outcome === "unchanged" ? 1
            : outcome === "shielded" ? juice.hit(pointAt(tile), camera, shields === 1)
            : juice.take(pointAt(tile), camera, country.code)
        playSound("click", {pitch: streakPitch(streak)})
        if (outcome === "shielded" && shields === 1) playSound("shatter")
        if (outcome !== "unchanged") buzz(outcome === "shielded" && shields === 1 ? "shatter" : "tick", isTouch(event))

        const seconds = performance.now() / 1000
        ownClicks.record(tile, country.code, seconds)
        if (outcome === "shielded") {
            ownHits.record(tile, country.code, seconds)
            plainClicks.playHit(tile, camera)
        } else {
            plainClicks.playOwnClick(tile, camera)
        }
        // What the click took from the bank, which the bank shows in tenths: "-0.5", never a multiplier.
        if (cost < WHOLE_CLICK) rallyPops.pop(pointAt(tile), camera, translator().number(-cost, {maximumFractionDigits: 2}))

        const clicked = country.code
        const shielding = switches.shield && shielder !== undefined
        const mining = mineAimed && miner !== undefined
        const trapping = trapAimed && trapper !== undefined
        const enclosing = switches.enclose && outcome === "taken" && !enclosuresUnlimited()
        tileClicker.clickTile(tile, clicked, switches, cost).then(() => {
            if (lifetime.signal.aborted) return
            if (outcome === "taken") endTap()
            onClickAccepted({country: clicked, took: outcome === "taken"})
            if (shielding) onNotice(outcome === "taken" ? "shieldTaken" : "shieldNotYours")
            if (mining) onNotice(outcome === "taken" ? "mineTaken" : "mineNotYours")
            if (trapping) onNotice(outcome === "taken" ? "trapTaken" : "trapNotYours")
            if (enclosing) setTimeout(() => {
                if (lifetime.signal.aborted || ownEnclosures.has(tile, clicked, performance.now() / 1000)) return
                onNotice("nothingEnclosed")
            }, ENCLOSURE_WAIT_MS)
        }, (e) => {
            if (lifetime.signal.aborted) return
            applyChanges(ownership.rollback(claim))
            if (!reportClickFailure(e, {onRateLimited, onFrozen, onVPNBlocked, onBanned, onSessionUnavailable, onAllegianceLocked, onOutOfReach})) return
            playSound("refused")
            juice.break()
        })
    }, listenerOptions);

    const resizeListener = () => {
        const {width, height} = layoutViewport();

        camera.left = -cameraSize * (width / height);
        camera.right = cameraSize * (width / height);
        camera.updateProjectionMatrix();

        gestureRatio.resting = sharpness.ratio()
        renderer.setSize(width, height);
        invalidate();
    };
    window.addEventListener('resize', resizeListener, listenerOptions);
    window.addEventListener('resize', dismissHeart, listenerOptions)

    // Range reads can come in a burst. Rebuild once before the next
    // drawing, then put only the changed cells into the GPU buffers.
    const updateVoid = (patch?: VoidPatch, last?: number[]) => {
        if (!invasion.head) {
            if (voidLayer && last?.length && !redrawVoid) {
                voidLayer.sync({cells: [], freed: last})
            } else {
                voidLayer?.dispose()
                voidLayer = undefined
            }
            redrawVoid = false
        } else {
            if (!voidLayer) {
                voidLayer = createVoidLayer(invasion, geometryData.positions, board.spacing, uniforms, tile => neighbourhood().of(tile))
                scene.add(voidLayer.object)
                redrawVoid = true
            }
            if (!patch) redrawVoid = true
            if (!redrawVoid) voidLayer.sync(patch)
            if (peeking !== undefined && invasion.cells.has(peeking)) endPeek()
        }
        showVoid(announced?.pressedHeart)
        invalidate()
    }
    const stopVoid = updatesListener.listenForVoid?.((patch) => {
        tiles.heard(patch.version)
        if (patch.disarmed?.length) {
            const changes = noChanges()
            tiles.disarm(patch.disarmed, patch.version, changes)
            markArmed(changes)
        }
        const head = invasion.head
        const sameEvent = head?.opening.epoch === patch.opening.epoch && head.opening.seq === patch.opening.seq
        // A final blow can clear a whole pocket. At zero area the server
        // sends only a header, so remember the last cells before the reset.
        const last = sameEvent && !patch.area && !head.paused && !head.remainingBeats && invasion.cells.size <= MAX_FINAL_RETRACTIONS
            ? [...invasion.cells.keys()] : undefined
        if (!invasion.apply(patch)) return
        if (ghosts.size) releaseGhosts(patch.cells.map(({tileId}) => tileId))
        updateVoid(sameEvent ? patch : undefined, last)
    })

    const cleanUpdatesListener = updatesListener.listenForUpdatesBatch((updates: Update[]) => {
        releaseGhosts(updates.map(({tile}) => tile))
        const changes = noChanges()
        tiles.applyUpdates(updates, changes)
        applyChanges(changes.owners)
        showShields(changes.shields)
        markInfections(changes.infections)
        markArmed(changes)
        playShields(changes.shields)

        const seconds = performance.now() / 1000
        for (const {tile, clicked, previousCountry, newCountry, by} of updates) {
            if (previousCountry === country.code && newCountry !== country.code) lost = tile
            if (!clicked || previousCountry === newCountry || ownClicks.has(tile, country.code, seconds)) continue
            plainClicks.playClick(tile, camera)
            if (by !== undefined && newCountry !== undefined) tags?.show(by, newCountry, pointAt(tile), seconds)
        }
    })

    // The counts go out once a second: they are current only up to the last change the stream told of them.
    let holdingsTold: MapVersion | undefined

    const stopHoldings = updatesListener.listenForHoldings((change) => {
        tiles.heard(change.version)
        if (!clock.counts(change.version)) return
        holdingsTold = change.version
        recount(holdings.change(change), true)
    })

    let tilesWereRead: () => void = () => {}
    const tilesRead = new Promise<void>((resolve) => {
        tilesWereRead = resolve
    })

    const takeBatch = (batch: Ownerships) => {
        const changes = noChanges()
        const seats = tiles.seats
        tiles.read(batch, changes)
        if (invasion.read(batch)) {
            if (ghosts.size && batch.worldVoid) releaseGhosts(batch.worldVoid.cells.map(({tileId}) => tileId))
            updateVoid()
        }
        if (tiles.seats !== seats) seatCapitals()
        applyChanges(changes.owners, false)
        showShields(changes.shields)
        markInfections(changes.infections)
        markArmed(changes)
        if (capitals) publishStanding()
        if (tracking) targets.touch(rangeTiles(batch.range))
        if (!loaded) {
            const share = tiles.readShare()
            if (share < 1) {
                guide.prepare(batch.range, country.code, shownOwnerOf)
                onLoadProgress(share)
            }
            if (share === 1) {
                loaded = true
                drawingWhole = true
                invalidate()
                tilesWereRead()
                sharpness.startMeasuring(performance.now())
                releaseGhosts(ghosts.snapshot().filter(({tile}) => ownership.ownerOf(tile) === undefined).map(({tile}) => tile))
                if (showFront) goToFront()
            }
        }
    }

    let waitingForOpening = false
    let reading: AbortController | undefined
    let firstOpened: (() => void) | undefined
    const opened = new Promise<void>((resolve) => {
        firstOpened = resolve
    })

    const catchUp = async (ranges: readonly TileRange[], holdingsToo: boolean, locksToo: boolean) => {
        reading?.abort()
        const round = new AbortController()
        reading = round
        if (!ranges.length && !holdingsToo) return

        let stale = ranges
        let staleHoldings = holdingsToo
        try {
            await readMapGaps(round.signal, opened, first => [
                staleHoldings ? ownershipsGetter.getHoldings(round.signal).then((read) => {
                    if (!round.signal.aborted) takeHoldings(read)
                }) : undefined,
                stale.length > 0 ? ownershipsGetter.getOwnerships(stale, takeBatch, round.signal) : undefined,
                locksToo && first ? readFortresses(round.signal) : undefined,
            ], () => {
                stale = tiles.stale(stale)
                staleHoldings = !holdingsCurrent()
                return stale.length > 0 || staleHoldings
            })
        } catch (e) {
            if (round.signal.aborted) return
            console.error("could not read the map", e)
            if (!loaded) void pause(READ_AGAIN_MS, round.signal).then(() => {
                if (!round.signal.aborted) void catchUp(tiles.stale(tiles.ranges), false, false)
            }, () => {})
        }
    }

    // A stream that opens again had a gap, and nothing replays it: what it may have missed is read again at once.
    const stopOpenings = updatesListener.listenForOpenings((version) => {
        waitingForOpening = false
        advances.reset()
        if (holdingsCurrent() && holdingsTold && holdingsAt && holdingsTold.epoch === holdingsAt.epoch && holdingsTold.seq > holdingsAt.seq) holdingsAt = holdingsTold
        const {restarted} = tiles.opened(version)
        if (restarted) {
            holdings.forget()
            invasion.reset()
            updateVoid()
        }
        if (firstOpened) {
            firstOpened()
            firstOpened = undefined
            // The initial read normally checks this opening itself. A match may have
            // cancelled it before the first heartbeat, leaving unread ranges on wake.
            if (!reading?.signal.aborted) return
        }
        void catchUp(tiles.stale(tiles.ranges), !holdingsCurrent(), true)
    })

    const payoffWave = createPayoffWave(eventTarget, geometryData.positions, (turned) => {
        repaint(turned)
        for (const tile of turned) plainClicks.playClick(tile, camera)
        invalidate()
    }, (delta) => translator().number(delta, {signDisplay: "always"}), () => screenRoomOf(canvasSize(), 0))

    const waves = createFortifyWaves(uniforms, geometryData.positions, (tiles) => {
        field.setShields(Array.from(tiles, (tile) => ({tile, shields: shielded.shieldsOf(tile), was: 0})))
        invalidate()
    })

    const stopFortifications = updatesListener.listenForFortifications((fortification) => {
        const {province} = fortification
        const members = tilesOfProvince(province)
        releaseGhosts(members)
        const fixed = fixedCapitals()
        const shielding = fixed ? members.filter((tile) => !fixed.has(tile)) : members
        const raised = tiles.applyFortification(shielding, fortification.countryId, tileShieldsMost(), fortification.version)
        markMissions(missionMarks.touch(raised.map(({tile}) => tile)))
        if (document.hidden || uniforms.motion.value === 0) showShields(raised)
        else waves.start({first: province, last: province}, members, fortification.tile, performance.now() / 1000)

        const own = fortification.countryId === country.code
        const news = isNews(fortification, members.length, country.code, scale)
        if (news) playSound("fortify", {volume: own ? 1 : DISTANT_BOMB_VOLUME})
        onFortified({fortification, name: provinceName(province), tiles: members.length, news})
        if (tracking) targets.lock(province, fortification.countryId)
    })

    const stopKnockOuts = updatesListener.listenForKnockOuts((knockOut) => {
        const changes = noChanges()
        tiles.applyKnockOut(knockOut.countryId, knockOut.cleared, knockOut.version, changes)
        applyChanges(changes.owners)
        showShields(changes.shields)
        markInfections(changes.infections)
        markArmed(changes)
        publishStanding()
    })

    const stopCutOffs = updatesListener.listenForCutOffs((cutOff) => {
        const changes = noChanges()
        tiles.applyCutOff(cutOff.cleared, cutOff.version, changes)
        applyChanges(changes.owners)
        showShields(changes.shields)
        markInfections(changes.infections)
        markArmed(changes)
    })

    const atmosphere = addDisplayObjects(scene, field.displayPoints, graphics, sphere, uniforms)
    // A bomb's effects built and first drawn at its drop froze the page for ~0.8 s: both happen at load, and the
    // virus's goo with them.
    void renderer.compileAsync(scene, camera).then(() => {
        if (lifetime.signal.aborted) return
        blasts.prime()
        slime.prime()
        surface?.prepare(renderer, camera)
    })

    let captureRequests: CaptureRequest[] = []

    const takeCaptureRequests = () => {
        const waiting = captureRequests
        captureRequests = []
        return waiting
    }

    // Paint only, as a ghost: the tiles go back to what they show as soon as the frame is read. They wear no shield
    // meanwhile: the badges of the players' shields there covered the new flag (the owner, 2026-11-26, at Bavaria). The
    // capital wears the game's crown and no other mark, nor does any tile of its ground: a crown drawn on the card at the
    // pin floated between the tiles (the owner, 2026-11-27, at Sardinia), and the rings of the flag played showed on it.
    type Preview = {code: string, direction: GlobePoint, resolve: (shot: FlagShot) => void, reject: (reason: Error) => void, ground?: number[], marks?: number[], atSea?: boolean}
    const previewCodes = new Map<string, string>()
    let preview: Preview | undefined

    const endPreview = () => {
        const ground = preview?.ground
        const marks = preview?.marks
        preview = undefined
        if (!ground) return
        field.setShields(ground.map((tile) => ({tile, shields: shielded.shieldsOf(tile), was: 0})))
        // Taken in the tick that drew the frame, put back once it is read: nothing else marks a tile in between.
        if (marks) field.putMarks(ground, marks)
        repaint(ground)
    }

    const flyToPreview = (direction: GlobePoint, atSea = false) => {
        const {most} = flownZoomsOf(renderer.domElement.height / renderer.getPixelRatio(), scale)
        fly({direction, zoom: atSea ? seaZoom(renderer.domElement) : Math.min(most, maxZoom)})
    }

    // Once the flight ended and the picture is in the atlas: the capital is the tile under the pin.
    const drivePreview = (moving: boolean) => {
        const job = preview
        if (!job || job.ground || flight || moving || !shownPictures.has(job.code)) return
        const facing = camera.position.clone().normalize().dot(new THREE.Vector3(job.direction.x, job.direction.y, job.direction.z))
        if (facing < 0.99) {
            flyToPreview(job.direction, job.atSea)
            return
        }
        const {width, height} = renderer.domElement
        const pixelOf = (point: THREE.Vector3) => {
            const projected = point.project(camera)
            return {x: (projected.x + 1) / 2 * width, y: (1 - projected.y) / 2 * height}
        }
        const pinned = pixelOf(new THREE.Vector3(job.direction.x, job.direction.y, job.direction.z))
        const capital = job.atSea ? undefined : picker.pick(camera, pinned.x, pinned.y)
        if (capital === undefined && !job.atSea) {
            // Pull back once, keeping the actual pin. A distant pick could mistake a nearby coast for the capital.
            job.atSea = true
            flyToPreview(job.direction, true)
            return
        }
        // The shot is centred on the capital's tile, or on the pin at sea.
        const at = capital === undefined ? pinned : pixelOf(pointAt(capital))
        job.ground = capital === undefined ? [] : groundAround(capital, PREVIEW_RINGS, (tile) => neighbourhood().of(tile))
        field.setOwners(job.ground.map((tile) => ({tile, country: job.code})))
        field.setShields(job.ground.map((tile) => ({tile, shields: 0, was: shielded.shieldsOf(tile)})))
        job.marks = field.takeMarks(job.ground)
        if (capital !== undefined) field.setCapitalMarks([capital], true)
        // The pointer left on the tile tapped would ring it: the next move lights it again.
        field.setHover(undefined)
        captureRequests.push({
            resolve: (frame) => {
                if (preview === job) endPreview()
                job.resolve({frame, at, atSea: job.atSea})
            },
            reject: (reason) => {
                if (preview === job) endPreview()
                job.reject(reason)
            },
        })
        invalidate()
    }

    const ghostSight = (): Sight | undefined => {
        const {width, height} = renderer.domElement
        const centre = surfacePoint(width / 2, height / 2)?.normalize()
        if (!centre) return undefined
        const half = Math.min(camera.right - camera.left, camera.top - camera.bottom) / 2 / camera.zoom
        const reach = Math.min(1, GHOSTS_SIGHT * half)
        return {flag: country.code, centre: {x: centre.x, y: centre.y, z: centre.z}, least: Math.sqrt(1 - reach * reach)}
    }

    let ghostsAt = -Infinity

    const driveGhosts = (seconds: number) => {
        if (seconds < ghostsAt + GHOSTS_EVERY_SECONDS || budget?.frozen) return
        ghostsAt = seconds
        const now = Date.now()
        const expired = ghosts.expire(now)
        if (expired.length > 0) {
            saveGhostTakes(ghosts.snapshot())
            repaint(expired)
            for (const tile of expired) plainClicks.playClick(tile, camera)
            publishBoard(true)
        }

        const virusAtWork = virusAimed || tiles.infections.count() > 0
        const clashOn = clash !== undefined || performance.now() / 1000 < payoffUntil
        if ((virusAtWork || clashOn) && ghosts.size > 0) releaseGhosts(ghosts.snapshot().map(({tile}) => tile))
        if (!army || inBattle || virusAtWork || clashOn || crowd === undefined || crowd >= GHOSTS_BELOW || orbiting()) return
        const sight = ghostSight()
        const take = sight && army.march(now, sight)
        if (take && !armedTile(take.tile) && !clashTiles.has(take.tile) && !quietTile(take.tile)) ghostTook(take)
    }

    // The zoom crossed the provinces' line: the flags fade to the other frames, and the pointer finds its territory by
    // the other divisions.
    const divide = (next: Divisions) => {
        divisions = next
        territoryPeek.hover(undefined, 0, pointerAt)
        endTerritoryPeek()
        hoveredTerritory = undefined
        pendingPointer ??= mouseOnCanvas
        // The camera is in motion: the flags are ranked again for the new frames once it comes to rest.
        settled = undefined
        settling.rankAgain()
        invalidate()
    }

    const reducedMotion = prefersReducedMotion()
    let fadedAt: number | undefined
    // A step of the fade to the divisions drawn, each frame until it is done: true while it runs.
    const fade = (seconds: number): boolean => {
        const share = uniforms.provinceShare.value
        if (share === (divisions === "provinces" ? 1 : 0)) {
            fadedAt = undefined
            return false
        }
        uniforms.provinceShare.value = provinceShareAfter(share, divisions, fadedAt === undefined ? 0 : seconds - fadedAt, reducedMotion)
        fadedAt = seconds
        invalidate()
        return true
    }

    const ratioAt = (time: number, turned: boolean) =>
        gestureRatio.forFrame(time, turned, captureRequests.length > 0 || preview !== undefined)
    const {stop: stopAnimation, sleep, cover} = startAnimation(frames, renderer, scene, camera, uniforms, scale, director, pilot, ratioAt, () => mapView, () => {
        const was = dirty
        dirty = false
        return was
    }, (seconds) => {
        if (redrawVoid) {
            voidLayer?.sync()
            redrawVoid = false
            if (announced?.pressedHeart) showVoid(announced.pressedHeart)
        }
        if (gestureRatio.reduced) sharpness.pause()
        else sharpness.tick(seconds * 1000)
        // Sampling the smaller drawing buffer would look like a zoom and rerank flag images.
        const motion = gestureRatio.reduced ? "moving" : settling.tick(seconds * 1000, viewpointOf(camera, renderer.domElement))
        if (motion === "settled") {
            settle()
            arrangeSlots()
        }
        if (motion !== "moving") {
            slots.upload(renderer)
            atlas.upload(renderer)
        }
        drivePreview(motion === "moving")
        driveGhosts(seconds)
        driveTap(seconds)
        const boxed = driveBonusBox(seconds)
        const turning = payoffWave.update(seconds, camera)
        const fortifying = waves.update(seconds) || turning
        const blasting = driveBlasts(seconds) || fortifying
        const shown = divisionsNow(divisions)
        if (shown !== divisions) divide(shown)
        fade(seconds)
        outline.update(camera.zoom, renderer.domElement.width, renderer.domElement.height, renderer.getPixelRatio(), mapView, uniforms.provinceShare.value)
        // The painted flags show whole or not at all: no batch fills the map on screen.
        if (loaded) field.uploadTiles(renderer)

        const peeked = armed ? undefined : peek.tick(seconds)
        if (peeked !== undefined) peekAt(peeked)
        const peekedTerritory = armed ? undefined : territoryPeek.tick(seconds)
        if (peekedTerritory !== undefined) peekTerritoryAt(peekedTerritory)

        const orbit = orbiting()
        if (orbit !== wasInOrbit) {
            wasInOrbit = orbit
            pendingPointer ??= mouseOnCanvas
        }
        const lit = highlight(orbit)

        if (pendingPointer === undefined) return boxed || blasting || lit
        const {x, y} = pendingPointer
        pendingPointer = undefined
        if (armed) {
            field.setHover(undefined)
            hoveredTerritory = undefined
            highlight(orbit)
            if (!hold.holding) aimAt(surfacePoint(x, y))
            return true
        }
        const hovered = onTag({x, y}) ? undefined : picker.pick(camera, x, y)
        if (mouse) {
            const tile = orbit ? undefined : hovered
            const territory = orbit ? territoryAt(hovered) : undefined
            if (orbit) notePointed(hovered)
            peek.hover(tile, seconds, pointerAt)
            territoryPeek.hover(territory, seconds, pointerAt)
            if (tile !== peeking) endPeek()
            if (territory !== peekingTerritory) endTerritoryPeek()
            hoveredTerritory = territory
        }
        const relit = highlight(orbit)
        return field.setHover(hovered) || relit || lit || boxed || blasting
    }, (attended, changed) => {
        if (surface && gestureRatio.reduced && loaded &&
            uniforms.flagPaint.value === 1 && uniforms.pixelsPerRadian.value <= 800 && !lit && !armed && !voidLayer) {
            surface.draw(renderer, camera, changed)
        } else surface?.release()
        field.cull(camera)
        outline.cull(camera)
        voidLayer?.render(renderer, camera, !attended || !!invasion.head?.paused)
        if (!invasion.head && voidLayer && (voidLayer.empty || !voidLayer.object.visible)) {
            voidLayer.dispose()
            voidLayer = undefined
        }
    }, () => {
        undoShake()
        if (!gestureRatio.reduced && sharpness.drew()) {
            gestureRatio.resting = sharpness.ratio()
            invalidate()
        }
        if (drawingWhole) {
            drawingWhole = false
            onLoadProgress(1)
        }
        if (captureRequests.length === 0) return

        const frame = readDrawingBuffer(renderer)
        for (const request of takeCaptureRequests()) request.resolve(frame)
    }, pulsing, driveGlints, () => sharpness.pause(), () => tagsFading,
    () => drawingWhole || captureRequests.length > 0 || preview !== undefined,
    () => performance.now() / 1000 < payoffUntil || clashPins.opened());

    const globe: Globe = {
        tilesCount: field.size,
        tilesRead,
        setCountry: (newCountry: Country) => {
            const changed = newCountry.code !== country.code
            country = newCountry
            if (changed) {
                lost = undefined
                const changes = noChanges()
                tiles.forgetMarks(changes)
                markArmed(changes)
                showRallies()
            }
            if (front && changed) lightFront(front.follow(newCountry.code))
        },
        setCrowd: (count: number | undefined) => {
            crowd = count
        },
        setBattle: (on: boolean) => {
            inBattle = on
            if (on) releaseGhosts(ghosts.snapshot().map(({tile}) => tile))
        },
        setMapView: (view: MapView) => {
            if (view === mapView) return
            mapView = view
            uniforms.splitFlags.value = splitFlagsOf(view)
            arrangeSlots()
            invalidate()
        },
        setHalo: (halo: Halo) => {
            paintHalo(atmosphere, halo)
            invalidate()
        },
        takeReward,
        setBonusesAllowed: (allowed) => {
            bonusesAllowed = allowed
            if (!allowed) {
                offered = undefined
                bonusBox.hide()
                putAway()
                putVirusAway()
                putMineAway()
                putTrapAway()
                putRallyAway()
            }
            switchTo(switches)
            invalidate()
        },
        setArmed: (on: boolean) => on && bonusesAllowed ? arm() : putAway(),
        setVirusAimed: (on: boolean) => on && bonusesAllowed ? aimVirus() : putVirusAway(),
        setMineAimed: (on: boolean) => on && bonusesAllowed ? aimMine() : putMineAway(),
        setTrapAimed: (on: boolean) => on && bonusesAllowed ? aimTrap() : putTrapAway(),
        setRallyAimed: (on: boolean) => on && bonusesAllowed ? aimRally() : putRallyAway(),
        setPinAimed: (on: boolean) => on ? aimPin() : stopAimingPin(),
        setSwitch: (name: keyof Switches, on: boolean) => {
            if (!bonusesAllowed) return
            if (name === restingSwitch(rules)) restSwitchedOff = !on
            const next = switchesHeld(switched(switches, name, on), charges, rules)
            if (next[name]) {
                disarm()
                stopAimingVirus()
                stopAimingMine()
                stopAimingTrap()
                stopAimingRally()
            }
            switchTo(next)
        },
        setClickHue: (hue: number | undefined) => plainClicks.setOwnHue(hue),
        territoryOf: (place: Place) => {
            const {landmass} = place
            const code = borders.codes[landmass]
            const own = place.kind === "landmass"
                ? {name: translator().landmass(landmass, code), size: territories.sizeOf(landmass), held: holdings.holdingsOf(landmass)}
                : {name: provinceName(place.province), size: provinceFrames.sizeOf(place.province), held: holdings.holdingsOfProvince(place.province)}
            // A province's card is about the province; a landmass's foot about the province under the pointer.
            const province = place.kind === "province" ? place.province : fortifiedIn(landmass)
            const named = place.kind === "landmass" && provinces.tiles[province] !== territories.sizeOf(landmass)
            return {
                place,
                name: own.name,
                ground: code || undefined,
                size: own.size,
                holdings: rankHoldings(own.held),
                province,
                provinceName: named ? provinceName(province) : undefined,
                fortifiedBy: targets.lockOf(province),
                target: targets.targetOf(province),
            }
        },
        showTerritory: (place: Place | undefined) => {
            shownTerritory = place
        },
        // The same object while its parts are the same: ClashesPlace's useRegions is keyed on it.
        ground: () => {
            const now: BoardGround = {
                board: board.name,
                positions: geometryData.positions,
                province: provinces.province,
                provinceTiles: provinces.tiles,
                provinceLandmass: provinces.landmass,
                landmassCodes: borders.codes,
                cells: geometryData.cells,
                chunks: geometryData.chunks,
                scale,
            }
            const was = givenGround
            if (was && (Object.keys(now) as (keyof BoardGround)[]).every((key) => now[key] === was[key])) return was
            givenGround = now
            return now
        },
        flyToLastLoss: () => {
            if (lost !== undefined) flyDown(lost)
        },
        flyToVoid: () => {
            const visit = invasion.visit(geometryData.positions)
            if (!visit) return
            pilot.cancel()
            endTap()
            showVoid()
            const shot = downTo(visit.tile)
            if (invasion.head?.remainingBeats || visit.across) {
                const {width, height} = canvasSize()
                shot.zoom = Math.max(MIN_ZOOM, Math.min(shot.zoom, eruptionZoom(width, height, board.spacing)))
                if (visit.across) {
                    const destination = pointOf(geometryData.positions, visit.across)
                    const wide = territoryShotOf([shot.direction, destination], width / height, MIN_ZOOM, shot.zoom)
                    if (wide) Object.assign(shot, wide)
                }
            }
            fly(shot)
            invalidate()
        },
        flyToTile: (tile: number) => {
            pilot.cancel()
            flyDown(tile)
        },
        flyToPoint: (direction: GlobePoint) => {
            pilot.cancel()
            const {least} = flownZoomsOf(renderer.domElement.height / renderer.getPixelRatio(), scale)
            fly({direction, zoom: Math.min(least, maxZoom)})
            return flight?.seconds ?? 0
        },
        sleep: (asleep) => {
            // A new stream opening on wake will reconcile every missed change.
            if (asleep) {
                surface?.release()
                guide.stop()
                waitingForOpening = true
                advances.reset()
                reading?.abort()
            }
            sleep(asleep)
        },
        cover: (on) => {
            if (on) surface?.release()
            cover(on)
        },
        setMissions: (targets: readonly MissionTarget[]) => {
            markMissions(missionMarks.follow(targets))
            const grounds = groundsOf(targets)
            const aimed = new Set<number>()
            for (let landmass = 1; landmass < borders.codes.length; landmass++) {
                if (grounds.has(borders.codes[landmass])) aimed.add(landmass)
            }
            outline.setAimed(aimed)
            invalidate()
        },
        setClashStage: (stage: ClashStage | undefined, raise: number) => {
            const staked = stage ? stage.bets.flatMap((bet) => bet.tiles) : []
            for (const tile of staked) clashTiles.add(tile)
            const epicentres = stage ? stage.bets.filter((bet) => bet.count > 0 && bet.epicentre > 0).map((bet) => bet.epicentre) : []
            const left = screenRoomOf(canvasSize(), raise).left
            const flies = stage !== undefined && (stage.province !== clash?.province || raise !== clash.raise || left !== clash.left)
            if (clash) {
                field.setStakeMarks(clash.staked, false)
                field.setEpicentreMarks(clash.epicentres, false)
            }
            field.setStakeMarks(staked, true)
            field.setEpicentreMarks(epicentres, true)
            clash = stage && {province: stage.province, raise, left, staked, epicentres, bets: stage.bets}
            stakeArrows.show(stage ? stage.bets.flatMap((bet) => {
                const centre = middleOf(bet.tiles.length > 0 ? bet.tiles : [bet.epicentre].filter((tile) => tile > 0))
                return centre ? [{key: bet.account, country: bet.country, centre}] : []
            }) : [])
            if (stage && flies) {
                clearTimeout(stakeReturn)
                pilot.cancel()
                flyToStage(stage.province, raise)
            }
            quietGhosts()
            invalidate()
        },
        peekStake,
        setClashPins: (spots: readonly ClashPinSpot[]) => {
            clashPins.show(spots.flatMap(({tile, element}) => {
                const centre = tile >= 1 && tile <= field.size ? middleOf([tile]) : undefined
                return centre ? [{element, centre}] : []
            }))
            quietProvinces.pin(spots.map(({tile}) => tile >= 1 && tile <= field.size ? provinceOfTile(tile) : 0), Date.now())
            quietGhosts()
            frames.wake()
        },
        playPayoff: (payoff: Payoff) => {
            if (waitingForOpening || payoff.tiles.some(({tile}) => !tiles.currentAt(tile))) return undefined
            for (const timer of payoffFlights) clearTimeout(timer)
            payoffFlights = []
            payoffWave.finish()
            releaseGhosts(ghosts.snapshot().map(({tile}) => tile))
            for (const {tile} of payoff.tiles) clashTiles.add(tile)
            quietProvinces.end([...payoff.tiles.map(({tile}) => provinceOfTile(tile)), clash?.province ?? 0], Date.now())
            quietGhosts()
            const turning = payoff.tiles.filter(({tile}) => ownership.ownerOf(tile) === payoff.winner)
            const legs = payoffLegs({...payoff, tiles: turning}, geometryData.positions, marksSpread())
            if (legs.length === 0) return 0
            pilot.cancel()
            taken = false
            field.setOwners(turning.map(({tile, from}) => ({tile, country: from})))
            const flightSeconds = prefersReducedMotion() ? 0 : FLIGHT_SECONDS
            const now = performance.now() / 1000
            let after = PAYOFF_LEAD_SECONDS
            let ends = 0
            let popped = 0
            for (const leg of legs) {
                const go = () => {
                    const shot = tilesShot(leg.tiles, 0, screenRoomOf(canvasSize(), 0))
                    if (shot) fly(shot)
                    invalidate()
                }
                payoffFlights.push(setTimeout(() => {
                    if (!taken) go()
                }, after * 1000))
                payoffWave.start(leg.tiles, leg.centre, now + after + flightSeconds, leg.delta)
                popped = after + flightSeconds + POP_MS / 1000
                ends = after + flightSeconds + FORTIFY_WAVE_SECONDS
                after = ends + PAYOFF_REST_SECONDS
            }
            ends = Math.max(ends + PAYOFF_REST_SECONDS, popped)
            payoffUntil = now + ends
            invalidate()
            return ends
        },
        flyToMission: (target: MissionTarget) => {
            const from = camera.position.clone().normalize()
            const tile = nearestPlayable(target, country.code, missionGround, geometryData.positions, from)
            if (tile === undefined) return
            pilot.cancel()
            flyDown(tile)
        },
        capture: () => new Promise<CapturedFrame>((resolve, reject) => {
            if (lifetime.signal.aborted) {
                reject(new Error("the globe is no longer running"))
                return
            }
            captureRequests.push({resolve, reject})
            invalidate()
        }),
        previewFlag: (pin: Pin, picture: FlagPicture) => new Promise<FlagShot>((resolve, reject) => {
            if (lifetime.signal.aborted) {
                reject(new Error("the globe is no longer running"))
                return
            }
            const was = preview
            endPreview()
            was?.reject(new DOMException("another preview was asked for", "AbortError"))
            const code = previewCodes.get(picture.url) ?? `${PREVIEW_CODE}${previewCodes.size + 1}`
            previewCodes.set(picture.url, code)
            atlas.want(new Map([[code, picture]]))
            const direction = pointOfPin(pin)
            preview = {code, direction, resolve, reject}
            flyToPreview(direction)
            invalidate()
        }),
        graphics: () => graphicsReportOf(renderer.getContext()),
        dispose: () => {
            lifetime.abort()

            for (const request of takeCaptureRequests()) {
                request.reject(new Error("the globe was disposed before the frame was read"))
            }
            preview?.reject(new Error("the globe was disposed before the flag was shown"))
            preview = undefined

            stopAnimation()
            surface?.dispose()
            cleanUpdatesListener()
            stopVoid?.()
            voidLayer?.dispose()
            stopOpenings()
            stopHoldings()
            stopFortifications()
            stopKnockOuts()
            stopCutOffs()
            reading?.abort()
            firstOpened?.()
            stopBoxes?.()
            stopBonuses?.()
            stopBombs?.()
            stopWatchingBudget?.()

            bonusPointer.dispose()
            blastPointer.dispose()
            wavePointer.dispose()
            rallyMarks.dispose()
            rallyPops.dispose()
            advances.reset()
            advancePops.dispose()
            trapSnaps.dispose()
            juice.dispose()
            tags?.dispose()
            stakeArrows.dispose()
            clashPins.dispose()
            payoffWave.dispose()
            clearTimeout(stakeReturn)
            for (const timer of payoffFlights) clearTimeout(timer)
            tapPointer?.dispose()
            blasts.dispose()
            field.dispose()
            territories.dispose()
            provinceFrames.dispose()
            slots.dispose()
            stopPictures()
            atlas.dispose()
            outline.dispose()
            bonusBox.dispose()
            enclosures.dispose()
            bonusClicks.dispose()
            plainClicks.dispose()
            slime.dispose()
            pendingInfections = []
            dropArcs()

            cleanup()
        }
    }

    const stopFollowingLoad = new AbortController()
    signal.addEventListener("abort", () => lifetime.abort(), {signal: stopFollowingLoad.signal})
    onLoadProgress(0)
    void catchUp(tiles.ranges, false, false)
    try {
        const [read] = await Promise.all([ownershipsGetter.getHoldings(lifetime.signal), readFortresses()])
        lifetime.signal.throwIfAborted()
        takeHoldings(read)
    } catch (e) {
        globe.dispose()
        throw e
    } finally {
        stopFollowingLoad.abort()
    }

    return globe
}

function rangeTiles({start, end}: TileRange): number[] {
    return Array.from({length: end - start + 1}, (_, i) => start + i)
}

function startAnimation(
    frames: FrameLoop,
    renderer: THREE.WebGLRenderer,
    scene: THREE.Scene,
    camera: THREE.OrthographicCamera,
    uniforms: Uniforms,
    scale: BoardScale,
    director: Director | undefined,
    pilot: Pilot,
    ratioAt: (time: number, turned: boolean) => number,
    mapView: () => MapView,
    takeChange: () => boolean,
    beforeRender: (seconds: number) => boolean,
    beforeDraw: (attended: boolean, changed: boolean) => void,
    afterRender: () => void,
    pulsing: (camera: THREE.Camera) => boolean,
    driveGlints: (seconds: number) => Glints,
    rest: () => void,
    // Something over the globe changes by the clock, as a tag that fades: the loop ticks on, and draws no frame for it.
    clocked: () => boolean,
    // A frame something waits for: drawn under a cover too.
    awaited: () => boolean,
    holdsStill: () => boolean,
): {stop: () => void, sleep: (asleep: boolean) => void, cover: (covered: boolean) => void} {
    const starfield = createStarfield();

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.minZoom = MIN_ZOOM;
    controls.maxZoom = maxZoomOf(scale);
    controls.panSpeed = 0.1;
    controls.enableDamping = true;
    controls.autoRotateSpeed = SPIN_TURNS_PER_MINUTE;
    controls.enabled = director === undefined;

    // A wheel zoom moves the camera inside OrbitControls' own handler, so update() misses it.
    let moved = false;

    controls.addEventListener('change', () => {
        moved = true;
        frames.wake();

        controls.rotateSpeed = (1 / camera.zoom) / 1.5;
    });

    let lastInputAt = performance.now();
    const listening = new AbortController();
    for (const input of INPUTS) {
        window.addEventListener(input, () => {
            lastInputAt = performance.now();
            frames.wake();
        }, {capture: true, passive: true, signal: listening.signal});
    }

    let interactingUntil = 0;
    controls.addEventListener('start', () => {
        interactingUntil = Infinity;
        pilot.cancel();
        frames.wake();
    });
    controls.addEventListener('end', () => {
        interactingUntil = performance.now() + INTERACTION_GRACE_MS;
    });

    let shownAttended = true;
    let covered = false;
    let drawnAt = -Infinity;
    let beatDrawn: number | undefined;
    let tickedAt: number | undefined;
    const viewport = new THREE.Vector2();

    const tick = (time: number) => {
        const sinceLastTick = tickedAt === undefined ? 0 : time - tickedAt;
        tickedAt = time;

        const attended = director !== undefined || watched({lastInputAt, now: time});
        if (attended !== shownAttended) {
            shownAttended = attended;
            document.documentElement.toggleAttribute(UNWATCHED_ATTRIBUTE, !attended);
        }
        // Nothing of the globe shows: no spin and no frame. Its clock runs on at the idle tick's pace, even while a blast
        // moves, so a bomb lands and clangs and a ghost goes back one by one, each at most an idle tick late; the tiles
        // changed meanwhile are drawn as it shows again.
        if (covered && director === undefined && !awaited()) {
            beforeRender(time / 1000);
            rest();
            return false;
        }

        const flown = director ? undefined : pilot.shotAt(time / 1000);
        // Flush the old spin during a flight. Its residual glide can otherwise
        // move a close-up by an entire tile after the target was centred.
        controls.autoRotate = !flown && spins({zoom: camera.zoom, lastInputAt, now: time}) && !holdsStill();
        controls.enableDamping = !flown;
        let turned = director
            ? aim(camera, director(time / 1000))
            : controls.update(spinStep(sinceLastTick)) || moved;

        if (flown) {
            controls.target.set(0, 0, 0);
            turned = aim(camera, flown);
            interactingUntil = Math.max(interactingUntil, performance.now() + INTERACTION_GRACE_MS);
        }

        const {y: height} = renderer.getSize(viewport);
        const ratio = ratioAt(time, turned)
        const resized = ratio !== renderer.getPixelRatio()
        // setPixelRatio clears the canvas. Apply it only here and always draw the resized frame.
        if (resized) renderer.setPixelRatio(ratio)
        uniforms.pointSize.value = tilePointSize(camera.zoom, height, scale) * ratio;
        uniforms.pixelRatio.value = ratio;

        uniforms.flagPaint.value = flagPaint(camera.zoom, height, mapView(), scale);
        uniforms.pixelsPerRadian.value = (renderer.domElement.height / 2) * camera.zoom;

        const moving = beforeRender(time / 1000);
        const changed = takeChange() || moving || resized;
        const glints = driveGlints(time / 1000);

        uniforms.pulseTime.value = beatClock({clock: uniforms.pulseTime.value, step: sinceLastTick / 1000, attended});
        const ambient = uniforms.pulseTime.value !== beatDrawn && pulsing(camera);
        const tick = {turned, changed, glints, ambient, attended, at: time, drawnAt, interactingUntil, sinceLastTick};
        if (!drawsFrame(tick)) {
            // A tag that fades asks for the next tick, with no frame of the globe: its opacity is the DOM's.
            const busy = ticksOn({...tick, flying: flown !== undefined, directed: director !== undefined}) || clocked();
            if (!busy) rest();
            return busy;
        }

        moved = false;
        drawnAt = time;
        beatDrawn = uniforms.pulseTime.value;

        beforeDraw(attended, changed);
        starfield.render(renderer, camera, () => renderer.render(scene, camera));
        afterRender();
        return true;
    };
    frames.start(tick);

    return {
        sleep: (asleep: boolean) => {
            controls.enabled = !asleep && director === undefined;
            if (asleep) {
                frames.stop();
                return;
            }
            moved = true;
            tickedAt = undefined;
            frames.start(tick);
        },
        cover: (on: boolean) => {
            if (on === covered) return;
            covered = on;
            if (on) return;
            moved = true;
            frames.wake();
        },
        stop: () => {
            frames.stop();
            document.documentElement.removeAttribute(UNWATCHED_ATTRIBUTE);
            listening.abort();
            controls.dispose();
            starfield.dispose();
        },
    };
}

function aim(camera: THREE.OrthographicCamera, {direction, zoom}: Shot): boolean {
    const distance = camera.position.length()
    camera.position.set(direction.x, direction.y, direction.z).setLength(distance)
    camera.lookAt(0, 0, 0)
    camera.zoom = zoom
    camera.updateProjectionMatrix()
    return true
}

function pixelsPerRadianOf(camera: THREE.OrthographicCamera, canvas: HTMLCanvasElement): number {
    return canvas.height * camera.zoom / (camera.top - camera.bottom)
}

function viewpointOf(camera: THREE.OrthographicCamera, canvas: HTMLCanvasElement): Viewpoint {
    const {x, y, z} = camera.position
    const distance = camera.position.length()
    return {x: x / distance, y: y / distance, z: z / distance, scale: pixelsPerRadianOf(camera, canvas)}
}

function screenViewOf(camera: THREE.OrthographicCamera, canvas: HTMLCanvasElement): ScreenView {
    const pixelsPerRadian = pixelsPerRadianOf(camera, canvas)
    const right = new THREE.Vector3(1, 0, 0).applyQuaternion(camera.quaternion)
    const up = new THREE.Vector3(0, 1, 0).applyQuaternion(camera.quaternion)
    return {
        toward: new THREE.Vector3(0, 0, 1).applyQuaternion(camera.quaternion),
        right,
        up,
        origin: {x: -camera.position.dot(right) * pixelsPerRadian, y: -camera.position.dot(up) * pixelsPerRadian},
        pixelsPerRadian,
        width: canvas.width,
        height: canvas.height,
    }
}

function splitFlagsOf(view: MapView): number {
    return view === "split" ? 1 : 0
}

function prefersReducedMotion(): boolean {
    return typeof window.matchMedia === "function"
        && window.matchMedia("(prefers-reduced-motion: reduce)").matches
}

export function reportClaimFailure(
    error: unknown,
    handlers: Pick<GlobeOptions, "onSessionUnavailable" | "onBanned">,
) {
    if (error instanceof BonusLostError || error instanceof BombRefusedError) return
    if (error instanceof SessionUnavailableError) handlers.onSessionUnavailable(error.reason)
    else if (error instanceof BannedError) handlers.onBanned(error.until)
    else console.error(error)
}

// Let each successful range land even if a different read failed. Recheck
// after the cache interval in case the stream caught up in the meantime.
export async function readMapGaps(
    signal: AbortSignal, opened: Promise<void>,
    read: (first: boolean) => (Promise<void> | undefined)[], missing: () => boolean,
) {
    for (let attempt = 0; attempt < READS_AT_MOST; attempt++) {
        if (attempt) {
            await pause(READ_AGAIN_MS, signal)
            if (!missing()) return
        }
        const reads = await Promise.allSettled(read(attempt === 0))
        if (signal.aborted) return
        const failure = reads.find(read => read.status === "rejected")
        if (failure && attempt + 1 === READS_AT_MOST) throw failure.reason
        if (!failure) await opened
        if (signal.aborted || !missing()) return
    }
}

export function reportClickFailure(
    error: unknown,
    handlers: {
        onRateLimited: () => void,
        onFrozen: () => void,
        onVPNBlocked: () => void,
        onBanned: (until: number) => void,
        onSessionUnavailable: GlobeOptions["onSessionUnavailable"],
        onAllegianceLocked: (allegiance: Allegiance) => void,
        onOutOfReach: () => void,
    },
): boolean {
    if (error instanceof OccupationChangedError) return true
    if (error instanceof RateLimitedError) handlers.onRateLimited()
    else if (error instanceof FrozenError) handlers.onFrozen()
    else if (error instanceof VPNBlockedError) handlers.onVPNBlocked()
    else if (error instanceof BannedError) handlers.onBanned(error.until)
    else if (error instanceof SessionUnavailableError) handlers.onSessionUnavailable(error.reason)
    else if (error instanceof AllegianceLockedError) handlers.onAllegianceLocked(error.allegiance)
    else if (error instanceof OutOfReachError) handlers.onOutOfReach()
    else {
        console.error(error)
        return false
    }
    return true
}
