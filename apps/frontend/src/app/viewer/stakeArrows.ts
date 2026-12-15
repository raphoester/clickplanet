import * as THREE from "three"
import {isBehindGlobe} from "@clickplanet/globe/bonusBox.ts"
import {pictureOf, regions} from "@clickplanet/globe/atlas.ts"
import {globeDiscOf, type GlobeDisc, type ViewSize} from "./bonusPointer.ts"
import {clothStyleOf} from "./rallyMarks.ts"
import {translator} from "../../i18n/page.ts"
import "./stakeArrows.css"

// The part of the screen the stage is seen in, in CSS pixels, as the plane's edge arrows keep (minigames/plane/run.ts):
// clear of the sides, of the desktop menu, of the bar at the top, and of the sheet at the bottom.
const EDGE = {side: 16, top: 72, bottom: 16}

// Where the desktop menu ends, as Menu publishes it (MENU_RIGHT), and where a sideways phone's sheet ends, as Sheet
// publishes it (SHEET_RIGHT): each none when it is not on the left.
const LEFT_PANELS = ["--menu-right", "--sheet-right"] as const

// From the edge to the flag's centre: the arrow's tip, then its length, then half the flag (the plane's 18 + 18).
const INSET = 34

// How far past the globe's edge the flag of a stake round its back sits, its arrow pointing round.
const RIM_GAP = 22

// Arrows closer than this are one: a flag's width and its arrow's, and a finger's room between two.
const MERGE = 40

// A group shows at most this many flags stacked; its count says how many stakes it points at.
const STACKED = 3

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

// panelRight: where the panel on the left ends, the desktop menu or a sideways sheet, 0 without one.
export function stageBoxOf(size: ViewSize, cover: number, panelRight = 0): ScreenBox {
    return {
        left: panelRight + EDGE.side,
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

// The arrows on the stage, in order, as groups: an arrow within MERGE of a group's first joins it, so that no two
// flags cover each other or crowd a finger. A group stands where its first arrow does and points its way.
export type ArrowGroup = {place: ArrowPlacement, keys: string[], countries: string[]}

export function groupArrows(arrows: readonly {key: string, country: string, place?: ArrowPlacement}[]): ArrowGroup[] {
    const groups: ArrowGroup[] = []
    for (const {key, country, place} of arrows) {
        if (!place) continue
        const near = groups.find((group) => Math.hypot(group.place.x - place.x, group.place.y - place.y) < MERGE)
        if (near) {
            near.keys.push(key)
            near.countries.push(country)
        } else groups.push({place, keys: [key], countries: [country]})
    }
    return groups
}

type Marked = {mark: StakeMark, centre: THREE.Vector3}
type Drawn = {root: HTMLElement, arrow: HTMLElement, flags: HTMLElement, count: HTMLElement, keys: string[], next: number, look: string, at: string}

// An arrow at the edge for each group of stakes off the stage, its flags behind it: the plane's arrows to rivals off
// screen, in the page, over the globe. Its flags take a tap, as a rally pin's do (rallyMarks.ts): each tap peeks at the
// group's next stake, so that every stake of a group is one tap away.
export function createStakeArrows(container: HTMLElement, peek: (key: string) => void): StakeArrows {
    const marks = new Map<string, Marked>()
    const drawn: Drawn[] = []
    const projected = new THREE.Vector3()
    const toCamera = new THREE.Vector3()

    const draw = (index: number): Drawn => {
        if (drawn[index]) return drawn[index]
        const made: Drawn = {...createArrow(), keys: [], next: 0, look: "", at: ""}
        const swallow = (event: Event) => event.stopPropagation()
        for (const type of ["pointerdown", "pointerup", "pointermove", "wheel"] as const) made.flags.addEventListener(type, swallow)
        made.flags.addEventListener("click", (event) => {
            event.stopPropagation()
            if (made.keys.length === 0) return
            peek(made.keys[made.next % made.keys.length])
            made.next = (made.next + 1) % made.keys.length
        })
        container.append(made.root)
        drawn[index] = made
        return made
    }

    return {
        show(stakes) {
            marks.clear()
            for (const mark of stakes) marks.set(mark.key, {mark, centre: new THREE.Vector3(mark.centre.x, mark.centre.y, mark.centre.z).normalize()})
            if (marks.size === 0) for (const each of drawn) each.root.hidden = true
        },

        update(camera, size, cover) {
            if (marks.size === 0) return
            camera.getWorldDirection(toCamera).negate()
            const ndcDisc = globeDiscOf(camera, size)
            const disc = {x: (ndcDisc.x + 1) / 2 * size.width, y: (1 - ndcDisc.y) / 2 * size.height, radius: ndcDisc.radius}
            const root = document.documentElement.style
            const panelRight = Math.max(...LEFT_PANELS.map((property) => parseFloat(root.getPropertyValue(property)) || 0))
            const box = stageBoxOf(size, cover, panelRight)
            const groups = groupArrows([...marks.values()].map(({mark, centre}) => {
                projected.copy(centre).project(camera)
                const point = {x: (projected.x + 1) / 2 * size.width, y: (1 - projected.y) / 2 * size.height}
                return {key: mark.key, country: mark.country, place: stakeArrowAt(point, isBehindGlobe(centre, toCamera), disc, box)}
            }))
            groups.forEach((group, index) => {
                const each = draw(index)
                const look = group.keys.join(" ")
                if (look !== each.look) {
                    each.next = 0
                    each.look = look
                    each.keys = group.keys
                    fill(each, group.countries)
                }
                const {place} = group
                const at = `${place.x.toFixed(1)} ${place.y.toFixed(1)} ${place.angle.toFixed(3)}`
                each.root.hidden = false
                if (at === each.at) return
                each.at = at
                each.root.style.transform = `translate(${place.x.toFixed(1)}px, ${place.y.toFixed(1)}px)`
                each.arrow.style.setProperty("--stake-arrow-angle", `${place.angle.toFixed(3)}rad`)
            })
            for (let index = groups.length; index < drawn.length; index++) {
                drawn[index].root.hidden = true
                drawn[index].at = ""
            }
        },

        dispose() {
            for (const each of drawn) each.root.remove()
            drawn.length = 0
            marks.clear()
        },
    }
}

// A group's flags, the first on top and the next ones peeking out behind it, and its count when it has more than one.
function fill(each: Drawn, countries: readonly string[]) {
    each.flags.replaceChildren(...countries.slice(0, STACKED).map((country, k) => {
        const flag = createFlag(country)
        flag.style.setProperty("--stake-arrow-depth", String(k))
        return flag
    }).reverse(), each.count)
    each.flags.setAttribute("aria-label", countries.map((country) => translator().country(country)).join(", "))
    each.count.hidden = countries.length < 2
    each.count.textContent = String(countries.length)
}

// The arrow in the "at stake" gold, its flags in ink frames as the plane draws them, and the count.
function createArrow() {
    const root = document.createElement("div")
    root.className = "stake-arrow"
    root.hidden = true

    const arrow = document.createElement("span")
    arrow.className = "stake-arrow-tip"

    const flags = document.createElement("button")
    flags.type = "button"
    flags.className = "stake-arrow-flags"

    const count = document.createElement("span")
    count.className = "stake-arrow-count"
    count.hidden = true

    flags.append(count)
    root.append(arrow, flags)
    return {root, arrow, flags, count}
}

function createFlag(country: string) {
    const flag = document.createElement("span")
    flag.className = "stake-arrow-flag"
    const region = regions.get(country)
    const picture = pictureOf(country)
    if (region) Object.assign(flag.style, clothStyleOf(region, CLOTH))
    else if (picture) Object.assign(flag.style, {backgroundImage: `url("${encodeURI(picture.url)}")`, backgroundSize: "cover", backgroundPosition: "center"})
    return flag
}
