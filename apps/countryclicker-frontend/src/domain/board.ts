import type {Board, BoardFiles} from "@clickplanet/globe/domain/board.ts"

// A board's geometry, its runs and its files are the shared globe's (@clickplanet/globe/domain/board.ts). This game's
// own: its first board, and the page's files of a board, which hold its border lines alone: no landmass names, no
// provinces.
export {decodeRuns, encodeRuns, runsOf, tilesOf} from "@clickplanet/globe/domain/board.ts"
export type {Board, BoardFiles, Lattice, Run, Tiles, TileOrder, Warp} from "@clickplanet/globe/domain/board.ts"

export const FIRST_BOARD = "d100"

export type PageFiles = {borderLines?: string, landmassNames?: string, provinceNames?: string, provinceLines?: string}

// A board as the page carries it: the manifest, its own files, and where each of them is served.
export type BoardAsset = Board & {page: PageFiles, urls: BoardFiles & PageFiles}
