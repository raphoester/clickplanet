import {RefObject, useMemo} from "react"
import {useFitSteps} from "@clickplanet/ui/useFitSteps.ts"

// Steps a text down through `steps`, classes from larger to smaller (a last one may let it wrap), until it fits its box
// in both directions; a text the last step cannot fit is cut by its own CSS. Its parent is watched: its own box follows
// its words.
// The step kept when none fits is the last, unless `fallback` names another.
export function useFitText(text: RefObject<HTMLElement | null>, steps: readonly string[], fallback?: string): void {
    const all = useMemo(() => ["", ...steps], [steps])
    useFitSteps(text, all, {fits, fallback, watch: "parent"})
}

// A face may overflow its line box by its tall accents: only half a line more counts as a line cut off. Both widths are
// to the fraction of a pixel: scrollWidth and clientWidth round, so a name 0.5px too wide passed and was drawn
// "FRANKREI…", and one in a box cut to its words failed at every size.
function fits(element: HTMLElement): boolean {
    const style = getComputedStyle(element)
    const room = element.getBoundingClientRect().width - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight)
    return element.scrollWidth <= element.clientWidth + 1 && wordsWidth(element) <= room + 0.1
        && element.scrollHeight <= element.clientHeight + parseFloat(style.fontSize) / 2
}

function wordsWidth(element: HTMLElement): number {
    if (typeof document.createRange !== "function") return 0
    const range = document.createRange()
    range.selectNodeContents(element)
    return range.getBoundingClientRect?.().width ?? 0
}
