import {RefObject, useLayoutEffect} from "react"

// The steps a title takes, in order, until it fits its column: whole, then without its logo, then smaller.
const STEPS = ["", "bare", "small"] as const

// Fits the shop's title beside its pills: the pills keep their size, and the title gives way, never touching them.
export function useTitleFit(title: RefObject<HTMLElement | null>) {
    useLayoutEffect(() => {
        const heading = title.current
        if (!heading || typeof ResizeObserver === "undefined") return
        const measure = () => {
            for (const step of STEPS) {
                if (step) heading.dataset.fit = step
                else delete heading.dataset.fit
                if (heading.scrollWidth <= heading.clientWidth + 1) return
            }
        }
        measure()
        const observer = new ResizeObserver(measure)
        observer.observe(heading)
        const words = new MutationObserver(measure)
        words.observe(heading, {subtree: true, characterData: true, childList: true})
        document.fonts?.addEventListener("loadingdone", measure)
        return () => {
            observer.disconnect()
            words.disconnect()
            document.fonts?.removeEventListener("loadingdone", measure)
        }
    }, [title])
}
