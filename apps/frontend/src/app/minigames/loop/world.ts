import {loadPointGeometryData} from "@clickplanet/globe/points.ts"
import {loadBorders, loadProvinces} from "@clickplanet/globe/borderField.ts"
import {loadTerrain} from "@clickplanet/globe/terrain.ts"
import {cellOf, latticeFaces, type LatticeFace, tileAt, type TileCells} from "@clickplanet/globe/domain/latticeCells.ts"
import type {Provinces} from "@clickplanet/globe/domain/provinces.ts"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"

export type World = {
    positions: Float32Array
    provinces: Provinces
    names: Record<string, string>
    spacing: number
    kindAt(x: number, y: number, z: number): number
    tileAt(x: number, y: number, z: number): number
}

export async function loadWorld(board: BoardAsset, signal?: AbortSignal): Promise<World> {
    const bordersLoad = loadBorders(board.urls.borders, signal)
    const [geometry, terrain, provinces, names] = await Promise.all([
        loadPointGeometryData(board, signal),
        loadTerrain(board.urls.terrain, board.lattice.cols, signal),
        loadProvinces(board, bordersLoad, signal),
        fetch(board.urls.provinceNames!, {signal}).then((r) => r.json() as Promise<{names: Record<string, string>}>),
    ])
    const faces: LatticeFace[] = latticeFaces(board.lattice)
    const cells: TileCells = geometry.cells
    return {
        positions: geometry.positions,
        provinces,
        names: names.names,
        spacing: board.spacing,
        kindAt: (x, y, z) => terrain[cellOf(faces, board.lattice, x, y, z)],
        tileAt: (x, y, z) => tileAt(cells, faces, x, y, z) ?? 0,
    }
}
