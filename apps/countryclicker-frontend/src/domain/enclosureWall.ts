import type {TileGraph} from "./tileGraph.ts"

// The wall of a shape an enclosure filled: the tile that closed it, then every tile of the owner that touches a
// filled tile. The stream tells the filled tiles alone; the wall is read off the map.
export function enclosureWall(graph: TileGraph, closing: number, filled: readonly number[], owner: number, owners: Uint8Array): number[] {
    const inside = new Set(filled)
    const wall = new Set([closing])
    for (const tile of filled) {
        if (tile < 1 || tile >= graph.at.length) continue
        for (let k = graph.at[tile - 1]; k < graph.at[tile]; k++) {
            const other = graph.to[k]
            if (!inside.has(other) && owners[other - 1] === owner) wall.add(other)
        }
    }
    return [...wall]
}
