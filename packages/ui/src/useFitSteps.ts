import {RefObject, useLayoutEffect} from "react"

export type FitOptions = {
    // How a step is shown: a class on the element, or its data-fit. "" is the element as it is.
    mark?: "class" | "data"
    // Whether the element fits at a step. Module-level: a new function at each render measures again.
    fits?: (element: HTMLElement, step: string) => boolean
    // The step kept when none fits: the last one unless said.
    fallback?: string
    // The box whose resize measures again: the element, or its parent when the element's own size follows its words.
    watch?: "self" | "parent"
}

// Steps a text through `steps` (largest first) until it fits. Measured again at each resize, each change of the words and
// each font that ends loading: a face that lands late makes the words wider.
export function useFitSteps(ref: RefObject<HTMLElement | null>, steps: readonly string[], options: FitOptions = {}): void {
    const {mark = "class", fits = noOverflow, fallback, watch = "self"} = options

    useLayoutEffect(() => {
        const element = ref.current
        if (!element || typeof ResizeObserver === "undefined") return
        const set = (step: string) => {
            if (mark === "data") {
                if (step) element.dataset.fit = step
                else delete element.dataset.fit
                return
            }
            element.classList.remove(...steps.filter(Boolean))
            if (step) element.classList.add(step)
        }
        const measure = () => {
            for (const step of steps) {
                set(step)
                if (fits(element, step)) return
            }
            set(fallback ?? steps[steps.length - 1])
        }
        measure()
        const observer = new ResizeObserver(measure)
        observer.observe(watch === "parent" ? element.parentElement ?? element : element)
        const words = new MutationObserver(measure)
        words.observe(element, {subtree: true, characterData: true, childList: true})
        document.fonts?.addEventListener("loadingdone", measure)
        return () => {
            observer.disconnect()
            words.disconnect()
            document.fonts?.removeEventListener("loadingdone", measure)
        }
    }, [ref, steps, mark, fits, fallback, watch])
}

function noOverflow(element: HTMLElement): boolean {
    return element.scrollWidth <= element.clientWidth + 1 && element.scrollHeight <= element.clientHeight + 1
}
