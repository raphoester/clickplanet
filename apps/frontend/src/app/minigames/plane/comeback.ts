export type Projected = {x: number, y: number, front?: boolean}

export function ringOnScreen(project: (x: number, y: number) => Projected, cx: number, cy: number, r: number, from: number, to: number, steps: number): {x: number, y: number}[] | undefined {
    const points: {x: number, y: number}[] = []
    for (let i = 0; i <= steps; i++) {
        const a = Math.PI / 2 - (from + (to - from) * i / steps) * Math.PI * 2
        const s = project(cx + Math.cos(a) * r, cy + Math.sin(a) * r)
        if (s.front === false) return undefined
        points.push({x: s.x, y: s.y})
    }
    return points
}
