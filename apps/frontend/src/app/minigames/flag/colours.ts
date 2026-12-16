import {Color, SRGBColorSpace} from "three"
import {pictureColours} from "@clickplanet/globe/flagPictureColours.ts"
import palettes from "@flag-atlas/flagPalette.json"
import {flagCatalog} from "../../flags/flagsStore.ts"

const built: Record<string, string[]> = palettes
const WHITE = 0xffffff
const RED = 0xff5055
const GOLD = 0xffd323
const GREEN = 0x36e782
const BLUE = 0x5599ff
const FALLBACK = [BLUE, GOLD, GREEN, RED]

// Keep the flag's hue but lift dark inks for the HUD. A shared set of bright paints
// also stops two subtly different reds from counting as different team colours.
function paint(colour: Color): number | undefined {
    const {h, s, l} = colour.getHSL({h: 0, s: 0, l: 0}, SRGBColorSpace)
    if (l > 0.92 || s < 0.2 || l < 0.1) return l > 0.6 ? WHITE : undefined
    const hue = 360 * h
    if (hue < 17 || hue >= 340) return RED
    if (hue < 40) return 0xff9135
    if (hue < 73) return GOLD
    if (hue < 103) return 0xa2ed46
    if (hue < 158) return GREEN
    if (hue < 180) return 0x35e5be
    if (hue < 205) return 0x4cd5ff
    if (hue < 250) return BLUE
    if (hue < 290) return 0xad84ff
    return 0xff68ba
}

async function options(code: string): Promise<number[]> {
    // Built flags never need canvas readback. Only custom flags use their own image,
    // and only its leading colour, as the remaining buckets can be edge pixels.
    const palette = built[code]
    if (palette) {
        const colours = [...new Set(palette.map(hex => paint(new Color(hex))).filter(c => c !== undefined))]
        // Prefer the emblem on a white field, e.g. Japan's red disc.
        if (colours.length === 2 && colours[0] === WHITE) colours.reverse()
        return colours.length ? colours : [WHITE]
    }
    const picture = flagCatalog().pictureOf(code)
    if (!picture) return FALLBACK
    let timer: ReturnType<typeof setTimeout> | undefined
    try {
        const [main] = await Promise.race([
            pictureColours(picture.url),
            new Promise<[]>(resolve => { timer = setTimeout(() => resolve([]), 500) }),
        ])
        if (main) return [paint(new Color().setRGB(main.r / 255, main.g / 255, main.b / 255, SRGBColorSpace)) ?? WHITE]
    } catch {
        // A blocked image must not prevent a match from starting.
    } finally {
        clearTimeout(timer)
    }
    return FALLBACK
}

function distance(a: number, b: number) {
    const r = (a >> 16) - (b >> 16)
    const g = ((a >> 8) & 255) - ((b >> 8) & 255)
    const blue = (a & 255) - (b & 255)
    return 2 * r * r + 4 * g * g + 3 * blue * blue
}

// At most four teams. Maximise separation of the closest pair, then prefer more
// prominent flag colours once the pair is already easy to distinguish.
function choose(palettes: number[][]) {
    let best: number[] = []
    let apart = -1, cost = Infinity
    const current: number[] = []
    function visit(nearest: number, rank: number) {
        if (nearest < apart || (nearest === apart && rank >= cost)) return
        if (current.length === palettes.length) {
            best = current.slice()
            apart = nearest
            cost = rank
            return
        }
        palettes[current.length].forEach((colour, i) => {
            let next = nearest
            for (const other of current) next = Math.min(next, distance(colour, other))
            current.push(colour)
            visit(next, rank + i)
            current.pop()
        })
    }
    visit(260 ** 2, 0)
    return {best, apart}
}

// When several flags are identical in colour, use nearby shades of their own paint.
function shades(colour: number) {
    if (colour === WHITE) return [0xa6b8d5, 0xffdeba, 0xcffff2]
    const {h, s} = new Color(colour).getHSL({h: 0, s: 0, l: 0}, SRGBColorSpace)
    return [h - 0.055, h + 0.055, h].map((hue, i) =>
        new Color().setHSL(hue, s, i === 2 ? 0.84 : 0.7, SRGBColorSpace).getHex())
}

export async function flightColours(teams: readonly string[]): Promise<string[]> {
    // Break ties by country code, independent of the pilot and roster order.
    const codes = [...new Set(teams)].sort()
    const choices = await Promise.all(codes.map(options))
    const primary = choose(choices)
    const best = primary.apart ? primary.best : choose(choices.map(c => [...c, ...shades(c[0])])).best
    return teams.map(code => "#" + best[codes.indexOf(code)].toString(16).padStart(6, "0"))
}
