import {useEffect, useState} from "react";

// Whether a scroller has more below what it shows: ScrollArea's own fade, and any scroller that draws its own.
export function useMoreBelow(scroller: HTMLElement | null): boolean {
    const [more, setMore] = useState(false)

    useEffect(() => {
        if (!scroller) return

        const measure = () => {
            const overflow = getComputedStyle(scroller).overflowY
            const scrolls = overflow === "auto" || overflow === "scroll"
            setMore(scrolls && scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight > 1)
        }
        const resizes = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(measure)
        const watch = () => {
            resizes?.disconnect()
            resizes?.observe(scroller)
            for (const child of scroller.children) resizes?.observe(child)
        }
        const mutations = new MutationObserver(() => {
            watch()
            measure()
        })

        watch()
        measure()
        mutations.observe(scroller, {childList: true})
        scroller.addEventListener("scroll", measure, {passive: true})

        return () => {
            scroller.removeEventListener("scroll", measure)
            mutations.disconnect()
            resizes?.disconnect()
        }
    }, [scroller])

    return more
}
