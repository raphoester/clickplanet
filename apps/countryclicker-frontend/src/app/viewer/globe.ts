import * as THREE from "three"
import {OrbitControls} from "three/addons/controls/OrbitControls.js"
import type {BoardAsset} from "../../domain/board.ts"
import {ClickOrDrag} from "../../domain/clickOrDrag.ts"
import {createBorderLines, loadBorderLines} from "./borderLines.ts"
import {loadPointGeometryData} from "./points.ts"
import {addEarth, setupScene} from "./scene.ts"
import {innerSphere} from "./sphere.ts"
import {loadTerrain} from "./terrain.ts"
import {type NationPaint, TerritoryLayer} from "./territoryLayer.ts"
import {TilePicker} from "./tilePicker.ts"
import {layoutViewport} from "./viewport.ts"

const CAMERA_DISTANCE = 5
const MIN_ZOOM = 1
const MAX_ZOOM = 8
// ClickPlanet's: how far a press may wander and stay a click.
const CLICK_TOLERANCE = {mousePx: 6, touchPx: 12}
// How far the camera turns to a place, each frame, of the way left.
const FLIGHT_EASE = 0.08

export type Globe = {
    paintAll(owners: Uint8Array): void
    paint(tile: number, owner: number): void
    nations(nations: readonly NationPaint[]): void
    // A gold ring around your capital, by its wire id; none for 0.
    yours(capital: number): void
    // Turns the camera to face the tile, by its wire id.
    lookAt(tile: number, zoom?: number): void
    // Each tile clicked, by its wire id; the sea and a drag are no click.
    onTileClicked(callback: (tile: number) => void): () => void
    dispose(): void
}

// The globe a match draws: ClickPlanet's scene, earth, territory layer, border lines and pick, under an orbit camera.
export async function createGlobe(container: HTMLElement, board: BoardAsset, signal?: AbortSignal): Promise<Globe> {
    const borderLinesUrl = board.urls.borderLines
    if (borderLinesUrl === undefined) throw new Error(`board ${board.name} has no border lines: run \`npm run borderLines -- ${board.name}\``)
    const [geometry, terrain, outline] = await Promise.all([
        loadPointGeometryData(board, signal),
        loadTerrain(board.urls.terrain, board.lattice.cols, signal),
        loadBorderLines(borderLinesUrl, signal),
    ])
    signal?.throwIfAborted()

    const {scene, camera, cameraSize, renderer, cleanup} = setupScene(container)
    const sphere = innerSphere()
    addEarth(scene, sphere)
    const territory = new TerritoryLayer(sphere, geometry.cells, terrain, geometry.positions, board.spacing)
    scene.add(territory.mesh)
    const borders = createBorderLines(outline)
    scene.add(borders.object)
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
    const onDown = (event: PointerEvent) => press.begin(event)
    const onMove = (event: PointerEvent) => press.move(event)
    const onUp = (event: PointerEvent) => {
        press.end(event)
        const spot = press.spotOf(event)
        if (spot === undefined) return
        const bounds = renderer.domElement.getBoundingClientRect()
        const scale = renderer.domElement.width / bounds.width
        const tile = picker.pick(camera, (spot.clientX - bounds.left) * scale, (spot.clientY - bounds.top) * scale)
        if (tile !== undefined) clicked.forEach((callback) => callback(tile))
    }
    renderer.domElement.addEventListener("pointerdown", onDown)
    renderer.domElement.addEventListener("pointermove", onMove)
    renderer.domElement.addEventListener("pointerup", onUp)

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
        controls.rotateSpeed = turnSpeed()
        controls.update()
        renderer.getDrawingBufferSize(drawingBuffer)
        const cssHeight = drawingBuffer.y / renderer.getPixelRatio()
        borders.update(drawingBuffer.x, drawingBuffer.y, renderer.getPixelRatio(), board.spacing * camera.zoom * cssHeight / (2 * cameraSize))
        renderer.render(scene, camera)
    })

    return {
        paintAll: (owners) => territory.paintAll(owners),
        paint: (tile, owner) => territory.paint(tile, owner),
        nations: (nations) => territory.nations(nations),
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
            controls.dispose()
            cleanup()
        },
    }
}
