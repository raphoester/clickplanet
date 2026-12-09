// Whether a point in normalised device coordinates is outside the screen.
export function offScreen(ndc: {x: number, y: number}): boolean {
    return Math.abs(ndc.x) > 1 || Math.abs(ndc.y) > 1
}
