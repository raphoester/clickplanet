import {translator} from "../../../i18n/page.ts"

export function percentOf(share: number): string {
    return translator().number(share, {style: "percent", maximumFractionDigits: share < 0.1 ? 1 : 0})
}

export function apartPercents(tiles: number[], total: number): string[] {
    const fine = tiles.some((n) => n > 0 && n / total < 0.1) ? 1 : 0
    for (let digits = fine; ; digits++) {
        const shown = tiles.map((n) => translator().number(n / total, {style: "percent", minimumFractionDigits: digits, maximumFractionDigits: digits}))
        if (digits >= 3 || tiles.every((a, i) => tiles.every((b, j) => a === b || shown[i] !== shown[j]))) return shown
    }
}
