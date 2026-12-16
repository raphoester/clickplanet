import {describe, expect, it} from "vitest"
import {FakeTally} from "./fakeTally.ts"

describe("initial ownership of the demo map", () => {
    it("matches individual captures, including unassigned tiles, empty grounds and the first change", () => {
        const countries = {assignment: new Uint16Array([1, 1, 0, 3, 3]), count: 4}
        const provinces = {assignment: new Uint16Array([2, 1, 0, 4, 4]), count: 5}
        const initial = new FakeTally(countries, provinces, "fr")
        const captured = new FakeTally(countries, provinces)
        for (let tile = 1; tile <= countries.assignment.length; tile++) captured.moved(tile, undefined, "fr")
        const version = {epoch: 1, seq: 0}
        expect(initial.read(version)).toEqual(captured.read(version))
        expect(initial.changes(version)).toEqual(captured.changes(version))
        expect(initial.changes(version)).toBeUndefined()
        initial.moved(2, "fr", "it")
        captured.moved(2, "fr", "it")
        expect(initial.changes(version)).toEqual(captured.changes(version))
    })
})
