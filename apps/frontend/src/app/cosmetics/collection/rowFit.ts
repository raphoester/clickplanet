import {type RefObject, useLayoutEffect} from "react"

// A row of choices that stays one line when it fits, and becomes two even rows when it does not: never a word cut at
// the edge, never one choice alone on a line, never a sideways scroll. It measures the row on one line each time its
// width or a choice's width changes (a display face loads after the first measure), and writes the answer as data-rows.
export function useRowFit(row: RefObject<HTMLElement | null>) {
    useLayoutEffect(() => {
        const element = row.current
        if (!element) return
        const fit = () => {
            element.dataset.rows = "1"
            element.dataset.rows = element.scrollWidth > element.clientWidth + 1 ? "2" : "1"
        }
        fit()
        void document.fonts?.ready.then(fit)
        const observer = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(fit)
        observer?.observe(element)
        for (const choice of element.children) observer?.observe(choice)
        return () => observer?.disconnect()
    }, [row])
}
