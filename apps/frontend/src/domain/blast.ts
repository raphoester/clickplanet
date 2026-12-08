import {BoardScale, scaledLength} from "./boardScale.ts"

// MAX_BLASTS and BLAST_TIMELINE are mirrored in app/viewer/shaders/tileEffects.glsl.
export const MAX_BLASTS = 4

export const BLAST_TIMELINE = {fall: 0.8, shock: 1.2, scorch: 5} as const

export const IMPACT_DELAY = BLAST_TIMELINE.fall

// About earth-1's arc between two tiles that touch.
const TILE_SPACING = 0.004

// A mine's blast takes its tile and `rings` rings of tiles around it: drawn a half tile past the last, of its board.
export function mineBlastRadius(rings: number, scale: BoardScale): number {
    return (rings + 0.5) * scaledLength(TILE_SPACING, scale)
}

// Tile spacings a second over the sea, as the server times the water's arrival.
export const WAVE_SPEED = 9

export type WaveTile = {tile: number, afterMs: number}

export type Wave = {
    // Radians of arc from the point.
    reach: number
    depth: number
    // Every tile its water reached, first reached first.
    tiles: WaveTile[]
}

export type Landing<Struck extends {tile: number}> = {afterMs: number, cleared: number[], struck: Struck[]}

// A wave's clear in parts, each when its water reaches its tiles; a bomb's is one part at its impact.
export function landingsOf<Struck extends {tile: number}>(
    {cleared, struck, wave}: {cleared: readonly number[], struck: readonly Struck[], wave?: Wave},
): Landing<Struck>[] {
    if (!wave) return [{afterMs: 0, cleared: [...cleared], struck: [...struck]}]

    const after = new Map(wave.tiles.map(({tile, afterMs}) => [tile, afterMs]))
    const landings = new Map<number, Landing<Struck>>()
    const at = (tile: number) => {
        const afterMs = after.get(tile) ?? 0
        let landing = landings.get(afterMs)
        if (!landing) landings.set(afterMs, landing = {afterMs, cleared: [], struck: []})
        return landing
    }
    for (const tile of cleared) at(tile).cleared.push(tile)
    for (const hit of struck) at(hit.tile).struck.push(hit)
    return [...landings.values()].sort((a, b) => a.afterMs - b.afterMs)
}

// The grounds a wave's water reached, most tiles first.
export function groundsHit(wave: Wave, groundOf: (tile: number) => string | undefined): string[] {
    const tiles = new Map<string, number>()
    for (const {tile} of wave.tiles) {
        const ground = groundOf(tile)
        if (ground) tiles.set(ground, (tiles.get(ground) ?? 0) + 1)
    }
    return [...tiles].sort(([a, many], [b, more]) => more - many || a.localeCompare(b)).map(([ground]) => ground)
}

const AIM_PROBES = 12

// The server's call: an aim past one spacing from every tile is at sea. tileAt is the tile whose cell holds a point.
export function aimedAtSea(
    aim: {x: number, y: number, z: number},
    spacing: number,
    tileAt: (x: number, y: number, z: number) => number | undefined,
    positions: Float32Array,
): boolean {
    const [x, y, z] = unit(aim.x, aim.y, aim.z)
    const [ex, ez] = Math.hypot(x, z) > 1e-9 ? [-z / Math.hypot(x, z), x / Math.hypot(x, z)] : [1, 0]
    const [nx, ny, nz] = [y * ez, z * ex - x * ez, -y * ex]
    const land = (tile: number | undefined) => {
        if (tile === undefined) return false
        const o = (tile - 1) * 3
        const [tx, ty, tz] = unit(positions[o], positions[o + 1], positions[o + 2])
        return Math.acos(Math.min(tx * x + ty * y + tz * z, 1)) <= spacing
    }
    if (land(tileAt(x, y, z))) return false
    for (const reach of [0.5 * spacing, spacing]) {
        for (let k = 0; k < AIM_PROBES; k++) {
            const bearing = (2 * Math.PI * k) / AIM_PROBES
            const across = Math.sin(reach), along = Math.cos(reach)
            const px = along * x + across * (Math.cos(bearing) * ex + Math.sin(bearing) * nx)
            const py = along * y + across * Math.sin(bearing) * ny
            const pz = along * z + across * (Math.cos(bearing) * ez + Math.sin(bearing) * nz)
            if (land(tileAt(px, py, pz))) return false
        }
    }
    return true
}

export type Blast =
    | {kind: "ocean"}
    | {kind: "wave", grounds: string[]}
    | {kind: "land", land: string}
    | {kind: "empty"}
    | {kind: "tiles", count: number}

export function blastOf(drop: {tile?: number, cleared: number, grounds?: readonly string[]}, land?: string): Blast {
    if (drop.grounds?.length) return {kind: "wave", grounds: [...drop.grounds]}
    if (drop.tile === undefined) return {kind: "ocean"}
    if (land) return {kind: "land", land}
    if (drop.cleared === 0) return {kind: "empty"}
    return {kind: "tiles", count: drop.cleared}
}

export function blastOver(elapsed: number): boolean {
    return elapsed >= BLAST_TIMELINE.fall + BLAST_TIMELINE.scorch
}

export function tilesWithin(positions: Float32Array, center: number, radius: number): number[] {
    const size = positions.length / 3
    if (!Number.isInteger(center) || center < 1 || center > size) return []

    const o = (center - 1) * 3
    const [cx, cy, cz] = unit(positions[o], positions[o + 1], positions[o + 2])
    const threshold = Math.cos(radius)

    const tiles: number[] = []
    for (let i = 0; i < size; i++) {
        const x = positions[i * 3], y = positions[i * 3 + 1], z = positions[i * 3 + 2]
        const length = Math.hypot(x, y, z)
        if (length === 0) continue
        if ((x * cx + y * cy + z * cz) / length >= threshold) tiles.push(i + 1)
    }
    return tiles
}

export function nearestTile(
    positions: Float32Array,
    target: {x: number, y: number, z: number},
): {tile: number | undefined, arc: number, point: {x: number, y: number, z: number}} {
    const length = Math.hypot(target.x, target.y, target.z)
    if (!(length > 0) || !Number.isFinite(length)) return {tile: undefined, arc: Math.PI, point: {x: 0, y: 0, z: 1}}

    const [tx, ty, tz] = unit(target.x, target.y, target.z)

    let tile: number | undefined
    let best = -Infinity
    for (let i = 0; i < positions.length / 3; i++) {
        const x = positions[i * 3], y = positions[i * 3 + 1], z = positions[i * 3 + 2]
        const along = (x * tx + y * ty + z * tz) / (Math.hypot(x, y, z) || 1)
        if (along > best) {
            best = along
            tile = i + 1
        }
    }

    return {tile, arc: Math.acos(Math.min(best, 1)), point: {x: tx, y: ty, z: tz}}
}

function unit(x: number, y: number, z: number): [number, number, number] {
    const length = Math.hypot(x, y, z) || 1
    return [x / length, y / length, z / length]
}
