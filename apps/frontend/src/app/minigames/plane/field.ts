import * as THREE from "three"
import atlasRegions from "@flag-atlas/atlas.json"
import {OPEN_SEA_COLOUR, terrainColours} from "@clickplanet/globe/terrain.ts"
import type {Province} from "./province.ts"
import type {FlagFrame} from "./flagFrames.ts"

const REGIONS: Record<string, {x: number, y: number, width: number, height: number} | undefined> = atlasRegions

const BORDER_PX = 3.5
const FIELD_OF_VIEW = 50
const FLAT_DISTANCE = 400

export type Framing = {
    x: number
    y: number
    z: number
    ax: number
    ay: number
    width: number
    tilt: number
}

export class Field {
    readonly renderer: THREE.WebGLRenderer
    readonly scene = new THREE.Scene()
    readonly perspective = new THREE.PerspectiveCamera(FIELD_OF_VIEW, 1, 0.5, 3000)
    readonly orthographic = new THREE.OrthographicCamera(-1, 1, 1, -1, 1, FLAT_DISTANCE * 3)
    camera: THREE.Camera = this.perspective
    flat = false
    private ground: THREE.Mesh<THREE.PlaneGeometry, THREE.ShaderMaterial> | undefined
    private data: THREE.DataTexture | undefined
    private readonly uniforms = groundUniforms()
    private readonly basis = new THREE.Matrix4()
    private readonly right = new THREE.Vector3()
    private readonly up = new THREE.Vector3()
    private readonly back = new THREE.Vector3()
    private readonly v = new THREE.Vector3()
    private width = 0
    private height = 0

    constructor(private readonly container: HTMLElement, atlas: HTMLImageElement) {
        this.renderer = new THREE.WebGLRenderer({antialias: true, powerPreference: "high-performance"})
        this.renderer.setClearColor(OPEN_SEA_COLOUR)
        container.appendChild(this.renderer.domElement)
        const texture = new THREE.Texture(atlas)
        texture.needsUpdate = true
        texture.anisotropy = 4
        this.uniforms.atlas.value = texture
        this.uniforms.atlasSize.value.set(atlas.width, atlas.height)
        this.resize()
    }

    get canvas(): HTMLCanvasElement {
        return this.renderer.domElement
    }

    setMap(province: Province, flags: string[], colours: THREE.Color[]) {
        if (this.ground) {
            this.scene.remove(this.ground)
            this.ground.geometry.dispose()
            this.ground.material.dispose()
            this.data?.dispose()
        }
        const {cols, rows} = province
        const bytes = new Uint8Array(cols * rows * 4)
        for (let at = 0; at < cols * rows; at++) {
            bytes[at * 4] = province.kind[at]
            bytes[at * 4 + 2] = province.tileOf[at] >= 0 ? 255 : 0
            bytes[at * 4 + 3] = shadeOf(at)
        }
        this.data = new THREE.DataTexture(bytes, cols, rows, THREE.RGBAFormat, THREE.UnsignedByteType)
        this.data.needsUpdate = true
        const u = this.uniforms
        u.data.value = this.data
        u.grid.value.set(cols, rows)
        u.origin.value.set(province.x0, province.y0)
        u.spacing.value.set(province.s, province.h)
        this.setFlags(flags, colours)
        const width = (cols + 1) * province.s, height = (rows + 1) * province.h
        const geometry = new THREE.PlaneGeometry(width, height).translate(province.x0 + width / 2 - province.s, province.y0 + height / 2 - province.h, 0)
        const material = new THREE.ShaderMaterial({uniforms: u, vertexShader: VERTEX, fragmentShader: FRAGMENT, glslVersion: THREE.GLSL3})
        this.ground = new THREE.Mesh(geometry, material)
        this.ground.renderOrder = -1
        this.scene.add(this.ground)
    }

    setFlags(flags: string[], colours: THREE.Color[]) {
        const u = this.uniforms
        const size = u.atlasSize.value
        flags.forEach((flag, k) => {
            const r = REGIONS[flag]
            if (r) u.flagRects.value[k + 1].set(r.x / size.x, 1 - (r.y + r.height) / size.y, r.width / size.x, r.height / size.y)
            const c = colours[k] ?? new THREE.Color(1, 1, 1)
            const rgb = c.getRGB({r: 0, g: 0, b: 0}, THREE.SRGBColorSpace)
            u.colours.value[k + 1].setRGB(rgb.r, rgb.g, rgb.b, THREE.LinearSRGBColorSpace)
        })
    }

    setFlagFrames(frames: FlagFrame[]) {
        const u = this.uniforms
        frames.forEach((f, k) => {
            u.flagBoxes.value[k + 1].set(f.x, f.y, f.halfU, f.halfV)
            u.flagAnchors.value[k + 1].set(f.anchorU, f.anchorV)
        })
    }

    setOwners(cells: ArrayLike<number>, owner: number) {
        const data = this.data
        if (!data) return
        const bytes = data.image.data as Uint8Array
        for (let k = 0; k < cells.length; k++) bytes[cells[k] * 4 + 1] = owner
        data.needsUpdate = true
    }

    setFlat(flat: boolean) {
        this.flat = flat
        this.camera = flat ? this.orthographic : this.perspective
    }

    frame(f: Framing) {
        const tilt = f.tilt * Math.PI / 180
        this.right.set(1, 0, 0)
        this.up.set(0, Math.cos(tilt), Math.sin(tilt))
        this.back.set(0, -Math.sin(tilt), Math.cos(tilt))
        this.basis.makeBasis(this.right, this.up, this.back)
        const aspect = this.width / Math.max(1, this.height)
        let across: number, upward: number, distance: number
        if (this.flat) {
            const halfW = f.width / 2, halfH = halfW / aspect
            const o = this.orthographic
            o.left = -halfW
            o.right = halfW
            o.top = halfH
            o.bottom = -halfH
            o.updateProjectionMatrix()
            across = f.ax * halfW
            upward = f.ay * halfH
            distance = FLAT_DISTANCE
        } else {
            const p = this.perspective
            if (p.aspect !== aspect) {
                p.aspect = aspect
                p.updateProjectionMatrix()
            }
            const ty = Math.tan(FIELD_OF_VIEW / 2 * Math.PI / 180), tx = ty * aspect
            distance = f.width / 2 / tx
            across = f.ax * distance * tx
            upward = f.ay * distance * ty
        }
        const camera = this.flat ? this.orthographic : this.perspective
        camera.position.set(f.x, f.y, f.z)
            .addScaledVector(this.right, -across)
            .addScaledVector(this.up, -upward)
            .addScaledVector(this.back, distance)
        camera.quaternion.setFromRotationMatrix(this.basis)
        camera.updateMatrixWorld()
    }

    project(x: number, y: number, z: number, out: {x: number, y: number, front?: boolean}) {
        this.v.set(x, y, z).applyMatrix4(this.camera.matrixWorldInverse)
        out.front = this.v.z < 0
        this.v.applyMatrix4((this.camera as THREE.PerspectiveCamera).projectionMatrix)
        out.x = (this.v.x + 1) / 2 * this.width
        out.y = (1 - this.v.y) / 2 * this.height
    }

    render() {
        this.resize()
        this.renderer.render(this.scene, this.camera)
    }

    drawCalls(): number {
        return this.renderer.info.render.calls
    }

    private resize() {
        const width = this.container.clientWidth, height = this.container.clientHeight
        if (width === this.width && height === this.height) return
        this.width = width
        this.height = height
        this.renderer.setPixelRatio(Math.min(2, window.devicePixelRatio || 1))
        this.uniforms.borderPx.value = BORDER_PX * Math.min(2, window.devicePixelRatio || 1)
        this.renderer.setSize(width, height)
    }

    dispose() {
        if (this.ground) {
            this.scene.remove(this.ground)
            this.ground.geometry.dispose()
            this.ground.material.dispose()
        }
        this.data?.dispose()
        this.uniforms.atlas.value?.dispose()
        this.renderer.dispose()
        this.renderer.forceContextLoss()
        this.renderer.domElement.remove()
    }
}

function shadeOf(at: number): number {
    let h = Math.imul(at, 747796405) + 2891336453
    h = Math.imul(((h >>> ((h >>> 28) + 4)) ^ h), 277803737)
    return (((h >>> 22) ^ h) >>> 0) % 256
}

function groundUniforms() {
    return {
        data: {value: null as THREE.Texture | null},
        grid: {value: new THREE.Vector2(1, 1)},
        origin: {value: new THREE.Vector2()},
        spacing: {value: new THREE.Vector2(1, 1)},
        terrain: {value: terrainColours()},
        colours: {value: Array.from({length: 5}, () => new THREE.Color())},
        flagRects: {value: Array.from({length: 5}, () => new THREE.Vector4())},
        flagBoxes: {value: Array.from({length: 5}, () => new THREE.Vector4(0, 0, 10, 10))},
        flagAnchors: {value: Array.from({length: 5}, () => new THREE.Vector2(0.5, 0.5))},
        borderPx: {value: BORDER_PX},
        atlas: {value: null as THREE.Texture | null},
        atlasSize: {value: new THREE.Vector2(1, 1)},
    }
}

const VERTEX =  `
out vec2 vMap;
void main() {
    vec4 world = modelMatrix * vec4(position, 1.0);
    vMap = world.xy;
    gl_Position = projectionMatrix * viewMatrix * world;
}
`

const FRAGMENT =  `
precision highp float;
in vec2 vMap;
out vec4 fragColour;
uniform sampler2D data;
uniform vec2 grid;
uniform vec2 origin;
uniform vec2 spacing;
uniform vec3 terrain[12];
uniform vec3 colours[5];
uniform vec4 flagRects[5];
uniform vec4 flagBoxes[5];
uniform vec2 flagAnchors[5];
uniform float borderPx;
uniform sampler2D atlas;
uniform vec2 atlasSize;

const float SHADE_JITTER = 0.02;
const float CELL_EDGE = 0.06;
const float EDGE_FROM = 7.0;
const float EDGE_FULL = 14.0;
const vec3 INK = vec3(0.0196, 0.0275, 0.051);
const vec3 LUMA = vec3(0.299, 0.587, 0.114);
const float FLAG_SATURATION = 0.5;
const float FLAG_CONTRAST = 0.55;
const float FLAG_TINT = 0.12;

vec4 cellAt(vec2 ij) {
    if (ij.x < 0.0 || ij.y < 0.0 || ij.x >= grid.x || ij.y >= grid.y) return vec4(11.0 / 255.0, 0.0, 0.0, 0.0);
    return texelFetch(data, ivec2(ij), 0);
}

vec2 centreOf(vec2 ij) {
    return vec2(origin.x + (ij.x + 0.5 * mod(ij.y, 2.0)) * spacing.x, origin.y + ij.y * spacing.y);
}

vec2 nearest(vec2 p) {
    float j0 = floor((p.y - origin.y) / spacing.y);
    vec2 best = vec2(0.0);
    float bestD = 1e20;
    for (int k = 0; k < 2; k++) {
        float j = j0 + float(k);
        float i = floor((p.x - origin.x) / spacing.x - 0.5 * mod(j, 2.0) + 0.5);
        vec2 d = p - centreOf(vec2(i, j));
        float dd = dot(d, d);
        if (dd < bestD) {
            bestD = dd;
            best = vec2(i, j);
        }
    }
    return best;
}

vec3 muted(vec3 c, float saturation, float contrast) {
    c = mix(vec3(dot(c, LUMA)), c, saturation);
    return mix(vec3(0.46), c, contrast);
}

vec3 flagOf(int owner, vec2 p) {
    vec4 box = flagBoxes[owner];
    vec2 uv = (p - box.xy) / box.zw * 0.5 + flagAnchors[owner];
    vec4 rect = flagRects[owner];
    vec2 within = step(vec2(0.0), uv) * step(uv, vec2(1.0));
    vec2 dx = dFdx(uv) * within * rect.zw, dy = dFdy(uv) * within * rect.zw;
    vec2 texels = rect.zw * atlasSize;
    float reach = 0.5 + 1.5 * max(length(dx * atlasSize), length(dy * atlasSize));
    vec2 inset = min(vec2(0.5), reach / texels);
    vec4 flag = textureGrad(atlas, rect.xy + clamp(uv, inset, 1.0 - inset) * rect.zw, dx, dy);
    vec3 c = mix(vec3(1.0), flag.rgb, flag.a);
    return mix(muted(c, FLAG_SATURATION, FLAG_CONTRAST), colours[owner], FLAG_TINT);
}

int ownerOf(vec4 cell) {
    return int(cell.g * 255.0 + 0.5);
}

void main() {
    vec2 p = vMap;
    vec2 ij = nearest(p);
    vec4 me = cellAt(ij);
    int kind = int(me.r * 255.0 + 0.5);
    int owner = ownerOf(me);
    vec2 c = centreOf(ij);
    vec2 off = p - c;
    float edge = 1e9;
    float border = 1e9;
    for (int k = 0; k < 6; k++) {
        float a = float(k) * 1.0471976;
        vec2 u = vec2(cos(a), sin(a));
        float e = 0.5 * spacing.x - dot(off, u);
        edge = min(edge, e);
        vec2 across = c + u * spacing.x;
        float jn = ij.y + floor((across.y - c.y) / spacing.y + 0.5);
        float in_ = floor((across.x - origin.x) / spacing.x - 0.5 * mod(jn, 2.0) + 0.5);
        if (ownerOf(cellAt(vec2(in_, jn))) != owner) border = min(border, e);
    }

    float pixel = max(length(vec2(dFdx(p.x), dFdy(p.x))), length(vec2(dFdx(p.y), dFdy(p.y))));
    float px = edge / pixel;
    float bpx = border / pixel;
    bool land = kind < 8;
    vec3 colour = terrain[kind];
    if (land) colour = muted(colour, 0.55, 0.8) * (1.0 + SHADE_JITTER * (2.0 * me.a - 1.0));
    if (owner > 0) colour = flagOf(owner, p) * (1.0 + SHADE_JITTER * (2.0 * me.a - 1.0));
    if (land || owner > 0) {
        float shown = smoothstep(EDGE_FROM, EDGE_FULL, spacing.x / pixel);
        colour *= 1.0 - CELL_EDGE * (1.0 - smoothstep(0.4, 1.6, px)) * shown;
    }
    if (owner > 0) colour = mix(colour, colours[owner], 1.0 - smoothstep(borderPx - 0.75, borderPx + 0.75, bpx));
    colour = mix(colour, INK, 0.85 * (1.0 - smoothstep(0.5, 1.5, bpx)));
    fragColour = vec4(colour, 1.0);
}
`
