export const TUNED_SCREEN = {width: 390, height: 844}

export const AREA_CAP = 2.5

export function pixelsPerUnit(across: number, width: number, height: number): number {
    const tuned = TUNED_SCREEN.width / across
    const zoom = Math.min(tuned, width / across)
    const area = width * height / (zoom * zoom)
    const most = AREA_CAP * across * TUNED_SCREEN.height / tuned
    return area > most ? zoom * Math.sqrt(area / most) : zoom
}

export function acrossWidth(across: number, width: number, height: number): number {
    if (width <= 0 || height <= 0) return across
    return width / pixelsPerUnit(across, width, height)
}

export function acrossShortSide(across: number, width: number, height: number): number {
    if (width <= 0 || height <= 0) return across
    return Math.min(width, height) / pixelsPerUnit(across, width, height)
}
