import * as THREE from "three"
import {mergeVertices} from "three/addons/utils/BufferGeometryUtils.js"
import {regionOf} from "@clickplanet/globe/atlas.ts"
import {box, cone, cylinder, merge, octahedron, ring} from "../plane/shapes.ts"
import type {Province} from "./province.ts"
import type {Player} from "./sim.ts"


const PLANE_SIZE = 1.8
export const PLANE_LENGTH = PLANE_SIZE * 1.21
const TRAIL_HEIGHT = 0.05
const MOST_POPS = 6000
const MOST_DEBRIS = 900
const MOST_SPRAY = 600
const SPRAY_RATE = 70
const POP_SECONDS = 0.42
const POP_HEIGHT = 0.6
const GRAVITY = 22
const OUTLINE_PIXELS = 2
const RING_RADIUS = 1.5
const LIGHT = new THREE.Vector3(-0.35, -0.5, 1).normalize()
const SHADOW_SLANT = {x: -0.12, y: -0.18}

type Pop = {tile: number, start: number, colour: THREE.Color, height: number}
type Piece = {x: number, y: number, h: number, vx: number, vy: number, vh: number, spin: number, size: number, life: number, colour: THREE.Color}
type Drop = {x: number, y: number, h: number, vx: number, vy: number, vh: number, life: number, colour: THREE.Color}
type Ring = {mesh: THREE.Mesh, start: number, length: number, reach: number}

type PlaneLook = {
    group: THREE.Group
    prop: THREE.Mesh
    shadow: THREE.Mesh
    ring: THREE.Mesh
    colour: string
    human: boolean
    paint: THREE.Color
    spraying: number
    lastHeading: number
    bank: number
    dropAt: number
}

export class Stage {
    readonly scene = new THREE.Scene()
    private readonly root = new THREE.Group()
    private readonly planes: PlaneLook[] = []
    private readonly pops: Pop[] = []
    private readonly popMesh: THREE.InstancedMesh
    private readonly pieces: Piece[] = []
    private readonly debrisMesh: THREE.InstancedMesh
    private readonly drops: Drop[] = []
    private readonly sprayMesh: THREE.InstancedMesh
    private readonly rings: Ring[] = []
    private readonly light: THREE.DirectionalLight
    private readonly matrix = new THREE.Matrix4()
    private readonly quaternion = new THREE.Quaternion()
    private readonly scale = new THREE.Vector3()
    private readonly rotation = new THREE.Euler()
    private readonly white = new THREE.Color("#FFFFFF")
    private readonly ringGeometry = ring(0.86, 1, 48)
    private readonly outline = {value: 0.05}

    constructor(
        private readonly province: Province,
        colours: string[],
        codes: string[],
        atlas: THREE.Texture,
        private readonly flyHeight: number,
    ) {
        this.scene.add(this.root)
        const hemisphere = new THREE.HemisphereLight("#FFFFFF", "#3A4060", 1.7)
        hemisphere.position.set(0, 0, 1)
        this.root.add(hemisphere)
        this.light = new THREE.DirectionalLight("#FFF4E0", 2.2)
        this.root.add(this.light, this.light.target)
        this.placeLight()

        const shadowTexture = softDisc()
        const ringTexture = inkedRing()
        codes.forEach((code, i) => this.planes.push(this.planeLook(code, colours[i], atlas, shadowTexture, ringTexture)))

        const hex = cylinder(0.56, 0.56, 1, 6)
        hex.translate(0, 0.5, 0)
        hex.rotateX(Math.PI / 2)
        hex.rotateZ(province.latticeAngle)
        this.popMesh = new THREE.InstancedMesh(hex, new THREE.MeshLambertMaterial({flatShading: true}), MOST_POPS)
        this.popMesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
        this.popMesh.setColorAt(0, this.white)
        this.popMesh.count = 0
        this.popMesh.frustumCulled = false
        this.root.add(this.popMesh)

        const piece = box(1, 1, 1)
        this.debrisMesh = new THREE.InstancedMesh(piece, new THREE.MeshLambertMaterial({flatShading: true}), MOST_DEBRIS)
        this.debrisMesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
        this.debrisMesh.setColorAt(0, this.white)
        this.debrisMesh.count = 0
        this.debrisMesh.frustumCulled = false
        this.root.add(this.debrisMesh)

        const drop = octahedron(0.5)
        this.sprayMesh = new THREE.InstancedMesh(drop, new THREE.MeshBasicMaterial(), MOST_SPRAY)
        this.sprayMesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage)
        this.sprayMesh.setColorAt(0, this.white)
        this.sprayMesh.count = 0
        this.sprayMesh.frustumCulled = false
        this.root.add(this.sprayMesh)
    }

    dispose() {
        this.scene.remove(this.root)
        this.root.traverse((object) => {
            const {geometry, material} = object as Partial<THREE.Mesh>
            geometry?.dispose()
            for (const one of Array.isArray(material) ? material : material ? [material] : []) one.dispose()
        })
        this.ringGeometry.dispose()
    }

    pop(tile: number, colour: string, now: number, height = POP_HEIGHT) {
        if (this.pops.length >= MOST_POPS) return
        this.pops.push({tile, start: now, colour: new THREE.Color(colour), height})
    }

    burst(x: number, y: number, colour: string, path: number[]) {
        const body = new THREE.Color(colour)
        const dark = new THREE.Color("#1A1F2E")
        for (let i = 0; i < 34; i++) {
            const angle = Math.random() * Math.PI * 2
            const v = 2 + Math.random() * 5
            this.piece(x, y, this.flyHeight, Math.cos(angle) * v, Math.sin(angle) * v, 3 + Math.random() * 7, i % 5 === 0 ? this.white : i % 7 === 0 ? dark : body, 0.12 + Math.random() * 0.16)
        }
        for (let k = 0; k < path.length; k += 4) {
            for (let j = 0; j < 2; j++) {
                const angle = Math.random() * Math.PI * 2
                const v = 0.5 + Math.random() * 1.8
                this.piece(path[k], path[k + 1], TRAIL_HEIGHT, Math.cos(angle) * v, Math.sin(angle) * v, 2 + Math.random() * 5, body, 0.1 + Math.random() * 0.12)
            }
        }
    }

    ring(x: number, y: number, colour: string, reach: number, length: number, now: number) {
        const material = new THREE.MeshBasicMaterial({color: colour, transparent: true, depthWrite: false, side: THREE.DoubleSide})
        const mesh = new THREE.Mesh(this.ringGeometry, material)
        mesh.matrixAutoUpdate = false
        mesh.userData = {x, y}
        mesh.renderOrder = 2
        this.root.add(mesh)
        this.rings.push({mesh, start: now, length, reach})
    }

    update(players: Player[], now: number, elapsed: number) {
        players.forEach((p, i) => this.updatePlane(p, this.planes[i], now, elapsed))
        this.updatePops(now)
        this.updateDebris(elapsed)
        this.updateSpray(elapsed)
        this.updateRings(now)
    }

    setScale(tilesPerPixel: number) {
        this.outline.value = OUTLINE_PIXELS * tilesPerPixel / PLANE_SIZE
    }

    respawn(index: number, now: number) {
        this.planes[index].dropAt = now
    }

    private placeLight() {
        const p = this.province
        const cx = (p.minX + p.maxX) / 2, cy = (p.minY + p.maxY) / 2
        this.light.target.position.set(cx, cy, 0)
        this.light.position.set(cx + LIGHT.x * 40, cy + LIGHT.y * 40, LIGHT.z * 40)
    }

    private planeLook(code: string, colour: string, atlas: THREE.Texture, shadowTexture: THREE.Texture, ringTexture: THREE.Texture): PlaneLook {
        const group = new THREE.Group()
        group.matrixAutoUpdate = false
        const geometry = planeGeometry(colour)
        const body = new THREE.Mesh(geometry, new THREE.MeshLambertMaterial({vertexColors: true, flatShading: true}))
        group.add(body)
        group.add(outlineOf(geometry, this.outline))
        const flag = new THREE.Mesh(flagGeometry(code, atlas), new THREE.MeshBasicMaterial({map: atlas}))
        group.add(flag)
        const prop = new THREE.Mesh(box(0.025, 0.62, 0.06), new THREE.MeshLambertMaterial({color: "#20242F"}))
        prop.position.set(0.66, 0, 0)
        group.add(prop)
        this.root.add(group)

        const shadow = new THREE.Mesh(new THREE.PlaneGeometry(1.5, 1.5), new THREE.MeshBasicMaterial({
            map: shadowTexture, transparent: true, depthWrite: false, opacity: 0.55, color: "#000000",
        }))
        shadow.matrixAutoUpdate = false
        shadow.renderOrder = 1
        this.root.add(shadow)
        const ring = new THREE.Mesh(new THREE.PlaneGeometry(RING_RADIUS * 2, RING_RADIUS * 2), new THREE.MeshBasicMaterial({
            map: ringTexture, transparent: true, depthWrite: false, color: colour,
        }))
        ring.matrixAutoUpdate = false
        ring.renderOrder = 1
        this.root.add(ring)
        const paint = new THREE.Color(colour).lerp(this.white, 0.25)
        return {group, prop, shadow, ring, colour, human: false, paint, spraying: 0, lastHeading: 0, bank: 0, dropAt: -10}
    }

    private updatePlane(p: Player, look: PlaneLook, now: number, elapsed: number) {
        const shown = p.alive
        look.group.visible = shown
        look.shadow.visible = shown
        look.ring.visible = shown
        if (!shown) return
        if (look.human !== p.human) {
            look.human = p.human
            ;(look.ring.material as THREE.MeshBasicMaterial).color.set(p.human ? "#FFFFFF" : look.colour)
        }
        const turn = elapsed > 0 ? wrapAngle(p.heading - look.lastHeading) / elapsed : 0
        look.lastHeading = p.heading
        look.bank += (Math.max(-0.75, Math.min(0.75, turn * 0.16)) - look.bank) * Math.min(1, elapsed * 10)
        const drop = Math.max(0, 1 - (now - look.dropAt) / 0.45)
        const h = this.flyHeight + Math.sin(now * 3.1 + p.index) * 0.08 + drop * drop * 14

        this.rotation.set(-look.bank, 0, p.heading, "ZYX")
        this.quaternion.setFromEuler(this.rotation)
        this.matrix.makeRotationFromQuaternion(this.quaternion)
        const size = PLANE_SIZE * (p.human ? 1.1 : 1)
        this.matrix.scale(this.scale.setScalar(size))
        this.matrix.setPosition(p.x, p.y, h)
        look.group.matrix.copy(this.matrix)
        look.group.matrixWorldNeedsUpdate = true
        look.prop.rotation.x += elapsed * 40

        const sx = p.x + SHADOW_SLANT.x * h, sy = p.y + SHADOW_SLANT.y * h
        this.matrix.makeRotationZ(p.heading)
        this.matrix.scale(this.scale.setScalar(size * (1 + drop + h * 0.04)))
        this.matrix.setPosition(sx, sy, 0.03)
        look.shadow.matrix.copy(this.matrix)
        ;(look.shadow.material as THREE.MeshBasicMaterial).opacity = 0.5 * (1 - drop * 0.8)
        this.matrix.makeScale(1 + drop * 2, 1 + drop * 2, 1)
        this.matrix.setPosition(p.x, p.y, 0.06)
        look.ring.matrix.copy(this.matrix)
        ;(look.ring.material as THREE.MeshBasicMaterial).opacity = 1 - drop

        if (p.trail.length > 0 && drop === 0) {
            look.spraying += elapsed * SPRAY_RATE
            const back = size * 0.35
            for (; look.spraying >= 1; look.spraying--) {
                const side = (Math.random() - 0.5) * size * 0.9
                const cos = Math.cos(p.heading), sin = Math.sin(p.heading)
                const fall = h / (0.16 + Math.random() * 0.08)
                this.spray(p.x - cos * back - sin * side, p.y - sin * back + cos * side, h * 0.85,
                    -cos * 2 + (Math.random() - 0.5) * 2, -sin * 2 + (Math.random() - 0.5) * 2, -fall, look.paint)
            }
        } else {
            look.spraying = 0
        }
    }

    private spray(x: number, y: number, h: number, vx: number, vy: number, vh: number, colour: THREE.Color) {
        if (this.drops.length >= MOST_SPRAY) return
        this.drops.push({x, y, h, vx, vy, vh, life: 0.45, colour})
    }

    private updateSpray(elapsed: number) {
        let n = 0, kept = 0
        for (const drop of this.drops) {
            drop.life -= elapsed
            if (drop.life <= 0) continue
            this.drops[kept++] = drop
            drop.x += drop.vx * elapsed
            drop.y += drop.vy * elapsed
            drop.h = Math.max(TRAIL_HEIGHT, drop.h + drop.vh * elapsed)
            const landed = drop.h <= TRAIL_HEIGHT
            if (landed) {
                drop.vx *= 0.8
                drop.vy *= 0.8
                drop.life = Math.min(drop.life, 0.12)
            }
            const s = landed ? 0.35 * Math.min(1, drop.life / 0.12) : 0.16
            this.matrix.makeScale(s, s, landed ? 0.05 : s * 1.6)
            this.matrix.setPosition(drop.x, drop.y, drop.h)
            this.sprayMesh.setMatrixAt(n, this.matrix)
            this.sprayMesh.setColorAt(n, drop.colour)
            n++
        }
        this.drops.length = kept
        this.sprayMesh.count = n
        this.sprayMesh.instanceMatrix.needsUpdate = true
        if (this.sprayMesh.instanceColor) this.sprayMesh.instanceColor.needsUpdate = true
    }

    private updatePops(now: number) {
        let kept = 0
        for (const pop of this.pops) if (now - pop.start < POP_SECONDS) this.pops[kept++] = pop
        this.pops.length = kept
        let n = 0
        const p = this.province
        for (const pop of this.pops) {
            const k = (now - pop.start) / POP_SECONDS
            if (k < 0) continue
            const rise = k < 0.35 ? easeOutBack(k / 0.35) : 1 - easeInCubic((k - 0.35) / 0.65)
            const height = Math.max(0.02, pop.height * rise)
            const x = p.xs[pop.tile], y = p.ys[pop.tile]
            const width = 0.82 + 0.12 * Math.min(1, rise)
            this.matrix.makeScale(width, width, height)
            this.matrix.setPosition(x, y, 0)
            this.popMesh.setMatrixAt(n, this.matrix)
            this.popMesh.setColorAt(n, pop.colour)
            n++
        }
        this.popMesh.count = n
        this.popMesh.instanceMatrix.needsUpdate = true
        if (this.popMesh.instanceColor) this.popMesh.instanceColor.needsUpdate = true
    }

    private piece(x: number, y: number, h: number, vx: number, vy: number, vh: number, colour: THREE.Color, size: number) {
        if (this.pieces.length >= MOST_DEBRIS) return
        this.pieces.push({x, y, h, vx, vy, vh, spin: Math.random() * 6, size, life: 0.7 + Math.random() * 0.6, colour})
    }

    private updateDebris(elapsed: number) {
        let n = 0
        let kept = 0
        for (const piece of this.pieces) {
            piece.life -= elapsed
            if (piece.life <= 0) continue
            this.pieces[kept++] = piece
            piece.vh -= GRAVITY * elapsed
            piece.x += piece.vx * elapsed
            piece.y += piece.vy * elapsed
            piece.h += piece.vh * elapsed
            if (piece.h < piece.size / 2) {
                piece.h = piece.size / 2
                piece.vh = Math.abs(piece.vh) * 0.35
                piece.vx *= 0.6
                piece.vy *= 0.6
            }
            piece.spin += elapsed * 9
            this.rotation.set(piece.spin, piece.spin * 0.7, 0)
            this.matrix.makeRotationFromEuler(this.rotation)
            const s = piece.size * Math.min(1, piece.life / 0.3)
            this.matrix.scale(this.scale.setScalar(s))
            this.matrix.setPosition(piece.x, piece.y, piece.h)
            this.debrisMesh.setMatrixAt(n, this.matrix)
            this.debrisMesh.setColorAt(n, piece.colour)
            n++
        }
        this.pieces.length = kept
        this.debrisMesh.count = n
        this.debrisMesh.instanceMatrix.needsUpdate = true
        if (this.debrisMesh.instanceColor) this.debrisMesh.instanceColor.needsUpdate = true
    }

    private updateRings(now: number) {
        for (let i = this.rings.length - 1; i >= 0; i--) {
            const ring = this.rings[i]
            const k = (now - ring.start) / ring.length
            if (k >= 1) {
                this.root.remove(ring.mesh)
                ;(ring.mesh.material as THREE.Material).dispose()
                this.rings.splice(i, 1)
                continue
            }
            const {x, y} = ring.mesh.userData as {x: number, y: number}
            const r = Math.max(0.01, ring.reach * easeOutCubic(k))
            ring.mesh.matrix.makeScale(r, r, r)
            ring.mesh.matrix.setPosition(x, y, 0.08)
            ring.mesh.matrixWorldNeedsUpdate = true
            ;(ring.mesh.material as THREE.MeshBasicMaterial).opacity = 1 - k
        }
    }
}

function planeGeometry(colour: string): THREE.BufferGeometry {
    const body = new THREE.Color(colour)
    const darker = body.clone().multiplyScalar(0.72)
    const glass = new THREE.Color("#DDEBFF")
    const parts: [THREE.BufferGeometry, THREE.Color][] = []
    const fuselage = cylinder(0.11, 0.06, 1.0, 6)
    fuselage.rotateZ(-Math.PI / 2)
    fuselage.rotateX(Math.PI / 6)
    parts.push([fuselage, body])
    const nose = cone(0.11, 0.2, 6)
    nose.rotateZ(-Math.PI / 2)
    nose.rotateX(Math.PI / 6)
    nose.translate(0.6, 0, 0)
    parts.push([nose, darker])
    const wing = box(0.34, 1.36, 0.05)
    wing.translate(0.08, 0, -0.02)
    parts.push([wing, body])
    const tail = box(0.18, 0.52, 0.04)
    tail.translate(-0.42, 0, 0.03)
    parts.push([tail, darker])
    const fin = box(0.22, 0.04, 0.28)
    fin.translate(-0.42, 0, 0.16)
    parts.push([fin, body])
    const cockpit = box(0.2, 0.12, 0.09)
    cockpit.translate(0.24, 0, 0.1)
    parts.push([cockpit, glass])
    const coloured = parts.map(([geometry, colour]) => {
        const g = geometry.index ? geometry.toNonIndexed() : geometry
        const colours = new Float32Array(g.getAttribute("position").count * 3)
        for (let i = 0; i < colours.length; i += 3) colour.toArray(colours, i)
        g.setAttribute("color", new THREE.BufferAttribute(colours, 3))
        g.deleteAttribute("uv")
        return g
    })
    return merge(coloured)
}

function flagGeometry(code: string, atlas: THREE.Texture): THREE.BufferGeometry {
    const region = regionOf(code)
    const image = atlas.image as {width: number, height: number}
    const span = 0.9
    const chord = Math.min(0.32, span * region.height / region.width)
    const geometry = new THREE.PlaneGeometry(span, chord)
    geometry.rotateZ(-Math.PI / 2)
    geometry.translate(0.08, 0, 0.012)
    const uv = geometry.getAttribute("uv") as THREE.BufferAttribute
    const u0 = region.x / image.width, u1 = (region.x + region.width) / image.width
    const v0 = 1 - (region.y + region.height) / image.height, v1 = 1 - region.y / image.height
    for (let i = 0; i < uv.count; i++) {
        uv.setXY(i, u0 + uv.getX(i) * (u1 - u0), v0 + uv.getY(i) * (v1 - v0))
    }
    return geometry
}

function outlineOf(geometry: THREE.BufferGeometry, width: {value: number}): THREE.Mesh {
    const shell = geometry.clone()
    shell.deleteAttribute("color")
    shell.deleteAttribute("normal")
    const merged = mergeVertices(shell, 1e-3)
    merged.computeVertexNormals()
    const material = new THREE.ShaderMaterial({
        side: THREE.BackSide,
        uniforms: {width},
        vertexShader: `uniform float width; void main() { gl_Position = projectionMatrix * modelViewMatrix * vec4(position + normal * width, 1.0); }`,
        fragmentShader: `void main() { gl_FragColor = vec4(0.02, 0.03, 0.05, 1.0); }`,
    })
    return new THREE.Mesh(merged, material)
}

function inkedRing(): THREE.Texture {
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = 128
    const context = canvas.getContext("2d")!
    context.lineWidth = 18
    context.strokeStyle = "rgba(5,7,13,0.9)"
    context.beginPath()
    context.arc(64, 64, 52, 0, Math.PI * 2)
    context.stroke()
    context.lineWidth = 10
    context.strokeStyle = "#FFFFFF"
    context.beginPath()
    context.arc(64, 64, 52, 0, Math.PI * 2)
    context.stroke()
    const texture = new THREE.CanvasTexture(canvas)
    texture.colorSpace = THREE.SRGBColorSpace
    return texture
}

function softDisc(): THREE.Texture {
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = 64
    const context = canvas.getContext("2d")!
    const gradient = context.createRadialGradient(32, 32, 4, 32, 32, 32)
    gradient.addColorStop(0, "rgba(255,255,255,1)")
    gradient.addColorStop(0.5, "rgba(255,255,255,0.6)")
    gradient.addColorStop(1, "rgba(255,255,255,0)")
    context.fillStyle = gradient
    context.fillRect(0, 0, 64, 64)
    const texture = new THREE.CanvasTexture(canvas)
    return texture
}

function wrapAngle(angle: number): number {
    return Math.atan2(Math.sin(angle), Math.cos(angle))
}

function easeOutBack(k: number): number {
    const c = 1.9
    return 1 + (c + 1) * Math.pow(k - 1, 3) + c * Math.pow(k - 1, 2)
}

function easeInCubic(k: number): number {
    return k * k * k
}

function easeOutCubic(k: number): number {
    return 1 - Math.pow(1 - k, 3)
}
