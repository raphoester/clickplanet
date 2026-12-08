const SVG_NS = "http://www.w3.org/2000/svg"

// A curling wave, the sea bomb's mark: what the arrow to a wave off screen carries.
export const WAVE_CREST = "M10 70 C22 70 26 40 46 30 C64 22 82 32 84 48 C74 40 60 42 58 54 C56 64 66 70 90 70 Z"

export function waveMarkSvg(className: string): SVGSVGElement {
    const svg = document.createElementNS(SVG_NS, "svg")
    svg.setAttribute("viewBox", "0 0 100 100")
    svg.setAttribute("class", className)
    svg.setAttribute("aria-hidden", "true")

    const crest = document.createElementNS(SVG_NS, "path")
    crest.setAttribute("d", WAVE_CREST)
    crest.style.setProperty("fill", "var(--cream)")
    crest.style.setProperty("stroke", "var(--ink)")
    crest.setAttribute("stroke-width", "7")
    crest.setAttribute("stroke-linejoin", "round")

    svg.append(crest)

    return svg
}
