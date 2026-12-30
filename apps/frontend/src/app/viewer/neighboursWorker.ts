import type {BoardScale} from "@clickplanet/globe/domain/boardScale.ts"
import {indexNeighbours, Neighbours} from "../../domain/neighbours.ts"
import {frontRange, type HeldRange} from "../../domain/front.ts"

export type NeighbourQuestion = {positions: Float32Array, scale: BoardScale} | HeldRange

let neighbours: Neighbours

self.onmessage = ({data}: MessageEvent<NeighbourQuestion>) => {
    if ("positions" in data) {
        const index = indexNeighbours(data.positions, data.scale)
        neighbours = new Neighbours(data.positions, data.scale, index)
        // The page can use the index at once. Keep this copy until the initial ranges are read.
        self.postMessage(index)
        return
    }
    const batch = frontRange(neighbours, data)
    self.postMessage(batch, {transfer: [batch.held.buffer, batch.adjacent.buffer]})
}
