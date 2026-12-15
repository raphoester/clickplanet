import type {Point} from "./types.ts"

const KEYS: Record<string, [number, number]> = {
    ArrowUp: [0, 1], KeyW: [0, 1], ArrowDown: [0, -1], KeyS: [0, -1],
    ArrowLeft: [-1, 0], KeyA: [-1, 0], ArrowRight: [1, 0], KeyD: [1, 0],
}

export function steerOn(surface: HTMLElement, stick: HTMLElement, steer: (angle: number) => void) {
    const input = new AbortController()
    const {signal} = input
    let drag: (Point & {id: number}) | undefined
    const keys = new Set<string>()
    const release = () => {
        drag = undefined
        stick.hidden = true
    }
    const key = (event: KeyboardEvent) => {
        if (!KEYS[event.code] || event.altKey || event.ctrlKey || event.metaKey) return
        event.preventDefault()
        if (event.type === "keydown") keys.add(event.code)
        else keys.delete(event.code)
        let x = 0, y = 0
        for (const code of keys) {
            x += KEYS[code][0]
            y += KEYS[code][1]
        }
        if (x || y) steer(Math.atan2(y, x))
    }
    window.addEventListener("keydown", key, {signal})
    window.addEventListener("keyup", key, {signal})
    window.addEventListener("blur", () => {
        keys.clear()
        release()
    }, {signal})
    surface.addEventListener("pointerdown", (e) => {
        if (drag || e.button !== 0) return
        e.preventDefault()
        surface.setPointerCapture(e.pointerId)
        drag = {id: e.pointerId, x: e.clientX, y: e.clientY}
    }, {signal})
    surface.addEventListener("pointermove", (e) => {
        if (drag?.id !== e.pointerId) return
        const dx = e.clientX - drag.x, dy = e.clientY - drag.y
        const size = Math.hypot(dx, dy)
        if (size < 4) return
        steer(Math.atan2(-dy, dx))
        const keep = Math.min(1, 35 / size)
        drag.x = e.clientX - dx * keep
        drag.y = e.clientY - dy * keep
        stick.hidden = false
        stick.style.transform = `translate(${drag.x}px,${drag.y}px)`
        stick.style.setProperty("--dx", `${dx * keep}px`)
        stick.style.setProperty("--dy", `${dy * keep}px`)
    }, {signal})
    surface.addEventListener("lostpointercapture", (e) => {
        if (drag?.id === e.pointerId) release()
    }, {signal})
    return () => {
        input.abort()
        release()
    }
}
