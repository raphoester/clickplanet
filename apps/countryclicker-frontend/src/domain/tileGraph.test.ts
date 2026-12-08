import {readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"
import {BOARDS} from "../app/viewer/boardsAsset.ts"
import {decodeRuns, tilesOf} from "./board.ts"
import {cellsOf} from "@clickplanet/globe/domain/latticeCells.ts"
import {type Bridge, near, tileGraph, tilePointsOf} from "./tileGraph.ts"

const STATIC = fileURLToPath(new URL("../../static/", import.meta.url))

function tilesOfBoard(name: string) {
    const board = BOARDS[name]
    const bytes = readFileSync(`${STATIC}boards/${name}/${board.files.runs}`)
    const runs = decodeRuns(bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength))
    return {board, tiles: tilesOf(board.lattice, runs, board.tiles)}
}

function d100() {
    const {board, tiles: {points}} = tilesOfBoard("d100")
    const {bridges} = JSON.parse(readFileSync(`${STATIC}boards/d100/${board.files.bridges}`, "utf8")) as {bridges: Bridge[]}
    return tileGraph(board.lattice, points, bridges)
}

describe("tilePointsOf", () => {
    it("reads each tile's lattice point back from the page's cells", () => {
        for (const name of Object.keys(BOARDS)) {
            const {board, tiles: {ids, points}} = tilesOfBoard(name)
            expect(tilePointsOf(cellsOf(ids, board.lattice))).toEqual(points)
        }
    })
})

describe("tileGraph", () => {
    // The backend's ground on d100: its tiles touch 96,452 times, bridges included, and Kyiv's tile is 6518.
    const graph = d100()

    it("touches as the backend's ground does", () => {
        expect(graph.to.length).toBe(96_452)
    })

    it("walks the steps a take walks", () => {
        const kyiv = 6518
        const fiveAway = 6266
        expect(near(graph, kyiv, 5, (tile) => tile === fiveAway)).toBe(true)
        expect(near(graph, kyiv, 4, (tile) => tile === fiveAway)).toBe(false)
        expect(near(graph, kyiv, 0, (tile) => tile === kyiv)).toBe(true)
    })
})
