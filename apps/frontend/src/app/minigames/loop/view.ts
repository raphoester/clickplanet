import * as THREE from "three"
import {boardOf} from "../../viewer/boards.ts"
import {netStats} from "../netStats.ts"
import {t} from "../../../i18n/page.ts"
import {loadWorld, type World} from "./world.ts"
import {GroundLayer} from "./ground.ts"
import {coloursFor, loadAtlas} from "./look.ts"
import {Minimap} from "./minimap.ts"
import {CHOICES, type GridSource, type Province, provinceFor, provinceOfGrid} from "./province.ts"
import {Battle, centroidOf, RESPAWN_SECONDS, type Round} from "./sim.ts"
import type {LiveBattle} from "./live.ts"
import {buzz, sounds} from "./sounds.ts"
import {PLANE_LENGTH, Stage} from "./stage.ts"
import type {Knobs} from "./tuning.ts"


export type Hud = {
    seconds: number
    shares: number[]
    alive: boolean
    hint: boolean
}

export type RoundResult = {
    codes: string[]
    colours: string[]
    shares: number[]
    won: boolean
    kills: number
    deaths: number
}

export type Stats = {approaches: number, nearAt: number[], samples: {t: number, share: number}[]}

type Word = {x: number, y: number, start: number, text: string, colour: string, size: number, share?: number}
type Reveal = {tile: number, at: number, player: number, colour: string, height: number}

const STEP = 1 / 60
const INTRO_HOLD = 0.6
const INTRO_ZOOM = 1.4
const INTRO_TILT = 10
const DRAG_DEAD = 6
const DRAG_LEASH = 34
const END_PAUSE = 0.9
const FIELD_OF_VIEW = 50
const LEAD = 0.34
const LOSS_GREY = "#59606F"
const IDENTITY = ["#3A6BFF", "#FFC93C", "#3BD16F", "#E94B9A", "#FF6B5B", "#3CCFF5"]
const ZOOM_SPRING = 4.2
const MIDDLE_SPRING = 2.5
const LEAD_SPRING = 3.2
const FIT_AHEAD = 1.12
const FIT_LEAD_SECONDS = [0.4, 0.8, 1.2]
const CENTRE_FROM = 1.5
const FIT_MARGIN = 28
const FIT_TOP = 104
const WORD_MERGE = 0.9
const HAZE = "#B8CCDD"
const DISPLAY_FONT = () => getComputedStyle(document.documentElement).getPropertyValue("--font-display") || "sans-serif"

type Shared = {world: World, renderer: THREE.WebGLRenderer}
let shared: Promise<Shared> | undefined

function sharedWorld(): Promise<Shared> {
    shared ??= (async () => {
        const world = await loadWorld(boardOf("earth-2"))
        const renderer = new THREE.WebGLRenderer({antialias: true})
        renderer.domElement.className = "loop-layer"
        return {world, renderer}
    })()
    return shared
}

export function releaseGlobe() {
    const held = shared
    shared = undefined
    void held?.then(({renderer}) => {
        renderer.dispose()
        renderer.forceContextLoss()
        renderer.domElement.remove()
    }, () => undefined)
}

export function preloadGlobe() {
    void sharedWorld().catch(() => {
        shared = undefined
    })
}

export async function startRound(
    host: HTMLElement,
    top: HTMLCanvasElement,
    map: HTMLCanvasElement,
    knobs: Knobs,
    onHud: (hud: Hud) => void,
    onEnd: (result: RoundResult) => void,
): Promise<BattleView> {
    const [{world, renderer}, atlas] = await Promise.all([sharedWorld(), loadAtlas()])
    host.prepend(renderer.domElement)
    const choice = CHOICES[knobs.province] ?? CHOICES[1]
    const rivals = ["de", "gb", "it", "es", "br", "jp", "pl"].filter((code) => code !== knobs.flag)
    const codes = [knobs.flag, ...rivals.slice(0, Math.max(1, Math.min(5, Math.round(knobs.rivals))))]
    const province = provinceFor(world, choice, codes.length, knobs.tilesPerPlayer)
    return new BattleView({province, battle: new Battle(province, knobs, codes), codes}, renderer, false, host, top, map, knobs, atlas, onHud, onEnd)
}

export type LiveSetup = {
    grid: GridSource
    kindAt: (x: number, y: number, z: number) => number
    battle: (province: Province) => LiveBattle
}

export async function startLive(
    host: HTMLElement,
    top: HTMLCanvasElement,
    map: HTMLCanvasElement,
    knobs: Knobs,
    setup: LiveSetup,
    onHud: (hud: Hud) => void,
    onEnd: (result: RoundResult) => void,
): Promise<BattleView> {
    const atlas = await loadAtlas()
    const province = provinceOfGrid(setup.grid, setup.kindAt)
    const battle = setup.battle(province)
    const renderer = new THREE.WebGLRenderer({antialias: true})
    renderer.domElement.className = "loop-layer"
    host.prepend(renderer.domElement)
    return new BattleView({province, battle, codes: battle.codes, live: battle}, renderer, true, host, top, map, knobs, atlas, onHud, onEnd)
}

type Setup = {province: Province, battle: Round, codes: string[], live?: LiveBattle}

export class BattleView {
    readonly battle: Round
    readonly live: LiveBattle | undefined
    readonly colours: string[]
    readonly codes: string[]
    readonly province: Province
    readonly stats: Stats = {approaches: 0, nearAt: [], samples: []}
    private readonly stage: Stage
    private readonly ground: GroundLayer
    private readonly minimap: Minimap
    private readonly overlay: CanvasRenderingContext2D
    private readonly atlasTexture: THREE.Texture
    private readonly perspective = new THREE.PerspectiveCamera(FIELD_OF_VIEW, 1, 0.5, 600)
    private readonly orthographic = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.5, 600)
    private readonly camera: THREE.PerspectiveCamera | THREE.OrthographicCamera
    private readonly raycaster = new THREE.Raycaster()
    private readonly ndc = new THREE.Vector2()
    private readonly flyHeight: number
    private readonly reveals: Reveal[] = []
    private readonly shownTiles: number[]
    private frame = 0
    private last = 0
    private accumulator = 0
    private clock = 0
    private started = false
    private ended = false
    private endedAt = 0
    private paused = false
    private held = false
    private dpr = 1
    private width = 0
    private height = 0
    private anchor = {x: 0, y: 0}
    readonly zoom = new Spring(1, ZOOM_SPRING)
    private readonly centring = new Spring(0, ZOOM_SPRING)
    private tripPull = 1
    private onTrip = false
    private readonly trailMiddle = {x: 0, y: 0}
    private readonly middle = {x: new Spring(0, MIDDLE_SPRING), y: new Spring(0, MIDDLE_SPRING)}
    private readonly lead = {x: new Spring(0, LEAD_SPRING), y: new Spring(0, LEAD_SPRING)}
    private readonly fit: number[] = []
    private words: Word[] = []
    private drag: {x: number, y: number} | null = null
    private pointer: number | null = null
    private steered = false
    private danger = false
    private lastBeat = 0
    private hudAt = 0
    private fixedAt = 0
    private halted = false
    frames = 0
    private mapAt = 0
    private redFlash = 0
    private whiteFlash = 0
    private nextSample = 0
    private readonly keys = new Set<string>()
    private readonly centre: {x: number, y: number}
    private readonly point = new THREE.Vector3()
    private readonly plane = new THREE.Plane(new THREE.Vector3(0, 0, 1), 0)
    private readonly screen = {x: 0, y: 0}

    constructor(
        setup: Setup,
        private readonly renderer: THREE.WebGLRenderer,
        private readonly ownsRenderer: boolean,
        private readonly host: HTMLElement,
        private readonly top: HTMLCanvasElement,
        private readonly map: HTMLCanvasElement,
        private readonly knobs: Knobs,
        atlas: HTMLImageElement,
        private readonly onHud: (hud: Hud) => void,
        private readonly onEnd: (result: RoundResult) => void,
    ) {
        this.codes = setup.codes
        this.province = setup.province
        this.battle = setup.battle
        this.live = setup.live
        this.shownTiles = new Array(this.codes.length + 1).fill(0)
        this.shownTiles[0] = this.province.count
        this.colours = knobs.identity ? IDENTITY.slice(0, this.codes.length) : coloursFor(atlas, this.codes)
        this.atlasTexture = new THREE.Texture(atlas)
        this.atlasTexture.colorSpace = THREE.SRGBColorSpace
        this.atlasTexture.anisotropy = 4
        this.atlasTexture.needsUpdate = true
        this.flyHeight = knobs.planeHeight * PLANE_LENGTH
        this.stage = new Stage(this.province, this.colours, this.codes, this.atlasTexture, this.flyHeight)
        const haze = new THREE.Color(HAZE)
        this.ground = new GroundLayer(this.province, this.colours, this.codes, atlas, new THREE.Color().setStyle(HAZE, THREE.LinearSRGBColorSpace), !knobs.identity)
        this.stage.scene.add(this.ground.mesh)
        this.stage.scene.background = haze
        this.stage.scene.fog = new THREE.Fog(haze, 60, 140)
        this.camera = knobs.flatCamera ? this.orthographic : this.perspective
        this.camera.up.set(0, 1, 0)
        this.minimap = new Minimap(map, this.province, this.colours)
        this.overlay = top.getContext("2d")!
        this.centre = centroidOf(this.province)
        this.anchor = {...this.centre}
        this.resize()

        top.addEventListener("pointerdown", this.onDown)
        top.addEventListener("pointermove", this.onMove)
        top.addEventListener("pointerup", this.onUp)
        top.addEventListener("pointercancel", this.onUp)
        window.addEventListener("resize", this.resize)
        window.addEventListener("keydown", this.onKey)
        window.addEventListener("keyup", this.onKey)
        document.addEventListener("visibilitychange", this.onVisibility)
    }

    start() {
        this.last = performance.now()
        this.frame = requestAnimationFrame(this.tick)
    }

    setPaused(paused: boolean) {
        this.held = paused
        this.pause()
    }

    private pause() {
        this.paused = this.held || document.hidden
        this.last = performance.now()
    }

    dispose() {
        cancelAnimationFrame(this.frame)
        this.top.removeEventListener("pointerdown", this.onDown)
        this.top.removeEventListener("pointermove", this.onMove)
        this.top.removeEventListener("pointerup", this.onUp)
        this.top.removeEventListener("pointercancel", this.onUp)
        window.removeEventListener("resize", this.resize)
        window.removeEventListener("keydown", this.onKey)
        window.removeEventListener("keyup", this.onKey)
        document.removeEventListener("visibilitychange", this.onVisibility)
        this.stage.scene.remove(this.ground.mesh)
        this.ground.dispose()
        this.stage.dispose()
        this.atlasTexture.dispose()
        if (this.ownsRenderer) {
            this.renderer.dispose()
            this.renderer.forceContextLoss()
            this.renderer.domElement.remove()
        }
    }

    setLevel(level: Knobs["level"]) {
        this.knobs.level = level
    }

    steer(heading: number) {
        if (this.live?.watching) return
        this.battle.human.want = heading
        this.steered = true
    }

    drawCalls(): number {
        return this.renderer.info.render.calls
    }

    toScreen(x: number, y: number, h = 0): {x: number, y: number} {
        this.project(x, y, h)
        return {...this.screen}
    }

    private readonly onVisibility = () => this.pause()

    private readonly resize = () => {
        this.dpr = Math.min(window.devicePixelRatio || 1, 2)
        const {clientWidth, clientHeight} = this.host
        this.width = clientWidth
        this.height = clientHeight
        this.top.width = Math.round(clientWidth * this.dpr)
        this.top.height = Math.round(clientHeight * this.dpr)
        this.renderer.setPixelRatio(this.dpr)
        this.ground?.setPixelRatio(this.dpr)
        this.renderer.setSize(clientWidth, clientHeight)
        this.perspective.aspect = clientWidth / Math.max(1, clientHeight)
        this.perspective.updateProjectionMatrix()
    }

    private readonly onDown = (event: PointerEvent) => {
        event.preventDefault()
        sounds.unlock()
        if (this.pointer !== null) return
        this.pointer = event.pointerId
        this.drag = {x: event.clientX, y: event.clientY}
        this.top.setPointerCapture?.(event.pointerId)
    }

    private readonly onMove = (event: PointerEvent) => {
        if (event.pointerId !== this.pointer || !this.drag) return
        event.preventDefault()
        const dx = event.clientX - this.drag.x, dy = event.clientY - this.drag.y
        const length = Math.hypot(dx, dy)
        if (length < DRAG_DEAD) return
        this.steer(Math.atan2(-dy, dx))
        if (length > DRAG_LEASH) {
            this.drag.x = event.clientX - (dx / length) * DRAG_LEASH
            this.drag.y = event.clientY - (dy / length) * DRAG_LEASH
        }
    }

    private readonly onUp = (event: PointerEvent) => {
        if (event.pointerId !== this.pointer) return
        this.pointer = null
        this.drag = null
    }

    private readonly onKey = (event: KeyboardEvent) => {
        const map: Record<string, [number, number]> = {
            ArrowUp: [0, 1], KeyW: [0, 1], ArrowDown: [0, -1], KeyS: [0, -1],
            ArrowLeft: [-1, 0], KeyA: [-1, 0], ArrowRight: [1, 0], KeyD: [1, 0],
        }
        if (!(event.code in map)) return
        if (event.type === "keydown") this.keys.add(event.code)
        else this.keys.delete(event.code)
        let x = 0, y = 0
        for (const key of this.keys) {
            x += map[key][0]
            y += map[key][1]
        }
        if (x !== 0 || y !== 0) this.steer(Math.atan2(y, x))
    }

    halt() {
        this.halted = true
        cancelAnimationFrame(this.frame)
    }

    private readonly tick = (now: number) => {
        if (this.halted) return
        this.frame = requestAnimationFrame(this.tick)
        this.frames++
        if (this.live) netStats.frame(now)
        const elapsed = Math.max(0, Math.min(0.1, (now - this.last) / 1000))
        this.last = now
        if (this.paused) return
        this.clock += elapsed

        const battle = this.battle
        const live = this.live
        if (live) {
            if (!this.started && live.started) {
                this.started = true
                sounds.play("go")
            }
            const before = battle.t
            live.step(elapsed)
            const left = this.knobs.roundSeconds - battle.t
            if (this.started && left < 5.5 && left > 0 && Math.ceil(left) !== Math.ceil(this.knobs.roundSeconds - before)) sounds.play("tick")
            if (!this.ended && live.ended) {
                this.ended = true
                this.endedAt = this.clock
            }
            if (now - this.fixedAt > 250) {
                this.fixedAt = now
                this.fixShown()
            }
        } else if (!this.started && this.clock >= INTRO_HOLD + INTRO_ZOOM) {
            this.started = true
            sounds.play("go")
        }
        if (!live && this.started && !this.ended) {
            this.accumulator += elapsed
            while (this.accumulator >= STEP) {
                this.accumulator -= STEP
                battle.step(STEP)
                if (battle.t >= this.nextSample) {
                    this.stats.samples.push({t: Math.round(battle.t), share: battle.shares()[0]})
                    this.nextSample += 20
                }
                if (battle.t >= this.knobs.roundSeconds) {
                    this.ended = true
                    this.endedAt = this.clock
                    if (this.stats.samples.at(-1)?.t !== Math.round(battle.t)) this.stats.samples.push({t: Math.round(battle.t), share: battle.shares()[0]})
                    break
                }
            }
            const left = this.knobs.roundSeconds - battle.t
            if (left < 5.5 && Math.ceil(left) !== Math.ceil(left + elapsed)) sounds.play("tick")
        }
        this.react()
        this.paint()
        const finishing = this.ended && this.endedAt > 0 && this.clock - this.endedAt > END_PAUSE
        if (finishing) {
            this.endedAt = -1
            this.finish()
        }

        this.moveCamera(elapsed)
        this.ground.setTrails(battle.trailOf)
        this.ground.setBlink(1, this.danger && Math.floor(this.clock * 9) % 2 === 0)
        this.ground.update(elapsed)
        this.stage.update(battle.players, this.clock, elapsed)
        this.renderer.render(this.stage.scene, this.camera)
        this.drawTop()
        if (now - this.mapAt > 100) {
            this.mapAt = now
            this.minimap.draw(this.ground.shown, battle, this.viewCorners())
        }
        this.redFlash = Math.max(0, this.redFlash - elapsed * 1.6)
        this.whiteFlash = Math.max(0, this.whiteFlash - elapsed * 3)

        if (now - this.hudAt > 100) {
            this.hudAt = now
            this.onHud({
                seconds: Math.max(0, this.knobs.roundSeconds - battle.t),
                shares: this.shownTiles.slice(1).map((n) => n / this.province.count),
                alive: battle.human.alive,
                hint: !this.steered,
            })
        }
        if (finishing) this.halt()
    }

    private fixShown() {
        const pending = new Set(this.reveals.map((reveal) => reveal.tile))
        const owner = this.battle.owner
        for (let tile = 0; tile < owner.length; tile++) {
            const before = this.ground.shown[tile]
            if (before === owner[tile] || pending.has(tile)) continue
            this.shownTiles[before]--
            this.shownTiles[owner[tile]]++
            this.ground.setOwner(tile, owner[tile])
        }
    }

    private paint() {
        if (this.reveals.length === 0) return
        let kept = 0
        for (const reveal of this.reveals) {
            if (reveal.at > this.clock) {
                this.reveals[kept++] = reveal
                continue
            }
            if (this.battle.owner[reveal.tile] !== reveal.player) continue
            const before = this.ground.shown[reveal.tile]
            if (before === reveal.player) continue
            this.shownTiles[before]--
            this.shownTiles[reveal.player]++
            this.ground.setOwner(reveal.tile, reveal.player)
            this.stage.pop(reveal.tile, reveal.colour, this.clock, reveal.height)
        }
        this.reveals.length = kept
    }

    private distanceFor(across: number): number {
        const aspect = this.width / Math.max(1, this.height)
        const halfTan = Math.tan(FIELD_OF_VIEW * Math.PI / 360)
        return across / (2 * halfTan * Math.min(1, aspect))
    }

    private pose(x: number, y: number, tilt: number, distance: number, across: number) {
        const camera = this.camera
        camera.position.set(x, y - Math.sin(tilt) * distance, Math.cos(tilt) * distance)
        camera.lookAt(x, y, 0)
        if (camera instanceof THREE.OrthographicCamera) {
            const aspect = this.width / Math.max(1, this.height)
            const half = across / 2
            camera.left = -half * Math.max(1, aspect)
            camera.right = half * Math.max(1, aspect)
            camera.top = half / Math.min(1, aspect)
            camera.bottom = -half / Math.min(1, aspect)
            camera.updateProjectionMatrix()
        }
        camera.updateMatrixWorld()
    }

    private groundAt(ndcX: number, ndcY: number, h: number, out: THREE.Vector3): THREE.Vector3 | null {
        this.ndc.set(ndcX, ndcY)
        this.raycaster.setFromCamera(this.ndc, this.camera)
        this.plane.constant = -h
        return this.raycaster.ray.intersectPlane(this.plane, out)
    }

    private moveCamera(elapsed: number) {
        const human = this.battle.human
        const p = this.province
        const playTilt = this.knobs.tilt * Math.PI / 180
        const closeAcross = this.knobs.zoom
        const cap = Math.max(1, this.knobs.zoomCap)

        const goal = human.alive ? human : human.home
        const off = Math.hypot(goal.x - this.anchor.x, goal.y - this.anchor.y)
        if (human.alive && off < 1.5) {
            this.anchor.x = goal.x
            this.anchor.y = goal.y
        } else {
            const follow = 1 - Math.exp(-elapsed * (human.alive ? 6 : 2.5))
            this.anchor.x += (goal.x - this.anchor.x) * follow
            this.anchor.y += (goal.y - this.anchor.y) * follow
        }
        const toward = human.alive ? {x: -Math.cos(human.heading) * LEAD, y: -Math.sin(human.heading) * LEAD} : {x: 0, y: 0}
        this.lead.x.step(toward.x, elapsed)
        this.lead.y.step(toward.y, elapsed)

        const intro = this.clock <= INTRO_HOLD + INTRO_ZOOM
        const trip = !intro && human.alive && human.path.length > 0
        if (trip && !this.onTrip) this.tripPull = 1
        this.onTrip = trip
        if (trip) {
            this.gatherTrail()
            this.tripPull = Math.max(this.tripPull, Math.min(cap, this.needPull(playTilt, closeAcross, cap) * FIT_AHEAD))
            const before = this.zoom.value
            if (this.tripPull >= before && this.zoom.speed >= 0) this.zoom.step(this.tripPull, elapsed)
            if (this.zoom.value < before || this.zoom.speed < 0) {
                this.zoom.value = before
                this.zoom.hold()
            }
        } else {
            this.zoom.step(1, elapsed)
        }
        const centring = trip ? smoothstep((this.zoom.value - CENTRE_FROM) / Math.max(0.01, cap - CENTRE_FROM)) : 0
        if (!trip || centring >= this.centring.value) this.centring.step(centring, elapsed)
        if (trip) {
            this.middle.x.step(this.trailMiddle.x, elapsed)
            this.middle.y.step(this.trailMiddle.y, elapsed)
        }

        let tilt = playTilt, across = closeAcross * this.zoom.value, k = 1
        if (intro) {
            k = this.clock <= INTRO_HOLD ? 0 : ease3(Math.min(1, (this.clock - INTRO_HOLD) / INTRO_ZOOM))
            const aspect = this.width / Math.max(1, this.height)
            const fitAcross = Math.max(p.maxX - p.minX, (p.maxY - p.minY) * Math.min(1, aspect)) * 1.25
            tilt = INTRO_TILT * Math.PI / 180 + (playTilt - INTRO_TILT * Math.PI / 180) * k
            across = fitAcross * Math.pow(closeAcross / fitAcross, k)
        }
        const look = this.framing(tilt, across, k)
        if (!trip) {
            this.middle.x.value = look.x
            this.middle.y.value = look.y
            this.middle.x.hold()
            this.middle.y.hold()
        }
        const x = this.centre.x + (look.x - this.centre.x) * k, y = this.centre.y + (look.y - this.centre.y) * k
        const distance = this.distanceFor(across)
        this.pose(x, y, tilt, distance, across)
        this.ground.setFog(distance * 1.35, distance * 2.9)
        const fog = this.stage.scene.fog as THREE.Fog
        fog.near = distance * 1.35
        fog.far = distance * 2.9
        this.stage.setScale(across / Math.max(1, Math.min(this.width, this.height)))
    }

    private framing(tilt: number, across: number, k = 1): {x: number, y: number} {
        this.pose(0, 0, tilt, this.distanceFor(across), across)
        const hit = this.groundAt(this.lead.x.value * k, this.lead.y.value * k, this.flyHeight * k, this.point)
        const x = this.anchor.x - (hit?.x ?? 0), y = this.anchor.y - (hit?.y ?? 0)
        const c = this.centring.value
        return {x: x + (this.middle.x.value - x) * c, y: y + (this.middle.y.value - y) * c}
    }

    private gatherTrail() {
        const human = this.battle.human
        const path = human.path
        const fit = this.fit
        fit.length = 0
        const every = Math.max(1, Math.ceil(path.length / 2 / 40))
        for (let i = 0; i < path.length; i += 2 * every) fit.push(path[i], path[i + 1])
        fit.push(human.x, human.y)
        let lowX = Infinity, lowY = Infinity, highX = -Infinity, highY = -Infinity
        for (let i = 0; i < fit.length; i += 2) {
            lowX = Math.min(lowX, fit[i])
            highX = Math.max(highX, fit[i])
            lowY = Math.min(lowY, fit[i + 1])
            highY = Math.max(highY, fit[i + 1])
        }
        this.trailMiddle.x = (lowX + highX) / 2
        this.trailMiddle.y = (lowY + highY) / 2
        const speed = this.battle.speedOf(human)
        for (const ahead of FIT_LEAD_SECONDS) fit.push(human.x + Math.cos(human.heading) * speed * ahead, human.y + Math.sin(human.heading) * speed * ahead)
    }

    private needPull(tilt: number, closeAcross: number, cap: number): number {
        const fit = this.fit
        const fits = (pull: number) => {
            const across = closeAcross * pull
            const look = this.framing(tilt, across)
            this.pose(look.x, look.y, tilt, this.distanceFor(across), across)
            const top = Math.min(FIT_TOP, this.height * 0.2)
            for (let i = 0; i < fit.length; i += 2) {
                this.project(fit[i], fit[i + 1], 0)
                const {x, y} = this.screen
                if (x < FIT_MARGIN || x > this.width - FIT_MARGIN || y < top || y > this.height - FIT_MARGIN) return false
            }
            return true
        }
        if (fits(1)) return 1
        if (!fits(cap)) return cap
        let low = 1, high = cap
        for (let n = 0; n < 7; n++) {
            const mid = (low + high) / 2
            if (fits(mid)) high = mid
            else low = mid
        }
        return high
    }

    private viewCorners(): {x: number, y: number}[] {
        const out: {x: number, y: number}[] = []
        const far = this.camera.position.z * 6
        for (const [cx, cy] of [[-1, -1], [1, -1], [1, 1], [-1, 1]]) {
            const hit = this.groundAt(cx, cy, 0, this.point) ?? this.raycaster.ray.at(far, this.point)
            out.push({x: hit.x, y: hit.y})
        }
        return out
    }

    private react() {
        const battle = this.battle
        const me = battle.human.index
        for (const event of battle.events) {
            if (event.kind === "capture") {
                const colour = this.colours[event.player - 1]
                event.tiles.forEach((tile, k) => this.reveals.push({tile, at: this.clock + event.at[k], player: event.player, colour, height: 0.6}))
                if (!this.started) continue
                const mine = event.player === me
                const share = event.tiles.length / this.province.count * 100
                this.stage.ring(event.x, event.y, mine ? "#FFFFFF" : colour, Math.min(16, 3 + Math.sqrt(event.tiles.length) * 0.5), 0.5, this.clock)
                if (mine) {
                    const big = share >= 2.5
                    const last = this.words.find((word) => word.share !== undefined && this.clock - word.start < WORD_MERGE)
                    const total = share + (last?.share ?? 0)
                    if (last) this.words.splice(this.words.indexOf(last), 1)
                    this.words.push({x: event.x, y: event.y, start: this.clock, text: shareText(total), colour: "#FFC93C", size: total >= 2.5 ? 40 : 30, share: total})
                    sounds.play("fill", {pitch: big ? 1.5 : share >= 1 ? 1.2 : 1})
                    buzz(big ? [18, 30, 18] : 12)
                }
            } else if (event.kind === "cut") {
                if (event.killer === me) {
                    this.words.push({x: event.x, y: event.y, start: this.clock, text: t("loopTest.cut"), colour: "#FFFFFF", size: 46})
                    this.stage.ring(event.x, event.y, "#FFFFFF", 6, 0.55, this.clock)
                    this.whiteFlash = 0.5
                    sounds.play("kill")
                    buzz([25, 40, 60])
                }
            } else if (event.kind === "death") {
                const colour = this.colours[event.victim - 1]
                this.stage.burst(event.x, event.y, colour, event.path)
                event.lost.forEach((tile, k) => this.reveals.push({tile, at: this.clock + event.at[k], player: 0, colour: LOSS_GREY, height: 0.45}))
                const fall = event.lost.length > 0 ? event.at.reduce((a, b) => Math.max(a, b), 0) : 0
                const seen = event.victim === me || event.killer === me || this.onScreen(event.x, event.y)
                if (event.share >= 0.0005 && seen) {
                    let x = event.x, y = event.y
                    if (event.victim !== me) {
                        x = y = 0
                        for (const tile of event.lost) {
                            x += this.province.xs[tile]
                            y += this.province.ys[tile]
                        }
                        x /= event.lost.length
                        y /= event.lost.length
                    }
                    this.words.push({x, y, start: this.clock + (event.killer === me ? 1 : 0.35), text: `−${percentText(event.share)}`, colour: event.victim === me ? "#FF6B5B" : "#FFFFFF", size: 38})
                    sounds.play("fall", {volume: event.victim === me ? 1 : 0.6, pitch: Math.max(0.6, fall)})
                }
                if (event.victim === me) {
                    this.redFlash = 1
                    sounds.play("death")
                    buzz(120)
                } else if (event.killer !== me && this.onScreen(event.x, event.y)) {
                    sounds.play("far", {volume: 0.5})
                }
            } else if (event.kind === "leave" && event.player === me) {
                sounds.play("leave")
            } else if (event.kind === "respawn") {
                const p = battle.players[event.player - 1]
                this.stage.respawn(event.player - 1, this.clock)
                this.stage.ring(p.x, p.y, this.colours[event.player - 1], 5, 0.5, this.clock + 0.4)
            }
        }
        battle.events.length = 0

        const human = battle.human
        const threat = human.alive ? battle.threatTo(human) : Infinity
        this.danger = threat < battle.dangerReach
        if (this.danger && this.clock - this.lastBeat > 0.45) {
            this.lastBeat = this.clock
            sounds.play("danger")
        }
        if (battle.encounters > this.stats.approaches) {
            this.stats.approaches = battle.encounters
            this.stats.nearAt.push(Math.round(battle.t * 10) / 10)
        }
    }

    private project(x: number, y: number, h: number) {
        this.point.set(x, y, h).project(this.camera)
        this.screen.x = (this.point.x + 1) / 2 * this.width
        this.screen.y = (1 - this.point.y) / 2 * this.height
    }

    private onScreen(x: number, y: number): boolean {
        this.project(x, y, 0)
        return this.screen.x > 0 && this.screen.y > 0 && this.screen.x < this.width && this.screen.y < this.height
    }

    private finish() {
        const battle = this.battle
        const shares = battle.shares()
        const best = Math.max(...shares)
        const won = this.live ? this.live.won : shares[0] === best && shares.filter((s) => s === best).length === 1
        sounds.play(won ? "win" : "lose")
        buzz(won ? [30, 60, 30, 60, 80] : 200)
        this.onEnd({codes: this.codes, colours: this.colours, shares, won, kills: battle.human.kills, deaths: battle.human.deaths})
    }

    private drawTop() {
        const ctx = this.overlay
        const w = this.top.width, h = this.top.height
        const dpr = this.dpr
        ctx.setTransform(1, 0, 0, 1, 0, 0)
        ctx.clearRect(0, 0, w, h)
        const at = this.screen

        const human = this.battle.human
        if (!human.alive && this.started) {
            const left = Math.max(0, Math.min(1, (human.respawnAt - this.battle.t) / RESPAWN_SECONDS))
            this.project(human.home.x, human.home.y, 0.3)
            ctx.strokeStyle = this.colours[0]
            ctx.lineWidth = 5 * dpr
            ctx.lineCap = "round"
            ctx.beginPath()
            ctx.arc(at.x * dpr, at.y * dpr, 22 * dpr, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * left)
            ctx.stroke()
        }

        ctx.textAlign = "center"
        ctx.textBaseline = "middle"
        ctx.lineJoin = "round"
        for (const word of this.words) {
            const k = (this.clock - word.start) / 1.1
            if (k < 0 || k > 1 || word.text === "") continue
            const pop = k < 0.15 ? 0.6 + (k / 0.15) * 0.6 : 1.2 - Math.min(0.2, (k - 0.15) * 0.8)
            ctx.globalAlpha = k > 0.7 ? 1 - (k - 0.7) / 0.3 : 1
            this.project(word.x, word.y, 3 + easeOut(k) * 2.5)
            const size = word.size * pop * dpr
            ctx.font = `${size}px ${DISPLAY_FONT()}`
            ctx.lineWidth = size * 0.16
            const half = ctx.measureText(word.text).width / 2 + 8 * dpr
            const x = Math.min(w - half, Math.max(half, at.x * dpr))
            ctx.strokeStyle = "#05070D"
            ctx.strokeText(word.text, x, at.y * dpr)
            ctx.fillStyle = word.colour
            ctx.fillText(word.text, x, at.y * dpr)
        }
        ctx.globalAlpha = 1
        this.words = this.words.filter((word) => this.clock - word.start < 1.1)

        this.drawPointers()
        if (this.redFlash > 0) {
            const gradient = ctx.createRadialGradient(w / 2, h / 2, Math.min(w, h) * 0.25, w / 2, h / 2, Math.max(w, h) * 0.75)
            gradient.addColorStop(0, "rgba(229,64,43,0)")
            gradient.addColorStop(1, `rgba(229,64,43,${0.7 * this.redFlash})`)
            ctx.fillStyle = gradient
            ctx.fillRect(0, 0, w, h)
        }
        if (this.whiteFlash > 0) {
            ctx.fillStyle = `rgba(255,255,255,${0.35 * this.whiteFlash})`
            ctx.fillRect(0, 0, w, h)
        }
    }

    private drawPointers() {
        if (!this.started) return
        const ctx = this.overlay
        const dpr = this.dpr
        const w = this.width, h = this.height
        const margin = 24
        const box = this.map.getBoundingClientRect()
        const host = this.host.getBoundingClientRect()
        const hud = this.host.querySelector(".loop-hud")?.getBoundingClientRect()
        const top = hud ? hud.bottom - host.top + 8 : 0
        const mapRight = box.right - host.left + 8, mapBottom = box.bottom - host.top + 8
        for (const p of this.battle.players) {
            if (p.human || !p.alive) continue
            this.project(p.x, p.y, this.flyHeight)
            const {x: sx, y: sy} = this.screen
            if (sx > 0 && sy > top - 20 && sx < w && sy < h) continue
            const cx = w / 2, cy = (h + top) / 2
            const angle = Math.atan2(sy - cy, sx - cx)
            const k = Math.min((w / 2 - margin) / Math.abs(Math.cos(angle) || 1e-6), ((h - top) / 2 - margin) / Math.abs(Math.sin(angle) || 1e-6))
            const x = cx + Math.cos(angle) * k
            let y = cy + Math.sin(angle) * k
            if (x < mapRight && y < mapBottom + 11) y = mapBottom + 11
            const s = 11
            ctx.save()
            ctx.scale(dpr, dpr)
            ctx.translate(x, y)
            ctx.rotate(angle)
            ctx.beginPath()
            ctx.moveTo(s, 0)
            ctx.lineTo(-s * 0.75, s * 0.8)
            ctx.lineTo(-s * 0.35, 0)
            ctx.lineTo(-s * 0.75, -s * 0.8)
            ctx.closePath()
            ctx.fillStyle = this.colours[p.index - 1]
            ctx.fill()
            ctx.lineWidth = 2.5
            ctx.strokeStyle = "#05070D"
            ctx.stroke()
            ctx.restore()
        }
    }
}

function shareText(share: number): string {
    if (share < 0.05) return ""
    return `+${share < 5 ? share.toFixed(1) : Math.round(share)}%`
}

function percentText(share: number): string {
    const percent = share * 100
    return `${percent < 5 ? percent.toFixed(1) : Math.round(percent)}%`
}

class Spring {
    speed = 0

    constructor(public value: number, private readonly omega: number) {}

    step(target: number, dt: number) {
        const x = this.value - target
        const decay = Math.exp(-this.omega * dt)
        const push = (this.speed + this.omega * x) * dt
        this.speed = (this.speed - this.omega * push) * decay
        this.value = target + (x + push) * decay
    }

    hold() {
        this.speed = 0
    }
}

function smoothstep(k: number): number {
    const t = Math.min(1, Math.max(0, k))
    return t * t * (3 - 2 * t)
}

function ease3(k: number): number {
    return k < 0.5 ? 4 * k * k * k : 1 - Math.pow(-2 * k + 2, 3) / 2
}

function easeOut(k: number): number {
    return 1 - Math.pow(1 - k, 3)
}
