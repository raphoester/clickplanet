import * as THREE from "three";
import type {OwnerChange} from "./domain/tileChanges.ts";
import type {ShieldChange} from "./domain/tileChanges.ts";
import {FLAG_NUMBERS, flagNumberOf, regionOfNumber} from "./atlas.ts";
import {disposeMaterial} from "./scene.ts";
import type {TileGeometry} from "./points.ts";
import type {Graphics} from "./graphics.ts";
import {chunkCount, chunkOf, drawnRanges, type TileChunks} from "./domain/tileChunks.ts";
import {joinSpans, type Span, spansOf} from "./domain/spans.ts";
import {ChunkSight, CULL_SLACK} from "./chunkSight.ts";
import {FootprintField} from "./footprintField.ts";

import displayVertex from "./shaders/display/vertex.glsl"
import displayFragment from "./shaders/display/fragment.glsl"

const MAX_UPDATE_RANGES = 64
// Tiles this close in a buffer go up in one range with the values between them.
const JOINED_TILES = 2

// A tile drawn for nothing costs the GPU less than one more draw call costs the CPU.
const MAX_DRAWS = 16
const LEAST_GAP = 8192

// Past this share of the globe's disc on screen, the cull skips little more than the shader's own far-side drop.
const CULL_BELOW = 0.5

const MAX_ROW_UPLOADS = 16

// Must match TILE_COLUMNS in shaders/territory/fragment.glsl.
// 1,024 columns: earth-2's 1,004,682 tiles fill 982 rows; at 512 they would fill 1,963 of the 2,048 WebGL2 guarantees.
export const TILE_COLUMNS = 1024

// Must match LIMB in shaders/display/vertex.glsl, and the throw it adds.
const LIMB = 0.05
const THROW = 0.6

// A sprite's width in tile sizes at most: a blast swells it up to 4 times, a virus's pods 1.8 times.
const SPRITE_MOST = 7.2

const UNOWNED = 0

// The pulse slot holds eight marks, one bit each: the display shaders read them back with floor and mod.
const FORTIFY_PULSE = 1
const FRONT_PULSE = 2
const MISSION_MARK = 4
const CAPITAL_MARK = 8
// Must match marked(16.0) in shaders/display.
const INFECTED_MARK = 16
// Must match marked(32.0) in shaders/display.
const MINE_MARK = 32
// Must match marked(64.0) in shaders/display.
const TRAP_MARK = 64
// Must match marked(128.0) in shaders/display.
const OUTLINE_MARK = 128

// A clash's marks, in the stake slot (shaders/display's marked(256.0) and marked(512.0)): the tile is at stake, the tile
// is a bet's epicentre. The compact layout has a free byte for them; the plain layout's pulse slot is a float, so they go
// there as the two bits over its eight.
const STAKE_MARK = 1
const EPICENTRE_MARK = 2
const STAKE_OVER_PULSE = 256

// The only marks a tile draws while the painted flags cover it: everything else it draws fades with it.
const RINGS = FORTIFY_PULSE | FRONT_PULSE

const RECTANGLE = 4

// Must match PACK in shaders/display/vertex.glsl: the plain layout holds a rectangle as x + y * PACK, width + height * PACK.
const PACK = 2048


type Slot = {attribute: THREE.BufferAttribute, offset: number, width: number}

type Slots = {flag: Slot, province: Slot, hover: Slot, shield: Slot, pulse: Slot, stake: Slot}

// stakeBit: what a clash's mark is multiplied by in its slot.
type Layout = {slots: Slots, stakeBit: number, attributes: Record<string, THREE.BufferAttribute>}

export type TileUniforms = {
    pointSize: THREE.IUniform<number>
    pixelsPerRadian: THREE.IUniform<number>
    flagPaint: THREE.IUniform<number>
    blastRadii: THREE.IUniform<number[]>
    motion: THREE.IUniform<number>
}

export class TileField {
    readonly displayPoints: THREE.Points
    readonly size: number
    // Each tile's flag and province at its cell's texel, for the territory layer.
    readonly tileData: THREE.DataTexture
    readonly flagRectangles: THREE.DataTexture
    // Each flag number's atlas rectangle, as the compact layout's texture and as the plain layout's two floats.
    private readonly rectangles = new Float32Array(FLAG_NUMBERS * RECTANGLE)
    private readonly packed = new Float32Array(FLAG_NUMBERS * 2)
    // Where each flag's own tiles lie on each ground, for the territory layer's flags that do not lead it.
    readonly footprints: FootprintField

    private readonly uniforms: TileUniforms
    private readonly compact: boolean
    private readonly slots: Slots
    private readonly stakeBit: number
    private readonly texels: Uint32Array
    private readonly tileValues: Uint16Array
    private readonly tileSource: THREE.DataTexture
    private readonly changedRows = new Set<number>()
    private readonly chunks: TileChunks
    private readonly shown: Uint32Array
    // How many tiles of each chunk wear a ring, and the ranges of those chunks, until a ring changes.
    private readonly ringed: Uint32Array
    private rings: Span[] | undefined
    private readonly sight: ChunkSight
    private readonly toClip = new THREE.Matrix4()
    private hovered: number | undefined

    constructor(
        uniforms: TileUniforms & {[uniform: string]: THREE.IUniform},
        data: TileGeometry,
        graphics: Pick<Graphics, "compact">,
    ) {
        const {positions, size, cells, chunks} = data
        this.size = size
        this.uniforms = uniforms
        this.compact = graphics.compact
        this.texels = cells.texels
        this.chunks = chunks
        this.shown = new Uint32Array(chunkCount(chunks))
        this.ringed = new Uint32Array(chunkCount(chunks))
        this.sight = new ChunkSight(chunks, this.shown, MAX_DRAWS, LEAST_GAP)
        for (let flag = 1; flag < FLAG_NUMBERS; flag++) this.writeRegion(flag)
        this.flagRectangles = flagRectangles(this.rectangles)

        const rows = Math.ceil(size / TILE_COLUMNS)
        this.tileValues = new Uint16Array(TILE_COLUMNS * rows * 2)
        this.tileData = tileTexture(this.tileValues, rows)
        this.tileSource = tileTexture(this.tileValues, rows)
        this.footprints = new FootprintField(positions, cells.texels, FLAG_NUMBERS)

        const {slots, stakeBit, attributes} = this.compact ? compactLayout(size) : plainLayout(size)
        this.slots = slots
        this.stakeBit = stakeBit

        const geometry = new THREE.BufferGeometry()
        geometry.setAttribute('position', new THREE.BufferAttribute(positions, 3))
        for (const [name, attribute] of Object.entries(attributes)) geometry.setAttribute(name, attribute)

        // An array of one material, so the geometry's groups are what is drawn: the pieces in sight.
        this.displayPoints = new THREE.Points(geometry, [new THREE.ShaderMaterial({
            transparent: true,
            defines: {COMPACT: this.compact},
            uniforms: this.compact ? {...uniforms, flagRectangles: {value: this.flagRectangles}} : uniforms,
            vertexShader: displayVertex,
            fragmentShader: displayFragment,
        })])
    }

    cull(camera: THREE.OrthographicCamera) {
        const geometry = this.displayPoints.geometry
        geometry.clearGroups()
        if (this.uniforms.flagPaint.value >= 1) {
            for (const {start, count} of this.ringRanges()) geometry.addGroup(start, count, 0)
            return
        }

        camera.updateMatrixWorld()
        this.toClip.multiplyMatrices(camera.projectionMatrix, camera.matrixWorldInverse)
        const m = this.toClip.elements
        const width = 2 / Math.hypot(m[0], m[4], m[8]), height = 2 / Math.hypot(m[1], m[5], m[9])
        if (width * height >= CULL_BELOW * Math.PI) {
            geometry.addGroup(0, this.size, 0)
            return
        }

        const pointSize = this.uniforms.pointSize.value
        const perUnit = Math.max(this.uniforms.pixelsPerRadian.value, 1)
        const thrown = this.uniforms.motion.value * Math.max(0, ...this.uniforms.blastRadii.value) * THROW
        const limb = LIMB + (pointSize * 0.5 + 1) / perUnit + thrown
        const reach = (pointSize * SPRITE_MOST * 0.5 + 1) / perUnit + thrown
        const ranges = this.sight.rangesFor(camera, m, limb, reach, CULL_SLACK * height / 2)
        for (const {start, count} of ranges) geometry.addGroup(start, count, 0)
    }

    // Wherever they are: a ring is a handful of tiles, and the vertex shader drops those behind the earth.
    private ringRanges(): Span[] {
        if (!this.rings) {
            let count = 0
            this.ringed.forEach((tiles, chunk) => {
                if (tiles > 0) this.shown[count++] = chunk
            })
            this.rings = drawnRanges(this.chunks, this.shown, count, MAX_DRAWS, LEAST_GAP)
        }
        return this.rings
    }

    setOwners(changes: OwnerChange[]) {
        const tiles = changes.map(({tile}) => tile)
        const flags = changes.map(({country}) => country === undefined ? UNOWNED : flagNumberOf(country))

        this.patch(this.slots.flag, tiles, (values, at, i) => {
            if (this.compact) values[at] = flags[i]
            else values.set(this.packed.subarray(flags[i] * 2, flags[i] * 2 + 2), at)
        })

        tiles.forEach((tile, i) => {
            const texel = this.texels[tile - 1]
            this.tileValues[texel * 2] = flags[i]
            this.changedRows.add(Math.floor(texel / TILE_COLUMNS))
        })
        this.footprints.setFlags(tiles.map((tile) => tile - 1), flags)
    }

    // A flag's picture reached the atlas: the plain layout holds the rectangle in each of its tiles.
    showFlag(flag: number) {
        this.writeRegion(flag)
        this.flagRectangles.needsUpdate = true
        if (this.compact) return
        const tiles: number[] = []
        for (let tile = 1; tile <= this.size; tile++) {
            if (this.tileValues[this.texels[tile - 1] * 2] === flag) tiles.push(tile)
        }
        this.patch(this.slots.flag, tiles, (values, at) => values.set(this.packed.subarray(flag * 2, flag * 2 + 2), at))
    }

    private writeRegion(flag: number) {
        const {x, y, width, height} = regionOfNumber(flag)
        this.rectangles.set([x, y, width, height], flag * RECTANGLE)
        this.packed.set([x + y * PACK, width + height * PACK], flag * 2)
    }

    setShields(changes: readonly ShieldChange[]) {
        this.patch(this.slots.shield, changes.map(({tile}) => tile), (values, at, i) => {
            values[at] = changes[i].shields
        })
    }

    setPulses(tiles: readonly number[], on: boolean) {
        this.mark(tiles, FORTIFY_PULSE, on)
    }

    setFront(tiles: readonly number[], on: boolean) {
        this.mark(tiles, FRONT_PULSE, on)
    }

    setMissionMarks(tiles: readonly number[], on: boolean) {
        this.mark(tiles, MISSION_MARK, on)
    }

    setCapitalMarks(tiles: readonly number[], on: boolean) {
        this.mark(tiles, CAPITAL_MARK, on)
    }

    setInfectedMarks(tiles: readonly number[], on: boolean) {
        this.mark(tiles, INFECTED_MARK, on)
    }

    // A clash's tiles at stake: they keep their flags, with a beating gold ring and a light that sweeps over them.
    setStakeMarks(tiles: readonly number[], on: boolean) {
        this.stakeMark(tiles, STAKE_MARK, on)
    }

    // Where a clash's bet starts: a target at the tile's centre.
    setEpicentreMarks(tiles: readonly number[], on: boolean) {
        this.stakeMark(tiles, EPICENTRE_MARK, on)
    }

    setMineMarks(tiles: readonly number[], on: boolean) {
        this.mark(tiles, MINE_MARK, on)
    }

    setTrapMarks(tiles: readonly number[], on: boolean) {
        this.mark(tiles, TRAP_MARK, on)
    }

    // A gold ring on the tile's rim, under its shield: an app's one tile to find at a glance (Country Clicker's capital).
    setOutlineMarks(tiles: readonly number[], on: boolean) {
        this.mark(tiles, OUTLINE_MARK, on)
    }

    // Each tile's province: a landmass is lit, and a fortify's wave runs, as the span of its provinces. `landmassOf` gives
    // each province's landmass; on a board with no provinces file a province is its landmass.
    setProvinces(province: Uint16Array, landmassOf?: Uint16Array) {
        const {attribute, offset} = this.slots.province
        const values = attribute.array
        for (let i = 0; i < this.size; i++) values[i * attribute.itemSize + offset] = province[i]
        // The flags may share this buffer: with their ranges pending, a bare needsUpdate would upload only those.
        attribute.addUpdateRange(0, values.length)
        attribute.needsUpdate = true

        for (let i = 0; i < this.size; i++) this.tileValues[this.texels[i] * 2 + 1] = province[i]
        this.tileData.needsUpdate = true

        let grounds = 1
        for (let i = 0; i < this.size; i++) grounds = Math.max(grounds, province[i] + 1)
        const landmasses = landmassOf ?? Uint16Array.from({length: grounds}, (_, i) => i)
        let landmassCount = 1
        for (const landmass of landmasses) landmassCount = Math.max(landmassCount, landmass + 1)
        this.footprints.setGrounds(province, landmasses, Math.max(grounds, landmasses.length), landmassCount)
    }

    // Sends the rows of tileData whose tiles changed hands, rather than the whole texture.
    uploadTiles(renderer: THREE.WebGLRenderer) {
        this.footprints.upload(renderer)
        if (this.changedRows.size === 0) return
        const rows = Uint32Array.from(this.changedRows).sort()
        this.changedRows.clear()
        for (const {start, count} of joinSpans(spansOf(rows), MAX_ROW_UPLOADS)) {
            renderer.copyTextureToTexture(
                this.tileSource,
                this.tileData,
                new THREE.Box2(new THREE.Vector2(0, start), new THREE.Vector2(TILE_COLUMNS, start + count)),
                new THREE.Vector2(0, start),
            )
        }
    }

    setHover(tile: number | undefined): boolean {
        if (tile === this.hovered) return false

        const tiles = [this.hovered, tile].filter((index) => index !== undefined)
        this.patch(this.slots.hover, tiles, (values, at, i) => {
            values[at] = tiles[i] === tile ? 1 : 0
        })

        this.hovered = tile
        return true
    }

    dispose() {
        this.displayPoints.geometry.dispose()
        for (const material of this.displayPoints.material as THREE.Material[]) disposeMaterial(material)
        this.tileData.dispose()
        this.footprints.dispose()
        this.flagRectangles.dispose()
    }

    // Takes every mark off the tiles (the rings, the crown, a mine or a trap) and says what each wore, for `putMarks`.
    takeMarks(tiles: readonly number[]): number[] {
        const {attribute, offset} = this.slots.pulse
        const worn = tiles.map((tile) => attribute.array[(tile - 1) * attribute.itemSize + offset])
        this.putMarks(tiles, tiles.map(() => 0))
        return worn
    }

    putMarks(tiles: readonly number[], marks: readonly number[]) {
        this.patch(this.slots.pulse, tiles, (values, at, i) => this.wear(values, at, tiles[i], marks[i]))
    }

    private mark(tiles: readonly number[], bit: number, on: boolean) {
        this.patch(this.slots.pulse, tiles, (values, at, i) => {
            const was = values[at]
            this.wear(values, at, tiles[i], on ? was | bit : was & ~bit)
        })
    }

    private stakeMark(tiles: readonly number[], mark: number, on: boolean) {
        const bit = mark * this.stakeBit
        this.patch(this.slots.stake, tiles, (values, at) => {
            values[at] = on ? values[at] | bit : values[at] & ~bit
        })
    }

    private wear(values: THREE.TypedArray, at: number, tile: number, is: number) {
        const was = values[at]
        values[at] = is
        if (!(was & RINGS) !== !(is & RINGS)) this.ring(tile - 1, (is & RINGS) !== 0)
    }

    private ring(tile: number, on: boolean) {
        const chunk = chunkOf(this.chunks, tile)
        this.ringed[chunk] += on ? 1 : -1
        this.rings = undefined
    }

    private patch(slot: Slot, tiles: readonly number[], write: (values: THREE.TypedArray, at: number, i: number) => void) {
        if (tiles.length === 0) return

        const {attribute, offset, width} = slot
        const starts = new Float64Array(tiles.length)
        tiles.forEach((tile, i) => {
            const at = (tile - 1) * attribute.itemSize + offset
            write(attribute.array, at, i)
            starts[i] = at
        })

        const spans = joinSpans(spansOf(starts.sort(), width), MAX_UPDATE_RANGES, attribute.itemSize * JOINED_TILES)
        for (const {start, count} of spans) attribute.addUpdateRange(start, count)
        attribute.needsUpdate = true
    }
}

// Only 32-bit floats: the white globe on Intel under Windows came with the compact layout's small integers.
function plainLayout(size: number): Layout {
    const flagRegion = new THREE.BufferAttribute(new Float32Array(size * 2), 2)
    const tileMarks = new THREE.BufferAttribute(new Float32Array(size * 4), 4)
    const at = (attribute: THREE.BufferAttribute, offset: number) => ({attribute, offset, width: 1})

    return {
        slots: {
            flag: {attribute: flagRegion, offset: 0, width: 2},
            province: at(tileMarks, 0),
            hover: at(tileMarks, 1),
            pulse: at(tileMarks, 2),
            shield: at(tileMarks, 3),
            stake: at(tileMarks, 2),
        },
        stakeBit: STAKE_OVER_PULSE,
        attributes: {flagRegion, tileMarks},
    }
}

function compactLayout(size: number): Layout {
    const ids = new THREE.BufferAttribute(new Uint16Array(size * 2), 2)
    const marks = new THREE.BufferAttribute(new Uint8Array(size * 4), 4)
    const at = (attribute: THREE.BufferAttribute, offset: number) => ({attribute, offset, width: 1})

    return {
        slots: {
            flag: at(ids, 0),
            province: at(ids, 1),
            hover: at(marks, 0),
            pulse: at(marks, 1),
            shield: at(marks, 2),
            stake: at(marks, 3),
        },
        stakeBit: 1,
        attributes: {ids, marks},
    }
}

function flagRectangles(rectangles: Float32Array): THREE.DataTexture {
    const texture = new THREE.DataTexture(rectangles, rectangles.length / RECTANGLE, 1, THREE.RGBAFormat, THREE.FloatType)
    texture.needsUpdate = true
    return texture
}

function tileTexture(values: Uint16Array, rows: number): THREE.DataTexture {
    const texture = new THREE.DataTexture(values, TILE_COLUMNS, rows, THREE.RGIntegerFormat, THREE.UnsignedShortType)
    texture.internalFormat = "RG16UI"
    texture.needsUpdate = true
    return texture
}
