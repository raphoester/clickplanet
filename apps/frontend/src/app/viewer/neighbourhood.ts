import type {BoardScale} from "@clickplanet/globe/domain/boardScale.ts"
import {Neighbours, type NeighbourIndex} from "../../domain/neighbours.ts"
import type {FrontRange} from "../../domain/front.ts"
import type {TileRange} from "../../backends/backend.ts"
import type {NeighbourQuestion} from "./neighboursWorker.ts"

// Only a guided visit is certain to need the index after the first read. Prepare it while the
// batches arrive. An earlier action, or a worker that failed to start, can still use it synchronously.
export function neighbourhoodOf(positions: Float32Array, scale: BoardScale, guided: boolean, signal: AbortSignal) {
    let neighbours: Neighbours | undefined
    let worker: Worker | undefined
    let prepared: Map<number, FrontRange> | undefined
    const stop = () => {
        signal.removeEventListener("abort", stop)
        worker?.terminate()
        worker = undefined
        prepared = undefined
    }

    if (guided && !signal.aborted) {
        try {
            worker = new Worker(new URL("./neighboursWorker.ts", import.meta.url), {type: "module"})
            signal.addEventListener("abort", stop, {once: true})
            worker.onmessage = ({data}: MessageEvent<NeighbourIndex | FrontRange>) => {
                if (!worker) return
                if ("heads" in data) neighbours = new Neighbours(positions, scale, data)
                else (prepared ??= new Map()).set(data.start, data)
            }
            worker.onerror = worker.onmessageerror = stop
            // The globe keeps its positions. Only the worker's temporary copy goes away on termination.
            worker.postMessage({positions, scale} satisfies NeighbourQuestion)
        } catch {
            stop()
        }
    }

    const prepare = ({start, end}: TileRange, flag: string, ownerOf: (tile: number) => string | undefined) => {
        if (!worker) return
        const held = new Uint8Array(end - start + 1)
        for (let i = 0; i < held.length; i++) {
            if (ownerOf(start + i) === flag) held[i] = 1
        }
        try {
            worker.postMessage({start, held} satisfies NeighbourQuestion, [held.buffer])
        } catch {
            stop()
        }
    }

    // Never wait for the worker. The caller follows any missing ranges normally.
    const finish = () => {
        const ranges = prepared
        stop()
        return ranges
    }
    const get = () => {
        if (worker) stop()
        return neighbours ??= new Neighbours(positions, scale)
    }
    return {get, prepare, finish, stop}
}
