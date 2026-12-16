import * as THREE from "three"
import {regions, SPRITE_WIDTH, type Region} from "@clickplanet/globe/atlas.ts"
import {flagCatalog} from "../../flags/flagsStore.ts"
import {terrainColours} from "@clickplanet/globe/terrain.ts"
import type {Province} from "../loop/province.ts"
import {INK, loadAtlas} from "../plane/draw.ts"
import {box} from "../plane/shapes.ts"
import {Aircraft, ALTITUDE, painted} from "./aircraft.ts"
import {Gust} from "./gust.ts"
import {PickupEffects} from "./pickupEffects.ts"
import {Ribbon} from "./ribbon.ts"
import {ShieldEffects} from "./shields.ts"
import {VolleyEffects} from "./volley.ts"
import {flagsOf, focusOf, withFlag} from "./objectives.ts"
import {objectiveCount, type FlagFrame, type FlagSetup, type Point} from "./types.ts"
import {acrossShortSide} from "../screenArea.ts"


export type FlagStage = {
    draw(frame: FlagFrame, follow: number, dt: number): void
    project(x: number, y: number): Point
    dispose(): void
}

const HAZE = 0x9ab5cc
const TILT = 38 * Math.PI / 180
const FOV = 46

// Sample the shipped sprite sheet directly. Repacking each flag with a
// cropped canvas draw can upload the wrong rectangle on mobile. Inset by
// half a texel to keep linear filtering inside one country's borders.
export function flagFrame({x, y, width, height}: Region, sheet: {width: number, height: number}) {
    return new THREE.Vector4((x + 0.5) / sheet.width, 1 - (y + height - 0.5) / sheet.height,
        (width - 1) / sheet.width, (height - 1) / sheet.height)
}

async function teamAtlas(teams: string[], colours: string[]) {
    const sheet = await loadAtlas()
    const atlas = new THREE.Texture(sheet)
    atlas.colorSpace = THREE.SRGBColorSpace
    atlas.generateMipmaps = false
    atlas.minFilter = THREE.LinearFilter
    const catalog = flagCatalog()
    // Only custom flags need extra space. Never move a built country's pixels.
    let extra: CanvasRenderingContext2D | undefined
    const sprites = teams.map((code, i) => {
        const sprite = regions.get(code)
        if (sprite) return sprite
        if (!extra) {
            const canvas = document.createElement("canvas")
            canvas.width = sheet.naturalWidth
            canvas.height = sheet.naturalHeight + SPRITE_WIDTH * 2
            extra = canvas.getContext("2d")!
            extra.drawImage(sheet, 0, 0)
            atlas.image = canvas
        }
        const picture = catalog.pictureOf(code)
        const width = SPRITE_WIDTH, x = i * width, y = sheet.naturalHeight
        const height = picture ? Math.max(2, Math.min(2 * width, Math.round(picture.height * width / picture.width))) : 67
        const ctx = extra
        ctx.fillStyle = colours[i]
        ctx.fillRect(x, y, width, height)
        if (picture) {
            const image = new Image()
            image.crossOrigin = "anonymous"
            image.onload = () => {
                ctx.drawImage(image, x, y, width, height)
                atlas.needsUpdate = true
            }
            image.src = picture.url
        }
        return {x, y, width, height}
    })
    atlas.needsUpdate = true
    return {frames: sprites.map(sprite => flagFrame(sprite, atlas.image)), atlas}
}

export async function createFlagStage(host: HTMLElement, province: Province, setup: FlagSetup, colours: string[]): Promise<FlagStage> {
    const {frames, atlas} = await teamAtlas(setup.teams, colours)
    const scene = new THREE.Scene()
    scene.background = new THREE.Color(HAZE)
    const fog = new THREE.Fog(HAZE)
    scene.fog = fog
    const sky = new THREE.HemisphereLight(0xfffbf4, 0x636899, 1.65)
    sky.position.set(0, 0, 1)
    const sun = new THREE.DirectionalLight(0xfff4df, 2.25)
    sun.position.set(-4, -5, 10)
    scene.add(sky, sun)
    const terrainFog = terrain(scene, province)
    const aircraft = new Aircraft(scene, setup, colours, frames, atlas)
    const objectives = Array.from({length: objectiveCount(setup)}, () => ({
        ribbon: new Ribbon(scene, setup, colours, frames, atlas), gust: new Gust(scene),
    }))
    const shields = new ShieldEffects(scene, setup.teamOf.length)
    const volley = new VolleyEffects(scene, setup.teamOf.length)
    const pickups = new PickupEffects(scene, setup.teamOf.length)
    const view = new ChaseCamera()
    const renderer = new THREE.WebGLRenderer({antialias: true})
    const canvas = renderer.domElement
    Object.assign(canvas.style, {position: "absolute", inset: "0", width: "100%", height: "100%", pointerEvents: "none"})
    host.prepend(canvas)

    // Warm up even the hidden pickup effects before the first live frame.
    // Avoid compiling their materials when the pilot reaches a bonus.
    renderer.compile(scene, view.camera)
    const resolution = new Resolution()
    let width = 1, height = 1
    const resize = () => {
        width = Math.max(1, host.clientWidth)
        height = Math.max(1, host.clientHeight)
        resolution.resize(width, height, window.devicePixelRatio || 1)
        renderer.setDrawingBufferSize(width, height, resolution.ratio)
        view.resize(width, height)
    }
    const observer = new ResizeObserver(resize)
    observer.observe(host)
    resize()

    return {
        draw(frame, follow, dt) {
            if (resolution.adjust(dt)) renderer.setDrawingBufferSize(width, height, resolution.ratio)
            view.move(focusOf(frame, follow, setup.teamOf), follow, dt)
            fog.near = view.distance * 1.15
            fog.far = view.distance * 2.1
            terrainFog.set(fog.near, fog.far)
            aircraft.update(frame, follow, dt)
            flagsOf(frame).forEach((flag, i) => {
                const view = withFlag(frame, flag)
                objectives[i].ribbon.update(view, dt)
                objectives[i].gust.update(view)
            })
            shields.update(frame)
            volley.update(frame)
            pickups.update(frame, follow, dt)
            renderer.render(scene, view.camera)
        },
        project: (x, y) => view.project(x, y),
        dispose() {
            observer.disconnect()
            const resources = new Set<THREE.BufferGeometry | THREE.Material>()
            scene.traverse((object) => {
                if (object instanceof THREE.InstancedMesh) object.dispose()
                if (!(object instanceof THREE.Mesh)) return
                resources.add(object.geometry)
                if (Array.isArray(object.material)) object.material.forEach((m) => resources.add(m))
                else resources.add(object.material)
            })
            resources.forEach((resource) => resource.dispose())
            atlas.dispose()
            renderer.dispose()
            renderer.forceContextLoss()
            canvas.remove()
        },
    }
}

// Keep the DOM, input and projections in CSS pixels. Reduce only the 3D
// buffer under sustained load, and recover slowly to avoid oscillation.
export class Resolution {
    ratio = 1
    private ceiling = 1
    private seconds = 0
    private frames = 0

    resize(width: number, height: number, dpr: number) {
        this.ratio = this.ceiling = Math.min(dpr, 2, Math.sqrt(1_600_000 / (width * height)))
        this.seconds = this.frames = 0
    }

    adjust(dt: number) {
        if (dt <= 0 || dt >= 0.15) return false
        this.seconds += dt
        this.frames++
        if (this.seconds < 1.5) return false
        const fps = this.frames / this.seconds
        const previous = this.ratio
        if (fps < 41) this.ratio = Math.max(Math.min(1, this.ceiling), this.ratio - 0.25)
        else if (fps > 56 && this.seconds < 6) return false
        else if (fps > 56) this.ratio = Math.min(this.ceiling, this.ratio + 0.25)
        this.seconds = this.frames = 0
        return this.ratio !== previous
    }
}

// North stays up. Ease the look-ahead independently so steering never drags the pilot behind the camera.
export class ChaseCamera {
    readonly camera = new THREE.PerspectiveCamera(FOV, 1, 0.25, 600)
    distance = 0
    private width = 1
    private height = 1
    private following = -1
    private across = 21
    private readonly lead = new THREE.Vector2()
    private readonly point = new THREE.Vector4()

    resize(width: number, height: number) {
        this.width = width
        this.height = height
        this.camera.aspect = width / height
        this.camera.updateProjectionMatrix()
    }

    move(frame: FlagFrame, follow: number, dt: number) {
        const pilot = frame.pilots[follow]
        const holding = follow === frame.carrier
        const reach = pilot.spinUntil > Math.max(0, frame.time) ? 0 : holding ? 4.1 : 3.2
        const k = this.following === follow ? 1 - Math.exp(-5 * dt) : 1
        this.following = follow
        this.lead.x += (Math.cos(pilot.heading) * reach - this.lead.x) * k
        this.lead.y += (Math.sin(pilot.heading) * reach - this.lead.y) * k
        // See other lanes in a pack. A carrier needs the next bend and the pickup
        // in view even before the cloth grows, especially on a narrow phone.
        const crowded = THREE.MathUtils.smoothstep(frame.pilots.length, 4, 16)
        const scale = acrossShortSide(1, this.width, this.height)
        const across = scale * (holding ? 31 + 2 * crowded + Math.min(3, frame.trail.length * 0.04) : 21 + 5 * crowded)
        this.across += (across - this.across) * (1 - Math.exp(-(holding ? 4 : 2) * dt))
        // Frame the starting line and the prize on either side of the countdown.
        const intro = THREE.MathUtils.smoothstep(-frame.time, 0.1, 2.45)
        const dx = frame.hook.x - pilot.x, dy = frame.hook.y - pilot.y
        const x = pilot.x + THREE.MathUtils.lerp(this.lead.x, dx / 2, intro)
        const y = pilot.y + THREE.MathUtils.lerp(this.lead.y, dy / 2, intro)
        const width = THREE.MathUtils.lerp(this.across, Math.max(21 * scale, 1.94 * Math.hypot(dx, dy)), intro)
        const tilt = TILT * (1 - 0.36 * intro)
        this.distance = width / (2 * Math.tan(FOV * Math.PI / 360) * Math.min(1, this.camera.aspect))
        this.camera.position.set(x, y - Math.sin(tilt) * this.distance, ALTITUDE + Math.cos(tilt) * this.distance)
        this.camera.lookAt(x, y, ALTITUDE)
        this.camera.updateMatrixWorld()
    }

    project(x: number, y: number): Point {
        const p = this.point.set(x, y, ALTITUDE, 1).applyMatrix4(this.camera.matrixWorldInverse).applyMatrix4(this.camera.projectionMatrix)
        // Keep a target behind the eye on its real side of the screen for the HUD arrow.
        const w = Math.max(0.01, p.w)
        return {x: (1 + p.x / w) * this.width / 2, y: (1 - p.y / w) * this.height / 2}
    }
}

// A static hex fan per ground sample, with a second instance batch for the raised boundary.
function terrain(scene: THREE.Scene, province: Province): THREE.Vector2 {
    const {ground, latticeAngle} = province
    const geometry = new THREE.InstancedBufferGeometry()
    const vertices = [0, 0, 0.5]
    const indices = []
    for (let i = 0; i < 6; i++) {
        const a = latticeAngle + Math.PI / 6 + i * Math.PI / 3
        vertices.push(Math.cos(a) * 0.58, Math.sin(a) * 0.58, 0)
        indices.push(0, i + 1, (i + 1) % 6 + 1)
    }
    geometry.setAttribute("position", new THREE.Float32BufferAttribute(vertices, 3))
    geometry.setIndex(indices)
    const cells = new THREE.InstancedBufferAttribute(new Float32Array(ground.count * 4), 4)
    const sides: THREE.Matrix4[] = []
    for (let i = 0; i < ground.count; i++) {
        const x = ground.xs[i], y = ground.ys[i]
        cells.setXYZW(i, x, y, ground.kinds[i], ground.tile[i] >= 0 ? 1 : 0)
        if (!ground.walls[i]) continue
        for (let j = 0; j < 6; j++) {
            if (!(ground.walls[i] & (1 << j))) continue
            const a = latticeAngle + j * Math.PI / 3
            sides.push(new THREE.Matrix4().makeRotationZ(a).setPosition(x + Math.cos(a) / 2, y + Math.sin(a) / 2, 0))
        }
    }
    geometry.setAttribute("cell", cells)
    geometry.instanceCount = ground.count
    const fog = new THREE.Vector2()
    const material = new THREE.ShaderMaterial({
        uniforms: {
            terrain: {value: terrainColours()},
            haze: {value: new THREE.Color(HAZE).convertLinearToSRGB()},
            hazeRange: {value: fog},
        },
        vertexShader: `
            attribute vec4 cell;
            uniform vec3 terrain[12];
            uniform vec3 haze;
            varying vec3 colour;
            varying float edge, depth;
            void main() {
                vec4 view = modelViewMatrix * vec4(cell.xy + position.xy, 0., 1.);
                gl_Position = projectionMatrix * view;
                depth = -view.z;
                edge = position.z;
                vec3 c = terrain[int(cell.z)];
                float luma = dot(c, vec3(0.299, 0.587, 0.114));
                float grain = fract(52.982 * fract(dot(cell.xy, vec2(0.06711, 0.00584))));
                vec3 land = mix(mix(vec3(luma), c, 0.74), haze, 0.1);
                vec3 outside = mix(mix(c, vec3(luma), 0.60), vec3(0.14, 0.22, 0.37), 0.53);
                colour = mix(outside, land, cell.w) * (0.96 + 0.07 * grain + position.z * 0.045);
            }`,
        fragmentShader: `
            uniform vec3 haze;
            uniform vec2 hazeRange;
            varying vec3 colour;
            varying float edge, depth;
            void main() {
                float pixel = fwidth(edge);
                float bevel = smoothstep(0., pixel * 1.3, edge);
                vec3 c = colour * (0.9 + 0.1 * bevel);
                gl_FragColor = vec4(mix(c, haze, smoothstep(hazeRange.x, hazeRange.y, depth)), 1.);
            }`,
    })
    const groundMesh = new THREE.Mesh(geometry, material)
    groundMesh.frustumCulled = false
    groundMesh.renderOrder = -3
    const rail = painted([
        [box(0.25, 0.72, 0.14).translate(0, 0, 0.07), INK],
        [box(0.15, 0.66, 0.065).translate(0, 0, 0.17), 0xfff1cc],
    ])
    const walls = new THREE.InstancedMesh(rail, new THREE.MeshLambertMaterial({vertexColors: true}), sides.length)
    sides.forEach((matrix, i) => walls.setMatrixAt(i, matrix))
    walls.renderOrder = -2
    scene.add(groundMesh, walls)
    return fog
}
