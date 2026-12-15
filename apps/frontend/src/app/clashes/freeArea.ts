import type {Box} from "./pinCard.ts"

const EDGE_PX = 8
const SAMPLES = [0.2, 0.35, 0.5, 0.65, 0.8]

// The part of the screen the map shows, read from the page as it stands: whatever covers a screen edge (the top bar,
// a side panel, the dock, the chat) pushes that edge in. What the pin itself stands in is the map.
export function freeArea(card: HTMLElement): Box {
    const width = window.innerWidth
    const height = window.innerHeight
    const map = card.closest(".clash-pin-spot")?.parentElement ?? undefined
    const free = {left: EDGE_PX, top: EDGE_PX, right: width - EDGE_PX, bottom: height - EDGE_PX}
    const cover = (x: number, y: number): DOMRect | undefined => {
        const hit = document.elementFromPoint(x, y)
        if (!hit || hit === document.body || hit === document.documentElement) return undefined
        if (map && (map.contains(hit) || hit.contains(map))) return undefined
        let top = hit
        while (top.parentElement && top.parentElement !== document.body && !(map && top.parentElement.contains(map))) top = top.parentElement
        return top.getBoundingClientRect()
    }
    for (const at of SAMPLES) {
        const left = cover(2, height * at)
        if (left && left.left <= 2 && left.right < width * 0.6) free.left = Math.max(free.left, left.right + EDGE_PX)
        const right = cover(width - 2, height * at)
        if (right && right.right >= width - 2 && right.left > width * 0.4) free.right = Math.min(free.right, right.left - EDGE_PX)
        const top = cover(width * at, 2)
        if (top && top.top <= 2 && top.bottom < height * 0.6) free.top = Math.max(free.top, top.bottom + EDGE_PX)
        const bottom = cover(width * at, height - 2)
        if (bottom && bottom.bottom >= height - 2 && bottom.top > height * 0.4) free.bottom = Math.min(free.bottom, bottom.top - EDGE_PX)
    }
    return free
}
