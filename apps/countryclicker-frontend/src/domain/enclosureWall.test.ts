import {describe, expect, it} from "vitest"
import {enclosureWall} from "./enclosureWall.ts"
import type {TileGraph} from "./tileGraph.ts"

const FRANCE = 1
const SPAIN = 2

// A row of six tiles, 1 to 6, each touching the next.
const row: TileGraph = {at: Uint32Array.from([0, 1, 3, 5, 7, 9, 10]), to: Uint32Array.from([2, 1, 3, 2, 4, 3, 5, 4, 6, 5])}

describe("enclosureWall", () => {
    it("is the closing tile and the owner's tiles around the filled ones", () => {
        const owners = Uint8Array.from([SPAIN, FRANCE, 0, SPAIN, FRANCE, FRANCE])

        expect(enclosureWall(row, 5, [3, 4], FRANCE, owners)).toEqual([5, 2])
    })

    it("keeps the closing tile when the map has not shown its take yet", () => {
        const owners = Uint8Array.from([SPAIN, FRANCE, 0, SPAIN, 0, 0])

        expect(enclosureWall(row, 5, [3, 4], FRANCE, owners)).toEqual([5, 2])
    })
})
