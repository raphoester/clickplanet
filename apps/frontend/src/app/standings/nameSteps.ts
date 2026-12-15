import {FitOptions} from "@clickplanet/ui/useFitSteps.ts"

// A name takes the steps in order until it fits its box: whole, then one size smaller, then on two lines, then (in the
// board's table) the smallest size on as many lines as it needs. A line breaks only between words. A name that fits
// none is cut on one line, smaller.
export const NAME_STEPS = ["", "small", "wrap", "tight"] as const

export const NAME_FIT: FitOptions = {mark: "data", fits, fallback: "small"}

// Not one pixel wider, or the ellipsis already hides a letter. A face may overflow its line box by its tall accents:
// only half a line more counts as a third line, hidden by the clamp.
function fits(element: HTMLElement): boolean {
    return element.scrollWidth <= element.clientWidth
        && element.scrollHeight <= element.clientHeight + parseFloat(getComputedStyle(element).fontSize) / 2
}
