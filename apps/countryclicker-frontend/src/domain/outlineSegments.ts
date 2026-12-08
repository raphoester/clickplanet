import type {BorderLineData} from "./borderLinesFile.ts"

// ClickPlanet's outlineSegments (apps/frontend/src/domain/outlineSets.ts). A piece runs from one corner of a run to the
// next: a run of n corners is n - 1 pieces.
export type Segments = {from: Int16Array, to: Int16Array}

export function outlineSegments(data: BorderLineData): Segments {
    const pieces = data.corners.length / 3 - data.runs.length
    const from = new Int16Array(pieces * 3)
    const to = new Int16Array(pieces * 3)

    let at = 0, piece = 0
    for (const corners of data.runs) {
        from.set(data.corners.subarray(at * 3, (at + corners - 1) * 3), piece * 3)
        to.set(data.corners.subarray((at + 1) * 3, (at + corners) * 3), piece * 3)
        piece += corners - 1
        at += corners
    }
    return {from, to}
}
