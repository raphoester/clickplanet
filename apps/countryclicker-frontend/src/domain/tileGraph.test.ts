import {readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"
import {BOARDS} from "../app/viewer/boardsAsset.ts"
import {decodeRuns, tilesOf} from "./board.ts"
import {type Bridge, near, tileGraph} from "./tileGraph.ts"

const STATIC = fileURLToPath(new URL("../../static/", import.meta.url))

function d100() {
    const board = BOARDS["d100"]
    const bytes = readFileSync(`${STATIC}boards/d100/${board.files.runs}`)
    const runs = decodeRuns(bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength))
    const {points} = tilesOf(board.lattice, runs, board.tiles)
    const {bridges} = JSON.parse(readFileSync(`${STATIC}boards/d100/${board.files.bridges}`, "utf8")) as {bridges: Bridge[]}
    return tileGraph(board.lattice, points, bridges)
}

describe("tileGraph", () => {
    // The backend's ground on d100: its tiles touch 96,308 times, bridges included, and Kyiv's tile is 6491.
    const graph = d100()

    it("touches as the backend's ground does", () => {
        expect(graph.to.length).toBe(96_308)
    })

    it("walks the steps a take walks", () => {
        const kyiv = 6491
        const fiveAway = 6239
        expect(near(graph, kyiv, 5, (tile) => tile === fiveAway)).toBe(true)
        expect(near(graph, kyiv, 4, (tile) => tile === fiveAway)).toBe(false)
        expect(near(graph, kyiv, 0, (tile) => tile === kyiv)).toBe(true)
    })
})
