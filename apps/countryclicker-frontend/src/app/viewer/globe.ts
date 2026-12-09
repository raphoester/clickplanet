import * as THREE from "three"
import {OrbitControls} from "three/addons/controls/OrbitControls.js"
import {addDisplayObjects, setupScene} from "@clickplanet/globe/scene.ts"
import {graphicsOf} from "@clickplanet/globe/graphics.ts"
import {loadPointGeometryData} from "@clickplanet/globe/points.ts"
import {TilePicker} from "@clickplanet/globe/tilePicker.ts"
import {innerSphere} from "@clickplanet/globe/sphere.ts"
import {TileField} from "@clickplanet/globe/tileField.ts"
import {BorderField, leastPaintedTiles, loadBorders} from "@clickplanet/globe/borderField.ts"
import {coarseTolerancesOf, createBorderLines, loadBorderLines} from "@clickplanet/globe/borderLines.ts"
import {FlagAtlas} from "@clickplanet/globe/flagAtlas.ts"
import {scaleOf} from "@clickplanet/globe/domain/boardScale.ts"
import {loadBridges} from "@clickplanet/globe/bridges.ts"
import {createBridgeArcs, ON_THE_SEA} from "@clickplanet/globe/bridgeArcs.ts"
import {flagPaint, leastFlagRadiusOf, tilePointSize, virusLiftOf} from "@clickplanet/globe/pointSize.ts"
import {createTerritoryLayer, NO_CELL} from "@clickplanet/globe/territoryLayer.ts"
import {loadTerrain} from "@clickplanet/globe/terrain.ts"
import {FlagSlots} from "@clickplanet/globe/flagSlots.ts"
import {slotBudgetOf} from "@clickplanet/globe/slotCells.ts"
import {LandmassSight, type ScreenView, tileAreaOf} from "@clickplanet/globe/slotNeed.ts"
import {joinedNeeds} from "@clickplanet/globe/slotRanking.ts"
import {Settling, type Viewpoint} from "@clickplanet/globe/settling.ts"
import {layoutViewport} from "@clickplanet/globe/viewport.ts"
import {maxZoomOf, MIN_ZOOM} from "@clickplanet/globe/zoom.ts"
import {createClickGlints, type Glints} from "@clickplanet/globe/clickGlints.ts"
import {FrameLoop} from "@clickplanet/globe/frameLoop.ts"
import {beatClock, drawsFrame, INPUTS, INTERACTION_GRACE_MS, ticksOn, watched} from "@clickplanet/globe/frameRules.ts"
import {Sharpness} from "@clickplanet/globe/sharpness.ts"
import {endStrayFingers} from "@clickplanet/globe/strayFingers.ts"
import {blastUniforms} from "@clickplanet/globe/blasts.ts"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import {createClickJuice} from "@clickplanet/globe/clickJuice.ts"
import {createClickBuzz, isTouch} from "@clickplanet/globe/clickBuzz.ts"
import {pictureColours} from "@clickplanet/globe/flagPictureColours.ts"
import {streakPitch} from "@clickplanet/globe/domain/clickStreak.ts"
import {type ClickOutcome, outcomeOf} from "@clickplanet/globe/domain/clickOutcome.ts"
import {type OptimisticClaim, TileOwnership} from "@clickplanet/globe/domain/tileOwnership.ts"
import atlasRegions from "@flag-atlas/atlas.json"
import {ATLAS_URL} from "@flag-atlas/atlasAsset.ts"
import {fortifyUniforms} from "@clickplanet/globe/fortifyWaves.ts"
import {drawShieldMarks, shieldCellsOf} from "@clickplanet/globe/shieldMarks.ts"
import {cellOf, latticeFaces} from "@clickplanet/globe/domain/latticeCells.ts"
import {Landmasses} from "@clickplanet/globe/domain/landmasses.ts"
import {bordersHashOf, landmassProvinces, NO_PROVINCES} from "@clickplanet/globe/domain/provinces.ts"
import type {OwnerChange, ShieldChange} from "@clickplanet/globe/domain/tileChanges.ts"
import type {MapView} from "@clickplanet/globe/domain/display.ts"
import type {BoardAsset} from "../../domain/board.ts"
import type {TileLook, Truth} from "../../domain/heldChanges.ts"
import {ClickOrDrag} from "@clickplanet/globe/domain/clickOrDrag.ts"
import {HoldToDrop} from "@clickplanet/globe/domain/holdToDrop.ts"
import {LandmassLeaders} from "../../domain/landmassLeaders.ts"
import {near, tileGraph, tilePointsOf} from "../../domain/tileGraph.ts"
import {type BombDropped, type BombSound, createBombs} from "./bombs.ts"
import {type ClaimSound, createClaims, type TilesClaimed} from "./claims.ts"
import {type Clicker, createSeatPlates} from "./seatPlates.ts"
import {createTileBoxes} from "./tileBoxes.ts"

export type {Clicker} from "./seatPlates.ts"
export type {BombDropped} from "./bombs.ts"
export type {TilesClaimed} from "./claims.ts"

// The sounds the globe plays, ClickPlanet's: the bomb, the spread click, the closed shape, the tile click, the refused
// click, a tile's last shield breaking and a box caught.
export type GlobeSound = BombSound | ClaimSound | "click" | "refused" | "shatter" | "bonusCaught"

export type {OptimisticClaim} from "@clickplanet/globe/domain/tileOwnership.ts"

// What your click on a tile would do, as the page can tell before the server answers: nothing on your own tile
// (`unchanged`), a hit on a shield (`shielded`), a take, or nothing the server would agree to on a tile that touches
// none of your land (`far`).
export type ClickReading = ClickOutcome | "far"

const FLAG_REGIONS: Readonly<Record<string, {x: number, y: number, width: number, height: number} | undefined>> = atlasRegions

const CAMERA_DISTANCE = 5
// ClickPlanet's: how far a press may wander and stay a click.
const CLICK_TOLERANCE = {mousePx: 6, touchPx: 12}
// How far the camera turns to a place, each frame, of the way left.
const FLIGHT_EASE = 0.08
// ClickPlanet's bomb: it drops on a press held still for 0.7 s, never on a click.
const HOLD_TO_DROP = {holdSeconds: 0.7, tolerancePx: 6}
// ClickPlanet's default map: each flag over its own tiles, the leader's over each landmass zoomed out.
const MAP_VIEW: MapView = "split"
// ClickPlanet's badges count up to 10 until a tile holds more: the sheet grows by tens past it.
const SHIELD_MOST = 10

// A nation's flag, by its index: the tiles it holds wear it.
export type NationFlag = {index: number, flag: string}

export type Globe = {
    // Each tile's owner and each tile with shields on it, by wire id, at the match's version.
    paint(owners: Uint8Array, shields: ReadonlyMap<number, number>, version: number): void
    nations(nations: readonly NationFlag[]): void
    // Aims a bomb, or puts it away with none: while aimed, a click claims no tile.
    arm(aim: BombAim | undefined): void
    // The boxes on the map and the tiles a virus infects, by wire id.
    marks(boxes: ReadonlySet<number>, infected: ReadonlySet<number>): void
    // Each bomb dropped, on the tile it was held on, by its wire id.
    onBombDropped(callback: (tile: number) => void): () => void
    // A bomb that went off, as the stream tells it: ClickPlanet's blast and sound, its tiles held until it lands.
    bomb(bomb: BombDropped, radius: number, own: boolean): void
    // A spread click, an enclosure or a virus's use or tick, as the stream tells it: ClickPlanet's animation, each tile
    // held until its part of it plays, and a spread's or an enclosure's sound when it is yours.
    claim(claim: TilesClaimed, own: boolean): void
    // The match's stream opened again after a gap: no tile waits for a bomb or a claim in flight any more, and the
    // boxes absent from the marks told next go with no burst.
    resumed(): void
    // Your capital's tile outlined in gold, by its wire id; none for 0.
    yours(capital: number): void
    // What a click of owner on the tile would do, read off what the globe shows: the clicks still in flight count as
    // land, so a row of fast taps reaches each next tile.
    read(tile: number, owner: number): ClickReading
    // Your click as you make it, ClickPlanet's: a take is painted before the server agrees, a hit on a shield paints
    // nothing; then its glint, its puff and the streak, the click's sound at the streak's pitch (a box's catch when it
    // opens one, a crack on a tile's last shield) and a phone's buzz. The claim to hand back if the click is refused.
    strike(tile: number, owner: number, touch: boolean, box: boolean): OptimisticClaim | undefined
    // The paint of a click the server did not agree to comes off, unless the server spoke of the tile since.
    rollback(claim: OptimisticClaim | undefined): void
    // A click refused, here or by the server: ClickPlanet's refused sound, and the streak broken.
    refuse(): void
    // The stream spoke of these tiles at this version, whether their owner changed or not: no click in flight covers
    // them once the globe is painted at it.
    told(tiles: readonly number[], version: number): void
    // The stream sent the match whole: it wins over every click in flight.
    toldAll(): void
    // Another seat's take of a tile as the stream tells it, before the globe is painted with it: a hit when the tile
    // keeps its owner, and the clicker's name over the tile a while.
    played(tile: number, owner: number, by: Clicker | undefined): void
    // A shield placed on a tile, yours as you tap or another seat's as the stream tells it: ClickPlanet's steel glint.
    shielded(tile: number): void
    // Turns the camera to face the tile, by its wire id.
    lookAt(tile: number, zoom?: number): void
    // Each tile clicked, by its wire id, and whether a finger did it; the sea and a drag are no click. A tap near a box
    // claims the box's tile.
    onTileClicked(callback: (tile: number, touch: boolean) => void): () => void
    dispose(): void
}

// A bomb's aim: the arc it clears, and where it may fall: within range steps of the tiles owner holds in owners.
export type BombAim = {radius: number, range: number, owner: number, owners: Uint8Array}

// The globe a match draws: ClickPlanet's globe from the shared package (its tiles and flags, hover, glints, borders and
// bridges, zoom range), with this game's capital outline, boxes, bomb aim and seat names over it.
export async function createGlobe(
    container: HTMLElement,
    board: BoardAsset,
    playSound: PlaySound<GlobeSound>,
    signal?: AbortSignal,
): Promise<Globe> {
    const borderLinesUrl = board.urls.borderLines
    if (borderLinesUrl === undefined) throw new Error(`board ${board.name} has no border lines: run \`npm run borderLines -- ${board.name}\``)
    const scale = scaleOf(board)
    const [geometry, borders, outlineSets, terrain, bridges] = await Promise.all([
        loadPointGeometryData(board, signal),
        loadBorders(board.urls.borders, signal),
        loadBorderLines(borderLinesUrl, coarseTolerancesOf(scale), signal),
        loadTerrain(board.urls.terrain, board.lattice.cols, signal),
        loadBridges(board.urls.bridges, board.tiles, signal),
    ])
    signal?.throwIfAborted()

    // ClickPlanet's: the globe's listeners live as long as it does.
    const lifetime = new AbortController()
    const listening = {signal: lifetime.signal}
    const graphics = graphicsOf(window.location.search, "sharp")
    const sharpness = new Sharpness(graphics, true, lifetime.signal)
    const {scene, camera, cameraSize, renderer, cleanup} = setupScene(container, graphics, sharpness.ratio())
    // ClickPlanet's, before the controls listen: a finger iOS took and never ended (its swipe back, the page put away)
    // would turn the next drag into a pinch, and throw the view out to the whole earth.
    endStrayFingers(renderer.domElement, lifetime.signal)

    // ClickPlanet's loop: a frame is drawn only when the one on screen stopped being right, and it sleeps with none to
    // draw. Whatever touches the scene from outside the loop asks for a frame here.
    const frames = new FrameLoop()
    let dirty = true
    const invalidate = () => {
        dirty = true
        frames.wake()
    }
    const now = () => performance.now() / 1000
    const provinces = landmassProvinces(bordersHashOf(board.files.borders), borders.assignment, borders.frames, borders.totals)

    const slots = new FlagSlots(invalidate, () => frames.wake())
    const atlas = new FlagAtlas(invalidate, (code, number) => {
        field.showFlag(number)
        territories.showFlag(code)
        arrangeSlots()
        invalidate()
    })
    const territories = new BorderField(borders, undefined, leastPaintedTiles(scale))

    const uniforms = {
        pointSize: {value: tilePointSize(camera.zoom, layoutViewport().height, scale) * renderer.getPixelRatio()},
        virusLift: {value: virusLiftOf(scale)},
        leastFlagRadius: {value: leastFlagRadiusOf(scale)},
        atlasTexture: atlas.texture,
        atlasTextureSize: atlas.size,
        landmassData: {value: territories.texture},
        landmassCount: {value: territories.count},
        // No provinces on this game's boards: its landmasses frame every flag.
        provinceData: {value: territories.texture},
        provinceCount: {value: territories.count},
        provinceShare: {value: 0},
        pixelsPerRadian: {value: 1},
        pixelRatio: {value: renderer.getPixelRatio()},
        flagPaint: {value: flagPaint(camera.zoom, layoutViewport().height, MAP_VIEW, scale)},
        splitFlags: {value: 1},
        shieldMost: {value: SHIELD_MOST},
        shieldMarks: {value: drawShieldMarks(SHIELD_MOST, invalidate)},
        shieldCells: {value: shieldCellsOf(SHIELD_MOST)},
        highlight: {value: new THREE.Vector2(NO_PROVINCES.first, NO_PROVINCES.last)},
        slotTexture: slots.texture,
        slotFrames: slots.frames,
        pulseTime: {value: 0},
        outlinedCell: {value: NO_CELL},
        ...blastUniforms(prefersReducedMotion(), board.spacing),
        ...fortifyUniforms(),
    }

    const field = new TileField(uniforms, geometry, graphics)
    field.setProvinces(provinces.province, provinces.landmass)
    const landmasses = new Landmasses(borders.assignment, borders.codes.length)
    const leaders = new LandmassLeaders(borders.assignment, borders.codes.length)
    const sight = new LandmassSight((landmass) => landmasses.tilesOf(landmass), borders.codes.length, geometry.positions, tileAreaOf(board.lattice.cols))
    const settling = new Settling()
    // The view the flags were last ranked for: a recount ranks them for it too, never for a camera in motion.
    let settled: {view: ScreenView, areas: Float32Array} | undefined
    const settle = () => {
        const view = screenViewOf(camera, renderer.domElement)
        settled = {view, areas: sight.areasOnScreen(view)}
        return settled
    }
    const viewSize = new THREE.Vector2()
    // Each landmass's leader's flag over it, and every other flag over its own footprint, as ClickPlanet's Split.
    const arrangeSlots = () => {
        if (flagPaint(camera.zoom, renderer.getSize(viewSize).y, MAP_VIEW, scale) <= 0) return
        const {view, areas} = settled ?? settle()
        const footprints = field.footprints.flagNeeds("countries", view, areas, territories, uniforms.leastFlagRadius.value)
        slots.arrange(joinedNeeds(territories.flagNeeds(view, areas), footprints), slotBudgetOf(renderer.domElement.width, renderer.domElement.height))
    }

    const sphere = innerSphere()
    const territory = createTerritoryLayer({
        sphere,
        cells: geometry.cells,
        terrain,
        tileData: field.tileData,
        footprintData: field.footprints.tileData,
        footprintFrames: field.footprints.frames,
        provinceLandmass: provinces.landmass,
        flagRectangles: field.flagRectangles,
        uniforms,
    })
    scene.add(territory)
    const outline = createBorderLines(outlineSets, scale)
    scene.add(outline.object)
    // On the sea: this game draws its lanes at every zoom, and an arch over one that crosses an ocean leaves the globe's
    // edge.
    const arcs = createBridgeArcs(bridges.all, geometry.positions, ON_THE_SEA)
    scene.add(arcs.object)
    const glints = createClickGlints(geometry.positions, scale)
    scene.add(glints.object)
    const boxes = createTileBoxes(geometry.positions, board.spacing)
    scene.add(boxes.object)
    const bombs = createBombs(uniforms, uniforms.pixelsPerRadian, uniforms.pixelRatio, playSound)
    scene.add(bombs.object)
    addDisplayObjects(scene, field.displayPoints, graphics, sphere, uniforms)
    const plates = createSeatPlates(container, geometry.positions)
    // ClickPlanet's juice and buzz, with its settings: this page has no switch for them.
    const juice = createClickJuice(container, {
        reducedMotion: prefersReducedMotion,
        colours: (flag) => pictureColours(ATLAS_URL, FLAG_REGIONS[flag]),
        number: String,
    })
    const buzz = createClickBuzz({isOn: () => true})
    const points = tilePointsOf(geometry.cells)
    const graph = tileGraph(board.lattice, points, bridges.all)
    // No bridge: an enclosure's wall stands on the land around it.
    const claims = createClaims(geometry.positions, scale, tileGraph(board.lattice, points, []), uniforms.virusLift, playSound)
    scene.add(claims.object)
    // ClickPlanet's: a bomb's effects built and first drawn at its drop froze the page for ~0.8 s, so both happen at
    // load, and the virus's goo with them.
    void renderer.compileAsync(scene, camera).then(() => {
        bombs.prime()
        claims.prime()
        frames.wake()
    })
    const faces = latticeFaces(board.lattice)

    // What the globe shows: each tile's owner, each nation's flag and each tile's shields, so a change paints only the
    // tiles it moves. The truth is the match's, which the tiles a bomb or a claim holds cover until its animation shows them.
    // `owners` is what shows, your clicks in flight included; `served` is the same without them, what the server said.
    // ClickPlanet's TileOwnership holds the clicks in flight, each owner under its number as a word.
    const owners = new Uint8Array(field.size)
    let served = new Uint8Array(field.size)
    const ownership = new TileOwnership(field.size)
    const inFlight = new Set<OptimisticClaim>()
    const spoken = new Map<number, number>()
    let flags: string[] = []
    let shown = new Map<number, number>()
    let infected = new Set<number>()
    let truth: Truth = {owners: new Uint8Array(field.size), shields: new Map(), version: 0}
    let infectedTruth: ReadonlySet<number> = new Set()
    const flagOf = (owner: number) => owner === 0 ? undefined : flags[owner - 1]
    const recount = () => {
        const moved = leaders.count(owners, flags)
        if (moved.length === 0) return
        territories.setRows(moved, (landmass) => leaders.leaderOf(landmass))
        arrangeSlots()
    }
    const wordOf = (owner: number) => owner === 0 ? undefined : String(owner)
    // ClickPlanet's applyChanges: what TileOwnership says changed is what the tiles repaint.
    const applyChanges = (changes: readonly OwnerChange[]) => {
        if (changes.length === 0) return
        for (const {tile, country} of changes) owners[tile - 1] = country === undefined ? 0 : Number(country)
        field.setOwners(changes.map(({tile}) => ({tile, country: flagOf(owners[tile - 1])})))
        recount()
        invalidate()
    }
    // The server's word on a tile wins over a click in flight: where it changed the owner, and where the stream spoke
    // of the tile at a version the truth has reached (a hit on a shield leaves the owner as it was).
    const showOwners = (next: Uint8Array) => {
        const changes: OwnerChange[] = []
        for (let i = 0; i < field.size && i < next.length; i++) {
            if (next[i] !== served[i]) ownership.set(i + 1, wordOf(next[i]), changes)
        }
        for (const [tile, version] of spoken) {
            if (version > truth.version) continue
            spoken.delete(tile)
            if (tile >= 1 && tile <= next.length) ownership.set(tile, wordOf(next[tile - 1]), changes)
        }
        served = next
        applyChanges(changes)
    }
    const showShields = (next: ReadonlyMap<number, number>) => {
        const changes: ShieldChange[] = []
        for (const [tile, was] of shown) {
            if (!next.has(tile)) changes.push({tile, shields: 0, was})
        }
        let most = 0
        for (const [tile, shields] of next) {
            most = Math.max(most, shields)
            const was = shown.get(tile) ?? 0
            if (shields !== was) changes.push({tile, shields, was})
        }
        shown = new Map(next)
        field.setShields(changes)
        const sheet = most <= SHIELD_MOST ? SHIELD_MOST : Math.ceil(most / 10) * 10
        if (sheet === uniforms.shieldMost.value) return
        uniforms.shieldMost.value = sheet
        uniforms.shieldMarks.value.dispose()
        uniforms.shieldMarks.value = drawShieldMarks(sheet, invalidate)
        uniforms.shieldCells.value = shieldCellsOf(sheet)
    }
    // ClickPlanet's: every cure bursts the tile's goo, whatever cured it.
    const showInfected = (next: ReadonlySet<number>) => {
        const off = [...infected].filter((tile) => !next.has(tile))
        field.setInfectedMarks(off, false)
        claims.cured(off)
        field.setInfectedMarks([...next].filter((tile) => !infected.has(tile)), true)
        infected = new Set(next)
    }
    // The truth, with each tile a bomb or a claim holds as it showed before.
    const redraw = () => {
        const nextOwners = truth.owners.slice(0, field.size)
        const nextShields = new Map(truth.shields)
        const nextInfected = new Set(infectedTruth)
        for (const [tile, look] of [...bombs.looks(), ...claims.looks()]) {
            if (tile >= 1 && tile <= nextOwners.length) nextOwners[tile - 1] = look.owner
            if (look.shields > 0) nextShields.set(tile, look.shields)
            else nextShields.delete(tile)
            if (look.infected) nextInfected.add(tile)
            else nextInfected.delete(tile)
        }
        showOwners(nextOwners)
        showShields(nextShields)
        showInfected(nextInfected)
        invalidate()
    }
    const lookOf = (tile: number): TileLook => ({owner: owners[tile - 1] ?? 0, shields: shown.get(tile) ?? 0, infected: infected.has(tile)})

    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enablePan = false
    controls.enableDamping = true
    controls.minZoom = MIN_ZOOM
    controls.maxZoom = maxZoomOf(scale)
    camera.zoom = 1.2
    camera.updateProjectionMatrix()

    const picker = new TilePicker(renderer.domElement, geometry.cells)
    const clicked = new Set<(tile: number, touch: boolean) => void>()
    const dropped = new Set<(tile: number) => void>()
    const hold = new HoldToDrop<number>(HOLD_TO_DROP)
    let armed: BombAim | undefined
    // Your capital's tile, outlined zoomed in by its mark and zoomed out by its cell.
    let outlinedTile: number | undefined
    // ClickPlanet's: the click that ends a press that aimed a bomb is no click, though the bomb is put away by then.
    let swallowClick = false

    // In drawing-buffer pixels, as the picker reads them.
    const canvasPosition = (at: Pick<MouseEvent, "clientX" | "clientY">) => {
        const canvas = renderer.domElement
        const bounds = canvas.getBoundingClientRect()
        return {x: (at.clientX - bounds.left) * (canvas.width / bounds.width), y: (at.clientY - bounds.top) * (canvas.height / bounds.height)}
    }
    const tileUnder = (event: Pick<MouseEvent, "clientX" | "clientY">): number | undefined => {
        const {x, y} = canvasPosition(event)
        return picker.pick(camera, x, y)
    }
    const positionOf = (tile: number): THREE.Vector3 => {
        const at = (tile - 1) * 3
        return new THREE.Vector3(geometry.positions[at], geometry.positions[at + 1], geometry.positions[at + 2])
    }
    // The ring sits on the tile under the pointer, where the bomb would fall.
    const aimAt = (event: Pick<MouseEvent, "clientX" | "clientY">) => {
        if (armed === undefined) return
        const tile = tileUnder(event)
        if (tile === undefined) return
        const {radius, range, owner, owners: held} = armed
        bombs.aim(positionOf(tile), radius)
        bombs.inRange(near(graph, tile, range, (other) => held[other - 1] === owner))
        invalidate()
    }

    // ClickPlanet's: a wheel zoom moves the camera inside OrbitControls' own handler, so update() misses it.
    let moved = false
    controls.addEventListener("change", () => {
        moved = true
        frames.wake()
    })
    // ClickPlanet's: an input anywhere on the page wakes the loop, and a minute after the last one the pulses stop.
    let lastInputAt = performance.now()
    for (const input of INPUTS) {
        window.addEventListener(input, () => {
            lastInputAt = performance.now()
            frames.wake()
        }, {capture: true, passive: true, signal: lifetime.signal})
    }
    let flight: {to: THREE.Vector3, zoom: number} | undefined
    let interactingUntil = 0
    controls.addEventListener("start", () => {
        flight = undefined
        interactingUntil = Infinity
        frames.wake()
    })
    controls.addEventListener("end", () => {
        interactingUntil = performance.now() + INTERACTION_GRACE_MS
    })

    const resize = () => {
        const {width, height} = layoutViewport()
        const aspect = width / height
        camera.left = -cameraSize * aspect
        camera.right = cameraSize * aspect
        camera.top = cameraSize
        camera.bottom = -cameraSize
        camera.updateProjectionMatrix()
        renderer.setPixelRatio(sharpness.ratio())
        renderer.setSize(width, height)
        invalidate()
    }
    window.addEventListener("resize", resize, listening)

    // ClickPlanet's hover: the tile under the mouse, picked once a frame.
    let pendingPointer: {x: number, y: number} | undefined
    const onMouseMove = (event: MouseEvent) => {
        pendingPointer = canvasPosition(event)
    }
    const onMouseLeave = () => {
        pendingPointer = undefined
        if (field.setHover(undefined)) invalidate()
    }
    container.addEventListener("mousemove", onMouseMove, listening)
    container.addEventListener("mouseleave", onMouseLeave, listening)

    const press = new ClickOrDrag(CLICK_TOLERANCE)
    // The last press was a finger's: a tap near a box reaches it from further.
    let finger = false
    // ClickPlanet's drop: only the primary press, held still on a tile, drops; never a tap.
    renderer.domElement.addEventListener("pointerdown", (event: PointerEvent) => {
        // A touch press that ends in a drag or a long press sends no click to swallow.
        if (event.isPrimary) swallowClick = false
        press.begin(event)
        finger = event.pointerType === "touch"
        if (armed === undefined || !event.isTrusted || !event.isPrimary || event.button !== 0) return
        const tile = tileUnder(event)
        if (tile === undefined) return
        hold.begin(event.pointerId, event.clientX, event.clientY, now(), tile)
        swallowClick = true
        aimAt(event)
    }, listening)
    renderer.domElement.addEventListener("pointermove", (event: PointerEvent) => {
        press.move(event)
        hold.move(event.pointerId, event.clientX, event.clientY)
        if (!hold.holding) aimAt(event)
    }, listening)
    // iOS takes a finger for its own gesture with a pointercancel and no pointerup.
    for (const ending of ["pointerup", "pointercancel"] as const) {
        renderer.domElement.addEventListener(ending, (event: PointerEvent) => hold.end(event.pointerId), listening)
    }
    renderer.domElement.addEventListener("pointerup", (event: PointerEvent) => press.end(event), listening)
    // ClickPlanet's click: the browser's own, never a script's, and never the end of a drag.
    renderer.domElement.addEventListener("click", (event: MouseEvent) => {
        if (!event.isTrusted) return
        if (swallowClick) {
            swallowClick = false
            return
        }
        if (armed !== undefined) return
        const spot = press.spotOf(event)
        if (spot === undefined) return
        const bounds = renderer.domElement.getBoundingClientRect()
        const x = spot.clientX - bounds.left
        const y = spot.clientY - bounds.top
        const tile = boxes.tileAt(camera, x, y, bounds.width, bounds.height, finger)
            ?? picker.pick(camera, x * (renderer.domElement.width / bounds.width), y * (renderer.domElement.height / bounds.height))
        if (tile !== undefined) clicked.forEach((callback) => callback(tile, isTouch(event)))
    }, listening)

    // Slower turns zoomed in, so a drag moves the ground about as far as the finger.
    const turnSpeed = () => 0.6 / Math.sqrt(camera.zoom)
    const takeChange = () => {
        const was = dirty
        dirty = false
        return was
    }

    const drawingBuffer = new THREE.Vector2()
    let tickedAt: number | undefined
    let drawnAt = -Infinity
    let beatDrawn: number | undefined
    frames.start((time) => {
        const seconds = time / 1000
        const sinceLastTick = tickedAt === undefined ? 0 : time - tickedAt
        tickedAt = time
        sharpness.tick(time)

        const flying = flight !== undefined
        if (flight) {
            const at = camera.position.clone().normalize()
            at.lerp(flight.to, FLIGHT_EASE).normalize()
            camera.position.copy(at.multiplyScalar(CAMERA_DISTANCE))
            camera.zoom += (flight.zoom - camera.zoom) * FLIGHT_EASE
            camera.updateProjectionMatrix()
            if (camera.position.clone().normalize().distanceTo(flight.to) < 1e-3 && Math.abs(flight.zoom - camera.zoom) < 1e-3) flight = undefined
            interactingUntil = Math.max(interactingUntil, performance.now() + INTERACTION_GRACE_MS)
        }
        const {progress, drop} = hold.tick(seconds)
        bombs.charge(progress)
        if (drop !== undefined) dropped.forEach((callback) => callback(drop))
        controls.rotateSpeed = turnSpeed()
        const turned = controls.update() || moved || flying

        // ClickPlanet's frame: the tiles' size and the flags' handover for this zoom, the slots ranked once the camera
        // settles, the tiles sent, the hover picked.
        const {y: height} = renderer.getSize(viewSize)
        const ratio = renderer.getPixelRatio()
        uniforms.pointSize.value = tilePointSize(camera.zoom, height, scale) * ratio
        uniforms.pixelRatio.value = ratio
        uniforms.flagPaint.value = flagPaint(camera.zoom, height, MAP_VIEW, scale)
        uniforms.pixelsPerRadian.value = (renderer.domElement.height / 2) * camera.zoom
        uniforms.time.value = seconds

        const motion = settling.tick(time, viewpointOf(camera, renderer.domElement))
        if (motion === "settled") {
            settle()
            arrangeSlots()
        }
        if (motion !== "moving") {
            slots.upload(renderer)
            atlas.upload(renderer)
        }
        outline.update(camera.zoom, renderer.domElement.width, renderer.domElement.height, ratio, MAP_VIEW, 0)
        field.uploadTiles(renderer)
        let moving = false
        if (pendingPointer !== undefined) {
            moving = field.setHover(armed === undefined ? picker.pick(camera, pendingPointer.x, pendingPointer.y) : undefined)
            pendingPointer = undefined
        }
        const blasting = bombs.update(seconds, camera)
        if (blasting.struck !== undefined) {
            redraw()
            for (const tile of blasting.struck) glints.playHit(tile, camera)
        }
        const claiming = claims.update(seconds, camera, renderer.domElement.height, ratio)
        if (claiming.struck !== undefined) {
            redraw()
            for (const tile of claiming.struck) glints.playHit(tile, camera)
        }
        const glinting = glints.update(seconds, camera, renderer.domElement.height, ratio)

        renderer.getDrawingBufferSize(drawingBuffer)
        const cssHeight = drawingBuffer.y / ratio
        const tilePx = board.spacing * camera.zoom * cssHeight / (2 * cameraSize)
        // A box in sight turns for as long as it is there: drawn at a glint's pace, 60 frames a second at most on a page
        // in use and 20 on one nobody touches.
        const boxTurns = boxes.update(seconds, camera, tilePx)
        // A name fades by the clock: the loop ticks on for it, with no frame of the globe.
        const named = plates.update(seconds, camera, drawingBuffer.x / ratio, cssHeight)
        juice.update(camera)

        // Undone after the render, or OrbitControls reads it back as the player turning.
        const shaking = bombs.shake(seconds, camera)
        const changed = takeChange() || moving || blasting.drawing || claiming.drawing || shaking
        const paced: Glints = glinting === "none" && boxTurns ? "playing" : glinting
        const attended = watched({lastInputAt, now: time})
        uniforms.pulseTime.value = beatClock({clock: uniforms.pulseTime.value, step: sinceLastTick / 1000, attended})
        // ClickPlanet's: an infected tile's virus is a pulse.
        const ambient = uniforms.pulseTime.value !== beatDrawn && infected.size > 0
        const tick = {turned, changed, glints: paced, ambient, attended, at: time, drawnAt, interactingUntil, sinceLastTick}
        if (!drawsFrame(tick)) {
            bombs.unshake(camera)
            const busy = ticksOn({...tick, flying, directed: false}) || named
            if (!busy) sharpness.pause()
            return busy
        }

        moved = false
        drawnAt = time
        beatDrawn = uniforms.pulseTime.value
        field.cull(camera)
        outline.cull(camera)
        renderer.render(scene, camera)
        bombs.unshake(camera)
        // ClickPlanet's: out of this frame, since sizing the canvas again clears it.
        if (sharpness.drew()) setTimeout(resize)
        return true
    })

    return {
        paint(nextOwners, nextShields, version) {
            truth = {owners: nextOwners, shields: nextShields, version}
            bombs.see(truth)
            claims.see(truth)
            redraw()
        },
        nations(nations) {
            const next: string[] = []
            for (const {index, flag} of nations) next[index] = flag
            const changed = new Set<number>()
            for (let index = 0; index < Math.max(next.length, flags.length); index++) {
                if (next[index] !== flags[index]) changed.add(index + 1)
            }
            flags = next
            if (changed.size === 0) return
            const changes: OwnerChange[] = []
            owners.forEach((owner, i) => {
                if (changed.has(owner)) changes.push({tile: i + 1, country: flagOf(owner)})
            })
            field.setOwners(changes)
            recount()
            invalidate()
        },
        arm(bombAim) {
            const wasArmed = armed !== undefined
            armed = bombAim
            renderer.domElement.classList.toggle("globe-armed", bombAim !== undefined)
            invalidate()
            if (bombAim === undefined) {
                hold.cancel()
                bombs.aim(undefined, 0)
                return
            }
            field.setHover(undefined)
            if (!wasArmed) hold.cancel()
        },
        marks(onBoxes, onInfected) {
            boxes.show(onBoxes)
            // A box taken bursts by the loop's clock.
            invalidate()
            infectedTruth = onInfected
            redraw()
        },
        onBombDropped(callback) {
            dropped.add(callback)
            return () => dropped.delete(callback)
        },
        bomb(bomb, radius, own) {
            if (bomb.tile < 1 || bomb.tile > field.size) return
            bombs.drop(bomb, positionOf(bomb.tile), radius, own, now(), lookOf)
            invalidate()
        },
        claim(claim, own) {
            if (claim.tile < 1 || claim.tile > field.size) return
            claims.play(claim, own, now(), lookOf, truth.owners)
            invalidate()
        },
        resumed() {
            bombs.reset()
            claims.reset()
            boxes.renew()
            redraw()
        },
        yours(capital) {
            const at = (capital - 1) * 3
            const known = capital >= 1 && at + 2 < geometry.positions.length
            if (outlinedTile !== undefined) field.setOutlineMarks([outlinedTile], false)
            outlinedTile = known ? capital : undefined
            if (outlinedTile !== undefined) field.setOutlineMarks([outlinedTile], true)
            uniforms.outlinedCell.value = known
                ? cellOf(faces, board.lattice, geometry.positions[at], geometry.positions[at + 1], geometry.positions[at + 2])
                : NO_CELL
            invalidate()
        },
        read(tile, owner) {
            if (tile < 1 || tile > field.size) return "far"
            const outcome = outcomeOf(wordOf(owners[tile - 1]), String(owner), shown.get(tile) ?? 0)
            if (outcome === "unchanged") return outcome
            for (let k = graph.at[tile - 1]; k < graph.at[tile]; k++) {
                if (owners[graph.to[k] - 1] === owner) return outcome
            }
            return "far"
        },
        strike(tile, owner, touch, box) {
            if (tile < 1 || tile > field.size) return undefined
            const shields = shown.get(tile) ?? 0
            const outcome = outcomeOf(wordOf(owners[tile - 1]), String(owner), shields)
            const {changes, claim} = outcome === "shielded"
                ? {changes: [], claim: undefined}
                : ownership.applyOptimistic(tile, String(owner))
            if (claim !== undefined) inFlight.add(claim)
            applyChanges(changes)
            const at = positionOf(tile)
            const last = outcome === "shielded" && shields === 1
            const streak = outcome === "unchanged" ? 1
                : outcome === "shielded" ? juice.hit(at, camera, last)
                : juice.take(at, camera, flagOf(owner) ?? "")
            if (box) playSound("bonusCaught")
            else playSound("click", {pitch: streakPitch(streak)})
            if (last) playSound("shatter")
            if (outcome !== "unchanged") buzz(last ? "shatter" : "tick", touch)
            if (outcome === "shielded") glints.playHit(tile, camera)
            else glints.playOwnClick(tile, camera)
            invalidate()
            return claim
        },
        rollback(claim) {
            if (claim === undefined) return
            inFlight.delete(claim)
            applyChanges(ownership.rollback(claim))
        },
        refuse() {
            playSound("refused")
            juice.break()
        },
        told(tiles, version) {
            for (const tile of tiles) spoken.set(tile, Math.max(version, spoken.get(tile) ?? 0))
        },
        toldAll() {
            spoken.clear()
            for (const {tile} of inFlight) spoken.set(tile, 0)
            inFlight.clear()
        },
        played(tile, owner, by) {
            if (tile < 1 || tile > field.size) return
            if (owners[tile - 1] === owner) glints.playHit(tile, camera)
            else glints.playClick(tile, camera)
            if (by !== undefined) plates.show(tile, by, now())
            invalidate()
        },
        shielded(tile) {
            if (tile < 1 || tile > field.size) return
            glints.playShielded(tile, camera)
            invalidate()
        },
        lookAt(tile, zoom = camera.zoom) {
            const at = (tile - 1) * 3
            if (at < 0 || at + 2 >= geometry.positions.length) return
            const to = new THREE.Vector3(geometry.positions[at], geometry.positions[at + 1], geometry.positions[at + 2]).normalize()
            flight = {to, zoom: Math.min(controls.maxZoom, Math.max(MIN_ZOOM, zoom))}
            frames.wake()
        },
        onTileClicked(callback) {
            clicked.add(callback)
            return () => clicked.delete(callback)
        },
        dispose() {
            frames.stop()
            lifetime.abort()
            controls.dispose()
            boxes.dispose()
            bombs.dispose()
            claims.dispose()
            arcs.dispose()
            glints.dispose()
            plates.dispose()
            juice.dispose()
            field.dispose()
            atlas.dispose()
            territories.dispose()
            cleanup()
        },
    }
}

// ClickPlanet's: the camera as the flags are ranked for it.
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

function prefersReducedMotion(): boolean {
    return typeof window.matchMedia === "function"
        && window.matchMedia("(prefers-reduced-motion: reduce)").matches
}
