import {DrawnArrow} from "../domain/clip/phased.ts"
import {arrowColoursOf, Colour, coloursOf} from "../domain/clip/flagColors.ts"
import {flagPictureUrl} from "../app/flags/flagPicture.ts"

const SVG = "http://www.w3.org/2000/svg"

// A campaign map's arrow, in shares of the screen's width: a band that widens from its tail to the head's neck, and a
// broad head; all smaller on an arrow too short to hold them.
const TAIL = 0.012

const NECK = 0.026

const HEAD_WIDTH = 0.06

const HEAD_LENGTH = 0.055

export type Arrows = {
    draw(arrows: readonly DrawnArrow[]): void
}

type Screen = {x: number, y: number}

// A war report in phases: the arrows of the phase being said, over the globe and under the words, each the way a push
// went, in its flag's colour. Set from JS each frame, as everything on the clip's page. leaders: the phases', in order.
export async function createArrows(root: HTMLElement, stage: HTMLElement, leaders: readonly string[]): Promise<Arrows> {
    const read = new Map(await Promise.all([...new Set(leaders)].map(async (leader) => [leader, await pictureColoursOf(leader)] as const)))
    const colours = arrowColoursOf(leaders, (leader) => read.get(leader) ?? [])
    const width = root.clientWidth
    const height = root.clientHeight
    const svg = document.createElementNS(SVG, "svg")
    svg.classList.add("clip-arrows")
    svg.setAttribute("viewBox", `0 0 ${width} ${height}`)
    stage.after(svg)
    const drawn: SVGPathElement[] = []

    return {
        draw(arrows) {
            while (drawn.length < arrows.length) {
                const shape = document.createElementNS(SVG, "path")
                shape.classList.add("clip-arrow")
                svg.append(shape)
                drawn.push(shape)
            }
            drawn.forEach((shape, i) => {
                const arrow = arrows[i]
                const points = arrow?.path.map(({x, y}) => ({x: x * width, y: y * height})) ?? []
                const outline = points.length < 2 ? undefined : outlineOf(points, width)
                shape.style.opacity = String(arrow === undefined || outline === undefined ? 0 : arrow.opacity)
                if (arrow === undefined || outline === undefined) return
                shape.style.fill = colours.get(arrow.leader) ?? "var(--gold)"
                shape.setAttribute("d", outline)
            })
        },
    }
}

// The arrow's outline around its path: the band on its left side up to the neck, the head, and back down its right.
function outlineOf(points: readonly Screen[], width: number): string | undefined {
    const lengths = [0]
    for (let i = 1; i < points.length; i++) lengths.push(lengths[i - 1] + Math.hypot(points[i].x - points[i - 1].x, points[i].y - points[i - 1].y))
    const total = lengths.at(-1)!
    if (total < 1) return undefined
    const scale = Math.min(1, total / (HEAD_LENGTH * width * 2.2))
    const head = HEAD_LENGTH * width * scale
    const neckAt = total - head
    const along = (i: number): Screen => {
        const a = points[Math.max(0, i - 1)]
        const b = points[Math.min(points.length - 1, i + 1)]
        const length = Math.hypot(b.x - a.x, b.y - a.y) || 1
        return {x: (b.x - a.x) / length, y: (b.y - a.y) / length}
    }
    const left: Screen[] = []
    const right: Screen[] = []
    const side = (point: Screen, direction: Screen, half: number) => {
        left.push({x: point.x - direction.y * half, y: point.y + direction.x * half})
        right.push({x: point.x + direction.y * half, y: point.y - direction.x * half})
    }
    for (let i = 0; i < points.length && lengths[i] < neckAt; i++) {
        side(points[i], along(i), width * scale * (TAIL + (NECK - TAIL) * lengths[i] / Math.max(1, neckAt)) / 2)
    }
    // The neck, on the path where the head starts.
    let k = 1
    while (k < points.length - 1 && lengths[k] < neckAt) k++
    const t = (neckAt - lengths[k - 1]) / Math.max(1e-6, lengths[k] - lengths[k - 1])
    const neck = {x: points[k - 1].x + (points[k].x - points[k - 1].x) * t, y: points[k - 1].y + (points[k].y - points[k - 1].y) * t}
    const tip = points.at(-1)!
    const toTip = {x: tip.x - neck.x, y: tip.y - neck.y}
    const reach = Math.hypot(toTip.x, toTip.y) || 1
    const direction = {x: toTip.x / reach, y: toTip.y / reach}
    side(neck, direction, width * scale * NECK / 2)
    const barb = width * scale * HEAD_WIDTH / 2
    const shape = [
        ...left,
        {x: neck.x - direction.y * barb, y: neck.y + direction.x * barb},
        tip,
        {x: neck.x + direction.y * barb, y: neck.y - direction.x * barb},
        ...right.reverse(),
    ]
    return `${shape.map(({x, y}, i) => `${i === 0 ? "M" : "L"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ")} Z`
}

// The colours of a flag's picture, none when it cannot be read.
async function pictureColoursOf(leader: string): Promise<Colour[]> {
    const picture = new Image()
    picture.crossOrigin = "anonymous"
    picture.src = flagPictureUrl(leader)
    try {
        await picture.decode()
        const canvas = document.createElement("canvas")
        canvas.width = 60
        canvas.height = 40
        const context = canvas.getContext("2d", {willReadFrequently: true})!
        context.drawImage(picture, 0, 0, canvas.width, canvas.height)
        return coloursOf(context.getImageData(0, 0, canvas.width, canvas.height).data)
    } catch {
        return []
    }
}
