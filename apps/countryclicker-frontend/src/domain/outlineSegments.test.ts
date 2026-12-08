import {describe, expect, it} from "vitest"
import {outlineSegments} from "./outlineSegments.ts"

describe("the outline's pieces", () => {
    it("joins each corner of a run to the next, and never one run to the next", () => {
        const {from, to} = outlineSegments({
            runs: Uint32Array.from([3, 2]),
            sides: Uint16Array.from([0, 1, 1, 2]),
            corners: Int16Array.from([1, 1, 1, 2, 2, 2, 3, 3, 3, 7, 7, 7, 8, 8, 8]),
        })

        expect([...from]).toEqual([1, 1, 1, 2, 2, 2, 7, 7, 7])
        expect([...to]).toEqual([2, 2, 2, 3, 3, 3, 8, 8, 8])
    })
})
