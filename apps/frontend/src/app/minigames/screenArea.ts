export const TUNED_SCREEN = {width: 390, height: 844}

const TUNED_ASPECT = TUNED_SCREEN.width / TUNED_SCREEN.height

export function acrossWidth(across: number, width: number, height: number): number {
    if (width <= 0 || height <= 0) return across
    return across * Math.sqrt(width / height / TUNED_ASPECT)
}

export function acrossShortSide(across: number, width: number, height: number): number {
    if (width <= 0 || height <= 0) return across
    return acrossWidth(across, width, height) / Math.max(1, width / height)
}
