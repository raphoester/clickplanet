import {RefObject, useLayoutEffect} from "react"

export type FitStep = "" | "small" | "wrap"

const WRAP_LINES = 2

// A name takes the steps in order until it fits its box: whole, then one size smaller, then (where the box allows it)
// on two lines, never splitting a word but where it hyphenates. A name that fits none is cut on one line, smaller.
export function useNameFit(name: RefObject<HTMLElement | null>, wrap = false) {
    useLayoutEffect(() => {
        const box = name.current
        if (!box || typeof ResizeObserver === "undefined") return
        const steps: FitStep[] = wrap ? ["", "small", "wrap"] : ["", "small"]
        const set = (step: FitStep) => {
            if (step) box.dataset.fit = step
            else delete box.dataset.fit
        }
        const fits = (step: FitStep) => box.scrollWidth <= box.clientWidth
            && (step === "wrap" ? linesOf(box) <= WRAP_LINES : box.scrollHeight <= box.clientHeight)
        const measure = () => {
            for (const step of steps) {
                set(step)
                if (fits(step)) return
            }
            set("small")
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

// The lines its words are laid out on, those the clamp hides included. A flag beside them is not a line.
function linesOf(box: HTMLElement): number {
    const bottoms = new Set<number>()
    const texts = document.createTreeWalker(box, NodeFilter.SHOW_TEXT)
    const range = document.createRange()
    for (let text = texts.nextNode(); text; text = texts.nextNode()) {
        range.selectNodeContents(text)
        for (const rect of range.getClientRects()) if (rect.width > 0) bottoms.add(Math.round(rect.bottom))
    }
    return bottoms.size
}
