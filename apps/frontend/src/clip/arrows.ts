import {DrawnArrow} from "../domain/clip/phased.ts"
import {arrowColoursOf, Colour, coloursOf} from "../domain/clip/flagColors.ts"
import {flagPictureUrl} from "../app/flags/flagPicture.ts"

const SVG = "http://www.w3.org/2000/svg"

const HEAD = 15

export type Arrows = {
    draw(arrows: readonly DrawnArrow[]): void
}

type Drawn = {group: SVGGElement, casing: SVGPathElement, line: SVGPathElement, headCasing: SVGPolygonElement, head: SVGPolygonElement}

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
    const drawn: Drawn[] = []
    const make = <K extends keyof SVGElementTagNameMap>(group: SVGGElement, name: K, className: string) => {
        const made = document.createElementNS(SVG, name)
        made.classList.add(className)
        group.append(made)
        return made
    }
    const another = (): Drawn => {
        const group = document.createElementNS(SVG, "g")
        svg.append(group)
        return {
            group,
            casing: make(group, "path", "clip-arrow-casing"),
            line: make(group, "path", "clip-arrow-line"),
            headCasing: make(group, "polygon", "clip-arrow-casing"),
            head: make(group, "polygon", "clip-arrow-head"),
        }
    }

    return {
        draw(arrows) {
            while (drawn.length < arrows.length) drawn.push(another())
            drawn.forEach((one, i) => {
                const arrow = arrows[i]
                one.group.style.opacity = String(arrow === undefined || arrow.path.length < 2 ? 0 : arrow.opacity)
                if (arrow === undefined || arrow.path.length < 2) return
                const colour = colours.get(arrow.leader) ?? "var(--gold)"
                one.line.style.stroke = colour
                one.head.style.fill = colour
                const points = arrow.path.map(({x, y}) => ({x: x * width, y: y * height}))
                const tip = points.at(-1)!
                // The head points along the last stretch of the line long enough to have a direction.
                const back = [...points].reverse().find(({x, y}) => Math.hypot(tip.x - x, tip.y - y) > HEAD) ?? points[0]
                const length = Math.hypot(tip.x - back.x, tip.y - back.y) || 1
                const along = {x: (tip.x - back.x) / length, y: (tip.y - back.y) / length}
                const base = {x: tip.x - along.x * HEAD, y: tip.y - along.y * HEAD}
                const side = {x: -along.y * HEAD * 0.6, y: along.x * HEAD * 0.6}
                const corners = [tip, {x: base.x + side.x, y: base.y + side.y}, {x: base.x - side.x, y: base.y - side.y}]
                    .map(({x, y}) => `${x.toFixed(1)},${y.toFixed(1)}`).join(" ")
                // The line stops under the head, so its round end does not poke out of the tip.
                const shaft = points.filter(({x, y}) => Math.hypot(tip.x - x, tip.y - y) > HEAD * 0.6)
                const d = (shaft.length > 0 ? shaft : [points[0]]).concat([base])
                    .map(({x, y}, k) => `${k === 0 ? "M" : "L"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ")
                one.casing.setAttribute("d", d)
                one.line.setAttribute("d", d)
                one.headCasing.setAttribute("points", corners)
                one.head.setAttribute("points", corners)
            })
        },
    }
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
