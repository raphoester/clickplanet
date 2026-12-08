
import {encodeRuns, runsOf} from "../src/domain/board.ts"
import {latticeIds, positionsHash} from "@clickplanet/globe/domain/lattice.ts"
import {boardAsked} from "./map/board.mjs"
import {encodeBorders} from "./map/bordersBinary.mjs"
import {capitalsOf} from "./map/capitals.mjs"
import {medianSpacingOf} from "./map/spacing.mjs"
import {SEA, loadGround} from "./map/ground.mjs"
import {landmasses} from "./map/landmasses.mjs"
import {lattice, neighbours} from "./map/lattice.mjs"
import {NATURAL_EARTH_TAG, naturalEarth} from "./map/naturalEarth.mjs"
import {latticeGround} from "./map/oracle.mjs"
import {seatsOf} from "./map/seats.mjs"
import {syncBoards, writeBoardFile, writeBoardJSON, writeManifest} from "./writeBoard.ts"

// `npm run map:generate -- d100` writes one board of BOARD_DEFINITIONS; d100 when none is named. Country Clicker keeps
// no match across a regeneration, so it writes no remap.
const board = boardAsked(process.argv.slice(2))
const {cols} = board.lattice
const ground = await loadGround()
const vertices = lattice(board.lattice)
const edges = neighbours(board.lattice)
const {at, to} = edges
const ids = latticeIds(board.lattice)
const {grounds: groundOfVertex, lakes, seated} = latticeGround(ground, vertices, edges, seatsOf(board.name))

// Keep the lattice's order (three's walk for earth-1, canonical for the rest): a tile's id is its rank among the tiles
// in it, the ledger holds earth-1's, and the remap migration relies on them staying monotonic.
const tilePositions: number[] = []
const tileIds: number[] = []
const grounds: string[] = []
const tileOf = new Int32Array(vertices.count).fill(-1)
for (let v = 0; v < vertices.count; v++) {
    const code = groundOfVertex[v]
    if (code === SEA) continue
    tileOf[v] = grounds.length
    grounds.push(code)
    tileIds.push(ids[v])
    tilePositions.push(vertices.positions[v * 3], vertices.positions[v * 3 + 1], vertices.positions[v * 3 + 2])
}
const count = grounds.length
const positions = Float32Array.from(tilePositions)
console.log(`Natural Earth ${NATURAL_EARTH_TAG}, ${board.name} at cols ${cols}${board.lattice.warp ? ", warped and rotated" : ""}: `
    + `${count} tiles of ${vertices.count} lattice points`)
console.log(`${lakes} lattice points on a country's ground are sea, because most of their cell is lake`)
const islands = seated.filter(({was}) => was === SEA).map(({code}) => code)
const onLand = seated.filter(({was}) => was !== SEA).map(({code, was}) => `${code} from ${was}`)
console.log(`seated ${seated.length} countries the lattice misses: ${islands.length} on a tile of their own at sea`
    + ` (${islands.join(" ")}), ${onLand.length} on a neighbour's (${onLand.join(", ")})`)

const pieces = landmasses({count, positions, grounds, tileOf, at, to})
const countries = new Set(pieces.codes.slice(1))
console.log(`${pieces.codes.length - 1} landmasses across ${countries.size} countries`)

const runs = runsOf(tileIds)
const runsFile = writeBoardFile(board.name, "runs", new Uint8Array(encodeRuns(runs)))
console.log(`wrote map/boards/${board.name}/${runsFile}: ${count} tiles in ${runs.length} runs`)

const borders = encodeBorders(pieces)
const bordersFile = writeBoardFile(board.name, "borders", borders.bytes)
console.log(`wrote map/boards/${board.name}/${bordersFile}: ${borders.bytes.byteLength} bytes`)

const [places, countryShapes] = await Promise.all([
    naturalEarth("ne_10m_populated_places"),
    naturalEarth("ne_50m_admin_0_countries"),
])
const capitals = capitalsOf(places, countryShapes, {
    codes: pieces.codes,
    landmass: pieces.assignment,
    positions,
    frames: pieces.frames,
    totals: pieces.totals,
})
const capitalsFile = writeBoardJSON(board.name, "capitals", {tiles: count, capitals})
console.log(`wrote map/boards/${board.name}/${capitalsFile.fileName}: ${Object.keys(capitals).length} capitals`)

const manifest = writeManifest(board.name, {
    body: board.body,
    lattice: board.lattice,
    tiles: count,
    spacing: medianSpacingOf(positions, {at, to, tileOf}),
    positionsHash: positionsHash(positions),
})
console.log(`wrote map/boards/${board.name}/${manifest}`)
syncBoards()

console.log(`
next:
  npm run bridges -- ${board.name}       # the crossings, from the new tiles and capitals
  npm run terrain -- ${board.name}       # each lattice point's look, from the new tiles
  cd ../countryclicker-backend && make map   # copy the board, then commit every copy`)
