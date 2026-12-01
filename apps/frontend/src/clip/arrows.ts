import {DrawnArrow} from "../domain/clip/phased.ts"
import {flagPictureUrl} from "../app/flags/flagPicture.ts"

const SVG = "http://www.w3.org/2000/svg"

const HEAD = 34

const FLAG = 48

export type Arrows = {
    draw(arrow: DrawnArrow | undefined): void
}

// A war report in phases: the arrow of the phase being said, over the globe and under the words, from the flag that
// strikes to what it takes. Set from JS each frame, as everything on the clip's page.
export function createArrows(root: HTMLElement, stage: HTMLElement): Arrows {
    const width = root.clientWidth
    const height = root.clientHeight
    const svg = document.createElementNS(SVG, "svg")
    svg.classList.add("clip-arrows")
    svg.setAttribute("viewBox", `0 0 ${width} ${height}`)
    stage.after(svg)
    const make = <K extends keyof SVGElementTagNameMap>(name: K, className: string) => {
        const made = document.createElementNS(SVG, name)
        made.classList.add(className)
        svg.append(made)
        return made
    }
    const casing = make("path", "clip-arrow-casing")
    const line = make("path", "clip-arrow-line")
    const headCasing = make("polygon", "clip-arrow-casing")
    const head = make("polygon", "clip-arrow-head")
    const flag = make("image", "clip-arrow-flag")
    flag.setAttribute("width", String(FLAG))
    flag.setAttribute("height", String(FLAG * 2 / 3))
    let leader: string | undefined

    return {
        draw(arrow) {
            svg.style.opacity = String(arrow?.opacity ?? 0)
            if (arrow === undefined || arrow.path.length < 2) return
            const points = arrow.path.map(({x, y}) => ({x: x * width, y: y * height}))
            const tip = points.at(-1)!
            // The head points along the last stretch of the line long enough to have a direction.
            const back = [...points].reverse().find(({x, y}) => Math.hypot(tip.x - x, tip.y - y) > HEAD) ?? points[0]
            const length = Math.hypot(tip.x - back.x, tip.y - back.y) || 1
            const along = {x: (tip.x - back.x) / length, y: (tip.y - back.y) / length}
            const base = {x: tip.x - along.x * HEAD, y: tip.y - along.y * HEAD}
            const side = {x: -along.y * HEAD * 0.7, y: along.x * HEAD * 0.7}
            const corners = [tip, {x: base.x + side.x, y: base.y + side.y}, {x: base.x - side.x, y: base.y - side.y}]
                .map(({x, y}) => `${x.toFixed(1)},${y.toFixed(1)}`).join(" ")
            // The line stops under the head, so its round end does not poke out of the tip.
            const shaft = points.filter(({x, y}) => Math.hypot(tip.x - x, tip.y - y) > HEAD * 0.6)
            const d = (shaft.length > 0 ? shaft : [points[0]]).concat([base])
                .map(({x, y}, i) => `${i === 0 ? "M" : "L"}${x.toFixed(1)},${y.toFixed(1)}`).join(" ")
            casing.setAttribute("d", d)
            line.setAttribute("d", d)
            headCasing.setAttribute("points", corners)
            head.setAttribute("points", corners)
            if (leader !== arrow.leader) {
                leader = arrow.leader
                flag.setAttribute("href", flagPictureUrl(arrow.leader))
            }
            flag.setAttribute("x", (points[0].x - FLAG / 2).toFixed(1))
            flag.setAttribute("y", (points[0].y - FLAG / 3).toFixed(1))
        },
    }
}
