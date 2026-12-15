import * as THREE from "three"
import {mergeGeometries} from "three/addons/utils/BufferGeometryUtils.js"
import {describe, expect, it} from "vitest"
import {box, cone, cylinder, dome, merge, octahedron, polygon, ring} from "./shapes.ts"

function same(mine: THREE.BufferGeometry, theirs: THREE.BufferGeometry) {
    expect(Array.from(mine.index?.array ?? [])).toEqual(Array.from(theirs.index?.array ?? []))
    expect(mine.groups).toEqual(theirs.groups)
    expect(Object.keys(mine.attributes).sort()).toEqual(Object.keys(theirs.attributes).sort())
    for (const name of Object.keys(theirs.attributes)) {
        const a = mine.getAttribute(name), b = theirs.getAttribute(name)
        expect(a.itemSize).toBe(b.itemSize)
        expect(Array.from(a.array)).toEqual(Array.from(b.array))
    }
}

describe("the plane match's shapes are three's, built from what /play already loads", () => {
    it("draws a cylinder as three does, its sides and both caps in their groups", () => {
        same(cylinder(0.078, 0.045, 0.8, 8), new THREE.CylinderGeometry(0.078, 0.045, 0.8, 8))
        same(cylinder(0.4, 0.4, 0.04, 6), new THREE.CylinderGeometry(0.4, 0.4, 0.04, 6))
    })

    it("draws a cone as three does", () => {
        same(cone(0.11, 0.14, 8), new THREE.ConeGeometry(0.11, 0.14, 8))
    })

    it("draws the upper half of a sphere as three does", () => {
        same(dome(0.075, 8, 4), new THREE.SphereGeometry(0.075, 8, 4, 0, Math.PI * 2, 0, Math.PI / 2))
    })

    it("draws a ring as three does", () => {
        same(ring(0.76, 0.81, 48), new THREE.RingGeometry(0.76, 0.81, 48))
    })

    it("draws a box as three does, each face in its group", () => {
        same(box(0.34, 1.36, 0.05), new THREE.BoxGeometry(0.34, 1.36, 0.05))
    })

    it("draws an octahedron's corners and flat normals as three does", () => {
        const mine = octahedron(0.5), theirs = new THREE.OctahedronGeometry(0.5, 0)
        for (const name of ["position", "normal"]) {
            expect(Array.from(mine.getAttribute(name).array)).toEqual(Array.from(theirs.getAttribute(name).array))
        }
    })

    it("fills a bolt with triangles that face up and cover it once", () => {
        const points: [number, number][] = [[0.12, 0.5], [-0.22, -0.04], [-0.02, -0.04], [-0.12, -0.5], [0.24, 0.06], [0.03, 0.06]]
        const shape = new THREE.Shape(points.map(([x, y]) => new THREE.Vector2(x, y)))
        const theirs = new THREE.ShapeGeometry(shape).toNonIndexed()
        const mine = polygon(points).toNonIndexed()
        const triangles = (g: THREE.BufferGeometry) => {
            const p = g.getAttribute("position")
            const areas: number[] = []
            for (let k = 0; k < p.count; k += 3) {
                areas.push(((p.getX(k + 1) - p.getX(k)) * (p.getY(k + 2) - p.getY(k)) - (p.getY(k + 1) - p.getY(k)) * (p.getX(k + 2) - p.getX(k))) / 2)
            }
            return areas
        }
        const sum = (areas: number[]) => areas.reduce((a, b) => a + b, 0)
        expect(triangles(mine).every((a) => a > 0)).toBe(true)
        expect(sum(triangles(mine))).toBeCloseTo(sum(triangles(theirs)), 6)
        expect(triangles(mine).length).toBe(triangles(theirs).length)
    })

    it("merges as three's mergeGeometries does", () => {
        const parts = () => [new THREE.BoxGeometry(1, 2, 3).toNonIndexed(), cylinder(0.2, 0.3, 0.5, 8).toNonIndexed()]
        same(merge(parts()), mergeGeometries(parts())!)
        const indexed = () => [ring(0.5, 1, 12), ring(1, 2, 12)]
        same(merge(indexed()), mergeGeometries(indexed())!)
    })
})
