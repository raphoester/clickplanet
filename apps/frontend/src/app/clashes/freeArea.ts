import type {Box} from "./pinCard.ts"

const EDGE_PX = 8
const SAMPLES = [0.2, 0.35, 0.5, 0.65, 0.8]
const PROBE_PX = 28
const NEAR_PX = 40

export function freeArea(card: HTMLElement): Box {
    const width = window.innerWidth
    const height = window.innerHeight
    const map = card.closest(".clash-pin-spot")?.parentElement ?? undefined
    const free = {left: EDGE_PX, top: EDGE_PX, right: width - EDGE_PX, bottom: height - EDGE_PX}
    const cover = (x: number, y: number): DOMRect | undefined => {
        const hit = document.elementFromPoint(x, y)
        if (!hit || hit === document.body || hit === document.documentElement) return undefined
        if (map && (map.contains(hit) || hit.contains(map))) return undefined
        return (hit.closest(".panel") ?? hit).getBoundingClientRect()
    }
    for (const at of SAMPLES) {
        const left = cover(PROBE_PX, height * at)
        if (left && left.left <= NEAR_PX && left.right < width * 0.6) free.left = Math.max(free.left, left.right + EDGE_PX)
        const right = cover(width - PROBE_PX, height * at)
        if (right && right.right >= width - NEAR_PX && right.left > width * 0.4) free.right = Math.min(free.right, right.left - EDGE_PX)
        const top = cover(width * at, PROBE_PX)
        if (top && top.top <= NEAR_PX && top.bottom < height * 0.6) free.top = Math.max(free.top, top.bottom + EDGE_PX)
        const bottom = cover(width * at, height - PROBE_PX)
        if (bottom && bottom.bottom >= height - NEAR_PX && bottom.top > height * 0.4) free.bottom = Math.min(free.bottom, bottom.top - EDGE_PX)
    }
    return free
}
