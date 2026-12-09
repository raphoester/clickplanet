import * as THREE from "three"
import {OrbitControls} from "three/addons/controls/OrbitControls.js"
import {addDisplayObjects, MAX_PIXEL_RATIO, pixelRatio, setupScene} from "@clickplanet/globe/scene.ts"
import {graphicsOf} from "@clickplanet/globe/graphics.ts"
import {loadPointGeometryData} from "@clickplanet/globe/points.ts"
import {TilePicker} from "@clickplanet/globe/tilePicker.ts"
import {endStrayFingers} from "@clickplanet/globe/strayFingers.ts"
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
import {createClickGlints} from "@clickplanet/globe/clickGlints.ts"
import {blastUniforms} from "@clickplanet/globe/blasts.ts"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import {fortifyUniforms} from "@clickplanet/globe/fortifyWaves.ts"
import {drawShieldMarks, shieldCellsOf} from "@clickplanet/globe/shieldMarks.ts"
import {cellOf, latticeFaces} from "@clickplanet/globe/domain/latticeCells.ts"
import {Landmasses} from "@clickplanet/globe/domain/landmasses.ts"
import {bordersHashOf, landmassProvinces, NO_PROVINCES} from "@clickplanet/globe/domain/provinces.ts"
import type {OwnerChange, ShieldChange} from "@clickplanet/globe/domain/tileChanges.ts"
import type {MapView} from "@clickplanet/globe/domain/display.ts"
import type {BoardAsset} from "../../domain/board.ts"
import type {TileLook, Truth} from "../../domain/heldChanges.ts"
import {ClickOrDrag} from "../../domain/clickOrDrag.ts"
import {HoldToDrop} from "../../domain/holdToDrop.ts"
import {LandmassLeaders} from "../../domain/landmassLeaders.ts"
import {near, tileGraph, tilePointsOf} from "../../domain/tileGraph.ts"
import {createAimRing} from "./aimRing.ts"
import {type BombDropped, type BombSound, createBombs} from "./bombs.ts"
import {type ClaimSound, createClaims, type TilesClaimed} from "./claims.ts"
import {type Clicker, createSeatPlates} from "./seatPlates.ts"
import {createTileBoxes} from "./tileBoxes.ts"

export type {Clicker} from "./seatPlates.ts"
export type {BombDropped} from "./bombs.ts"
export type {TilesClaimed} from "./claims.ts"

// The sounds the globe plays: ClickPlanet's bomb, spread click and closed shape.
export type GlobeSound = BombSound | ClaimSound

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
    // A spread click or an enclosure, as the stream tells it: ClickPlanet's animation, each tile held until its part of
    // it plays, and its sound when it is yours.
    claim(claim: TilesClaimed, own: boolean): void
    // Your capital's tile outlined in gold, by its wire id; none for 0.
    yours(capital: number): void
    // Your click's glint, as you click: a hit on another nation's shielded tile, else a take.
    playOwnClick(tile: number, hit: boolean): void
    // Another seat's take of a tile as the stream tells it, before the globe is painted with it: a hit when the tile
    // keeps its owner, and the clicker's name over the tile a while.
    played(tile: number, owner: number, by: Clicker | undefined): void
    // A shield placed on a tile, yours as you tap or another seat's as the stream tells it: ClickPlanet's steel glint.
    shielded(tile: number): void
    // Turns the camera to face the tile, by its wire id.
    lookAt(tile: number, zoom?: number): void
    // Each tile clicked, by its wire id; the sea and a drag are no click. A tap near a box claims the box's tile.
    onTileClicked(callback: (tile: number) => void): () => void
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

    const graphics = graphicsOf(window.location.search, "sharp")
    const {scene, camera, cameraSize, renderer, cleanup} = setupScene(container, graphics, pixelRatio(graphics, MAX_PIXEL_RATIO))
    const provinces = landmassProvinces(bordersHashOf(board.files.borders), borders.assignment, borders.frames, borders.totals)

    const slots = new FlagSlots(() => {}, () => {})
    const atlas = new FlagAtlas(() => {}, (code, number) => {
        field.showFlag(number)
        territories.showFlag(code)
        arrangeSlots()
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
        shieldMarks: {value: drawShieldMarks(SHIELD_MOST, () => {})},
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
    // ClickPlanet's: a bomb's effects built and first drawn at its drop froze the page for ~0.8 s, so both happen at load.
    void renderer.compileAsync(scene, camera).then(() => bombs.prime())
    const plates = createSeatPlates(container, geometry.positions)
    const points = tilePointsOf(geometry.cells)
    const graph = tileGraph(board.lattice, points, bridges.all)
    // No bridge: an enclosure's wall stands on the land around it.
    const claims = createClaims(geometry.positions, scale, tileGraph(board.lattice, points, []), playSound)
    scene.add(claims.object)
    const faces = latticeFaces(board.lattice)

    // What the globe shows: each tile's owner, each nation's flag and each tile's shields, so a change paints only the
    // tiles it moves. The truth is the match's, which the tiles a bomb or a claim holds cover until its animation shows them.
    let owners = new Uint8Array(field.size)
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
    const showOwners = (next: Uint8Array) => {
        const changes: OwnerChange[] = []
        for (let i = 0; i < field.size && i < next.length; i++) {
            if (next[i] !== owners[i]) changes.push({tile: i + 1, country: flagOf(next[i])})
        }
        owners = next
        field.setOwners(changes)
        recount()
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
        uniforms.shieldMarks.value = drawShieldMarks(sheet, () => {})
        uniforms.shieldCells.value = shieldCellsOf(sheet)
    }
    const showInfected = (next: ReadonlySet<number>) => {
        field.setInfectedMarks([...infected].filter((tile) => !next.has(tile)), false)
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
    }
    const lookOf = (tile: number): TileLook => ({owner: owners[tile - 1] ?? 0, shields: shown.get(tile) ?? 0, infected: infected.has(tile)})

    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enablePan = false
    controls.enableDamping = true
    controls.minZoom = MIN_ZOOM
    controls.maxZoom = maxZoomOf(scale)
    camera.zoom = 1.2
    camera.updateProjectionMatrix()
    // ClickPlanet's: a finger iOS took and never ended (its swipe home, the page put away) would turn the next drag
    // into a pinch, and throw the view out to the whole earth.
    const fingers = new AbortController()
    endStrayFingers(renderer.domElement, fingers.signal)

    const picker = new TilePicker(renderer.domElement, geometry.cells)
    const clicked = new Set<(tile: number) => void>()
    const dropped = new Set<(tile: number) => void>()
    const aim = createAimRing()
    scene.add(aim.mesh)
    const hold = new HoldToDrop<number>(HOLD_TO_DROP)
    let armed: BombAim | undefined
    // Your capital's tile, outlined zoomed in by its mark and zoomed out by its cell.
    let outlinedTile: number | undefined
    // The press that dropped a bomb: its release is no click, though the bomb is put away by then.
    let dropping: number | undefined
    const clock = new THREE.Clock()

    // In drawing-buffer pixels, as the picker reads them.
    const canvasPosition = (at: Pick<MouseEvent, "clientX" | "clientY">) => {
        const canvas = renderer.domElement
        const bounds = canvas.getBoundingClientRect()
        return {x: (at.clientX - bounds.left) * (canvas.width / bounds.width), y: (at.clientY - bounds.top) * (canvas.height / bounds.height)}
    }
    const tileUnder = (event: PointerEvent): number | undefined => {
        const {x, y} = canvasPosition(event)
        return picker.pick(camera, x, y)
    }
    const positionOf = (tile: number): THREE.Vector3 => {
        const at = (tile - 1) * 3
        return new THREE.Vector3(geometry.positions[at], geometry.positions[at + 1], geometry.positions[at + 2])
    }
    // The ring sits on the tile under the pointer, where the bomb would fall.
    const aimAt = (event: PointerEvent) => {
        if (armed === undefined) return
        const tile = tileUnder(event)
        if (tile === undefined) return
        const {radius, range, owner, owners: held} = armed
        aim.setAim(positionOf(tile), radius)
        aim.setInRange(near(graph, tile, range, (other) => held[other - 1] === owner))
    }

    let flight: {to: THREE.Vector3, zoom: number} | undefined
    controls.addEventListener("start", () => {
        flight = undefined
    })

    const resize = () => {
        const {width, height} = layoutViewport()
        const aspect = width / height
        camera.left = -cameraSize * aspect
        camera.right = cameraSize * aspect
        camera.top = cameraSize
        camera.bottom = -cameraSize
        camera.updateProjectionMatrix()
        renderer.setSize(width, height)
    }
    window.addEventListener("resize", resize)

    // ClickPlanet's hover: the tile under the mouse, picked once a frame.
    let pendingPointer: {x: number, y: number} | undefined
    const onMouseMove = (event: MouseEvent) => {
        pendingPointer = canvasPosition(event)
    }
    const onMouseLeave = () => {
        pendingPointer = undefined
        field.setHover(undefined)
    }
    container.addEventListener("mousemove", onMouseMove)
    container.addEventListener("mouseleave", onMouseLeave)

    const press = new ClickOrDrag(CLICK_TOLERANCE)
    // ClickPlanet's drop: only the primary press, held still on a tile, drops; never a tap.
    const onDown = (event: PointerEvent) => {
        press.begin(event)
        if (armed === undefined || !event.isTrusted || !event.isPrimary || event.button !== 0) return
        const tile = tileUnder(event)
        if (tile === undefined) return
        hold.begin(event.pointerId, event.clientX, event.clientY, clock.getElapsedTime(), tile)
        aimAt(event)
    }
    const onMove = (event: PointerEvent) => {
        press.move(event)
        hold.move(event.pointerId, event.clientX, event.clientY)
        if (!hold.holding) aimAt(event)
    }
    const onUp = (event: PointerEvent) => {
        press.end(event)
        hold.end(event.pointerId)
        if (dropping === event.pointerId) {
            dropping = undefined
            return
        }
        if (armed !== undefined) return
        const spot = press.spotOf(event)
        if (spot === undefined) return
        const bounds = renderer.domElement.getBoundingClientRect()
        const x = spot.clientX - bounds.left
        const y = spot.clientY - bounds.top
        const tile = boxes.tileAt(camera, x, y, bounds.width, bounds.height, event.pointerType === "touch")
            ?? picker.pick(camera, x * (renderer.domElement.width / bounds.width), y * (renderer.domElement.height / bounds.height))
        if (tile !== undefined) clicked.forEach((callback) => callback(tile))
    }
    // iOS takes a finger for its own gesture with a pointercancel and no pointerup.
    const onCancel = (event: PointerEvent) => {
        hold.end(event.pointerId)
        if (dropping === event.pointerId) dropping = undefined
    }
    renderer.domElement.addEventListener("pointerdown", onDown)
    renderer.domElement.addEventListener("pointermove", onMove)
    renderer.domElement.addEventListener("pointerup", onUp)
    renderer.domElement.addEventListener("pointercancel", onCancel)

    // Slower turns zoomed in, so a drag moves the ground about as far as the finger.
    const turnSpeed = () => 0.6 / Math.sqrt(camera.zoom)

    const drawingBuffer = new THREE.Vector2()
    let tickedAt: number | undefined
    renderer.setAnimationLoop(() => {
        if (flight) {
            const at = camera.position.clone().normalize()
            at.lerp(flight.to, FLIGHT_EASE).normalize()
            camera.position.copy(at.multiplyScalar(CAMERA_DISTANCE))
            camera.zoom += (flight.zoom - camera.zoom) * FLIGHT_EASE
            camera.updateProjectionMatrix()
            if (camera.position.clone().normalize().distanceTo(flight.to) < 1e-3 && Math.abs(flight.zoom - camera.zoom) < 1e-3) flight = undefined
        }
        const seconds = clock.getElapsedTime()
        const step = tickedAt === undefined ? 0 : seconds - tickedAt
        tickedAt = seconds
        const pointer = hold.pointer
        const {progress, drop} = hold.tick(seconds)
        aim.setCharge(progress)
        aim.update(seconds)
        if (drop !== undefined) {
            dropping = pointer
            dropped.forEach((callback) => callback(drop))
        }
        controls.rotateSpeed = turnSpeed()
        controls.update()

        // ClickPlanet's frame: the tiles' size and the flags' handover for this zoom, the slots ranked once the camera
        // settles, the tiles sent, the hover picked.
        const {y: height} = renderer.getSize(viewSize)
        const ratio = renderer.getPixelRatio()
        uniforms.pointSize.value = tilePointSize(camera.zoom, height, scale) * ratio
        uniforms.pixelRatio.value = ratio
        uniforms.flagPaint.value = flagPaint(camera.zoom, height, MAP_VIEW, scale)
        uniforms.pixelsPerRadian.value = (renderer.domElement.height / 2) * camera.zoom
        uniforms.pulseTime.value += step
        uniforms.time.value = seconds

        const motion = settling.tick(seconds * 1000, viewpointOf(camera, renderer.domElement))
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
        if (pendingPointer !== undefined) {
            field.setHover(armed === undefined ? picker.pick(camera, pendingPointer.x, pendingPointer.y) : undefined)
            pendingPointer = undefined
        }
        const struck = bombs.update(seconds, camera)
        if (struck !== undefined) {
            redraw()
            for (const tile of struck) glints.playHit(tile, camera)
        }
        const claimed = claims.update(seconds, camera, renderer.domElement.height, ratio)
        if (claimed !== undefined) {
            redraw()
            for (const tile of claimed) glints.playHit(tile, camera)
        }
        glints.update(seconds, camera, renderer.domElement.height, ratio)

        renderer.getDrawingBufferSize(drawingBuffer)
        const cssHeight = drawingBuffer.y / ratio
        const tilePx = board.spacing * camera.zoom * cssHeight / (2 * cameraSize)
        boxes.update(seconds, camera, tilePx)
        plates.update(seconds, camera, drawingBuffer.x / ratio, cssHeight)

        field.cull(camera)
        outline.cull(camera)
        // Undone after the render, or OrbitControls reads it back as the player turning.
        const shake = bombs.shakeAt(seconds, camera.zoom)
        camera.position.add(shake)
        renderer.render(scene, camera)
        camera.position.sub(shake)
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
        },
        arm(bombAim) {
            const wasArmed = armed !== undefined
            armed = bombAim
            renderer.domElement.classList.toggle("globe-armed", bombAim !== undefined)
            if (bombAim === undefined) {
                hold.cancel()
                aim.setAim(undefined, 0)
                return
            }
            field.setHover(undefined)
            if (!wasArmed) hold.cancel()
        },
        marks(onBoxes, onInfected) {
            boxes.show(onBoxes)
            infectedTruth = onInfected
            redraw()
        },
        onBombDropped(callback) {
            dropped.add(callback)
            return () => dropped.delete(callback)
        },
        bomb(bomb, radius, own) {
            if (bomb.tile < 1 || bomb.tile > field.size) return
            bombs.drop(bomb, positionOf(bomb.tile), radius, own, clock.getElapsedTime(), lookOf)
        },
        claim(claim, own) {
            if (claim.tile < 1 || claim.tile > field.size) return
            claims.play(claim, own, clock.getElapsedTime(), lookOf, truth.owners)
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
        },
        playOwnClick(tile, hit) {
            if (hit) glints.playHit(tile, camera)
            else glints.playOwnClick(tile, camera)
        },
        played(tile, owner, by) {
            if (tile < 1 || tile > field.size) return
            if (owners[tile - 1] === owner) glints.playHit(tile, camera)
            else glints.playClick(tile, camera)
            if (by !== undefined) plates.show(tile, by, clock.getElapsedTime())
        },
        shielded(tile) {
            if (tile < 1 || tile > field.size) return
            glints.playShielded(tile, camera)
        },
        lookAt(tile, zoom = camera.zoom) {
            const at = (tile - 1) * 3
            if (at < 0 || at + 2 >= geometry.positions.length) return
            const to = new THREE.Vector3(geometry.positions[at], geometry.positions[at + 1], geometry.positions[at + 2]).normalize()
            flight = {to, zoom: Math.min(controls.maxZoom, Math.max(MIN_ZOOM, zoom))}
        },
        onTileClicked(callback) {
            clicked.add(callback)
            return () => clicked.delete(callback)
        },
        dispose() {
            window.removeEventListener("resize", resize)
            container.removeEventListener("mousemove", onMouseMove)
            container.removeEventListener("mouseleave", onMouseLeave)
            renderer.domElement.removeEventListener("pointerdown", onDown)
            renderer.domElement.removeEventListener("pointermove", onMove)
            renderer.domElement.removeEventListener("pointerup", onUp)
            renderer.domElement.removeEventListener("pointercancel", onCancel)
            fingers.abort()
            controls.dispose()
            aim.dispose()
            boxes.dispose()
            bombs.dispose()
            claims.dispose()
            arcs.dispose()
            glints.dispose()
            plates.dispose()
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
