import {cosmeticSets} from "../cosmeticSets.ts"
import "./captureEffect.css"

const SVG = "http://www.w3.org/2000/svg"
export const CREST_EVERY = 3

const designs = {
    [cosmeticSets.pl.effect.id]: feathers,
    [cosmeticSets.pw.effect.id]: lagoon,
    [cosmeticSets.void.effect.id]: voidPulse,
}

export function hasCaptureEffect(id?: string): id is keyof typeof designs {
    return id !== undefined && Object.hasOwn(designs, id)
}

// The view box is twice the live size. Group whole pieces so each moving part gets one transform.
function layer(svg: SVGSVGElement, motion: string) {
    const group = document.createElementNS(SVG, "g")
    group.setAttribute("class", motion)
    svg.append(group)
    return group
}

function paint(group: SVGGElement, colour: string, d: string, outline = 0) {
    const path = document.createElementNS(SVG, "path")
    path.setAttribute("d", d)
    path.setAttribute("fill", `var(--${colour})`)
    if (outline) {
        path.setAttribute("stroke", "var(--ink)")
        path.setAttribute("stroke-width", String(outline))
    }
    group.append(path)
}

function feathers(svg: SVGSVGElement, crest: boolean) {
    const wing = layer(svg, "capture-wing")
    paint(wing, "capture-red", `M78 51Q41 53 11 36Q16 57 39 64L24 63Q43 88 78 72Z`, 4)
    paint(wing, "capture-ruby", "M29 52Q55 61 74 59L72 72Q55 79 32 67L51 67Z")
    paint(wing, "action-light", "M19 44Q31 51 58 54Q40 57 24 50ZM35 67L55 70 42 71Z")
    paint(wing, "text", `M78 54Q59 26 6 12Q12 32 32 40L23 40Q41 58 76 63Z`, 4)
    paint(wing, "text-soft", `M19 25Q51 40 77 57L74 61Q48 56 34 45L53 49Z`)
    paint(wing, "ink", "M37 31L65 47 56 44Z")
    if (crest) {
        paint(wing, "text", "M76 53Q58 39 45 38L55 50 47 49Q57 65 77 68Z", 2.8)
        paint(wing, "text-soft", "M55 54Q65 58 71 56L75 66Q62 63 55 54Z")
        paint(wing, "gold", "M20 74L23 80 30 82 23 85 20 92 17 85 10 82 17 80Z", 2.5)
    }
    const other = layer(svg, "capture-wing capture-wing-right")
    const mirrored = wing.cloneNode(true) as SVGGElement
    mirrored.removeAttribute("class")
    mirrored.setAttribute("transform", "translate(160 0) scale(-1 1)")
    other.append(mirrored)

    if (!crest) {
        const spark = layer(svg, "capture-glint")
        paint(spark, "gold", "M80 33L86 48 102 53 86 59 80 76 74 59 58 53 74 48Z", 3)
        paint(spark, "cream", "M80 42L83 51 92 53 83 56 80 64 77 56 68 53 77 51Z")
        return
    }

    const eagle = layer(svg, "capture-eagle")
    paint(eagle, "text", "M78 64L58 87 70 88 80 97 90 88 102 87 82 64Z", 4)
    paint(eagle, "text-soft", "M80 94L73 85 69 84 78 70 92 85 86 86Z")
    paint(eagle, "text", `M63 44Q56 25 78 25Q96 24 98 43L105 53 98 52 102 64 95 62
        Q94 73 80 80Q64 72 64 59L57 62 63 48Z`, 4)
    paint(eagle, "text-soft", `M87 31Q94 40 89 50L83 60 91 56Q89 66 80 73L67 62Q69 71 80 77
        Q93 70 93 58L98 61 94 48 100 50 96 44Q95 35 87 31Z`)
    paint(eagle, "gold", "M73 40Q51 31 52 51Q57 45 66 50L73 46Z", 3)
    paint(eagle, "gold-shade", "M69 42L59 42 66 47Z")
    paint(eagle, "ink", "M67 32L83 35Q79 43 73 39L72 36Z")
    paint(eagle, "text", "M77 36L79 36 78 38Z")
    paint(eagle, "gold", "M67 26L61 10 73 16 79 5 87 16 99 10 93 28Q82 24 67 26Z", 3.5)
    paint(eagle, "gold-light", "M66 15L74 19 79 10 81 20 69 22Z")
    paint(eagle, "capture-red", "M76 21L80 16 84 21 80 24Z")
}

function lagoon(svg: SVGSVGElement, crest: boolean) {
    const moon = layer(svg, "capture-moon")
    paint(moon, "gold", "M28 42a31 31 0 1 1 62 0a31 31 0 1 1-62 0", 4)
    paint(moon, "gold-shade", "M73 17A29 29 0 0 1 36 60Q88 66 73 17Z")
    paint(moon, "gold-light", "M34 41Q36 17 61 15L54 21Q43 22 34 41Z")
    paint(moon, "cream", "M43 27Q47 20 57 19L50 22Z")

    const swell = layer(svg, "capture-swell")
    paint(swell, "capture-blue", `M8 52Q21 60 41 54T80 53Q105 57 113 49Q130 40 151 52
        Q146 79 110 87L118 90Q62 103 20 75L30 73Q14 68 8 52Z`, 4)
    paint(swell, "capture-deep", `M17 62Q23 70 43 73L30 75Q65 97 109 90L95 87Q130 83 143 64
        Q110 84 84 75Q34 75 17 62Z`)
    paint(swell, "freeze-light", `M13 57Q27 61 43 55T86 56Q67 54 46 61Q23 66 13 57Z`)

    const reflection = layer(svg, "capture-reflection")
    paint(reflection, "gold", `M28 59Q43 51 73 54L90 58 62 59 72 61Q49 59 28 59Z
        M43 66Q61 63 80 66L67 69 48 68ZM48 74L70 73 65 77 53 77ZM53 81L65 81 60 84Z`)
    paint(reflection, "cream", "M37 58Q48 53 69 56L60 57ZM50 66L65 66 61 68 50 68ZM54 75L62 75 58 76Z")

    const surf = layer(svg, "capture-surf")
    if (crest) {
        paint(surf, "capture-blue", `M73 81Q105 80 111 50Q113 37 103 40Q96 43 101 52
            Q80 41 96 27C120 7 147 32 148 61L139 57Q136 80 108 86Z`, 4)
        paint(surf, "freeze-light", `M99 48Q82 38 102 26Q124 14 140 43L130 39 130 46 120 40
            Q121 53 114 54Q120 28 103 35Q97 37 99 48Z`)
        paint(surf, "freeze", `M98 32Q118 18 130 33L119 31 124 35Q110 28 98 38Z`)
        paint(surf, "capture-deep", `M123 49Q124 70 94 80Q129 78 132 51L128 60Z`)
    }
    paint(surf, "freeze", `M78 82Q96 79 111 65L110 70Q123 68 135 57Q145 47 155 61
        Q149 59 143 67Q127 91 78 82Z`, 3)
    paint(surf, "text", "M98 79Q124 72 136 59Q143 53 150 58Q141 56 134 67L129 67 131 70Z")
    paint(surf, "capture-blue", "M94 82Q118 79 137 70Q124 84 94 82Z")

    const spray = layer(svg, "capture-glint")
    paint(spray, "freeze-light", `M15 46Q3 45 5 36Q13 33 15 46ZM143 27Q142 15 150 17Q154 24 143 27Z
        M131 83Q143 81 140 88Q134 95 131 83Z`, 2.5)
    paint(spray, "cream", "M27 8L31 16 39 19 31 22 27 30 24 22 15 19 24 16Z", 2.5)
}

function voidPulse(svg: SVGSVGElement, crest: boolean) {
    svg.classList.add("capture-void")
    // Both hooks sweep the same way around the tile. Leave the centre open on ordinary takes.
    const coil = layer(svg, "capture-coil")
    paint(coil, "capture-vein", `M78 70C48 73 32 54 41 36C47 24 61 24 63 36
        C70 13 38 7 26 30C19 42 21 55 27 64C16 60 8 53 6 42
        C4 65 21 75 37 77Q46 79 53 84Q39 83 32 95C45 85 60 98 78 70Z`, 3)
    paint(coil, "ink", `M71 74C45 77 21 47 45 26C32 31 28 44 31 54Q26 45 30 33
        C22 49 32 66 44 72Q24 70 14 60Q23 73 40 75Q56 77 62 82Z`)
    paint(coil, "void-muscle", `M23 52C19 26 46 3 61 25C47 12 27 30 23 52Z
        M34 46Q39 68 64 71Q40 72 34 46ZM9 53Q15 63 29 67Q14 66 9 53Z`)
    paint(coil, "void-glint", `M26 35Q33 15 50 19Q36 21 31 32ZM40 58Q48 66 56 68Q45 67 40 58Z
        M8 59Q14 71 33 75Q15 74 8 59ZM41 88Q53 84 60 85Q52 88 41 88Z`)
    paint(coil, "text", "M31 28Q35 21 44 20L37 24ZM25 38Q30 34 27 40Q24 43 25 38Z")
    const opposite = coil.cloneNode(true) as SVGGElement
    opposite.removeAttribute("class")
    opposite.setAttribute("transform", "rotate(180 80 52)")
    coil.append(opposite)

    const drops = layer(svg, "capture-drops")
    paint(drops, "capture-vein", `M16 33C2 25 9 15 14 20Q18 22 16 33ZM145 71C156 74 155 85 149 83Q144 82 145 71Z
        M138 16a4 4 0 1 1 8 0a4 4 0 1 1-8 0M16 81a3 3 0 1 1 6 0a3 3 0 1 1-6 0`, 2.5)
    paint(drops, "void-glint", "M11 27Q7 19 14 21ZM147 74Q154 78 149 80ZM139 17Q138 12 144 14ZM17 82Q17 79 21 80Z")

    if (!crest) {
        const glint = layer(svg, "capture-glint")
        paint(glint, "void-glint", "M66 65Q77 53 62 44Q76 50 94 39Q83 51 98 60Q84 54 66 65Z", 3)
        paint(glint, "text", "M73 59Q79 52 71 49Q80 52 87 45Q81 52 89 55Q80 52 73 59Z")
        return
    }

    const heart = layer(svg, "capture-heart")
    paint(heart, "capture-vein", `M58 48C61 32 73 32 70 20Q68 10 54 5C68 6 76 9 79 19
        Q85 17 89 19Q90 9 98 5Q92 13 96 23Q104 28 100 44L88 50
        C94 25 77 25 81 44Z`, 3)
    paint(heart, "void-muscle", "M74 32Q78 13 95 26Q81 20 74 32ZM66 10Q75 12 74 23Z")
    paint(heart, "capture-vein", `M78 42C69 23 43 33 49 58C54 78 79 91 96 93
        Q103 94 103 85C103 70 115 56 108 42C103 31 86 31 78 42Z`, 4)
    paint(heart, "ink", `M51 53C53 41 66 36 78 47C87 35 103 39 106 48
        Q109 54 104 64Q100 56 96 55Q103 65 98 79Q98 88 93 88
        Q59 80 56 58Q62 65 75 68Q59 62 61 52Z`)
    paint(heart, "void-muscle", `M50 54Q50 29 71 38Q55 38 50 54ZM81 43Q94 29 105 42
        Q92 36 81 43ZM56 66Q65 78 84 86Q65 82 56 66Z
        M60 49Q80 48 89 62Q85 54 90 44Q87 58 95 70Q90 67 89 65Q79 60 74 60
        L84 60Q75 51 60 49Z`)
    paint(heart, "void-glint", `M52 49Q54 35 67 37Q58 39 57 45ZM84 41Q92 32 101 39Z
        M60 49Q72 47 79 54Q71 50 60 49ZM72 84Q85 91 98 91Q88 95 72 84Z
        M75 28Q80 17 89 23Q81 22 75 28Z`)
    paint(heart, "text", "M54 43Q56 37 63 37L59 41ZM52 51a2 2 0 1 0 4 0a2 2 0 1 0-4 0")
}

// Two templates per design, built on first use. Never attach a React root, parse markup or read a store per particle.
const templates = new Map<string, SVGSVGElement>()

export function captureEffect(design: string | undefined, streak: number) {
    if (!hasCaptureEffect(design)) return
    const crest = streak % CREST_EVERY === 0
    const key = `${design}:${crest}`
    let svg = templates.get(key)
    if (!svg) {
        svg = document.createElementNS(SVG, "svg")
        svg.setAttribute("class", crest ? "capture-effect capture-crest" : "capture-effect")
        svg.setAttribute("viewBox", "0 0 160 104")
        svg.setAttribute("stroke-linejoin", "round")
        svg.setAttribute("aria-hidden", "true")
        designs[design](svg, crest)
        templates.set(key, svg)
    }
    return svg.cloneNode(true) as SVGSVGElement
}
