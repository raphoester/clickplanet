import {RefObject, useLayoutEffect} from "react"

// Steps a text down through `steps`, classes from larger to smaller (a last one may let it wrap), until it fits its box
// in both directions; a text the last step cannot fit is cut by its own CSS. Measured at each resize, each change of
// the words and each font that ends loading: a face that lands late makes the words wider.
export function useFitText(text: RefObject<HTMLElement | null>, steps: readonly string[]): void {
    useLayoutEffect(() => {
        const element = text.current
        if (!element || typeof ResizeObserver === "undefined") return
        // A face may overflow its line box by its tall accents: only half a line more counts as a line cut off.
        const fits = () => element.scrollWidth <= element.clientWidth + 1
            && element.scrollHeight <= element.clientHeight + parseFloat(getComputedStyle(element).fontSize) / 2
        const measure = () => {
            element.classList.remove(...steps)
            for (const step of steps) {
                if (fits()) return
                element.classList.add(step)
                if (fits()) return
                element.classList.remove(step)
            }
            element.classList.add(steps[steps.length - 1])
        }
        measure()
        const observer = new ResizeObserver(measure)
        observer.observe(element.parentElement ?? element)
        const words = new MutationObserver(measure)
        words.observe(element, {subtree: true, characterData: true, childList: true})
        document.fonts?.addEventListener("loadingdone", measure)
        return () => {
            observer.disconnect()
            words.disconnect()
            document.fonts?.removeEventListener("loadingdone", measure)
        }
    }, [text, steps])
}
