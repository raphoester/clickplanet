export type Buzz = "tick" | "shatter"

export type Vibrate = (pattern: number | number[]) => boolean

export const PATTERNS: Record<Buzz, number | number[]> = {
    tick: 9,
    shatter: [20, 30, 20],
}

// A fast thumb would otherwise be one long buzz.
export const MIN_GAP_MS: Record<Buzz, number> = {
    tick: 50,
    shatter: 60,
}

export type ClickBuzzOptions = {
    isOn: () => boolean
    vibrate?: Vibrate | undefined
    now?: () => number
    isHidden?: () => boolean
}

export type ClickBuzz = (buzz: Buzz, touch: boolean) => void

export function createClickBuzz(options: ClickBuzzOptions): ClickBuzz {
    const {
        isOn,
        vibrate = defaultVibrate(),
        now = () => performance.now(),
        isHidden = () => document.hidden,
    } = options
    const lastAt = new Map<Buzz, number>()

    return (buzz, touch) => {
        if (!vibrate || !touch || !isOn() || isHidden()) return
        const at = now()
        const last = lastAt.get(buzz)
        if (last !== undefined && at - last < MIN_GAP_MS[buzz]) return
        lastAt.set(buzz, at)
        vibrate(PATTERNS[buzz])
    }
}

// A mouse never buzzes. A click event is a PointerEvent where the browser can vibrate; elsewhere the screen says.
export function isTouch(event: MouseEvent): boolean {
    if ("pointerType" in event && typeof event.pointerType === "string" && event.pointerType !== "") {
        return event.pointerType === "touch" || event.pointerType === "pen"
    }
    return typeof matchMedia === "function" && matchMedia("(pointer: coarse)").matches
}

// iOS Safari has no navigator.vibrate: nothing buzzes there.
function defaultVibrate(): Vibrate | undefined {
    if (typeof navigator === "undefined" || typeof navigator.vibrate !== "function") return undefined
    return (pattern) => navigator.vibrate(pattern)
}
