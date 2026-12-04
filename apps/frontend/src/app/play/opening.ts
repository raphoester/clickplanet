import {useEffect, useLayoutEffect, useRef} from "react"
import {create} from "zustand"
import {HUD_IN_MS, Landing, Opening} from "../../domain/opening.ts"

// The inputs that cut the opening short. Not a pointer's move: a mouse over the page as it loads is no choice.
export const SKIPS = ["pointerdown", "wheel", "keydown", "touchstart"] as const

const OPENING_ATTRIBUTE = "data-opening"

// One a page load: a globe built again later (HD graphics, a new board) does not play it again.
export const opening = new Opening(() => performance.now() / 1000, prefersReducedMotion())

type OpeningStore = {landing: Landing | undefined}

export const useOpening = create<OpeningStore>()(() => ({landing: opening.landed ? "skipped" : undefined}))

opening.onLand((landing) => useOpening.setState({landing}))

// Read on the window before anything stops it, as the globe's own inputs are: a press on a panel cuts it short too.
export function listenForSkips(target: EventTarget, played: Opening, signal: AbortSignal) {
    for (const input of SKIPS) {
        target.addEventListener(input, () => played.skip(), {capture: true, passive: true, signal})
    }
}

export function useOpeningSkips() {
    useEffect(() => {
        const listening = new AbortController()
        listenForSkips(window, opening, listening.signal)
        return () => listening.abort()
    }, [])
}

// out: the zones are off the screen while the camera comes in. in: they slide in, once the camera is down and the
// zones are drawn. Nothing once they are in, or when an input cut the opening short.
export type HudStage = "out" | "in" | undefined

export function hudStageOf(landing: Landing | undefined, ready: boolean, slid: boolean): HudStage {
    if (landing === undefined) return "out"
    if (landing === "skipped" || !ready || slid) return undefined
    return "in"
}

// Before the paint: zones drawn in the same commit start off the screen, not in place for a frame.
export function useOpeningHud(ready: boolean, root: HTMLElement = document.documentElement) {
    const landing = useOpening((store) => store.landing)
    // Once: a globe built again later draws the zones again, in place.
    const slid = useRef(false)

    useLayoutEffect(() => {
        const show = (stage: HudStage) => {
            if (stage === undefined) root.removeAttribute(OPENING_ATTRIBUTE)
            else root.setAttribute(OPENING_ATTRIBUTE, stage)
        }
        const stage = hudStageOf(landing, ready, slid.current)
        show(stage)
        if (stage !== "in") return
        const timer = window.setTimeout(() => {
            slid.current = true
            show(undefined)
        }, HUD_IN_MS)
        return () => window.clearTimeout(timer)
    }, [landing, ready, root])

    useEffect(() => () => root.removeAttribute(OPENING_ATTRIBUTE), [root])
}

function prefersReducedMotion(): boolean {
    return typeof window !== "undefined"
        && typeof window.matchMedia === "function"
        && window.matchMedia("(prefers-reduced-motion: reduce)").matches
}
