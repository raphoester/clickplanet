import {RefObject, useLayoutEffect} from "react"

export type FitStep = "" | "small" | "wrap"

// A name takes the steps in order until it fits its box: whole, then one size smaller, then (where the box allows it)
// on two lines. Only a name that fits none of them is cut.
export function useNameFit(name: RefObject<HTMLElement | null>, wrap = false) {
    useLayoutEffect(() => {
        const steps: FitStep[] = wrap ? ["", "small", "wrap"] : ["", "small"]
        const box = name.current
        if (!box || typeof ResizeObserver === "undefined") return
        const fits = () => box.scrollWidth <= box.clientWidth && box.scrollHeight <= box.clientHeight
        const measure = () => {
            for (const step of steps) {
                if (step) box.dataset.fit = step
                else delete box.dataset.fit
                if (fits()) return
            }
        }
        measure()
        const observer = new ResizeObserver(measure)
        observer.observe(box)
        const words = new MutationObserver(measure)
        words.observe(box, {subtree: true, characterData: true, childList: true})
        document.fonts?.addEventListener("loadingdone", measure)
        return () => {
            observer.disconnect()
            words.disconnect()
            document.fonts?.removeEventListener("loadingdone", measure)
        }
    }, [name, wrap])
}
