import {type RefObject, useLayoutEffect} from "react"

// Marks a row that scrolls sideways with the sides that hide more of it, so its CSS fades only those sides.
export function useScrollFade(row: RefObject<HTMLElement | null>) {
    useLayoutEffect(() => {
        const element = row.current
        if (!element) return
        const mark = () => {
            const start = Math.abs(element.scrollLeft)
            const hidden = element.scrollWidth - element.clientWidth
            element.dataset.moreStart = String(start > 1)
            element.dataset.moreEnd = String(hidden - start > 1)
        }
        mark()
        element.addEventListener("scroll", mark, {passive: true})
        const observer = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(mark)
        observer?.observe(element)
        return () => {
            element.removeEventListener("scroll", mark)
            observer?.disconnect()
        }
    }, [row])
}
