import {Footprints} from "@clickplanet/globe/domain/footprints.ts"
import atlasRegions from "@flag-atlas/atlas.json"
import flagFit from "@flag-atlas/flagFit.json"
import type {Province} from "./province.ts"

const SCALE = 1e-3
const MAX_STRETCH = 2.6
const FOCUS_BIAS = 2
const LEAST_HALF = 4
const EASE = 4

type FlagFit = {stretch: boolean, focus: number[], detail?: number}
const fits: Record<string, FlagFit> = flagFit
const REGIONS: Record<string, {x: number, y: number, width: number, height: number} | undefined> = atlasRegions

export type FlagFrame = {x: number, y: number, halfU: number, halfV: number, anchorU: number, anchorV: number}

export class FlagFrames {
    readonly shown: FlagFrame[]
    private readonly targets: FlagFrame[]
    private readonly footprints: Footprints

    constructor(province: Province, private readonly flags: string[], owner: Uint8Array) {
        const unit = new Float32Array(province.count * 3)
        for (let i = 0; i < province.count; i++) {
            const x = province.xs[i] * SCALE, y = province.ys[i] * SCALE
            const length = Math.hypot(x, y, 1)
            unit[i * 3] = x / length
            unit[i * 3 + 1] = y / length
            unit[i * 3 + 2] = 1 / length
        }
        const ground = new Uint16Array(province.count).fill(1)
        this.footprints = new Footprints(unit, ground, 2, flags.length + 1, 2 * (flags.length + 1) + 1)
        for (let i = 0; i < owner.length; i++) this.footprints.set(i, owner[i])
        this.targets = flags.map(() => ({x: 0, y: 0, halfU: 1, halfV: 1, anchorU: 0.5, anchorV: 0.5}))
        this.refit()
        this.shown = this.targets.map((t) => ({...t}))
    }

    set(tiles: ArrayLike<number>, faction: number) {
        for (let k = 0; k < tiles.length; k++) this.footprints.set(tiles[k], faction)
    }

    update(dt: number) {
        if (this.footprints.takeChanged().length > 0) this.refit()
        const k = 1 - Math.exp(-dt * EASE)
        this.shown.forEach((s, f) => {
            const t = this.targets[f]
            s.x += (t.x - s.x) * k
            s.y += (t.y - s.y) * k
            s.halfU *= Math.exp(Math.log(t.halfU / s.halfU) * k)
            s.halfV *= Math.exp(Math.log(t.halfV / s.halfV) * k)
            s.anchorU += (t.anchorU - s.anchorU) * k
            s.anchorV += (t.anchorV - s.anchorV) * k
        })
    }

    private refit() {
        this.footprints.forEachFootprint((id, _ground, flag) => {
            const frame = this.footprints.frameOf(id)
            const code = this.flags[flag - 1]
            const region = REGIONS[code]
            if (!frame || !region) return
            const [cx, cy, cz] = frame.centre
            const reachU = Math.max(0.5, frame.halfEast / SCALE)
            const reachV = Math.max(0.5, frame.halfNorth / SCALE)
            const aspect = region.width / region.height
            let halfU: number, halfV: number
            if (fits[code]?.stretch) {
                const wanted = reachU / reachV
                const pulled = Math.min(Math.max(wanted, aspect / MAX_STRETCH), aspect * MAX_STRETCH)
                halfV = Math.max(reachV, reachU / pulled)
                halfU = halfV * pulled
            } else {
                halfV = Math.max(reachV, reachU / aspect)
                halfU = halfV * aspect
            }
            if (halfV < LEAST_HALF) {
                halfU *= LEAST_HALF / halfV
                halfV = LEAST_HALF
            }
            const t = this.targets[flag - 1]
            t.x = cx / cz / SCALE
            t.y = cy / cz / SCALE
            t.halfU = halfU
            t.halfV = halfV
            t.anchorU = anchor(focusOf(code, 0), reachU / (2 * halfU))
            t.anchorV = anchor(1 - focusOf(code, 1), reachV / (2 * halfV))
        })
    }
}

function focusOf(code: string, axis: 0 | 1): number {
    const focus = fits[code]?.focus?.[axis] ?? 0.5
    return Math.min(1, Math.max(0, 0.5 + (focus - 0.5) * FOCUS_BIAS))
}

function anchor(focus: number, half: number): number {
    return half >= 0.5 ? 0.5 : Math.min(Math.max(focus, half), 1 - half)
}
