import {country, type Front} from "./render"
import type {Point} from "./terrain"

const element = (id: string) => document.getElementById(id)!

export function describeCell(front: Front, id: number) {
    front.aim = id
    const tip = element("callout")
    const cell = front.cells.get(id)
    tip.hidden = !cell
    element("world").classList.toggle("aim", !!cell?.Open)
    if (!cell) return
    const tile = front.map.byId.get(id)!
    const p = front.center(id)
    if (cell.Capacity) {
        const state = cell.Open ? "Exposé" : cell.Contracting ? "En contraction" : "Protégé"
        tip.textContent = "Énergie " + cell.HP + "/" + cell.Capacity + " · " + state
    } else {
        const focus = cell.Gestation
            ? "Embryon " + cell.Gestation + " %"
            : cell.Dying
              ? "Nécrose dans " + Math.ceil(cell.Dying * 1.5) + " s"
              : cell.Core
                ? "Lobe"
                : country(tile.Flag)
        const name = front.anchors.has(id) && !cell.Dying ? "Ancrage · " + country(tile.Flag) : focus
        tip.textContent = name + " · " + (cell.Open ? (cell.HP === 1 ? "Dernier clic" : cell.HP + " clics") : "Protégé")
    }
    tip.style.left = Math.max(108, Math.min(front.camera.width - 108, p.x)) + "px"
    tip.style.top = Math.max(42, p.y - Math.max(35, front.camera.zoom * 0.67)) + "px"
}

export function bindMap(
    canvas: HTMLCanvasElement,
    front: Front,
    attack: (id: number) => void,
    aim: (id: number) => void,
    redraw: () => void
) {
    let touchUntil = 0
    element("in").onclick = () => {
        front.zoom(1.25)
        aim(0)
        redraw()
    }
    element("out").onclick = () => {
        front.zoom(0.8)
        aim(0)
        redraw()
    }
    element("coast").onclick = () => {
        front.fit(undefined, true)
        aim(0)
        redraw()
    }
    element("center").onclick = () => {
        front.fit()
        aim(0)
        redraw()
    }
    window.addEventListener("resize", () => {
        front.resize()
        aim(0)
        redraw()
    })
    const pointers = new Map<number, Point>()
    let down: Point | undefined
    const locationOf = (e: PointerEvent | WheelEvent) => {
        const bounds = canvas.getBoundingClientRect()
        return {x: e.clientX - bounds.left, y: e.clientY - bounds.top}
    }
    canvas.addEventListener(
        "wheel",
        e => {
            e.preventDefault()
            const p = locationOf(e)
            front.zoom(Math.exp(-e.deltaY * (e.deltaMode ? 0.06 : 0.0025)), p.x, p.y)
            aim(0)
            redraw()
        },
        {passive: false}
    )
    canvas.onpointerdown = e => {
        if (e.button !== 0) return
        touchUntil = 0
        const p = locationOf(e)
        pointers.set(e.pointerId, p)
        canvas.setPointerCapture(e.pointerId)
        down = pointers.size === 1 ? p : undefined
        aim(front.at(p.x, p.y)?.ID ?? 0)
        redraw()
    }
    canvas.onpointermove = e => {
        const before = pointers.get(e.pointerId)
        const point = locationOf(e)
        if (!before) {
            if (e.pointerType === "mouse") aim(front.at(point.x, point.y)?.ID ?? 0)
            redraw()
            return
        }
        if (down && Math.hypot(point.x - down.x, point.y - down.y) < 6) return
        down = undefined
        canvas.classList.add("dragging")
        if (pointers.size === 2) {
            const fixed = [...pointers.entries()].find(([id]) => id !== e.pointerId)![1]
            const dist = (p: Point) => Math.max(4, Math.hypot(p.x - fixed.x, p.y - fixed.y))
            front.zoom(dist(point) / dist(before), fixed.x, fixed.y)
        } else front.move(point.x - before.x, point.y - before.y)
        pointers.set(e.pointerId, point)
        aim(0)
        redraw()
    }
    const up = (e: PointerEvent) => {
        if (!pointers.has(e.pointerId)) return
        const p = locationOf(e)
        if (e.type === "pointerup" && down && Math.hypot(p.x - down.x, p.y - down.y) < 6) {
            attack(front.at(down.x, down.y)?.ID ?? 0)
        }
        pointers.delete(e.pointerId)
        down = undefined
        if (!pointers.size) canvas.classList.remove("dragging")
        if (e.pointerType !== "mouse") touchUntil = performance.now() + 850
    }
    canvas.onpointerup = canvas.onpointercancel = canvas.onlostpointercapture = up
    canvas.onpointerleave = e => {
        if (e.pointerType === "mouse" && !pointers.size) {
            aim(0)
            redraw()
        }
    }
    return (time: number) => {
        if (touchUntil && time > touchUntil) {
            touchUntil = 0
            aim(0)
            redraw()
        }
    }
}
