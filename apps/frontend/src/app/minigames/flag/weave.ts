import flagFit from "@flag-atlas/flagFit.json"

const fits: Record<string, {stretch: boolean, vertical?: boolean}> = flagFit

// Keep the stripes running along the flight. Every other flag, including
// pictures without a known axis, gets a full repeat at its own aspect ratio.
export function bandsOf(code: string) {
    const fit = fits[code]
    if (!fit?.stretch) return undefined
    return fit.vertical ? "vertical" : "horizontal"
}
