import {translator} from "../../../i18n/page.ts"
import {FLAG_HZ} from "./types.ts"

export function seconds(ticks: number, precision: number) {
    return translator().number(ticks / FLAG_HZ, {style: "unit", unit: "second", unitDisplay: "narrow",
        minimumFractionDigits: precision, maximumFractionDigits: precision})
}

// In game metres (ten per flight tile), independent of the province's real surface.
export function metres(points: number, speed: number) {
    return translator().number(points * speed * 10 / FLAG_HZ, {style: "unit", unit: "meter", maximumFractionDigits: 0})
}
