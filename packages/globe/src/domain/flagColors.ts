// A flag's colours, as an arrow wears them: the most of its picture first, white, grey and black only when it has no
// other, and softened so the arrow reads over the flags painted on the map.
export type Colour = {r: number, g: number, b: number}

// Pixels are counted in buckets of this many levels a channel.
const BUCKET = 32

// A colour with less saturation or lightness than this is white, grey or black.
const GREY = 0.2

const DARK = 0.12

const BRIGHT = 0.92

// Two flags' colours closer than this many degrees of hue, both coloured, read as one.
const SAME_HUE = 25

const SOFTER = 0.8

const LIGHTEST = 0.62

const DARKEST = 0.45

// rgba: a picture's pixels, 4 bytes each. The colours it shows, the most first.
export function coloursOf(rgba: ArrayLike<number>): Colour[] {
    const buckets = new Map<number, {count: number, r: number, g: number, b: number}>()
    for (let i = 0; i + 3 < rgba.length; i += 4) {
        if (rgba[i + 3] < 128) continue
        const key = Math.floor(rgba[i] / BUCKET) * 64 + Math.floor(rgba[i + 1] / BUCKET) * 8 + Math.floor(rgba[i + 2] / BUCKET)
        const bucket = buckets.get(key) ?? {count: 0, r: 0, g: 0, b: 0}
        bucket.count++
        bucket.r += rgba[i]
        bucket.g += rgba[i + 1]
        bucket.b += rgba[i + 2]
        buckets.set(key, bucket)
    }
    const ranked = [...buckets.values()].sort((a, b) => b.count - a.count)
        .map(({count, r, g, b}) => ({r: r / count, g: g / count, b: b / count}))
    return [...ranked.filter((colour) => !isPlain(colour)), ...ranked.filter(isPlain)]
}

// Each leader its own colour: its most, unless a leader before it took that hue, then its next.
export function arrowColoursOf(leaders: readonly string[], coloursOfLeader: (leader: string) => readonly Colour[]): Map<string, string> {
    const chosen = new Map<string, Colour>()
    for (const leader of leaders) {
        if (chosen.has(leader)) continue
        const colours = coloursOfLeader(leader)
        const taken = [...chosen.values()]
        const free = colours.find((colour) => taken.every((other) => !alike(colour, other)))
        chosen.set(leader, free ?? colours[0] ?? {r: 255, g: 201, b: 60})
    }
    return new Map([...chosen].map(([leader, colour]) => [leader, softened(colour)]))
}

function alike(a: Colour, b: Colour): boolean {
    const [hueA, saturationA, lightnessA] = hslOf(a)
    const [hueB, saturationB, lightnessB] = hslOf(b)
    if (isPlain(a) || isPlain(b)) return isPlain(a) === isPlain(b) && Math.abs(lightnessA - lightnessB) < 0.3
    const apart = Math.abs(hueA - hueB)
    return Math.min(apart, 360 - apart) < SAME_HUE && Math.abs(saturationA - saturationB) < 0.5
}

function isPlain(colour: Colour): boolean {
    const [, saturation, lightness] = hslOf(colour)
    return saturation < GREY || lightness < DARK || lightness > BRIGHT
}

function softened(colour: Colour): string {
    const [hue, saturation, lightness] = hslOf(colour)
    return `hsl(${hue.toFixed(0)} ${(saturation * SOFTER * 100).toFixed(0)}% ${(Math.min(LIGHTEST, Math.max(DARKEST, lightness)) * 100).toFixed(0)}%)`
}

function hslOf({r, g, b}: Colour): [number, number, number] {
    const [red, green, blue] = [r / 255, g / 255, b / 255]
    const most = Math.max(red, green, blue)
    const least = Math.min(red, green, blue)
    const lightness = (most + least) / 2
    if (most === least) return [0, 0, lightness]
    const range = most - least
    const saturation = range / (1 - Math.abs(2 * lightness - 1))
    const hue = most === red ? ((green - blue) / range + 6) % 6 : most === green ? (blue - red) / range + 2 : (red - green) / range + 4
    return [hue * 60, saturation, lightness]
}
