import {translator} from "../../../i18n/page.ts"
import {FLAG_HZ, type Point} from "./types.ts"

export function seconds(ticks: number, precision: number) {
    return translator().number(ticks / FLAG_HZ, {style: "unit", unit: "second", unitDisplay: "narrow",
        minimumFractionDigits: precision, maximumFractionDigits: precision})
}

// Inverse gnomonic projection, as in provinceFor and provinceOfGrid.
// Each point is the direction (unit*x, unit*y, 1) on the globe. atan2 of
// the cross and dot products gives the arc without rounding tiny steps away.
export function ribbonKm(trail: readonly Point[], unit: number) {
    let radians = 0
    for (let i = 1; i < trail.length; i++) {
        const a = trail[i - 1], b = trail[i]
        const cross = unit * Math.hypot(a.x - b.x, a.y - b.y, unit * (a.x * b.y - a.y * b.x))
        radians += Math.atan2(cross, 1 + unit * unit * (a.x * b.x + a.y * b.y))
    }
    return radians * 6371
}

export function lengthOf(trail: readonly Point[], unit: number) {
    return translator().number(ribbonKm(trail, unit), {style: "unit", unit: "kilometer", maximumFractionDigits: 0})
}
