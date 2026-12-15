import {useEffect} from "react"

export const MOMENTS_BOTTOM = "--moments-bottom"

// A moment's frame stands this far over its drop, its tilt and its shadow.
const DROP_PX = 10

// Publishes where the moment lines under the status bar end (the quiz's banner, a news line, the push ask), so an open
// sheet starts under them rather than hide them. The moments are fixed children of `moments`; one placed lower down
// the screen (a card in its middle) is not a line and does not count. Measured from the layout, not the drawn box, so a
// line sliding in or fading out does not move the sheet at each frame.
export function useMomentsEdge(moments: HTMLElement | null) {
    useEffect(() => {
        if (!moments) return
        const style = document.documentElement.style
        const sizes = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(() => publish())

        const publish = () => {
            let bottom = 0
            for (const child of moments.children) {
                if (!(child instanceof HTMLElement) || child.offsetHeight === 0) continue
                if (getComputedStyle(child).position !== "fixed") continue
                if (child.offsetTop > window.innerHeight * 0.4) continue
                bottom = Math.max(bottom, child.offsetTop + child.offsetHeight + DROP_PX)
            }
            if (bottom > 0) style.setProperty(MOMENTS_BOTTOM, `${Math.ceil(bottom)}px`)
            else style.removeProperty(MOMENTS_BOTTOM)
        }

        const watch = () => {
            sizes?.disconnect()
            for (const child of moments.children) sizes?.observe(child)
            publish()
        }
        watch()
        const lines = new MutationObserver(watch)
        lines.observe(moments, {childList: true})
        window.addEventListener("resize", publish)

        return () => {
            lines.disconnect()
            sizes?.disconnect()
            window.removeEventListener("resize", publish)
            style.removeProperty(MOMENTS_BOTTOM)
        }
    }, [moments])
}
