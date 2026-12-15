import * as THREE from "three"
import {regionOf} from "@clickplanet/globe/atlas.ts"
import {terrainColours} from "@clickplanet/globe/terrain.ts"
import {LAND} from "@clickplanet/globe/domain/terrain.ts"
import {STEPS, type Province} from "./province.ts"


const MOST = 6
const SHADE_JITTER = 0.04
const OUTSIDE_HAZE = 0.16
const BOX_EASE = 5
const FLAG_LEAST_WIDTH = 30
const BORDER_PIXELS = 3.5
const TRAIL_EDGE_PIXELS = 2

const vertexShader = /* glsl */ `
attribute vec4 cell;
attribute vec4 meta;
uniform sampler2D state;
varying vec2 vLocal;
varying vec2 vWorld;
varying vec2 vCentre;
varying float vKind;
varying float vShade;
varying float vInside;
varying float vWalls;
varying float vOwner;
varying float vTrail;
varying float vDepth;
varying vec2 vPoint;

void main() {
    vec2 world = cell.xy + position.xy;
    vec4 view = modelViewMatrix * vec4(world, 0.0, 1.0);
    gl_Position = projectionMatrix * view;
    vDepth = -view.z;
    vLocal = position.xy;
    vWorld = world;
    vCentre = cell.xy;
    vKind = cell.z;
    vShade = cell.w;
    vInside = meta.x;
    vWalls = meta.y;
    vPoint = meta.zw;
    vec2 s = texelFetch(state, ivec2(meta.zw + 0.5), 0).rg * 255.0;
    vOwner = s.r;
    vTrail = s.g;
}
`

const fragmentShader = /* glsl */ `
uniform vec3 terrainColours[12];
uniform vec3 haze;
uniform vec2 fog;
uniform vec3 colours[${MOST}];
uniform vec4 flagFrames[${MOST}];
uniform vec4 flagBoxes[${MOST}];
uniform float blinks[${MOST}];
uniform sampler2D atlas;
uniform sampler2D state;
uniform vec2 axes[3];
uniform float dpr;
uniform bool classic;
varying vec2 vLocal;
varying vec2 vWorld;
varying vec2 vCentre;
varying float vKind;
varying float vShade;
varying float vInside;
varying float vWalls;
varying float vOwner;
varying float vTrail;
varying float vDepth;
varying vec2 vPoint;

const int LAND_KINDS = ${LAND.length};
const ivec2 STEPS[6] = ivec2[6](${STEPS.map(([a, b]) => `ivec2(${b}, ${a})`).join(", ")});
const vec3 WALL = vec3(1.0, 0.96, 0.82);
const vec3 INK = vec3(0.02, 0.03, 0.05);

float luma(vec3 c) {
    return dot(c, vec3(0.299, 0.587, 0.114));
}

vec2 across(int k) {
    return texelFetch(state, ivec2(vPoint + 0.5) + STEPS[k], 0).rg * 255.0;
}

void main() {
    int kind = int(vKind + 0.5);
    vec3 c = terrainColours[kind];
    bool inside = vInside > 0.5;
    int owner = int(vOwner + 0.5);
    int trail = int(vTrail + 0.5);

    vec3 along = vec3(dot(vLocal, axes[0]), dot(vLocal, axes[1]), dot(vLocal, axes[2]));
    float inward[6];
    inward[0] = 0.5 - along.x;
    inward[1] = 0.5 - along.y;
    inward[2] = 0.5 - along.z;
    inward[3] = 0.5 + along.x;
    inward[4] = 0.5 + along.y;
    inward[5] = 0.5 + along.z;
    float d = max(abs(along.x), max(abs(along.y), abs(along.z)));
    float pixel = fwidth(d);
    float nearest = 0.5 - d;
    int walls = int(vWalls + 0.5);

    if (classic) {
        if (kind < LAND_KINDS) c *= 1.0 + ${SHADE_JITTER} * (2.0 * vShade - 1.0);
        if (!inside) c = mix(c, haze, ${OUTSIDE_HAZE});
        if (owner > 0) {
            vec4 box = flagBoxes[owner - 1];
            vec4 frame = flagFrames[owner - 1];
            vec2 uv = clamp((vCentre - box.xy) / (2.0 * box.zw) + 0.5, 0.004, 0.996);
            vec4 flag = texture2D(atlas, frame.xy + uv * frame.zw);
            c = mix(vec3(1.0), flag.rgb, flag.a);
            c = mix(c, vec3(1.0), 0.08);
        }
        if (trail > 0) {
            vec3 own = colours[trail - 1];
            float stripe = step(0.5, fract(dot(vWorld, vec2(0.7071, 0.7071)) * 2.4));
            vec3 paint = mix(own, mix(own, vec3(1.0), 0.5), stripe);
            c = mix(c, paint, 0.92);
            if (blinks[trail - 1] > 0.5) c = mix(c, vec3(1.0), 0.85);
        }
        c *= 1.0 - (owner > 0 ? 0.1 : 0.16) * (1.0 - smoothstep(0.5 * pixel, 1.6 * pixel, nearest));
    } else {
        c = mix(vec3(luma(c)), c, 0.6);
        c = mix(c, haze, inside ? 0.12 : 0.3);
        if (owner > 0) {
            vec3 own = colours[owner - 1];
            vec4 box = flagBoxes[owner - 1];
            vec4 frame = flagFrames[owner - 1];
            vec2 uv = clamp((vWorld - box.xy) / (2.0 * box.zw) + 0.5, 0.004, 0.996);
            vec4 flag = texture2D(atlas, frame.xy + uv * frame.zw);
            vec3 f = mix(vec3(1.0), flag.rgb, flag.a);
            f = mix(vec3(luma(f)), f, 0.5);
            f = mix(vec3(0.66), f, 0.5);
            c = mix(f, own, 0.32);
        } else {
            c *= 1.0 - 0.05 * (1.0 - smoothstep(0.5 * pixel, 1.6 * pixel, nearest));
        }

        float borderWidth = min(float(${BORDER_PIXELS}) * dpr * pixel, 0.3);
        float edgeWidth = min(float(${TRAIL_EDGE_PIXELS}) * dpr * pixel, 0.12);
        float reach = max(0.13, edgeWidth) + pixel;
        if (trail > 0) {
            vec3 own = colours[trail - 1];
            vec3 top = mix(own, vec3(1.0), 0.12);
            if (blinks[trail - 1] > 0.5) top = mix(top, vec3(1.0), 0.8);
            c = top;
            for (int k = 0; k < 6; k++) {
                if (inward[k] > reach) continue;
                vec2 n = across(k);
                if (int(n.g + 0.5) == trail) continue;
                vec2 dir = k < 3 ? axes[k] : -axes[k - 3];
                float south = clamp(-dir.y, 0.0, 1.0);
                float side = 1.0 - smoothstep(0.13 * south, 0.13 * south + pixel, inward[k]);
                c = mix(c, own * 0.55, side * step(0.01, south));
                float lit = (1.0 - smoothstep(0.06, 0.06 + pixel, inward[k])) * clamp(dir.y, 0.0, 1.0);
                c = mix(c, vec3(1.0), lit * 0.5);
                float ink = 1.0 - smoothstep(edgeWidth, edgeWidth + pixel, inward[k]);
                c = mix(c, INK, ink * 0.9);
            }
        } else if (owner > 0 && nearest < borderWidth + pixel) {
            vec3 own = colours[owner - 1];
            for (int k = 0; k < 6; k++) {
                if (inward[k] > borderWidth + pixel) continue;
                vec2 n = across(k);
                if (int(n.r + 0.5) == owner) continue;
                float line = 1.0 - smoothstep(borderWidth, borderWidth + pixel, inward[k]);
                c = mix(c, own, line);
                float ink = 1.0 - smoothstep(0.7 * dpr * pixel, 0.7 * dpr * pixel + pixel, inward[k]);
                c = mix(c, INK, ink * 0.6);
            }
        }
    }

    if (walls > 0) {
        int k = abs(along.x) >= abs(along.y) && abs(along.x) >= abs(along.z) ? 0 : (abs(along.y) >= abs(along.z) ? 1 : 2);
        float s = k == 0 ? along.x : (k == 1 ? along.y : along.z);
        if (s < 0.0) k += 3;
        if (((walls >> k) & 1) == 1) {
            float bandWidth = classic || owner == 0 ? 0.13 : 0.04;
            float band = 1.0 - smoothstep(bandWidth, bandWidth + pixel * 1.5, nearest);
            float ink = 1.0 - smoothstep(0.035, 0.035 + pixel * 1.5, nearest);
            c = mix(mix(c, WALL, band), INK, ink);
        }
    }

    gl_FragColor = vec4(mix(c, haze, smoothstep(fog.x, fog.y, vDepth)), 1.0);
}
`

export class GroundLayer {
    readonly mesh: THREE.Mesh
    readonly shown: Uint8Array
    private readonly data: Uint8Array
    private readonly texture: THREE.DataTexture
    private readonly material: THREE.ShaderMaterial
    private readonly boxes: THREE.Vector4[]
    private readonly targets: THREE.Vector4[]
    private readonly aspects: number[]
    private readonly atlasTexture: THREE.Texture
    private boxesStale = true

    constructor(private readonly province: Province, colours: string[], codes: string[], atlas: HTMLImageElement, haze: THREE.Color, private readonly classic: boolean) {
        const {ground, spanA, spanB} = province
        this.data = new Uint8Array(spanA * spanB * 2)
        this.texture = new THREE.DataTexture(this.data, spanB, spanA, THREE.RGFormat, THREE.UnsignedByteType)
        this.texture.needsUpdate = true
        this.shown = new Uint8Array(province.count)

        this.atlasTexture = new THREE.Texture(atlas)
        this.atlasTexture.colorSpace = THREE.NoColorSpace
        this.atlasTexture.generateMipmaps = false
        this.atlasTexture.minFilter = THREE.LinearFilter
        this.atlasTexture.needsUpdate = true

        const raw = (hex: string) => new THREE.Color().setStyle(hex, THREE.LinearSRGBColorSpace)
        const frames = Array.from({length: MOST}, () => new THREE.Vector4())
        this.aspects = []
        codes.forEach((code, i) => {
            const region = regionOf(code)
            const {width, height} = atlas
            frames[i].set((region.x + 0.5) / width, 1 - (region.y + region.height - 0.5) / height, (region.width - 1) / width, (region.height - 1) / height)
            this.aspects.push(region.width / region.height)
        })
        this.boxes = Array.from({length: MOST}, () => new THREE.Vector4(0, 0, 1, 1))
        this.targets = Array.from({length: MOST}, () => new THREE.Vector4(0, 0, 1, 1))
        const axes = [0, 1, 2].map((k) => new THREE.Vector2(Math.cos(province.latticeAngle + k * Math.PI / 3), Math.sin(province.latticeAngle + k * Math.PI / 3)))

        this.material = new THREE.ShaderMaterial({
            vertexShader,
            fragmentShader,
            uniforms: {
                state: {value: this.texture},
                terrainColours: {value: terrainColours()},
                haze: {value: haze.clone()},
                fog: {value: new THREE.Vector2(60, 140)},
                colours: {value: Array.from({length: MOST}, (_, i) => raw(colours[i] ?? "#FFFFFF"))},
                flagFrames: {value: frames},
                flagBoxes: {value: this.boxes},
                blinks: {value: new Array(MOST).fill(0)},
                atlas: {value: this.atlasTexture},
                axes: {value: axes},
                dpr: {value: 1},
                classic: {value: classic},
            },
        })

        const hexagon = new THREE.BufferGeometry()
        const corners: number[] = [0, 0, 0]
        const radius = 0.5 / Math.cos(Math.PI / 6) * 1.01
        for (let k = 0; k < 6; k++) {
            const a = province.latticeAngle + Math.PI / 6 + k * Math.PI / 3
            corners.push(Math.cos(a) * radius, Math.sin(a) * radius, 0)
        }
        hexagon.setAttribute("position", new THREE.Float32BufferAttribute(corners, 3))
        hexagon.setIndex([0, 1, 2, 0, 2, 3, 0, 3, 4, 0, 4, 5, 0, 5, 6, 0, 6, 1])
        const geometry = new THREE.InstancedBufferGeometry()
        geometry.index = hexagon.index
        geometry.setAttribute("position", hexagon.getAttribute("position"))
        const cell = new Float32Array(ground.count * 4)
        const meta = new Float32Array(ground.count * 4)
        for (let g = 0; g < ground.count; g++) {
            cell[g * 4] = ground.xs[g]
            cell[g * 4 + 1] = ground.ys[g]
            cell[g * 4 + 2] = ground.kinds[g]
            cell[g * 4 + 3] = shadeOf(Math.round(ground.xs[g] * 7) * 7919 + Math.round(ground.ys[g] * 7))
            meta[g * 4] = ground.tile[g] >= 0 ? 1 : 0
            meta[g * 4 + 1] = ground.walls[g]
            meta[g * 4 + 2] = ground.points[g] % spanB
            meta[g * 4 + 3] = Math.floor(ground.points[g] / spanB)
        }
        geometry.setAttribute("cell", new THREE.InstancedBufferAttribute(cell, 4))
        geometry.setAttribute("meta", new THREE.InstancedBufferAttribute(meta, 4))
        geometry.instanceCount = ground.count
        this.mesh = new THREE.Mesh(geometry, this.material)
        this.mesh.frustumCulled = false
    }

    setOwner(tile: number, owner: number) {
        if (this.shown[tile] === owner) return
        this.shown[tile] = owner
        this.data[this.province.pointOf[tile] * 2] = owner
        this.texture.needsUpdate = true
        this.boxesStale = true
    }

    setTrails(trailOf: Uint8Array) {
        let changed = false
        const pointOf = this.province.pointOf
        for (let i = 0; i < trailOf.length; i++) {
            const at = pointOf[i] * 2 + 1
            if (this.data[at] === trailOf[i]) continue
            this.data[at] = trailOf[i]
            changed = true
        }
        if (changed) this.texture.needsUpdate = true
    }

    setBlink(player: number, on: boolean) {
        (this.material.uniforms.blinks.value as number[])[player - 1] = on ? 1 : 0
    }

    setFog(near: number, far: number) {
        (this.material.uniforms.fog.value as THREE.Vector2).set(near, far)
    }

    setPixelRatio(dpr: number) {
        this.material.uniforms.dpr.value = dpr
    }

    update(elapsed: number) {
        if (this.boxesStale) {
            this.boxesStale = false
            this.measureBoxes()
        }
        const k = Math.min(1, elapsed * BOX_EASE)
        this.boxes.forEach((box, i) => box.lerp(this.targets[i], k))
    }

    dispose() {
        this.mesh.geometry.dispose()
        this.material.dispose()
        this.texture.dispose()
        this.atlasTexture.dispose()
    }

    private measureBoxes() {
        const low = this.aspects.map(() => [Infinity, Infinity])
        const high = this.aspects.map(() => [-Infinity, -Infinity])
        const {xs, ys} = this.province
        for (let i = 0; i < this.shown.length; i++) {
            const owner = this.shown[i]
            if (owner === 0) continue
            const lo = low[owner - 1], hi = high[owner - 1]
            lo[0] = Math.min(lo[0], xs[i])
            lo[1] = Math.min(lo[1], ys[i])
            hi[0] = Math.max(hi[0], xs[i])
            hi[1] = Math.max(hi[1], ys[i])
        }
        this.aspects.forEach((aspect, i) => {
            if (low[i][0] === Infinity) return
            let halfW = (high[i][0] - low[i][0]) / 2 + 0.6
            const halfH = (high[i][1] - low[i][1]) / 2 + 0.6
            if (!this.classic) halfW = Math.max(halfW, FLAG_LEAST_WIDTH / 2)
            const halfV = Math.max(halfH, halfW / aspect)
            const target = this.targets[i]
            const fresh = this.boxes[i].z === 1 && this.boxes[i].w === 1 && this.boxes[i].x === 0
            target.set((low[i][0] + high[i][0]) / 2, (low[i][1] + high[i][1]) / 2, halfV * aspect, halfV)
            if (fresh) this.boxes[i].copy(target)
        })
    }
}

function shadeOf(id: number): number {
    let h = (Math.imul(id >>> 0, 747796405) + 2891336453) >>> 0
    h = Math.imul(((h >>> ((h >>> 28) + 4)) ^ h) >>> 0, 277803737) >>> 0
    return (((h >>> 22) ^ h) >>> 0) / 4294967295
}
