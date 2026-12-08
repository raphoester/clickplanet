import * as THREE from "three"
import {OrbitControls} from "three/addons/controls/OrbitControls.js"
import type {BoardAsset} from "../../domain/board.ts"
import {ClickOrDrag} from "../../domain/clickOrDrag.ts"
import {HoldToDrop} from "../../domain/holdToDrop.ts"
import {createAimRing} from "./aimRing.ts"
import {createBorderLines, loadBorderLines} from "./borderLines.ts"
import {loadPointGeometryData} from "./points.ts"
import {addEarth, setupScene} from "./scene.ts"
import {innerSphere} from "./sphere.ts"
import {loadTerrain} from "./terrain.ts"
import {type NationPaint, TerritoryLayer} from "./territoryLayer.ts"
import {type Bridge, near, tileGraph} from "../../domain/tileGraph.ts"
import {createTileBoxes} from "./tileBoxes.ts"
import {createTileMarks} from "./tileMarks.ts"
import {TilePicker} from "./tilePicker.ts"
import {layoutViewport} from "./viewport.ts"

const CAMERA_DISTANCE = 5
const MIN_ZOOM = 1
const MAX_ZOOM = 8
// ClickPlanet's: how far a press may wander and stay a click.
const CLICK_TOLERANCE = {mousePx: 6, touchPx: 12}
// How far the camera turns to a place, each frame, of the way left.
const FLIGHT_EASE = 0.08
// ClickPlanet's bomb: it drops on a press held still for 0.7 s, never on a click.
const HOLD_TO_DROP = {holdSeconds: 0.7, tolerancePx: 6}

export type Globe = {
    paintAll(owners: Uint8Array): void
    paint(tile: number, owner: number): void
    nations(nations: readonly NationPaint[]): void
    // Each nation's capital's shields, by nation index.
    shields(counts: readonly number[]): void
    // Aims a bomb, or puts it away with none: while aimed, a click claims no tile.
    arm(aim: BombAim | undefined): void
    // The boxes on the map and the tiles a virus infects, by wire id.
    marks(boxes: ReadonlySet<number>, infected: ReadonlySet<number>): void
    // Each bomb dropped, on the tile it was held on, by its wire id.
    onBombDropped(callback: (tile: number) => void): () => void
    // A gold ring around your capital, by its wire id; none for 0.
    yours(capital: number): void
    // Turns the camera to face the tile, by its wire id.
    lookAt(tile: number, zoom?: number): void
    // Each tile clicked, by its wire id; the sea and a drag are no click.
    onTileClicked(callback: (tile: number) => void): () => void
    dispose(): void
}

// A bomb's aim: the arc it clears, and where it may fall: within range steps of the tiles owner holds in owners.
export type BombAim = {radius: number, range: number, owner: number, owners: Uint8Array}

// The globe a match draws: ClickPlanet's scene, earth, territory layer, border lines and pick, under an orbit camera.
export async function createGlobe(container: HTMLElement, board: BoardAsset, signal?: AbortSignal): Promise<Globe> {
    const borderLinesUrl = board.urls.borderLines
    if (borderLinesUrl === undefined) throw new Error(`board ${board.name} has no border lines: run \`npm run borderLines -- ${board.name}\``)
    const [geometry, terrain, outline, bridges] = await Promise.all([
        loadPointGeometryData(board, signal),
        loadTerrain(board.urls.terrain, board.lattice.cols, signal),
        loadBorderLines(borderLinesUrl, signal),
        loadBridges(board.urls.bridges, signal),
    ])
    signal?.throwIfAborted()

    const {scene, camera, cameraSize, renderer, cleanup} = setupScene(container)
    const sphere = innerSphere()
    addEarth(scene, sphere)
    const territory = new TerritoryLayer(sphere, geometry.cells, terrain, geometry.positions, board.spacing)
    scene.add(territory.mesh)
    const borders = createBorderLines(outline)
    scene.add(borders.object)
    const tileMarks = createTileMarks(geometry.positions)
    scene.add(tileMarks.object)
    const tileBoxes = createTileBoxes(geometry.positions, board.spacing)
    scene.add(tileBoxes.object)
    const graph = tileGraph(board.lattice, geometry.points, bridges)
    const drawingBuffer = new THREE.Vector2()

    const controls = new OrbitControls(camera, renderer.domElement)
    controls.enablePan = false
    controls.enableDamping = true
    controls.minZoom = MIN_ZOOM
    controls.maxZoom = MAX_ZOOM
    camera.zoom = 1.2
    camera.updateProjectionMatrix()

    const picker = new TilePicker(renderer.domElement, geometry.cells)
    const clicked = new Set<(tile: number) => void>()
    const dropped = new Set<(tile: number) => void>()
    const aim = createAimRing()
    scene.add(aim.mesh)
    const hold = new HoldToDrop<number>(HOLD_TO_DROP)
    let armed: BombAim | undefined
    // The press that dropped a bomb: its release is no click, though the bomb is put away by then.
    let dropping: number | undefined
    const clock = new THREE.Clock()

    const tileUnder = (event: PointerEvent): number | undefined => {
        const bounds = renderer.domElement.getBoundingClientRect()
        const scale = renderer.domElement.width / bounds.width
        return picker.pick(camera, (event.clientX - bounds.left) * scale, (event.clientY - bounds.top) * scale)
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
        const {radius, range, owner, owners} = armed
        aim.setAim(positionOf(tile), radius)
        aim.setInRange(near(graph, tile, range, (other) => owners[other - 1] === owner))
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
        const scale = renderer.domElement.width / bounds.width
        const x = spot.clientX - bounds.left
        const y = spot.clientY - bounds.top
        const tile = tileBoxes.tileAt(camera, x, y, bounds.width, bounds.height, event.pointerType === "touch")
            ?? picker.pick(camera, x * scale, y * scale)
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
        renderer.getDrawingBufferSize(drawingBuffer)
        const cssHeight = drawingBuffer.y / renderer.getPixelRatio()
        const tilePx = board.spacing * camera.zoom * cssHeight / (2 * cameraSize)
        borders.update(drawingBuffer.x, drawingBuffer.y, renderer.getPixelRatio(), tilePx)
        tileMarks.resize(tilePx)
        tileBoxes.update(seconds, camera, tilePx)
        renderer.render(scene, camera)
    })

    return {
        paintAll: (owners) => territory.paintAll(owners),
        paint: (tile, owner) => territory.paint(tile, owner),
        nations: (nations) => territory.nations(nations),
        shields: (counts) => territory.shields(counts),
        arm(bombAim) {
            const wasArmed = armed !== undefined
            armed = bombAim
            renderer.domElement.classList.toggle("globe-armed", bombAim !== undefined)
            if (bombAim === undefined) {
                hold.cancel()
                aim.setAim(undefined, 0)
            } else if (!wasArmed) {
                hold.cancel()
            }
        },
        marks(boxes, infected) {
            tileBoxes.show(boxes)
            tileMarks.show(infected)
        },
        onBombDropped(callback) {
            dropped.add(callback)
            return () => dropped.delete(callback)
        },
        yours: (capital) => territory.yours(capital),
        lookAt(tile, zoom = camera.zoom) {
            const at = (tile - 1) * 3
            if (at < 0 || at + 2 >= geometry.positions.length) return
            const to = new THREE.Vector3(geometry.positions[at], geometry.positions[at + 1], geometry.positions[at + 2]).normalize()
            flight = {to, zoom: Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, zoom))}
        },
        onTileClicked(callback) {
            clicked.add(callback)
            return () => clicked.delete(callback)
        },
        dispose() {
            window.removeEventListener("resize", resize)
            renderer.domElement.removeEventListener("pointerdown", onDown)
            renderer.domElement.removeEventListener("pointermove", onMove)
            renderer.domElement.removeEventListener("pointerup", onUp)
            renderer.domElement.removeEventListener("pointercancel", onCancel)
            controls.dispose()
            aim.dispose()
            tileMarks.dispose()
            tileBoxes.dispose()
            cleanup()
        },
    }
}

async function loadBridges(url: string, signal?: AbortSignal): Promise<Bridge[]> {
    const response = await fetch(url, {signal})
    if (!response.ok) throw new Error(`Failed to fetch ${url}: ${response.status} ${response.statusText}`)
    const file = await response.json() as {bridges?: Bridge[]}
    return file.bridges ?? []
}
