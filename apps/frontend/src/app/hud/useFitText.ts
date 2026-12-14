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

// A face may overflow its line box by its tall accents: only half a line more counts as a line cut off.
function fits(element: HTMLElement): boolean {
    return element.scrollWidth <= element.clientWidth + 1
        && element.scrollHeight <= element.clientHeight + parseFloat(getComputedStyle(element).fontSize) / 2
}
