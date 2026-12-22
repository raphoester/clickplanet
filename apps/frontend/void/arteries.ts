import type {Cell, Scene} from "./engine"
import {random, TAU, type Land, type Point} from "./terrain"

export type Artery = {source: number; path: Point[]; thickness: number}

// Trace only through living neighbours. From the tips in each direction
// follow a shortest path back to a pumping centre. An isolated piece has
// no new pulse, even if its old heart is right across a one-cell gap.
export function arteries(board: Map<number, Land>, cells: Map<number, Cell>, frame: Scene): Artery[] {
    const queue = frame.Hearts.map(h => h.ID)
    const source = new Map(queue.map(id => [id, id]))
    const depth = new Map(queue.map(id => [id, 0]))
    const rays = new Map<number, number[]>()
    for (const id of queue) rays.set(id, new Array<number>(16).fill(0))
    for (let i = 0; i < queue.length; i++) {
        const id = queue[i],
            root = source.get(id)!
        const t = board.get(id)!,
            origin = board.get(root)!
        const d = depth.get(id)!
        const angle = Math.atan2(t.Y - origin.Y, t.X - origin.X)
        const sector = Math.floor((angle / TAU + 1) * 16) % 16
        const tips = rays.get(root)!
        if (d > 0 && (!tips[sector] || depth.get(tips[sector])! < d)) tips[sector] = id
        for (const n of t.Links ?? []) {
            if (source.has(n) || !cells.has(n)) continue
            depth.set(n, d + 1)
            source.set(n, root)
            queue.push(n)
        }
    }

    const out: Artery[] = []
    for (const [root, tips] of rays)
        for (const end of tips) {
            if (!end) continue
            const from = board.get(root)!,
                to = board.get(end)!
            const direction = Math.atan2(to.Y - from.Y, to.X - from.X)
            const path: Point[] = []
            const rng = random(Math.imul(end, 0x9e3779b1))
            const curve = rng() * 0.54 - 0.27,
                phase = rng() * TAU
            let id = end
            for (;;) {
                const t = board.get(id)!
                const ratio = depth.get(id)! / depth.get(end)!
                const offset = Math.sin(Math.PI * ratio) * (curve + 0.14 * Math.sin(phase + ratio * TAU))
                path.push({x: t.X - Math.sin(direction) * offset, y: t.Y + Math.cos(direction) * offset})
                if (id === root) break
                let best = Infinity,
                    chosen = 0
                for (const n of t.Links ?? []) {
                    if (source.get(n) !== root || depth.get(n) !== depth.get(id)! - 1) continue
                    const a = board.get(n)!
                    const dist = Math.abs((a.X - from.X) * Math.sin(direction) - (a.Y - from.Y) * Math.cos(direction))
                    if (dist < best) {
                        best = dist
                        chosen = n
                    }
                }
                if (!chosen) break
                id = chosen
            }
            if (id !== root) continue
            // A straight run across alternating rows of hexes would otherwise
            // kink once per tile. Keep the two tips and soften the bends.
            const smooth = path.reverse().map((p, i) => {
                const a = path[i - 1],
                    b = path[i + 1]
                if (!a || !b) return p
                return {x: p.x * 0.58 + (a.x + b.x) * 0.21, y: p.y * 0.58 + (a.y + b.y) * 0.21}
            })
            out.push({source: root, path: smooth, thickness: 0.21 + rng() * 0.25})
        }
    return out
}

export function along(path: Point[], t: number) {
    const x = t * (path.length - 1)
    const n = Math.min(path.length - 2, Math.floor(x)),
        u = x - n
    const a = path[Math.max(0, n - 1)],
        b = path[n],
        c = path[n + 1],
        d = path[Math.min(path.length - 1, n + 2)]
    const ab = -0.5 * u * (1 - u) * (1 - u),
        bc = 0.5 * u * u * (u - 1)
    const f = u * u * (3 - 2 * u)
    return {
        x: b.x + (c.x - b.x) * f + ab * (a.x - c.x) + bc * (d.x - b.x),
        y: b.y + (c.y - b.y) * f + ab * (a.y - c.y) + bc * (d.y - b.y),
    }
}
