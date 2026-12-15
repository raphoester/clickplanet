import type {Box} from "./pinCard.ts"

const EDGE_PX = 8
const SAMPLES = [0.2, 0.35, 0.5, 0.65, 0.8]
const PROBE_PX = 28
const NEAR_PX = 40
const STACK = 3

type Edge = {
    size: number
    point: (depth: number, along: number) => [number, number]
    near: (box: DOMRect) => number
    far: (box: DOMRect) => number
}

export function freeArea(card: HTMLElement): Box {
    const width = window.innerWidth
    const height = window.innerHeight
    const map = card.closest(".clash-pin-spot")?.parentElement ?? undefined
    const cover = ([x, y]: [number, number]): DOMRect | undefined => {
        const hit = document.elementFromPoint(x, y)
        if (!hit || hit === document.body || hit === document.documentElement) return undefined
        if (map && (map.contains(hit) || hit.contains(map))) return undefined
        return (hit.closest(".panel") ?? hit).getBoundingClientRect()
    }
    const inset = (edge: Edge): number => {
        let deepest = 0
        for (const along of SAMPLES) {
            let reached = 0
            for (let i = 0; i < STACK; i++) {
                const box = cover(edge.point(reached + PROBE_PX, along))
                if (!box || edge.near(box) > reached + NEAR_PX || edge.far(box) >= edge.size * 0.6 || edge.far(box) <= reached) break
                reached = edge.far(box)
            }
            deepest = Math.max(deepest, reached)
        }
        return deepest + EDGE_PX
    }
    return {
        left: inset({size: width, point: (d, s) => [d, height * s], near: (b) => b.left, far: (b) => b.right}),
        right: width - inset({size: width, point: (d, s) => [width - d, height * s], near: (b) => width - b.right, far: (b) => width - b.left}),
        top: inset({size: height, point: (d, s) => [width * s, d], near: (b) => b.top, far: (b) => b.bottom}),
        bottom: height - inset({size: height, point: (d, s) => [width * s, height - d], near: (b) => height - b.bottom, far: (b) => height - b.top}),
    }
}
