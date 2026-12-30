import {IcosahedronGeometry} from "three"
import {expect, it} from "vitest"
import {EARTH_RADIUS, innerSphere} from "./sphere.ts"

it("indexes the same triangles in the same winding with smooth normals across the seams", () => {
    const reference = new IcosahedronGeometry(EARTH_RADIUS, 50)
    const sphere = innerSphere()
    const index = sphere.getIndex()!
    expect(index.array).toBeInstanceOf(Uint16Array)
    expect(index.count).toBe(reference.getAttribute("position").count)
    expect(sphere.getAttribute("position").count).toBe(26012)
    for (const name of ["position", "normal"]) {
        const expected = reference.getAttribute(name).array
        const actual = sphere.getAttribute(name).array
        let error = 0
        for (let i = 0; i < index.count; i++) {
            const vertex = index.getX(i)
            for (let axis = 0; axis < 3; axis++) {
                error = Math.max(error, Math.abs(actual[vertex * 3 + axis] - expected[i * 3 + axis]))
            }
        }
        expect(error, name).toBeLessThan(1e-12)
    }
})
