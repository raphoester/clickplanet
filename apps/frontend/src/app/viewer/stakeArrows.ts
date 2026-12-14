import * as THREE from "three"
import {isBehindGlobe} from "@clickplanet/globe/bonusBox.ts"
import {pictureOf, regions} from "@clickplanet/globe/atlas.ts"
import {globeDiscOf, type GlobeDisc, type ViewSize} from "./bonusPointer.ts"
import {clothStyleOf} from "./rallyMarks.ts"
import "./stakeArrows.css"

// The part of the screen the stage is seen in, in CSS pixels, as the plane's edge arrows keep (minigames/plane/run.ts):
// clear of the sides, of the bar at the top, and of the sheet at the bottom.
const EDGE = {side: 16, top: 72, bottom: 16}

// From the edge to the flag's centre: the arrow's tip, then its length, then half the flag (the plane's 18 + 18).
const INSET = 34

// How far past the globe's edge the flag of a stake round its back sits, its arrow pointing round.
const RIM_GAP = 22

// Two flags closer than this would cover each other: one flag's width and its arrow's.
const APART = 34

// The flag's cloth, in CSS pixels, inside its ink frame: the plane's.
const CLOTH = {width: 26, height: 17} as const

export type ScreenBox = {left: number, top: number, right: number, bottom: number}

export type ArrowPlacement = {x: number, y: number, angle: number}

// A stake on the globe: its player, its flag, and its tiles' middle on the unit sphere.
export type StakeMark = {key: string, country: string, centre: {x: number, y: number, z: number}}

export type StakeArrows = {
    show(stakes: readonly StakeMark[]): void
    // cover: the share of the canvas's height a sheet covers at the bottom.
    update(camera: THREE.OrthographicCamera, size: ViewSize, cover: number): void
    dispose(): void
}

export function stageBoxOf(size: ViewSize, cover: number): ScreenBox {
    return {
        left: EDGE.side,
        top: EDGE.top,
        right: size.width - EDGE.side,
        bottom: size.height * (1 - cover) - EDGE.bottom,
    }
}

// The plane's edge arrow: the box's edge on the way from its centre to the point, and the way's angle.
export function edgeOf(x: number, y: number, {left, top, right, bottom}: ScreenBox): ArrowPlacement {
    const cx = (left + right) / 2, cy = (top + bottom) / 2
    const dx = x - cx, dy = y - cy
    const k = Math.min(dx > 0 ? (right - cx) / dx : dx < 0 ? (left - cx) / dx : Infinity, dy > 0 ? (bottom - cy) / dy : dy < 0 ? (top - cy) / dy : Infinity)
    return Number.isFinite(k) ? {x: cx + dx * k, y: cy + dy * k, angle: Math.atan2(dy, dx)} : {x: cx, y: bottom, angle: Math.PI / 2}
}

function inside(x: number, y: number, {left, top, right, bottom}: ScreenBox, margin = 0): boolean {
    return x > left + margin && x < right - margin && y > top + margin && y < bottom - margin
}

// Where a stake's flag goes, in CSS pixels, its arrow at `angle`, or none while the stake is seen. A stake in front
// out of the box: on the box's edge toward it, as the plane's rival. A stake round the back: past the globe's edge on
// its side, pointing round, as a rally's arrow (bonusPointer.ts placeOnRim); on the box's edge when that is out of it.
// disc: the globe's centre and radius in CSS pixels.
export function stakeArrowAt(point: {x: number, y: number}, behind: boolean, disc: GlobeDisc, box: ScreenBox): ArrowPlacement | undefined {
    let target = point
    if (behind) {
        const dx = point.x - disc.x, dy = point.y - disc.y
        const length = Math.hypot(dx, dy)
        const [ux, uy] = length > 1e-6 ? [dx / length, dy / length] : [0, -1]
        const rim = {x: disc.x + ux * (disc.radius + RIM_GAP), y: disc.y + uy * (disc.radius + RIM_GAP)}
        if (inside(rim.x, rim.y, box, INSET)) return {...rim, angle: Math.atan2(uy, ux)}
        target = rim
    } else if (inside(point.x, point.y, box)) {
        return undefined
    }
    const edge = edgeOf(target.x, target.y, box)
    return {x: edge.x - Math.cos(edge.angle) * INSET, y: edge.y - Math.sin(edge.angle) * INSET, angle: edge.angle}
}

// The arrows on the stage, in order, so that no two flags cover each other: an arrow near one of the same flag already
// placed is left out, as that flag already points there; one near another flag steps along the edge until it is clear.
export function spreadArrows(arrows: readonly {country: string, place?: ArrowPlacement}[]): (ArrowPlacement | undefined)[] {
    const placed: {country: string, place: ArrowPlacement}[] = []
    const near = (x: number, y: number, each: {place: ArrowPlacement}) => Math.hypot(each.place.x - x, each.place.y - y) < APART
    return arrows.map(({country, place}) => {
        if (!place) return undefined
        if (placed.some((each) => each.country === country && near(place.x, place.y, each))) return undefined
        const along = {x: -Math.sin(place.angle), y: Math.cos(place.angle)}
        let {x, y} = place
        for (let step = 0; step < placed.length; step++) {
            const hit = placed.find((each) => near(x, y, each))
            if (!hit) break
            x = hit.place.x + along.x * APART
            y = hit.place.y + along.y * APART
        }
        const spread = {x, y, angle: place.angle}
        placed.push({country, place: spread})
        return spread
    })
}

type Shown = {mark: StakeMark, root: HTMLElement, arrow: HTMLElement, centre: THREE.Vector3, at?: string}

// An arrow at the edge for each stake off the stage, its flag behind it: the plane's arrows to rivals off screen, in the
// page, over the globe. They take no pointer.
export function createStakeArrows(container: HTMLElement): StakeArrows {
    const shown = new Map<string, Shown>()
    const projected = new THREE.Vector3()
    const toCamera = new THREE.Vector3()

    const drop = (key: string) => {
        shown.get(key)?.root.remove()
        shown.delete(key)
    }

    return {
        show(stakes) {
            const keys = new Set(stakes.map((stake) => stake.key))
            for (const [key, each] of shown) if (!keys.has(key) || stakes.find((stake) => stake.key === key)?.country !== each.mark.country) drop(key)
            for (const mark of stakes) {
                const made = shown.get(mark.key)
                const centre = new THREE.Vector3(mark.centre.x, mark.centre.y, mark.centre.z).normalize()
                if (made) {
                    made.mark = mark
                    made.centre = centre
                    continue
                }
                const {root, arrow} = createArrow(mark.country)
                container.append(root)
                shown.set(mark.key, {mark, root, arrow, centre})
            }
        },

        update(camera, size, cover) {
            if (shown.size === 0) return
            camera.getWorldDirection(toCamera).negate()
            const ndcDisc = globeDiscOf(camera, size)
            const disc = {x: (ndcDisc.x + 1) / 2 * size.width, y: (1 - ndcDisc.y) / 2 * size.height, radius: ndcDisc.radius}
            const box = stageBoxOf(size, cover)
            const all = [...shown.values()]
            const places = spreadArrows(all.map((each) => {
                projected.copy(each.centre).project(camera)
                const point = {x: (projected.x + 1) / 2 * size.width, y: (1 - projected.y) / 2 * size.height}
                return {country: each.mark.country, place: stakeArrowAt(point, isBehindGlobe(each.centre, toCamera), disc, box)}
            }))
            for (const [index, each] of all.entries()) {
                const place = places[index]
                const at = place ? `${place.x.toFixed(1)} ${place.y.toFixed(1)} ${place.angle.toFixed(3)}` : ""
                if (at === each.at) continue
                each.at = at
                each.root.hidden = !place
                if (!place) continue
                each.root.style.transform = `translate(${place.x.toFixed(1)}px, ${place.y.toFixed(1)}px)`
                each.arrow.style.setProperty("--stake-arrow-angle", `${place.angle.toFixed(3)}rad`)
            }
        },

        dispose() {
            for (const key of [...shown.keys()]) drop(key)
        },
    }
}

// The flag in an ink frame, as the plane draws it, and the arrow out of it in the "at stake" gold.
function createArrow(country: string) {
    const root = document.createElement("div")
    root.className = "stake-arrow"
    root.hidden = true

    const arrow = document.createElement("span")
    arrow.className = "stake-arrow-tip"

    const flag = document.createElement("span")
    flag.className = "stake-arrow-flag"
    const region = regions.get(country)
    const picture = pictureOf(country)
    if (region) Object.assign(flag.style, clothStyleOf(region, CLOTH))
    else if (picture) Object.assign(flag.style, {backgroundImage: `url("${encodeURI(picture.url)}")`, backgroundSize: "cover", backgroundPosition: "center"})

    root.append(arrow, flag)
    return {root, arrow}
}
