import type {FlagBonus, Point} from "./types.ts"

const SHORTCUTS: Record<string, FlagBonus> = {
    Digit1: "gust", Digit2: "shield", Digit3: "fire", Numpad1: "gust", Numpad2: "shield", Numpad3: "fire",
}

const KEYS: Record<string, [number, number]> = {
    ArrowUp: [0, 1], KeyW: [0, 1], ArrowDown: [0, -1], KeyS: [0, -1],
    ArrowLeft: [-1, 0], KeyA: [-1, 0], ArrowRight: [1, 0], KeyD: [1, 0],
}

export function steerOn(surface: HTMLElement, stick: HTMLElement, steer: (angle: number) => void, activate?: (kind: FlagBonus) => void) {
    const input = new AbortController()
    const {signal} = input
    let drag: (Point & {id: number, touch: boolean}) | undefined
    const keys = new Set<string>()
    const release = () => {
        const active = drag
        drag = undefined
        stick.hidden = true
        if (active && surface.hasPointerCapture?.(active.id)) surface.releasePointerCapture(active.id)
    }
    const key = (event: KeyboardEvent) => {
        if (event.altKey || event.ctrlKey || event.metaKey) return
        if (SHORTCUTS[event.code] && activate) {
            event.preventDefault()
            if (event.type === "keydown" && !event.repeat) activate(SHORTCUTS[event.code])
            return
        }
        if (!KEYS[event.code]) return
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
    const reset = () => {
        keys.clear()
        release()
    }
    window.addEventListener("blur", reset, {signal})
    window.addEventListener("pagehide", reset, {signal})
    document.addEventListener("visibilitychange", reset, {signal})

    // A native gesture can take a finger without dispatching lostpointercapture.
    // Listen above the surface even if capture failed or the drag ended over UI.
    const capture = {signal, capture: true}
    const end = (e: PointerEvent) => {
        if (drag?.id === e.pointerId) release()
    }
    window.addEventListener("pointerup", end, capture)
    window.addEventListener("pointercancel", end, capture)
    surface.addEventListener("lostpointercapture", end, {signal})
    const lastFinger = (e: TouchEvent) => {
        if (drag?.touch && e.touches.length === 0) release()
    }
    window.addEventListener("touchend", lastFinger, capture)
    window.addEventListener("touchcancel", lastFinger, capture)
    surface.addEventListener("pointerdown", (e) => {
        if (e.button !== 0 || (drag && !e.isPrimary && drag.id !== e.pointerId)) return
        e.preventDefault()
        // A new primary press supersedes an orphaned drag, even if the
        // browser dropped every end event or reused the old pointer ID.
        if (drag) release()
        drag = {id: e.pointerId, touch: e.pointerType === "touch", x: e.clientX, y: e.clientY}
        try {
            surface.setPointerCapture?.(e.pointerId)
        } catch {
            // The window listeners still track an uncaptured pointer.
        }
    }, {signal})
    window.addEventListener("pointermove", (e) => {
        if (drag?.id !== e.pointerId) return
        if (e.pointerType === "mouse" && !(e.buttons & 1)) {
            release()
            return
        }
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
    }, capture)
    return () => {
        input.abort()
        release()
    }
}
