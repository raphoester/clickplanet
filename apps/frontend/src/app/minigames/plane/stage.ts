import * as THREE from "three"
import {mergeVertices} from "three/addons/utils/BufferGeometryUtils.js"
import {cone, cylinder, dome, merge, polygon, ring} from "./shapes.ts"
import atlasRegions from "@flag-atlas/atlas.json"
import {AA_RANGE, angleDiff, type Dogfight, type Fort, LOOP_HEIGHT, PAD_RADIUS} from "./dogfight.ts"
import {loadAtlas} from "./draw.ts"

export const PLANE_SPAN = 2.5
const SHADOW_SOFTNESS = 6
const WRECK_FALL = 0.8
const CHIP_SECONDS = 0.42
const TRAIL_SECONDS = 0.5
const TRAIL_SAMPLES = 40
const TRAIL_WIDTH = 0.07
const INK = new THREE.Color("#05070D")
const NAVY = new THREE.Color("#2B3A6B")
const CREAM = new THREE.Color("#FFF7E6")
const GOLD = new THREE.Color("#FFC93C")
const LOSS = new THREE.Color("#FF6B5B")
const GAIN = new THREE.Color("#3BD16F")
const WHITE = new THREE.Color(1, 1, 1)
const DIM = new THREE.Color(0.32, 0.32, 0.36)
const FIRE = ["#FFC93C", "#FF8A3D", "#FFE58A"].map((c) => new THREE.Color(c))
const SMOKE = new THREE.Color("#7C8194")
const DUST = new THREE.Color("#B9AE9C")

const REGIONS: Record<string, {x: number, y: number, width: number, height: number} | undefined> = atlasRegions

type Faction = {flag: string, colour: THREE.Color, body: THREE.BufferGeometry, hull: THREE.BufferGeometry, flagMaterial: THREE.MeshLambertMaterial, bodyMaterial: THREE.MeshLambertMaterial, paint: THREE.MeshLambertMaterial, chips: THREE.InstancedMesh}
type PlaneView = {group: THREE.Group, prop: THREE.Mesh, shadow: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>, ring: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>, bubble: THREE.Mesh<THREE.BufferGeometry, THREE.ShaderMaterial>, roll: number, wreck: Wreck | undefined, wasAlive: boolean, trail: TrailPoint[], flameAt: number, sparkAt: number}
type TrailPoint = {t: number, lx: number, ly: number, lz: number, rx: number, ry: number, rz: number}
type Wreck = {x: number, y: number, heading: number, speed: number, spin: number, at: number, crashAt: number, crashX: number, crashY: number, crashed: boolean, smokeAt: number, from: number}
type Debris = {x: number, y: number, z: number, vx: number, vy: number, vz: number, size: number, at: number, until: number, spin: number, colour: THREE.Color}
type Puff = {x: number, y: number, z: number, vz: number, size: number, at: number, until: number, colour: THREE.Color}
type Chip = {x: number, y: number, ax: number, ay: number, at: number, faction: number}
type Flash = {x: number, y: number, z: number, size: number, at: number, until: number, colour: THREE.Color}
type GroundMark = {mesh: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>, x: number, y: number, from: number, to: number, at: number, until: number, opacity: number, rise: boolean}
type FortView = {range: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>, takenAt: number}

export type StageEvents = {crashed(x: number, y: number, faction: number, player: boolean): void}

export class Stage {
    private readonly root = new THREE.Group()
    private readonly sun = new THREE.DirectionalLight(0xfff4e0, 2.2)
    private readonly sky = new THREE.HemisphereLight(0xdfe8ff, 0x50483a, 1.1)
    private readonly outline = outlineMaterial()
    private factions: Faction[] = []
    private views: PlaneView[] = []
    private forts: FortView[] = []
    private debris: Debris[] = []
    private puffs: Puff[] = []
    private chips: Chip[] = []
    private flashes: Flash[] = []
    private readonly flashMesh: THREE.InstancedMesh
    private readonly rings: GroundMark[] = []
    private readonly spots: GroundMark[] = []
    private readonly scorches: GroundMark[] = []
    private readonly shadowTexture = shadowTexture()
    private readonly blobTexture = blobTexture()
    private readonly debrisMesh: THREE.InstancedMesh
    private readonly puffMesh: THREE.InstancedMesh
    private readonly bombMesh: THREE.InstancedMesh
    private readonly bombShadows: THREE.InstancedMesh
    private readonly bulletMesh: THREE.InstancedMesh
    private readonly shellMesh: THREE.InstancedMesh
    private readonly aim: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>
    private readonly aimDot: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>
    private readonly trails: THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial>
    private readonly bulletOutline: THREE.InstancedMesh
    private readonly padMesh: THREE.InstancedMesh
    private readonly fortStone: THREE.InstancedMesh
    private readonly fortPaint: THREE.InstancedMesh
    private readonly fortGun: THREE.InstancedMesh
    private fortFlags: THREE.InstancedMesh[] = []
    private readonly fortFlagGeometry = fortFlagGeometry()
    private readonly rackMesh: THREE.InstancedMesh
    private readonly rackOutline: THREE.InstancedMesh
    private readonly ringGeometry = bandedRing(1.25, 1.65, 0.1)
    private readonly bubbleGeometry = new THREE.IcosahedronGeometry(1, 3)
    private readonly propGeometry = propGeometry()
    private readonly flagGeometry = flagGeometry()
    private readonly shadowGeometry = new THREE.PlaneGeometry(1.25, 1.25)
    private chipGeometry = chipGeometryOf(1)
    private readonly darkMaterial = new THREE.MeshLambertMaterial({vertexColors: true, flatShading: true})
    private readonly m = new THREE.Matrix4()
    private readonly tmp = new THREE.Matrix4()
    private readonly local = new THREE.Matrix4()
    private readonly q = new THREE.Quaternion()
    private readonly q2 = new THREE.Quaternion()
    private readonly v = new THREE.Vector3()
    private readonly s = new THREE.Vector3()
    private readonly axis = new THREE.Vector3()
    private clock = 0
    private altitude = 2.4
    private tileSize = 1

    constructor(scene: THREE.Scene, private readonly events: StageEvents) {
        scene.add(this.root)
        this.root.add(this.sun, this.sun.target, this.sky)
        this.sky.position.set(0, 0, 1)
        const lit = (geometry: THREE.BufferGeometry, count: number, material: THREE.Material) => {
            const mesh = new THREE.InstancedMesh(geometry, material, count)
            mesh.count = 0
            mesh.frustumCulled = false
            this.root.add(mesh)
            return mesh
        }
        this.debrisMesh = lit(new THREE.BoxGeometry(1, 1, 1).toNonIndexed(), 160, new THREE.MeshLambertMaterial({flatShading: true}))
        this.puffMesh = lit(new THREE.IcosahedronGeometry(1, 0), 220, new THREE.MeshLambertMaterial({flatShading: true}))
        this.bombMesh = lit(bombGeometry(), 32, this.darkMaterial)
        this.bombShadows = lit(new THREE.PlaneGeometry(1, 1), 32, new THREE.MeshBasicMaterial({color: 0x000000, map: this.blobTexture, transparent: true, opacity: 0.45, depthWrite: false}))
        this.bombShadows.renderOrder = 3
        this.bulletOutline = lit(new THREE.BoxGeometry(1.12, 0.3, 0.3), 96, new THREE.MeshBasicMaterial({color: INK, side: THREE.BackSide}))
        this.bulletMesh = lit(new THREE.BoxGeometry(1, 0.17, 0.17), 96, new THREE.MeshBasicMaterial())
        this.shellMesh = lit(new THREE.IcosahedronGeometry(0.27, 1), 24, new THREE.MeshBasicMaterial({color: "#FF8A3D"}))
        this.aim = this.groundMesh(bandedRing(0.86, 1, 0.045), GOLD, 0.9)
        this.aim.material.vertexColors = true
        this.aimDot = this.groundMesh(new THREE.CircleGeometry(0.27, 16), GOLD, 0.9)
        this.flashMesh = lit(new THREE.IcosahedronGeometry(1, 1), 8, new THREE.MeshBasicMaterial({transparent: true, opacity: 0.85, depthWrite: false}))
        this.flashMesh.renderOrder = 5
        for (const mesh of [this.debrisMesh, this.puffMesh, this.bulletMesh, this.flashMesh]) mesh.setColorAt(0, CREAM)
        for (let k = 0; k < 10; k++) this.rings.push(this.mark(ring(0.9, 1, 48)))
        for (let k = 0; k < 8; k++) {
            const spot = this.mark(new THREE.CircleGeometry(1, 32))
            spot.mesh.material.map = this.blobTexture
            this.spots.push(spot)
        }
        for (let k = 0; k < 10; k++) {
            const scorch = this.mark(new THREE.CircleGeometry(1, 32))
            scorch.mesh.material.map = this.blobTexture
            scorch.mesh.renderOrder = 2
            this.scorches.push(scorch)
        }
        this.trails = trailMesh()
        this.root.add(this.trails)
        this.padMesh = lit(padGeometry(), 12, new THREE.MeshBasicMaterial({vertexColors: true, transparent: true, opacity: 0.72, depthWrite: false}))
        this.padMesh.renderOrder = 2
        this.padMesh.setColorAt(0, CREAM)
        this.fortStone = lit(fortStoneGeometry(), 24, new THREE.MeshLambertMaterial({vertexColors: true, flatShading: true}))
        this.fortPaint = lit(fortPaintGeometry(), 24, new THREE.MeshLambertMaterial({color: 0xffffff, flatShading: true}))
        this.fortGun = lit(barrelGeometry(), 24, new THREE.MeshLambertMaterial({vertexColors: true, flatShading: true}))
        this.fortPaint.setColorAt(0, CREAM)
        this.fortGun.setColorAt(0, CREAM)
        const rack = bombGeometry(RACK_BOMB)
        this.rackOutline = lit(hullOf(rack), 48, this.outline)
        this.rackMesh = lit(rack, 48, this.darkMaterial)
        void loadAtlas().then(() => this.factions.forEach((f) => this.paintFlag(f)))
    }

    private groundMesh(geometry: THREE.BufferGeometry, colour: THREE.Color, opacity: number) {
        const mesh = new THREE.Mesh(geometry, new THREE.MeshBasicMaterial({color: colour, transparent: true, opacity, depthWrite: false, side: THREE.DoubleSide}))
        mesh.renderOrder = 3
        mesh.matrixAutoUpdate = false
        mesh.frustumCulled = false
        this.root.add(mesh)
        return mesh
    }

    private mark(geometry: THREE.BufferGeometry): GroundMark {
        const mesh = this.groundMesh(geometry, CREAM, 1)
        mesh.visible = false
        return {mesh, x: 0, y: 0, from: 0, to: 0, at: 0, until: 0, opacity: 1, rise: false}
    }

    setAltitude(altitude: number) {
        this.altitude = altitude
    }

    setRound(dogfight: Dogfight, identity: string[]) {
        this.clear()
        const p = dogfight.province
        const cx = (p.minX + p.maxX) / 2, cy = (p.minY + p.maxY) / 2
        this.sun.position.set(cx - 4.5, cy - 6, 10)
        this.sun.target.position.set(cx, cy, 0)
        this.sun.target.updateMatrixWorld()
        this.tileSize = p.s
        this.chipGeometry.dispose()
        this.chipGeometry = chipGeometryOf(p.s)
        this.factions = dogfight.flags.map((flag, k) => this.factionOf(flag, new THREE.Color(identity[k])))
        this.views = dogfight.planes.map((plane) => this.planeView(this.factions[plane.faction - 1], plane.player))
        this.forts = dogfight.forts.map(() => ({range: this.groundMesh(ring(AA_RANGE - 0.12, AA_RANGE + 0.12, 96), CREAM, 0.2), takenAt: -10}))
        this.fortFlags = this.factions.map((f) => {
            const mesh = new THREE.InstancedMesh(this.fortFlagGeometry, f.flagMaterial, 24)
            mesh.count = 0
            mesh.frustumCulled = false
            this.root.add(mesh)
            return mesh
        })
    }

    clear() {
        for (const view of this.views) {
            this.root.remove(view.group, view.shadow, view.ring, view.bubble)
            view.shadow.material.dispose()
            view.ring.material.dispose()
            view.bubble.material.dispose()
        }
        for (const faction of this.factions) {
            this.root.remove(faction.chips)
            faction.chips.dispose()
            faction.body.dispose()
            faction.hull.dispose()
            faction.flagMaterial.map?.dispose()
            faction.flagMaterial.dispose()
            faction.bodyMaterial.dispose()
            faction.paint.dispose()
        }
        for (const fort of this.forts) {
            this.root.remove(fort.range)
            fort.range.geometry.dispose()
            fort.range.material.dispose()
        }
        for (const flags of this.fortFlags) {
            this.root.remove(flags)
            flags.dispose()
        }
        this.views = []
        this.factions = []
        this.forts = []
        this.fortFlags = []
        this.debris = []
        this.puffs = []
        this.chips = []
        this.flashes = []
        for (const r of [...this.rings, ...this.spots, ...this.scorches]) {
            r.mesh.visible = false
            r.until = 0
        }
        this.aim.visible = this.aimDot.visible = false
        this.trails.geometry.setDrawRange(0, 0)
    }

    dispose() {
        this.clear()
        const geometries = new Set<THREE.BufferGeometry>([this.chipGeometry, this.shadowGeometry, this.fortFlagGeometry, this.propGeometry, this.flagGeometry])
        const materials = new Set<THREE.Material>([this.outline, this.darkMaterial])
        this.root.traverse((object) => {
            if (object instanceof THREE.InstancedMesh) object.dispose()
            if (!(object instanceof THREE.Mesh)) return
            geometries.add(object.geometry)
            for (const material of [object.material].flat()) materials.add(material)
        })
        const textures = new Set<THREE.Texture>([this.shadowTexture, this.blobTexture])
        for (const material of materials) {
            for (const value of Object.values(material)) if (value instanceof THREE.Texture) textures.add(value)
            material.dispose()
        }
        for (const geometry of geometries) geometry.dispose()
        for (const texture of textures) texture.dispose()
        this.root.removeFromParent()
    }

    private compose(x: number, y: number, z: number, heading: number, scale: number, out: THREE.Matrix4, pitch = 0, roll = 0, sx = scale, sy = scale, sz = scale) {
        this.q.setFromAxisAngle(Z, heading)
        if (pitch !== 0) this.q.multiply(this.q2.setFromAxisAngle(Y, pitch))
        if (roll !== 0) this.q.multiply(this.q2.setFromAxisAngle(X, roll))
        this.v.set(x, y, z)
        this.s.set(sx, sy, sz)
        return out.compose(this.v, this.q, this.s)
    }

    private place(object: THREE.Object3D, x: number, y: number, z: number, heading: number, scale: number, pitch = 0, roll = 0) {
        this.compose(x, y, z, heading, scale, object.matrix, pitch, roll)
        object.matrixWorldNeedsUpdate = true
    }

    private factionOf(flag: string, colour: THREE.Color): Faction {
        const flagMaterial = new THREE.MeshLambertMaterial({color: 0xffffff, side: THREE.DoubleSide})
        const bodyMaterial = new THREE.MeshLambertMaterial({vertexColors: true, flatShading: true})
        const paint = new THREE.MeshLambertMaterial({color: colour, flatShading: true})
        const chips = new THREE.InstancedMesh(this.chipGeometry, [paint, flagMaterial, paint], 320)
        chips.count = 0
        chips.frustumCulled = false
        this.root.add(chips)
        const body = bodyGeometry(colour)
        const faction: Faction = {flag, colour, body, hull: hullOf(body), flagMaterial, bodyMaterial, paint, chips}
        this.paintFlag(faction)
        return faction
    }

    private paintFlag(faction: Faction) {
        const canvas = flagCanvas(faction.flag, 96, 64)
        if (!canvas) return
        const texture = new THREE.CanvasTexture(canvas)
        texture.colorSpace = THREE.SRGBColorSpace
        texture.anisotropy = 4
        faction.flagMaterial.map?.dispose()
        faction.flagMaterial.map = texture
        faction.flagMaterial.needsUpdate = true
    }

    private planeView(faction: Faction, player: boolean): PlaneView {
        const group = new THREE.Group()
        group.matrixAutoUpdate = false
        const body = new THREE.Mesh(faction.body, faction.bodyMaterial)
        const flags = new THREE.Mesh(this.flagGeometry, faction.flagMaterial)
        const outline = new THREE.Mesh(faction.hull, this.outline)
        const prop = new THREE.Mesh(this.propGeometry, this.darkMaterial)
        prop.position.x = 0.56
        group.add(outline, body, flags, prop)
        group.userData.span = PLANE_SPAN * (player ? 1.08 : 1)
        const shadow = new THREE.Mesh(this.shadowGeometry, new THREE.MeshBasicMaterial({color: 0x000000, map: this.shadowTexture, transparent: true, opacity: 0.42, depthWrite: false}))
        shadow.matrixAutoUpdate = false
        shadow.renderOrder = 3
        const ring = new THREE.Mesh(this.ringGeometry, new THREE.MeshBasicMaterial({color: player ? CREAM : faction.colour, vertexColors: true, transparent: true, opacity: 0.95, depthWrite: false}))
        ring.matrixAutoUpdate = false
        ring.renderOrder = 3
        const bubble = new THREE.Mesh(this.bubbleGeometry, bubbleMaterial(player ? CREAM : faction.colour))
        bubble.matrixAutoUpdate = false
        bubble.renderOrder = 4
        bubble.visible = false
        this.root.add(group, shadow, ring, bubble)
        return {group, prop, shadow, ring, bubble, roll: 0, wreck: undefined, wasAlive: true, trail: [], flameAt: 0, sparkAt: 0}
    }

    flash(x: number, y: number, z: number, size: number, seconds: number, colour: string, t: number) {
        this.flashes.push({x, y, z, size, at: t, until: t + seconds, colour: new THREE.Color(colour)})
        if (this.flashes.length > 8) this.flashes.shift()
    }

    private use(pool: GroundMark[], x: number, y: number, from: number, to: number, seconds: number, colour: THREE.Color | string, opacity: number, t: number, rise = false) {
        const free = pool.find((r) => t >= r.until) ?? pool.reduce((a, b) => (a.until < b.until ? a : b))
        Object.assign(free, {x, y, from, to, at: t, until: t + seconds, opacity, rise})
        free.mesh.material.color.set(colour)
    }

    ring(x: number, y: number, from: number, to: number, seconds: number, colour: THREE.Color | string, opacity: number, t: number) {
        this.use(this.rings, x, y, from, to, seconds, colour, opacity, t)
    }

    spot(x: number, y: number, from: number, to: number, seconds: number, colour: THREE.Color | string, opacity: number, t: number) {
        this.use(this.spots, x, y, from, to, seconds, colour, opacity, t, true)
    }

    private scorch(x: number, y: number, radius: number, t: number) {
        this.use(this.scorches, x, y, radius, radius * 1.05, 2.2, INK, 0.32, t)
    }

    debrisBurst(x: number, y: number, z: number, count: number, power: number, colours: THREE.Color[], t: number) {
        for (let k = 0; k < count; k++) {
            const a = Math.random() * Math.PI * 2
            const out = power * (0.3 + Math.random() * 0.7)
            this.debris.push({
                x, y, z, vx: Math.cos(a) * out, vy: Math.sin(a) * out, vz: power * (0.8 + Math.random() * 1.2),
                size: 0.16 + Math.random() * 0.26, at: t, until: t + 0.6 + Math.random() * 0.45, spin: (Math.random() - 0.5) * 20,
                colour: colours[k % colours.length],
            })
        }
        if (this.debris.length > 160) this.debris.splice(0, this.debris.length - 160)
    }

    smoke(x: number, y: number, z: number, count: number, spread: number, size: number, life: number, colour: THREE.Color | string, t: number) {
        const c = colour instanceof THREE.Color ? colour : new THREE.Color(colour)
        for (let k = 0; k < count; k++) {
            this.puffs.push({
                x: x + (Math.random() - 0.5) * spread, y: y + (Math.random() - 0.5) * spread, z: z + Math.random() * spread * 0.4,
                vz: 0.6 + Math.random() * 1, size: size * (0.6 + Math.random() * 0.6), at: t, until: t + life * (0.7 + Math.random() * 0.6), colour: c,
            })
        }
        if (this.puffs.length > 220) this.puffs.splice(0, this.puffs.length - 220)
    }

    explode(x: number, y: number, z: number, scale: number, colour: THREE.Color, t: number) {
        this.flash(x, y, z + 0.3, 2 * scale, 0.26, "#FFE58A", t)
        this.debrisBurst(x, y, z + 0.2, Math.round(22 * scale), 6 * scale, [colour, INK, ...FIRE], t)
        this.smoke(x, y, z + 0.3, Math.round(6 * scale), 1.6 * scale, 0.7 * scale, 1.1, SMOKE, t)
        this.smoke(x, y, z + 0.4, Math.round(4 * scale), 1.1 * scale, 0.6 * scale, 0.45, FIRE[1], t)
    }

    falling(x: number, y: number, radius: number, seconds: number, t: number) {
        this.ring(x, y, radius * 1.25, radius, seconds, CREAM, 0.7, t)
    }

    landed(dogfight: Dogfight, x: number, y: number, radius: number, faction: number, changed: number[], oldOwners: number[], t: number) {
        const {xs, ys} = dogfight.province
        for (const i of changed) {
            const dx = xs[i] - x, dy = ys[i] - y
            const d = Math.hypot(dx, dy)
            this.chips.push({x: xs[i], y: ys[i], ax: d > 0.01 ? -dy / d : 1, ay: d > 0.01 ? dx / d : 0, at: t + d * 0.045, faction})
        }
        const struck = oldOwners.filter((o) => o > 0).map((o) => this.factions[o - 1].colour)
        this.flash(x, y, 0.3, Math.min(radius, 2.4), 0.22, "#FFE58A", t)
        this.debrisBurst(x, y, 0.1, 14, 4.2, struck.length > 0 ? [...struck, INK] : [INK, FIRE[1]], t)
        this.smoke(x, y, 0.3, 5, radius * 0.8, 0.6, 1, DUST, t)
        this.scorch(x, y, radius * 0.85, t)
    }

    fortTaken(dogfight: Dogfight, fort: Fort, t: number) {
        const k = dogfight.forts.indexOf(fort)
        if (k >= 0) this.forts[k].takenAt = t
        const colour = this.colourOf(dogfight.holderOf(fort))
        const size = fort.capital ? FORT_CAPITAL : FORT_SIZE
        this.flash(fort.x, fort.y, 1.2 * size, 1.6 * size, 0.24, "#FFE58A", t)
        this.debrisBurst(fort.x, fort.y, 1.2 * size, 18, 5, [colour, colour, INK, CREAM], t)
        this.ring(fort.x, fort.y, 0.8, 4.5 * size, 0.6, colour, 0.9, t)
    }

    wreck(dogfight: Dogfight, id: number, t: number) {
        const plane = dogfight.planes[id]
        const view = this.views[id]
        const spin = Math.sign(angleDiff(plane.want, plane.heading)) || (Math.random() < 0.5 ? -1 : 1)
        const speed = dogfight.planeSpeed(plane)
        let x = plane.x, y = plane.y, h = plane.heading, v = speed
        for (let s = 0; s < WRECK_FALL; s += 1 / 60) {
            h += spin * 2.6 / 60
            v *= Math.exp(-1.2 / 60)
            x += Math.cos(h) * v / 60
            y += Math.sin(h) * v / 60
        }
        view.wreck = {x: plane.x, y: plane.y, heading: plane.heading, speed, spin, at: t, crashAt: t + WRECK_FALL, crashX: x, crashY: y, crashed: false, smokeAt: t, from: this.altitude}
        this.ring(x, y, 2.6, 1.2, WRECK_FALL, LOSS, 0.5, t)
        this.explode(plane.x, plane.y, this.altitude, 0.55, this.factions[plane.faction - 1].colour, t)
    }

    update(dogfight: Dogfight | undefined, t: number, dt: number, clock: number, show: boolean, bombRadius: number, aimAhead: number) {
        this.clock = clock
        this.root.visible = show && !!dogfight
        if (!dogfight || !show) return
        this.updatePads(dogfight, t)
        this.updatePlanes(dogfight, t, dt)
        this.updateTrails(dogfight, t)
        this.updateForts(dogfight, t)
        this.updateRacks(dogfight)
        this.updateBombs(dogfight, t)
        this.updateBullets(dogfight)
        this.updateShells(dogfight, t)
        this.updateAim(dogfight, bombRadius, aimAhead)
        this.updateEffects(t, dt)
    }

    private updatePlanes(dogfight: Dogfight, t: number, dt: number) {
        const altitude = this.altitude
        dogfight.planes.forEach((plane, id) => {
            const view = this.views[id]
            const faction = this.factions[plane.faction - 1]
            if (plane.alive) {
                view.wreck = undefined
                if (!view.wasAlive) {
                    view.roll = 0
                    view.trail.length = 0
                }
                view.wasAlive = true
                const bob = Math.sin(t * 2.1 + id * 1.7) * 0.1
                const span = view.group.userData.span as number
                const k = dogfight.loopPhase(plane)
                let z = altitude + bob
                if (k >= 0) {
                    view.roll *= 1 - Math.min(1, dt * 10)
                    const e = k * k * (3 - 2 * k)
                    const heading = plane.loopFrom + angleDiff(plane.loopTo, plane.loopFrom + Math.PI) * e
                    const roll = Math.PI * smooth(0.55, 1, k)
                    z += LOOP_HEIGHT * Math.sin(Math.PI * k)
                    this.place(view.group, plane.x, plane.y, z, heading, span, -Math.PI * e, roll + view.roll)
                } else {
                    const want = Math.max(-0.95, Math.min(0.95, -angleDiff(plane.want, plane.heading) * 1.3))
                    view.roll += (want - view.roll) * (1 - Math.exp(-dt * 7))
                    this.place(view.group, plane.x, plane.y, z, plane.heading, span, 0, view.roll)
                }
                if (dogfight.boosting(plane) && t >= view.flameAt) {
                    view.flameAt = t + 0.035
                    const back = 0.55 * span
                    this.smoke(plane.x - Math.cos(plane.heading) * back, plane.y - Math.sin(plane.heading) * back, z, 1, 0.15, 0.32, 0.25, FIRE[Math.floor(Math.random() * 2)], t)
                }
                view.group.visible = true
                const shield = plane.shieldUntil - t
                const flash = t - plane.shieldHitAt < 0.12 ? 1 : 0
                view.bubble.visible = shield > 0 || flash > 0
                if (view.bubble.visible) {
                    const fade = shield > 0.5 || flash > 0 ? 1 : Math.floor(t * 14) % 2 === 0 ? 0.35 : 0.9
                    view.bubble.material.uniforms.fade.value = fade
                    view.bubble.material.uniforms.flash.value = flash
                    this.compose(plane.x, plane.y, z, 0, span * 0.78, view.bubble.matrix)
                    view.bubble.matrixWorldNeedsUpdate = true
                }
                view.prop.rotation.x = this.clock * 55
                const hit = t - plane.hitAt < 0.08 ? 0.55 : 0
                faction.bodyMaterial.emissive.setScalar(hit)
                faction.flagMaterial.emissive.setScalar(hit)
                const high = (z - altitude) / LOOP_HEIGHT
                this.compose(plane.x, plane.y, 0.04, plane.heading, span * (1 - 0.35 * Math.max(0, high)), view.shadow.matrix)
                view.shadow.matrixWorldNeedsUpdate = true
                view.shadow.visible = view.group.visible
                view.shadow.material.opacity = 0.42 * (1 - 0.5 * Math.max(0, high))
                this.compose(plane.x, plane.y, 0.06, 0, 1, view.ring.matrix)
                view.ring.matrixWorldNeedsUpdate = true
                view.ring.visible = true
                const tailed = plane.player && dogfight.tailed(plane)
                view.ring.material.color.copy(tailed ? LOSS : plane.repairing ? GAIN : plane.player ? CREAM : faction.colour)
                if (plane.repairing && t >= view.sparkAt && k < 0) {
                    view.sparkAt = t + 0.08
                    const a = Math.random() * Math.PI * 2, r = span * (0.25 + 0.3 * Math.random())
                    this.smoke(plane.x + Math.cos(a) * r, plane.y + Math.sin(a) * r, z - 0.3, 1, 0.1, 0.14, 0.55, GAIN, t)
                }
                return
            }
            view.wasAlive = false
            view.ring.visible = false
            view.bubble.visible = false
            faction.bodyMaterial.emissive.setScalar(0)
            const wreck = view.wreck
            if (!wreck || wreck.crashed) {
                view.group.visible = view.shadow.visible = false
                return
            }
            const age = t - wreck.at
            if (t >= wreck.crashAt) {
                wreck.crashed = true
                view.group.visible = view.shadow.visible = false
                this.explode(wreck.crashX, wreck.crashY, 0, 1, faction.colour, t)
                this.scorch(wreck.crashX, wreck.crashY, 1.6, t)
                this.events.crashed(wreck.crashX, wreck.crashY, plane.faction, plane.player)
                return
            }
            wreck.heading += wreck.spin * 2.6 * dt
            wreck.speed *= Math.exp(-1.2 * dt)
            wreck.x += Math.cos(wreck.heading) * wreck.speed * dt
            wreck.y += Math.sin(wreck.heading) * wreck.speed * dt
            const k = age / WRECK_FALL
            const z = Math.max(0, wreck.from * (1 - k * k))
            const span = view.group.userData.span as number
            this.place(view.group, wreck.x, wreck.y, z, wreck.heading, span, Math.min(1.1, age * 2), wreck.spin * age * 9)
            view.group.visible = true
            view.prop.rotation.x += dt * 8
            this.compose(wreck.x, wreck.y, 0.04, wreck.heading, span * (0.7 + 0.3 * (1 - z / Math.max(0.1, wreck.from))), view.shadow.matrix)
            view.shadow.matrixWorldNeedsUpdate = true
            view.shadow.visible = true
            if (t >= wreck.smokeAt) {
                wreck.smokeAt = t + 0.03
                this.smoke(wreck.x, wreck.y, z + 0.1, 1, 0.4, 0.5, 0.8, SMOKE, t)
                this.smoke(wreck.x, wreck.y, z + 0.1, 1, 0.25, 0.4, 0.3, FIRE[1], t)
            }
        })
    }

    private updateTrails(dogfight: Dogfight, t: number) {
        const geometry = this.trails.geometry
        const position = geometry.getAttribute("position") as THREE.BufferAttribute
        const colour = geometry.getAttribute("color") as THREE.BufferAttribute
        let n = 0
        dogfight.planes.forEach((plane, id) => {
            const view = this.views[id]
            const trail = view.trail
            if (view.group.visible && (plane.alive || view.wreck)) {
                view.group.updateMatrixWorld()
                const e = view.group.matrixWorld.elements
                const tip = (side: number) => {
                    const lx = 0.08, ly = 0.5 * side, lz = -0.035
                    return [e[0] * lx + e[4] * ly + e[8] * lz + e[12], e[1] * lx + e[5] * ly + e[9] * lz + e[13], e[2] * lx + e[6] * ly + e[10] * lz + e[14]]
                }
                const [lx, ly, lz] = tip(1), [rx, ry, rz] = tip(-1)
                trail.push({t, lx, ly, lz, rx, ry, rz})
            }
            while (trail.length > 0 && (t - trail[0].t > TRAIL_SECONDS || trail.length > TRAIL_SAMPLES)) trail.shift()
            for (const side of [0, 1]) {
                let px = 0, py = 0, pz = 0, qx = 0, qy = 0, qz = 0, pa = 0
                for (let k = 0; k < trail.length; k++) {
                    if (n + 6 > position.count) break
                    const a = trail[k]
                    const b = trail[Math.min(trail.length - 1, k + 1)]
                    const c = trail[Math.max(0, k - 1)]
                    const x = side ? a.rx : a.lx, y = side ? a.ry : a.ly, z = side ? a.rz : a.lz
                    const dx = (side ? b.rx - c.rx : b.lx - c.lx), dy = (side ? b.ry - c.ry : b.ly - c.ly)
                    const d = Math.hypot(dx, dy) || 1
                    const age = (t - a.t) / TRAIL_SECONDS
                    const w = TRAIL_WIDTH * (1 - age * 0.5)
                    const alpha = 0.85 * Math.max(0, 1 - age) * Math.min(1, (trail.length - 1 - k) / 3)
                    const ux = x - dy / d * w, uy = y + dx / d * w, vx = x + dy / d * w, vy = y - dx / d * w
                    if (k > 0) {
                        position.setXYZ(n, px, py, pz)
                        position.setXYZ(n + 1, qx, qy, qz)
                        position.setXYZ(n + 2, ux, uy, z)
                        position.setXYZ(n + 3, ux, uy, z)
                        position.setXYZ(n + 4, qx, qy, qz)
                        position.setXYZ(n + 5, vx, vy, z)
                        for (const [v, al] of [[0, pa], [1, pa], [2, alpha], [3, alpha], [4, pa], [5, alpha]]) colour.setXYZW(n + v, 1, 1, 1, al)
                        n += 6
                    }
                    px = ux
                    py = uy
                    pz = z
                    qx = vx
                    qy = vy
                    qz = z
                    pa = alpha
                }
            }
        })
        position.needsUpdate = colour.needsUpdate = true
        geometry.setDrawRange(0, Math.max(0, n))
    }

    private updatePads(dogfight: Dogfight, t: number) {
        const me = dogfight.player
        dogfight.pads.forEach((pad, k) => {
            const spent = dogfight.clockOf(me) < me.padReady[k]
            const breath = 1 + 0.05 * Math.sin(t * 3 + k * 1.3)
            this.padMesh.setMatrixAt(k, this.compose(pad.x, pad.y, 0.05, 0, PAD_RADIUS * breath, this.tmp))
            this.padMesh.setColorAt(k, spent ? DIM : WHITE)
        })
        this.padMesh.count = dogfight.pads.length
        this.padMesh.instanceMatrix.needsUpdate = true
        if (this.padMesh.instanceColor) this.padMesh.instanceColor.needsUpdate = true
    }

    private updateForts(dogfight: Dogfight, t: number) {
        const counts = this.fortFlags.map(() => 0)
        const me = dogfight.player
        dogfight.forts.forEach((fort, k) => {
            const view = this.forts[k]
            const holder = dogfight.holderOf(fort)
            const colour = this.colourOf(holder)
            const age = t - view.takenAt
            const pop = age >= 0 && age < 0.45 ? 1 + 0.35 * Math.sin(Math.PI * age / 0.45) : 1
            const m = this.compose(fort.x, fort.y, 0, 0, (fort.capital ? FORT_CAPITAL : FORT_SIZE) * pop, this.m)
            this.fortStone.setMatrixAt(k, m)
            this.fortPaint.setMatrixAt(k, m)
            this.fortPaint.setColorAt(k, colour)
            this.tmp.makeRotationZ(fort.aim).multiply(this.local.makeRotationY(-0.75))
            this.tmp.setPosition(0, 0, FORT_TOP)
            this.fortGun.setMatrixAt(k, this.local.multiplyMatrices(m, this.tmp))
            this.fortGun.setColorAt(k, colour)
            const flags = this.fortFlags[holder - 1]
            if (flags) {
                this.tmp.makeRotationZ(0.15 * Math.sin(t * 2.2 + k))
                flags.setMatrixAt(counts[holder - 1]++, this.local.multiplyMatrices(m, this.tmp))
            }
            const range = view.range
            range.visible = dogfight.antiAirOn
            if (range.visible) {
                const enemy = holder !== me.faction
                const inside = enemy && me.alive && Math.hypot(me.x - fort.x, me.y - fort.y) < AA_RANGE
                range.material.color.copy(colour)
                range.material.opacity = enemy ? (inside ? 0.7 : 0.32) : 0.2
                this.compose(fort.x, fort.y, 0.06, 0, 1, range.matrix)
                range.matrixWorldNeedsUpdate = true
            }
        })
        const n = dogfight.forts.length
        for (const mesh of [this.fortStone, this.fortPaint, this.fortGun]) {
            mesh.count = n
            mesh.instanceMatrix.needsUpdate = true
            if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true
        }
        this.fortFlags.forEach((mesh, f) => {
            mesh.count = counts[f]
            mesh.instanceMatrix.needsUpdate = true
        })
    }

    private updateRacks(dogfight: Dogfight) {
        let n = 0
        dogfight.planes.forEach((plane, id) => {
            const view = this.views[id]
            if (!plane.alive || !view.group.visible) return
            const perSide = Math.ceil(dogfight.maxBombs / 2)
            const step = perSide > 1 ? Math.min(RACK_STEP, RACK_SPAN / (perSide - 1)) : 0
            for (let k = 0; k < plane.bombs && n < this.rackMesh.instanceMatrix.count; k++) {
                const side = k % 2 === 0 ? 1 : -1, row = Math.floor(k / 2)
                this.compose(RACK_X, side * (RACK_FROM + step * row), RACK_Z, 0, RACK_SCALE, this.tmp)
                const m = this.local.multiplyMatrices(view.group.matrix, this.tmp)
                this.rackMesh.setMatrixAt(n, m)
                this.rackOutline.setMatrixAt(n, m)
                n++
            }
        })
        this.rackMesh.count = this.rackOutline.count = n
        this.rackMesh.instanceMatrix.needsUpdate = this.rackOutline.instanceMatrix.needsUpdate = true
    }

    private updateBombs(dogfight: Dogfight, t: number) {
        let n = 0
        const altitude = this.altitude
        for (const bomb of dogfight.bombs) {
            if (n >= this.bombMesh.instanceMatrix.count) break
            const k = Math.min(1, (t - bomb.at) / (bomb.lands - bomb.at))
            const x = bomb.x0 + (bomb.x - bomb.x0) * k, y = bomb.y0 + (bomb.y - bomb.y0) * k
            const z = altitude * (1 - k * k) - 0.15
            const heading = Math.atan2(bomb.y - bomb.y0, bomb.x - bomb.x0)
            this.bombMesh.setMatrixAt(n, this.compose(x, y, Math.max(0.1, z), heading, 2, this.tmp, 0.25 + 1.1 * k))
            this.bombShadows.setMatrixAt(n, this.compose(x, y, 0.05, 0, 1, this.tmp, 0, 0, 0.6 + 0.6 * k, 0.6 + 0.6 * k, 1))
            n++
        }
        this.bombMesh.count = this.bombShadows.count = n
        this.bombMesh.instanceMatrix.needsUpdate = this.bombShadows.instanceMatrix.needsUpdate = true
    }

    private updateBullets(dogfight: Dogfight) {
        let n = 0
        const player = dogfight.player.faction
        for (const b of dogfight.bullets) {
            if (n >= this.bulletMesh.instanceMatrix.count) break
            const m = this.compose(b.x, b.y, this.altitude, Math.atan2(b.vy, b.vx), 1, this.tmp, 0, 0, 1.3, 1, 1)
            this.bulletMesh.setMatrixAt(n, m)
            this.bulletOutline.setMatrixAt(n, m)
            this.bulletMesh.setColorAt(n, b.owner === 0 ? GOLD : b.faction === player ? this.colourOf(b.faction) : LOSS)
            n++
        }
        this.bulletMesh.count = this.bulletOutline.count = n
        this.bulletMesh.instanceMatrix.needsUpdate = this.bulletOutline.instanceMatrix.needsUpdate = true
        if (this.bulletMesh.instanceColor) this.bulletMesh.instanceColor.needsUpdate = true
    }

    private updateShells(dogfight: Dogfight, t: number) {
        let n = 0
        const altitude = this.altitude
        for (const shell of dogfight.shells) {
            if (n >= this.shellMesh.instanceMatrix.count) break
            const k = (t - shell.at) / (shell.bursts - shell.at)
            const x = shell.x0 + (shell.x - shell.x0) * k, y = shell.y0 + (shell.y - shell.y0) * k
            const z = 0.8 + (altitude - 0.8) * k + 1.8 * k * (1 - k)
            this.shellMesh.setMatrixAt(n, this.compose(x, y, z, 0, 1, this.tmp))
            n++
            if (Math.random() < 0.5) this.smoke(x, y, z, 1, 0.06, 0.2, 0.4, "#C9C2B8", t)
        }
        this.shellMesh.count = n
        this.shellMesh.instanceMatrix.needsUpdate = true
    }

    private updateAim(dogfight: Dogfight, bombRadius: number, ahead: number) {
        const p = dogfight.player
        const on = p.alive && p.bombs > 0
        this.aim.visible = this.aimDot.visible = on
        if (!on) return
        const x = p.x + Math.cos(p.heading) * ahead, y = p.y + Math.sin(p.heading) * ahead
        const owner = dogfight.ownerAt(x, y)
        const takes = owner !== 0 && owner !== p.faction
        this.compose(x, y, 0.08, 0, bombRadius, this.aim.matrix)
        this.compose(x, y, 0.08, 0, 1, this.aimDot.matrix)
        this.aim.matrixWorldNeedsUpdate = this.aimDot.matrixWorldNeedsUpdate = true
        this.aim.material.color.copy(takes ? GOLD : CREAM)
        this.aim.material.opacity = takes ? 0.95 : 0.35
        this.aimDot.material.color.copy(takes ? GOLD : CREAM)
        this.aimDot.material.opacity = takes ? 0.95 : 0.35
    }

    private updateEffects(t: number, dt: number) {
        let n = 0
        this.debris = this.debris.filter((d) => t < d.until)
        for (const d of this.debris) {
            d.vz -= 19 * dt
            d.x += d.vx * dt
            d.y += d.vy * dt
            d.z += d.vz * dt
            if (d.z < 0.05) {
                d.z = 0.05
                d.vz *= -0.35
                d.vx *= 0.6
                d.vy *= 0.6
            }
            const k = (t - d.at) / (d.until - d.at)
            const size = d.size * (k < 0.75 ? 1 : 1 - (k - 0.75) / 0.25)
            this.debrisMesh.setMatrixAt(n, this.compose(d.x, d.y, d.z, (t - d.at) * d.spin, size, this.tmp, (t - d.at) * d.spin * 0.7))
            this.debrisMesh.setColorAt(n, d.colour)
            n++
        }
        this.debrisMesh.count = n
        this.debrisMesh.instanceMatrix.needsUpdate = true
        if (this.debrisMesh.instanceColor) this.debrisMesh.instanceColor.needsUpdate = true

        n = 0
        this.puffs = this.puffs.filter((p) => t < p.until)
        for (const p of this.puffs) {
            p.z += p.vz * dt
            const k = (t - p.at) / (p.until - p.at)
            const size = p.size * (k < 0.25 ? 0.4 + 2.4 * k : 1 - (k - 0.25) / 0.75 * 0.9)
            this.puffMesh.setMatrixAt(n, this.compose(p.x, p.y, p.z, p.at * 7, size, this.tmp, p.at * 3))
            this.puffMesh.setColorAt(n, p.colour)
            n++
        }
        this.puffMesh.count = n
        this.puffMesh.instanceMatrix.needsUpdate = true
        if (this.puffMesh.instanceColor) this.puffMesh.instanceColor.needsUpdate = true

        this.chips = this.chips.filter((c) => t < c.at + CHIP_SECONDS)
        const counts = this.factions.map(() => 0)
        const rise = this.tileSize * 1.2
        for (const c of this.chips) {
            if (t < c.at) continue
            const faction = this.factions[c.faction - 1]
            if (counts[c.faction - 1] >= faction.chips.instanceMatrix.count) continue
            const k = (t - c.at) / CHIP_SECONDS
            const z = rise * Math.sin(Math.PI * k)
            const flip = Math.PI * 2 * (k < 0.5 ? 2 * k * k : 1 - (-2 * k + 2) ** 2 / 2)
            const grow = k < 0.15 ? 0.5 + k / 0.15 * 0.5 : 1
            this.axis.set(c.ax, c.ay, 0)
            this.q.setFromAxisAngle(this.axis, flip)
            this.v.set(c.x, c.y, z + 0.1)
            this.s.setScalar(grow)
            faction.chips.setMatrixAt(counts[c.faction - 1]++, this.m.compose(this.v, this.q, this.s))
        }
        this.factions.forEach((f, k) => {
            f.chips.count = counts[k]
            f.chips.instanceMatrix.needsUpdate = true
        })

        n = 0
        this.flashes = this.flashes.filter((f) => t < f.until)
        for (const f of this.flashes) {
            const k = (t - f.at) / (f.until - f.at)
            this.flashMesh.setMatrixAt(n, this.compose(f.x, f.y, f.z, 0, f.size * (0.6 + 0.6 * k) * (1 - k ** 3), this.tmp))
            this.flashMesh.setColorAt(n, f.colour)
            n++
        }
        this.flashMesh.count = n
        this.flashMesh.instanceMatrix.needsUpdate = true
        if (this.flashMesh.instanceColor) this.flashMesh.instanceColor.needsUpdate = true
        for (const r of [...this.rings, ...this.spots, ...this.scorches]) {
            r.mesh.visible = t < r.until && t >= r.at
            if (!r.mesh.visible) continue
            const k = (t - r.at) / (r.until - r.at)
            this.compose(r.x, r.y, r.rise ? 0.07 : 0.05, 0, r.from + (r.to - r.from) * k, r.mesh.matrix)
            r.mesh.matrixWorldNeedsUpdate = true
            r.mesh.material.opacity = r.opacity * (r.rise ? 0.25 + 0.75 * k : 1 - k)
        }
    }

    colourOf(faction: number): THREE.Color {
        return this.factions[faction - 1]?.colour ?? GOLD
    }

    colourCss(faction: number): string {
        return `#${this.colourOf(faction).getHexString()}`
    }

    get colours(): THREE.Color[] {
        return this.factions.map((f) => f.colour)
    }
}

function chipGeometryOf(size: number): THREE.BufferGeometry {
    const r = size / Math.sqrt(3)
    return cylinder(r, r, size * 0.3, 6).rotateX(Math.PI / 2)
}

function trailMesh(): THREE.Mesh<THREE.BufferGeometry, THREE.MeshBasicMaterial> {
    const most = 4 * 2 * TRAIL_SAMPLES * 6
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute("position", new THREE.BufferAttribute(new Float32Array(most * 3), 3).setUsage(THREE.DynamicDrawUsage))
    geometry.setAttribute("color", new THREE.BufferAttribute(new Float32Array(most * 4), 4).setUsage(THREE.DynamicDrawUsage))
    geometry.setDrawRange(0, 0)
    const mesh = new THREE.Mesh(geometry, new THREE.MeshBasicMaterial({vertexColors: true, transparent: true, depthWrite: false, side: THREE.DoubleSide}))
    mesh.frustumCulled = false
    mesh.renderOrder = 4
    return mesh
}

const FORT_TOP = 0.98
const FORT_SIZE = 1.3
const FORT_CAPITAL = 1.85
const RACK_X = 0.33
const RACK_Z = -0.06
const RACK_FROM = 0.17
const RACK_SPAN = 0.3
const RACK_STEP = 0.12
const RACK_SCALE = 0.5

const X = new THREE.Vector3(1, 0, 0)
const Y = new THREE.Vector3(0, 1, 0)
const Z = new THREE.Vector3(0, 0, 1)

function smooth(from: number, to: number, x: number): number {
    const k = Math.max(0, Math.min(1, (x - from) / (to - from)))
    return k * k * (3 - 2 * k)
}

function coloured(geometry: THREE.BufferGeometry, colour: THREE.Color): THREE.BufferGeometry {
    const flat = geometry.index ? geometry.toNonIndexed() : geometry
    flat.deleteAttribute("uv")
    const count = flat.getAttribute("position").count
    const colours = new Float32Array(count * 3)
    for (let i = 0; i < count; i++) colour.toArray(colours, i * 3)
    flat.setAttribute("color", new THREE.BufferAttribute(colours, 3))
    return flat
}

function along(geometry: THREE.BufferGeometry): THREE.BufferGeometry {
    return geometry.rotateZ(-Math.PI / 2)
}

function bodyGeometry(main: THREE.Color): THREE.BufferGeometry {
    const dark = new THREE.Color("#262C3F")
    const parts = [
        coloured(along(cylinder(0.078, 0.045, 0.8, 8)).translate(0.04, 0, 0), main),
        coloured(along(cylinder(0.088, 0.09, 0.1, 8)).translate(0.47, 0, 0), dark),
        coloured(along(cone(0.045, 0.09, 8)).translate(0.56, 0, 0), CREAM),
        coloured(dome(0.075, 8, 4).scale(1.7, 1, 1.05).translate(0.12, 0, 0.045), NAVY.clone().lerp(new THREE.Color("#9BD3FF"), 0.45)),
        coloured(new THREE.BoxGeometry(0.27, 1, 0.04).translate(0.07, 0, -0.035), main),
        coloured(new THREE.BoxGeometry(0.14, 0.4, 0.03).translate(-0.34, 0, 0.005), main),
        coloured(new THREE.BoxGeometry(0.16, 0.024, 0.19).translate(-0.35, 0, 0.1), main),
        coloured(new THREE.BoxGeometry(0.03, 0.03, 0.08).translate(0.12, 0.17, -0.09), dark),
        coloured(new THREE.BoxGeometry(0.03, 0.03, 0.08).translate(0.12, -0.17, -0.09), dark),
        coloured(cylinder(0.035, 0.035, 0.03, 8).translate(0.12, 0.17, -0.13), dark),
        coloured(cylinder(0.035, 0.035, 0.03, 8).translate(0.12, -0.17, -0.13), dark),
    ]
    const body = merge(parts)
    body.computeVertexNormals()
    return body
}

function hullOf(body: THREE.BufferGeometry): THREE.BufferGeometry {
    const bare = new THREE.BufferGeometry()
    bare.setAttribute("position", body.getAttribute("position").clone())
    const hull = mergeVertices(bare, 1e-4)
    hull.computeVertexNormals()
    return hull
}

function bubbleMaterial(colour: THREE.Color): THREE.ShaderMaterial {
    return new THREE.ShaderMaterial({
        uniforms: {colour: {value: colour.clone()}, fade: {value: 1}, flash: {value: 0}},
        vertexShader: `
            varying vec3 vNormal;
            varying vec3 vView;
            void main() {
                vec4 mv = modelViewMatrix * vec4(position, 1.0);
                vNormal = normalize(normalMatrix * normal);
                vView = normalize(-mv.xyz);
                gl_Position = projectionMatrix * mv;
            }`,
        fragmentShader: `
            uniform vec3 colour;
            uniform float fade;
            uniform float flash;
            varying vec3 vNormal;
            varying vec3 vView;
            void main() {
                float rim = 1.0 - abs(dot(normalize(vNormal), normalize(vView)));
                float edge = smoothstep(0.82, 0.97, rim);
                vec3 c = mix(mix(colour, vec3(0.02, 0.03, 0.05), edge * 0.85), vec3(1.0), flash * 0.7);
                gl_FragColor = vec4(c, (0.1 + 0.55 * pow(rim, 2.2) + 0.3 * edge) * fade + flash * 0.35);
                #include <colorspace_fragment>
            }`,
        transparent: true,
        depthWrite: false,
    })
}

function outlineMaterial(): THREE.MeshBasicMaterial {
    const material = new THREE.MeshBasicMaterial({color: INK, side: THREE.BackSide})
    material.onBeforeCompile = (shader) => {
        shader.vertexShader = shader.vertexShader.replace("#include <begin_vertex>", "vec3 transformed = position + normal * 0.034;")
    }
    return material
}

function flagGeometry(): THREE.BufferGeometry {
    const quad = (corners: number[][], uvs: number[][], normal: number[]) => {
        const g = new THREE.BufferGeometry()
        const order = [0, 1, 2, 0, 2, 3]
        g.setAttribute("position", new THREE.Float32BufferAttribute(order.flatMap((i) => corners[i]), 3))
        g.setAttribute("uv", new THREE.Float32BufferAttribute(order.flatMap((i) => uvs[i]), 2))
        g.setAttribute("normal", new THREE.Float32BufferAttribute(order.flatMap(() => normal), 3))
        return g
    }
    const top = -0.035 + 0.021
    const wing = (from: number, to: number) => quad([[0.2, from, top], [-0.06, from, top], [-0.06, to, top], [0.2, to, top]], [[0, 1], [0, 0], [1, 0], [1, 1]], [0, 0, 1])
    const fin = (side: number) => quad(
        [[-0.27, side, 0.02], [-0.43, side, 0.02], [-0.43, side, 0.19], [-0.27, side, 0.19]],
        side > 0 ? [[1, 0], [0, 0], [0, 1], [1, 1]] : [[0, 0], [1, 0], [1, 1], [0, 1]], [0, Math.sign(side), 0])
    return merge([wing(0.47, 0.1), wing(-0.1, -0.47), fin(0.0135), fin(-0.0135)])
}

function bandedRing(inner: number, outer: number, line: number): THREE.BufferGeometry {
    const band = (a: number, b: number, colour: THREE.Color) => coloured(ring(a, b, 48), colour)
    const black = new THREE.Color(0, 0, 0)
    return merge([band(inner - line, inner, black), band(inner, outer, WHITE), band(outer, outer + line, black)])
}

function padGeometry(): THREE.BufferGeometry {
    const bolt = (grow: number, colour: THREE.Color, z: number) => {
        const p: [number, number][] = [[0.12, 0.5], [-0.22, -0.04], [-0.02, -0.04], [-0.12, -0.5], [0.24, 0.06], [0.03, 0.06]]
        return coloured(polygon(p.map(([x, y]) => [x * grow, y * grow])).translate(0, 0, z), colour)
    }
    return merge([
        coloured(ring(0.76, 0.81, 48), INK),
        coloured(ring(0.81, 0.91, 48), GOLD),
        coloured(ring(0.91, 0.96, 48), INK),
        bolt(1.25, INK, 0.004),
        bolt(1, GOLD, 0.008),
    ])
}

function propGeometry(): THREE.BufferGeometry {
    const dark = new THREE.Color("#1A1E2B")
    return merge([
        coloured(new THREE.BoxGeometry(0.02, 0.46, 0.05), dark),
        coloured(new THREE.BoxGeometry(0.02, 0.05, 0.46), dark),
    ])
}

const RACK_BOMB = new THREE.Color("#7C8CC4")

function bombGeometry(body: THREE.Color = NAVY): THREE.BufferGeometry {
    return merge([
        coloured(along(cylinder(0.11, 0.11, 0.3, 8)), body),
        coloured(along(dome(0.11, 8, 4)).translate(0.15, 0, 0), body),
        coloured(along(cone(0.11, 0.14, 8)).rotateZ(Math.PI).translate(-0.22, 0, 0), body),
        coloured(new THREE.BoxGeometry(0.1, 0.28, 0.02).translate(-0.27, 0, 0), INK),
        coloured(new THREE.BoxGeometry(0.1, 0.02, 0.28).translate(-0.27, 0, 0), INK),
    ])
}

function fortStoneGeometry(): THREE.BufferGeometry {
    const stone = new THREE.Color("#D9D2C5"), dark = new THREE.Color("#3A3F52"), pole = new THREE.Color("#262C3F")
    const up = (g: THREE.BufferGeometry, z: number) => g.rotateX(Math.PI / 2).translate(0, 0, z)
    const parts = [
        coloured(up(cylinder(0.62, 0.66, 0.14, 8), 0.07), dark),
        coloured(up(cylinder(0.4, 0.48, 0.66, 8), 0.47), stone),
        coloured(up(cylinder(0.5, 0.46, 0.1, 8), 0.85), stone),
        coloured(new THREE.BoxGeometry(0.04, 0.04, 0.95).translate(-0.3, 0.26, 1.3), pole),
    ]
    for (let k = 0; k < 8; k++) {
        const a = (k + 0.5) / 8 * Math.PI * 2
        parts.push(coloured(new THREE.BoxGeometry(0.16, 0.12, 0.13).rotateZ(a).translate(Math.cos(a) * 0.44, Math.sin(a) * 0.44, 0.96), stone))
    }
    return merge(parts)
}

function fortPaintGeometry(): THREE.BufferGeometry {
    const up = (g: THREE.BufferGeometry, z: number) => g.rotateX(Math.PI / 2).translate(0, 0, z)
    return merge([
        coloured(up(cylinder(0.47, 0.47, 0.16, 8), 0.62), WHITE),
        coloured(up(cylinder(0.4, 0.4, 0.04, 8), 0.92), WHITE),
    ])
}

function fortFlagGeometry(): THREE.BufferGeometry {
    return new THREE.PlaneGeometry(0.6, 0.4).rotateX(Math.PI / 2).translate(0, 0.26, 1.56)
}

function barrelGeometry(): THREE.BufferGeometry {
    const tube = coloured(along(cylinder(0.07, 0.09, 0.62, 6)).translate(0.33, 0, 0), WHITE)
    const mount = coloured(dome(0.2, 8, 4).rotateX(Math.PI / 2), new THREE.Color("#4A5068"))
    return merge([tube, mount])
}

function flagCanvas(flag: string, width: number, height: number): HTMLCanvasElement | undefined {
    const region = REGIONS[flag]
    const atlas = atlasImage()
    if (!region || !atlas) return undefined
    const canvas = document.createElement("canvas")
    canvas.width = width
    canvas.height = height
    canvas.getContext("2d", {willReadFrequently: true})!.drawImage(atlas, region.x, region.y, region.width, region.height, 0, 0, width, height)
    return canvas
}

let atlasLoaded: HTMLImageElement | undefined
void loadAtlas().then((image) => {
    atlasLoaded = image
})

function atlasImage(): HTMLImageElement | undefined {
    return atlasLoaded
}

function shadowTexture(): THREE.Texture {
    const size = 128
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = size
    const ctx = canvas.getContext("2d")!
    const unit = size / 1.25
    const draw = () => {
        ctx.beginPath()
        ctx.ellipse(0.04 * unit, 0, 0.44 * unit, 0.075 * unit, 0, 0, Math.PI * 2)
        ctx.fill()
        ctx.fillRect(-0.065 * unit, -0.5 * unit, 0.27 * unit, 1 * unit)
        ctx.fillRect(-0.41 * unit, -0.2 * unit, 0.14 * unit, 0.4 * unit)
    }
    ctx.fillStyle = "rgba(255,255,255,0.16)"
    for (let k = 0; k < 9; k++) {
        const a = k / 9 * Math.PI * 2
        ctx.setTransform(1, 0, 0, -1, size / 2 + Math.cos(a) * SHADOW_SOFTNESS * (k % 2 ? 0.5 : 1), size / 2 + Math.sin(a) * SHADOW_SOFTNESS * (k % 2 ? 0.5 : 1))
        draw()
    }
    ctx.fillStyle = "rgba(255,255,255,0.5)"
    ctx.setTransform(1, 0, 0, -1, size / 2, size / 2)
    draw()
    const texture = new THREE.CanvasTexture(canvas)
    texture.flipY = false
    return texture
}

function blobTexture(): THREE.Texture {
    const size = 64
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = size
    const ctx = canvas.getContext("2d")!
    const g = ctx.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2)
    g.addColorStop(0, "rgba(255,255,255,1)")
    g.addColorStop(0.5, "rgba(255,255,255,0.7)")
    g.addColorStop(1, "rgba(255,255,255,0)")
    ctx.fillStyle = g
    ctx.fillRect(0, 0, size, size)
    return new THREE.CanvasTexture(canvas)
}
