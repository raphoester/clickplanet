import * as THREE from "three"

type Built = {indices: number[], positions: number[], normals: number[], uvs: number[]}

function geometryOf({indices, positions, normals, uvs}: Built): THREE.BufferGeometry {
    const geometry = new THREE.BufferGeometry()
    geometry.setIndex(indices)
    geometry.setAttribute("position", new THREE.Float32BufferAttribute(positions, 3))
    geometry.setAttribute("normal", new THREE.Float32BufferAttribute(normals, 3))
    geometry.setAttribute("uv", new THREE.Float32BufferAttribute(uvs, 2))
    return geometry
}

export function cylinder(radiusTop: number, radiusBottom: number, height: number, segments: number): THREE.BufferGeometry {
    const built: Built = {indices: [], positions: [], normals: [], uvs: []}
    const groups: [number, number, number][] = []
    const half = height / 2
    const slope = (radiusBottom - radiusTop) / height
    const normal = new THREE.Vector3()
    const rows: number[][] = []
    let index = 0
    for (let y = 0; y <= 1; y++) {
        const radius = y * (radiusBottom - radiusTop) + radiusTop
        const row: number[] = []
        for (let x = 0; x <= segments; x++) {
            const u = x / segments
            const theta = u * Math.PI * 2
            const sin = Math.sin(theta), cos = Math.cos(theta)
            built.positions.push(radius * sin, -y * height + half, radius * cos)
            normal.set(sin, slope, cos).normalize()
            built.normals.push(normal.x, normal.y, normal.z)
            built.uvs.push(u, 1 - y)
            row.push(index++)
        }
        rows.push(row)
    }
    for (let x = 0; x < segments; x++) {
        const a = rows[0][x], b = rows[1][x], c = rows[1][x + 1], d = rows[0][x + 1]
        if (radiusTop > 0) built.indices.push(a, b, d)
        if (radiusBottom > 0) built.indices.push(b, c, d)
    }
    groups.push([0, built.indices.length, 0])
    for (const top of [true, false]) {
        const radius = top ? radiusTop : radiusBottom
        if (radius <= 0) continue
        const sign = top ? 1 : -1
        const centres = index
        for (let x = 1; x <= segments; x++) {
            built.positions.push(0, half * sign, 0)
            built.normals.push(0, sign, 0)
            built.uvs.push(0.5, 0.5)
            index++
        }
        const rim = index
        for (let x = 0; x <= segments; x++) {
            const theta = x / segments * Math.PI * 2
            const cos = Math.cos(theta), sin = Math.sin(theta)
            built.positions.push(radius * sin, half * sign, radius * cos)
            built.normals.push(0, sign, 0)
            built.uvs.push(cos * 0.5 + 0.5, sin * 0.5 * sign + 0.5)
            index++
        }
        const start = built.indices.length
        for (let x = 0; x < segments; x++) {
            const c = centres + x, i = rim + x
            if (top) built.indices.push(i, i + 1, c)
            else built.indices.push(i + 1, i, c)
        }
        groups.push([start, built.indices.length - start, top ? 1 : 2])
    }
    const geometry = geometryOf(built)
    for (const [start, count, material] of groups) geometry.addGroup(start, count, material)
    return geometry
}

export function cone(radius: number, height: number, segments: number): THREE.BufferGeometry {
    return cylinder(0, radius, height, segments)
}

export function dome(radius: number, widthSegments: number, heightSegments: number): THREE.BufferGeometry {
    const built: Built = {indices: [], positions: [], normals: [], uvs: []}
    const thetaLength = Math.PI / 2
    const vertex = new THREE.Vector3()
    const grid: number[][] = []
    let index = 0
    for (let iy = 0; iy <= heightSegments; iy++) {
        const v = iy / heightSegments
        const uOffset = iy === 0 ? 0.5 / widthSegments : 0
        const row: number[] = []
        for (let ix = 0; ix <= widthSegments; ix++) {
            const u = ix / widthSegments
            const phi = u * Math.PI * 2, theta = v * thetaLength
            vertex.set(-radius * Math.cos(phi) * Math.sin(theta), radius * Math.cos(theta), radius * Math.sin(phi) * Math.sin(theta))
            built.positions.push(vertex.x, vertex.y, vertex.z)
            vertex.normalize()
            built.normals.push(vertex.x, vertex.y, vertex.z)
            built.uvs.push(u + uOffset, 1 - v)
            row.push(index++)
        }
        grid.push(row)
    }
    for (let iy = 0; iy < heightSegments; iy++) {
        for (let ix = 0; ix < widthSegments; ix++) {
            const a = grid[iy][ix + 1], b = grid[iy][ix], c = grid[iy + 1][ix], d = grid[iy + 1][ix + 1]
            if (iy !== 0) built.indices.push(a, b, d)
            built.indices.push(b, c, d)
        }
    }
    return geometryOf(built)
}

export function ring(inner: number, outer: number, segments: number): THREE.BufferGeometry {
    const built: Built = {indices: [], positions: [], normals: [], uvs: []}
    for (const radius of [inner, outer]) {
        for (let i = 0; i <= segments; i++) {
            const angle = i / segments * Math.PI * 2
            const x = radius * Math.cos(angle), y = radius * Math.sin(angle)
            built.positions.push(x, y, 0)
            built.normals.push(0, 0, 1)
            built.uvs.push((x / outer + 1) / 2, (y / outer + 1) / 2)
        }
    }
    for (let i = 0; i < segments; i++) {
        const a = i, b = i + segments + 1, c = i + segments + 2, d = i + 1
        built.indices.push(a, b, d, b, c, d)
    }
    return geometryOf(built)
}

export function box(width: number, height: number, depth: number): THREE.BufferGeometry {
    const built: Built = {indices: [], positions: [], normals: [], uvs: []}
    const groups: [number, number, number][] = []
    const sizes = {x: width, y: height, z: depth}
    const faces: [keyof typeof sizes, keyof typeof sizes, keyof typeof sizes, number, number, number][] = [
        ["z", "y", "x", -1, -1, 1], ["z", "y", "x", 1, -1, -1], ["x", "z", "y", 1, 1, 1],
        ["x", "z", "y", 1, -1, -1], ["x", "y", "z", 1, -1, 1], ["x", "y", "z", -1, -1, -1],
    ]
    faces.forEach(([u, v, w, uDir, vDir, side], material) => {
        const start = built.positions.length / 3
        for (let iy = 0; iy <= 1; iy++) {
            for (let ix = 0; ix <= 1; ix++) {
                const at = {x: 0, y: 0, z: 0}
                at[u] = (ix - 0.5) * sizes[u] * uDir
                at[v] = (iy - 0.5) * sizes[v] * vDir
                at[w] = sizes[w] / 2 * side
                built.positions.push(at.x, at.y, at.z)
                const normal = {x: 0, y: 0, z: 0}
                normal[w] = side
                built.normals.push(normal.x, normal.y, normal.z)
                built.uvs.push(ix, 1 - iy)
            }
        }
        built.indices.push(start, start + 2, start + 1, start + 2, start + 3, start + 1)
        groups.push([material * 6, 6, material])
    })
    const geometry = geometryOf(built)
    for (const [start, count, material] of groups) geometry.addGroup(start, count, material)
    return geometry
}

export function octahedron(radius: number): THREE.BufferGeometry {
    const corners = [[1, 0, 0], [-1, 0, 0], [0, 1, 0], [0, -1, 0], [0, 0, 1], [0, 0, -1]]
    const faces = [0, 2, 4, 0, 4, 3, 0, 3, 5, 0, 5, 2, 1, 2, 5, 1, 5, 3, 1, 3, 4, 1, 4, 2]
    const positions: number[] = []
    for (let f = 0; f < faces.length; f += 3) {
        for (const corner of [faces[f + 1], faces[f + 2], faces[f]]) positions.push(...corners[corner].map((c) => c * radius))
    }
    const geometry = new THREE.BufferGeometry()
    geometry.setAttribute("position", new THREE.Float32BufferAttribute(positions, 3))
    geometry.computeVertexNormals()
    return geometry
}

export function polygon(points: [number, number][]): THREE.BufferGeometry {
    const area = points.reduce((sum, [x, y], k) => {
        const [nx, ny] = points[(k + 1) % points.length]
        return sum + x * ny - nx * y
    }, 0)
    const outline = area < 0 ? points.slice().reverse() : points.slice()
    const left = outline.map((_, k) => k)
    const indices: number[] = []
    const cross = (a: number, b: number, c: number) => {
        const [ax, ay] = outline[a], [bx, by] = outline[b], [cx, cy] = outline[c]
        return (bx - ax) * (cy - ay) - (by - ay) * (cx - ax)
    }
    const inside = (p: number, a: number, b: number, c: number) => cross(a, b, p) >= 0 && cross(b, c, p) >= 0 && cross(c, a, p) >= 0
    while (left.length > 3) {
        const ear = left.findIndex((b, k) => {
            const a = left[(k + left.length - 1) % left.length], c = left[(k + 1) % left.length]
            return cross(a, b, c) > 0 && left.every((p) => p === a || p === b || p === c || !inside(p, a, b, c))
        })
        if (ear < 0) break
        indices.push(left[(ear + left.length - 1) % left.length], left[ear], left[(ear + 1) % left.length])
        left.splice(ear, 1)
    }
    indices.push(left[0], left[1], left[2])
    return geometryOf({
        indices, positions: outline.flatMap(([x, y]) => [x, y, 0]), normals: outline.flatMap(() => [0, 0, 1]), uvs: outline.flatMap(([x, y]) => [x, y]),
    })
}

export function merge(geometries: THREE.BufferGeometry[]): THREE.BufferGeometry {
    const merged = new THREE.BufferGeometry()
    const first = geometries[0]
    for (const name of Object.keys(first.attributes)) {
        const attribute = first.getAttribute(name) as THREE.BufferAttribute
        const arrays = geometries.map((g) => (g.getAttribute(name) as THREE.BufferAttribute).array)
        const joined = new (attribute.array.constructor as Float32ArrayConstructor)(arrays.reduce((n, a) => n + a.length, 0))
        let at = 0
        for (const array of arrays) {
            joined.set(array, at)
            at += array.length
        }
        merged.setAttribute(name, new THREE.BufferAttribute(joined, attribute.itemSize, attribute.normalized))
    }
    if (first.index) {
        const indices: number[] = []
        let offset = 0
        for (const g of geometries) {
            for (const i of g.index!.array) indices.push(i + offset)
            offset += g.getAttribute("position").count
        }
        merged.setIndex(indices)
    }
    return merged
}
