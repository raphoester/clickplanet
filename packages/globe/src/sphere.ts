import * as THREE from "three"
import {latticeTriangles, spherePositions} from "./domain/lattice.ts"

export const EARTH_RADIUS = 0.999

export function innerSphere(): THREE.BufferGeometry {
    // Three's detail 50, indexed directly. Neither the sea nor the territory shader needs UV seams.
    const cols = 51
    const position = new THREE.BufferAttribute(spherePositions(cols, EARTH_RADIUS), 3)
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute("position", position)
    geometry.setAttribute("normal", position.clone())
    geometry.normalizeNormals()
    // 10 × 51² + 2 distinct vertices fit in 16 bits.
    geometry.setIndex(new THREE.BufferAttribute(new Uint16Array(latticeTriangles(cols)), 1))
    return geometry
}
