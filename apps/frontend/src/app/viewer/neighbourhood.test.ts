import {afterEach, describe, expect, it, vi} from "vitest"
import {EARTH_1_SCALE} from "@clickplanet/globe/domain/boardScale.ts"
import {indexNeighbours} from "../../domain/neighbours.ts"
import {neighbourhoodOf} from "./neighbourhood.ts"

const positions = Float32Array.of(1, 0, 0, 1, 0.004, 0)

function prepare(guided = true) {
    const worker = {postMessage: vi.fn(), terminate: vi.fn()} as unknown as Worker
    vi.stubGlobal("Worker", vi.fn(() => worker))
    const controller = new AbortController()
    const guide = neighbourhoodOf(positions, EARTH_1_SCALE, guided, controller.signal)
    const sendIndex = () => worker.onmessage!(new MessageEvent("message", {data: indexNeighbours(positions, EARTH_1_SCALE)}))
    return {get: guide.get, worker, controller, sendIndex, guide}
}

describe("neighbourhoodOf", () => {
    afterEach(() => vi.unstubAllGlobals())

    it("only starts a worker for a guided visit", () => {
        const {get} = prepare(false)
        expect(Worker).not.toHaveBeenCalled()
        expect(get().of(1)).toEqual([2])
    })

    it("takes the ranges already computed and reuses the index after the first read", () => {
        const {get, worker, sendIndex, guide} = prepare()
        expect(worker.postMessage).toHaveBeenCalledWith({positions, scale: EARTH_1_SCALE})
        sendIndex()
        expect(worker.terminate).not.toHaveBeenCalled()
        const held = Uint8Array.of(1, 0)
        guide.prepare({start: 1, end: 2}, "fr", tile => tile === 1 ? "fr" : "de")
        expect(worker.postMessage).toHaveBeenLastCalledWith({start: 1, held}, [held.buffer])
        const batch = {start: 1, held, adjacent: Uint32Array.of(2)}
        worker.onmessage!(new MessageEvent("message", {data: batch}))
        expect(guide.finish()?.get(1)).toEqual(batch)
        expect(guide.finish()).toBeUndefined()
        expect(worker.terminate).toHaveBeenCalledOnce()
        expect(get().of(1)).toEqual([2])
        expect(get()).toBe(get())
    })

    it("answers an early action once, ignoring a late message", () => {
        const {get, worker, sendIndex} = prepare()
        const now = get()
        expect(now.of(1)).toEqual([2])
        expect(worker.terminate).toHaveBeenCalledOnce()
        sendIndex()
        expect(get()).toBe(now)
    })

    it("terminates when the globe is disposed, even before a message arrives", () => {
        const {controller, worker, sendIndex} = prepare()
        controller.abort()
        sendIndex()
        expect(worker.terminate).toHaveBeenCalledOnce()
    })

    it("keeps a ready index but discards a partial front when the globe sleeps", () => {
        const {guide, worker, sendIndex} = prepare()
        sendIndex()
        worker.onmessage!(new MessageEvent("message", {data: {start: 1, held: Uint8Array.of(1, 0), adjacent: Uint32Array.of(2)}}))
        guide.stop()
        guide.prepare({start: 1, end: 2}, "fr", () => { throw new Error("asleep") })
        expect(guide.finish()).toBeUndefined()
        expect(worker.terminate).toHaveBeenCalledOnce()
        expect(guide.get().of(1)).toEqual([2])
    })

    it("handles a worker blocked by the browser or a failed transfer", () => {
        vi.stubGlobal("Worker", vi.fn(() => { throw new Error("worker not permitted") }))
        const local = neighbourhoodOf(positions, EARTH_1_SCALE, true, new AbortController().signal)
        expect(local.get().of(2)).toEqual([1])
        const {guide, worker, sendIndex} = prepare()
        sendIndex()
        vi.mocked(worker.postMessage).mockImplementationOnce(() => { throw new Error("transfer failed") })
        guide.prepare({start: 1, end: 2}, "fr", () => "fr")
        expect(worker.terminate).toHaveBeenCalledOnce()
        expect(guide.finish()).toBeUndefined()
        expect(guide.get().of(1)).toEqual([2])
    })

    it("falls back after a worker failure or when workers are unavailable", () => {
        const {get, worker} = prepare()
        worker.onerror!({} as ErrorEvent)
        expect(worker.terminate).toHaveBeenCalledOnce()
        expect(get().of(1)).toEqual([2])
        vi.stubGlobal("Worker", undefined)
        expect(neighbourhoodOf(positions, EARTH_1_SCALE, true, new AbortController().signal).get().of(1)).toEqual([2])
    })
})
