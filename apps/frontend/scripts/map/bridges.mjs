import {EARTH_1_SPACING} from "@clickplanet/globe/domain/boardScale.ts"
import {positionOf} from "./seats.mjs"

const EARTH_KM = 6371

// A lane's end lands on a coast tile this near its point, or the lane is refused: a point placed off its shore. On a
// board coarser than earth-1, as many of its own spacings (`snapKmOf`).
export const SNAP_KM = 150

/** @param {number} spacing a board's, in radians @returns {number} */
export function snapKmOf(spacing) {
    return SNAP_KM * Math.max(1, spacing / EARTH_1_SPACING)
}

/**
 * Sea lanes: crossings placed by hand over the seas the stepping stones do not cross, each a point [lon, lat] on either
 * shore. An end snaps to the nearest coast tile that is no capital, or to a capital whose land has no other coast. The points are pinned, like the seats: moving one
 * moves a bridge.
 * @type {Record<string, [[number, number], [number, number]]>}
 */
export const LANES = {
    "North Atlantic: Ireland – Newfoundland": [[-10.0, 53.5], [-52.7, 47.6]],
    "Columbus: Canaries – Puerto Rico": [[-15.6, 28.1], [-65.7, 18.35]],
    "Florida Straits: Key West – Cuba": [[-81.8, 24.55], [-81.6, 23.05]],
    "South Atlantic: Senegal – Brazil": [[-17.2, 14.8], [-35.2, -5.8]],
    "Cape: South Africa – Brazil": [[18.4, -33.9], [-43.2, -22.95]],
    "Gibraltar: Spain – Morocco": [[-5.6, 36.02], [-5.8, 35.78]],
    "Sicily – Tunisia": [[12.45, 37.8], [11.0, 37.05]],
    "Bab-el-Mandeb: Yemen – Djibouti": [[43.45, 12.65], [43.3, 12.45]],
    "Hormuz: Iran – Oman": [[56.3, 27.15], [56.25, 26.2]],
    "Monsoon: Kenya – India": [[39.7, -4.05], [76.25, 9.95]],
    "Indian Ocean: South Africa – Australia": [[31.0, -29.9], [115.75, -32.0]],
    "Bay of Bengal: Sri Lanka – Sumatra": [[81.25, 8.55], [95.3, 5.55]],
    "Korea Strait: Busan – Fukuoka": [[129.05, 35.1], [130.4, 33.6]],
    "Tasman: Sydney – Auckland": [[151.25, -33.85], [174.8, -36.85]],
    "Galleon: Philippines – Mexico": [[122.2, 14.1], [-99.9, 16.85]],
    "North Pacific: Japan – Hawaii": [[140.85, 35.7], [-158.1, 21.4]],
    "North Pacific: Hawaii – California": [[-157.85, 21.3], [-122.5, 37.75]],
}

/**
 * Each board's lanes: earth-1's, with an end moved where a coarser lattice puts the other shore nearer.
 * @type {Record<string, typeof LANES>}
 */
export const LANES_BY_BOARD = {
    "earth-1": LANES,
    "earth-2": LANES,
    "siege-1": {
        ...LANES,
        // The Rock is Gibraltar's one tile, and Morocco's coast is nearer Tarifa than Spain's next: the lane leaves
        // from Málaga.
        "Gibraltar: Spain – Morocco": [[-5.1, 36.75], LANES["Gibraltar: Spain – Morocco"][1]],
    },
}

/** @param {string} board @returns {typeof LANES} */
export function lanesOf(board) {
    const lanes = LANES_BY_BOARD[board]
    if (lanes === undefined) throw new Error(`no sea lanes for board ${board}: name them in LANES_BY_BOARD`)
    return lanes
}

/**
 * Every bridge of the map, in three kinds:
 * - the stepping stones join two pieces of land when no third piece is nearer to both, so every piece is joined and a
 *   strait or an island chain is crossed where it is narrowest;
 * - the sea lanes, placed by hand;
 * - the second ways: while one bridge alone holds some land to the rest, the shortest other crossing between its two
 *   sides is added, smallest side first, so no bridge's loss cuts any land off and every island group has two ways in.
 *   A second beach normally lies `APART_KM` from the first. If that would jump between lakes, use a local beach.
 * A piece is land that touches, whatever its countries. A bridge lands on a coast tile, and on a capital only when its
 * piece has no other coast.
 * @param {{positions: ArrayLike<number>, at: Uint32Array, to: Uint32Array, tileOf: Int32Array,
 *   capitals: Record<string, number>, boardName?: string}} map the tiles' positions (x, y, z per tile), the lattice's edges by vertex, each
 *   vertex's tile index or -1 at sea, and each country's capital as a wire id
 * @param {typeof LANES} lanes
 * @param {number} snapKm how far a lane's point may be from its coast: `snapKmOf` the board's spacing
 * @returns {{bridges: [number, number][], pieces: number, stones: number, lanes: number, seconds: number}} each
 *   bridge's ends as wire ids, the smaller first, in order
 */
export function bridgesOf({positions, at, to, tileOf, capitals, boardName}, lanes = LANES, snapKm = SNAP_KM) {
    const tiles = positions.length / 3
    const {pieceOf, pieces, coast} = piecesOf(tiles, {at, to, tileOf})
    const capital = new Set(Object.values(capitals).map((id) => id - 1))

    const shores = Array.from({length: pieces}, () => [])
    for (let t = 0; t < tiles; t++) if (coast[t] && !capital.has(t)) shores[pieceOf[t]].push(t)
    for (let t = 0; t < tiles; t++) if (coast[t] && capital.has(t) && shores[pieceOf[t]].length === 0) shores[pieceOf[t]].push(t)
    const ends = shores.flat()
    // Historical replays and their audit use the original Earth 1 asset.
    const across = boardName === "earth-1" ? () => true : sharedWater({at, to, tileOf})

    const first = closestCrossings(positions, ends, pieceOf, pieces)
    const second = closestCrossings(positions, ends, pieceOf, pieces, first)

    const graph = new Crossings(pieceOf)
    const gap = (a, b) => a === b ? -Infinity : -first.along[a < b ? a * pieces + b : b * pieces + a]
    for (let a = 0; a < pieces; a++) {
        for (let b = a + 1; b < pieces; b++) {
            let nearer = false
            for (let c = 0; c < pieces && !nearer; c++) {
                if (c !== a && c !== b && Math.max(gap(a, c), gap(b, c)) < gap(a, b)) nearer = true
            }
            if (!nearer) graph.add(first.from[a * pieces + b], first.onto[a * pieces + b])
        }
    }
    const stones = graph.size

    // A lane lands where a stone does: a coast tile, and a capital only when its piece has no other coast (Puerto
    // Rico on siege-1 is one tile, its capital).
    for (const [name, [start, end]] of Object.entries(lanes)) {
        const a = snap(positions, ends, start, name, snapKm)
        const b = snap(positions, ends, end, name, snapKm)
        if (a === b) throw new Error(`${name}: both ends snap to tile ${a + 1}`)
        if (!across(a, b)) throw new Error(`${name}: the shores do not share any water`)
        graph.add(a, b)
    }
    const laid = graph.size

    for (const side of graph.lonelySides(pieces)) {
        let best
        for (const p of side) {
            for (let q = 0; q < pieces; q++) {
                if (side.has(q)) continue
                const k = p < q ? p * pieces + q : q * pieces + p
                for (const pick of [first, second]) {
                    if (pick.along[k] <= -2 || graph.has(pick.from[k], pick.onto[k])) continue
                    if (!best || pick.along[k] > best.along) best = {along: pick.along[k], a: pick.from[k], b: pick.onto[k]}
                    break
                }
            }
        }
        if (best) graph.add(best.a, best.b)
    }

    // Choose beaches after deciding which land masses to connect. Relaxing the distance during the cut search
    // would change the graph elsewhere, even where every existing crossing is valid.
    const resolved = new Crossings(pieceOf)
    for (const [a, b] of graph.pairs.values()) {
        if (across(a, b)) {
            resolved.add(a, b)
            continue
        }
        const p = Math.min(pieceOf[a], pieceOf[b]), q = Math.max(pieceOf[a], pieceOf[b])
        const k = p * pieces + q
        const beach = localBeach(positions, shores[p], shores[q], first.from[k], first.onto[k], across)
        if (!beach || graph.has(beach.a, beach.b)) throw new Error(`no water crossing for ${a + 1} – ${b + 1}`)
        resolved.add(beach.a, beach.b)
    }
    if (resolved.size !== graph.size) throw new Error("two bridges chose the same beach")
    return {bridges: resolved.sorted(), pieces, stones, lanes: laid - stones, seconds: graph.size - laid}
}

// Flood water vertices only. A narrow isthmus can face several different bodies of water.
function sharedWater({at, to, tileOf}) {
    const seen = new Uint8Array(tileOf.length)
    const queue = new Uint32Array(tileOf.length)
    const waters = []
    for (let start = 0; start < tileOf.length; start++) {
        if (tileOf[start] >= 0 || seen[start]) continue
        seen[start] = 1
        queue[0] = start
        let length = 1
        for (let i = 0; i < length; i++) {
            const v = queue[i]
            for (let e = at[v]; e < at[v + 1]; e++) {
                const next = to[e], tile = tileOf[next]
                if (tile >= 0) {
                    const touches = waters[tile] ??= []
                    if (touches.at(-1) !== start) touches.push(start)
                } else if (!seen[next]) {
                    seen[next] = 1
                    queue[length++] = next
                }
            }
        }
    }
    return (a, b) => waters[a].some((water) => waters[b].includes(water))
}

// Keep two distinct landings wherever the island has room. A one-tile island can only change its mainland end.
function localBeach(positions, left, right, from, onto, across) {
    let best
    for (const a of left) {
        if (a === from && left.length > 1) continue
        for (const b of right) {
            if (b === onto && (right.length > 1 || a === from)) continue
            if (!across(a, b)) continue
            const along = positions[a * 3] * positions[b * 3] + positions[a * 3 + 1] * positions[b * 3 + 1]
                + positions[a * 3 + 2] * positions[b * 3 + 2]
            if (!best || along > best.along) best = {a, b, along}
        }
    }
    return best
}

// Preferred separation on at least one shore.
export const APART_KM = 250

// Each pair of pieces' nearest coast tiles; with `besides`, its nearest pair landing APART_KM from that one.
function closestCrossings(positions, ends, pieceOf, pieces, besides) {
    const along = new Float64Array(pieces * pieces).fill(-2)
    const from = new Int32Array(pieces * pieces)
    const onto = new Int32Array(pieces * pieces)
    const far = Math.cos(APART_KM / EARTH_KM)
    const dot = (a, b) => positions[a * 3] * positions[b * 3] + positions[a * 3 + 1] * positions[b * 3 + 1]
        + positions[a * 3 + 2] * positions[b * 3 + 2]
    for (let i = 0; i < ends.length; i++) {
        const a = ends[i]
        const pa = pieceOf[a]
        const ax = positions[a * 3], ay = positions[a * 3 + 1], az = positions[a * 3 + 2]
        for (let j = i + 1; j < ends.length; j++) {
            const b = ends[j]
            const pb = pieceOf[b]
            if (pa === pb) continue
            const d = ax * positions[b * 3] + ay * positions[b * 3 + 1] + az * positions[b * 3 + 2]
            const k = pa < pb ? pa * pieces + pb : pb * pieces + pa
            if (d <= along[k]) continue
            if (besides) {
                if (besides.along[k] <= -2) continue
                const [low, high] = pa < pb ? [a, b] : [b, a]
                if (dot(low, besides.from[k]) > far && dot(high, besides.onto[k]) > far) continue
            }
            along[k] = d
            if (pa < pb) {
                from[k] = a
                onto[k] = b
            } else {
                from[k] = b
                onto[k] = a
            }
        }
    }
    return {along, from, onto}
}

// The bridges laid so far, between pieces of land.
class Crossings {
    constructor(pieceOf) {
        this.pieceOf = pieceOf
        this.pairs = new Map()
    }

    get size() {
        return this.pairs.size
    }

    has(a, b) {
        return this.pairs.has(a < b ? `${a},${b}` : `${b},${a}`)
    }

    add(a, b) {
        const pair = a < b ? [a, b] : [b, a]
        this.pairs.set(`${pair[0]},${pair[1]}`, pair)
    }

    sorted() {
        return [...this.pairs.values()].map(([a, b]) => [a + 1, b + 1]).sort((x, y) => x[0] - y[0] || x[1] - y[1])
    }

    // Each time it is asked, the smallest side some single bridge alone holds to the rest, until none is left.
    * lonelySides(pieces) {
        for (;;) {
            const side = this.smallestCutOff(pieces)
            if (!side) return
            const before = this.size
            yield side
            if (this.size === before) return
        }
    }

    smallestCutOff(pieces) {
        const edges = [...this.pairs.values()].map(([a, b]) => [this.pieceOf[a], this.pieceOf[b]])
        const around = Array.from({length: pieces}, () => [])
        edges.forEach(([p, q], e) => {
            if (p === q) return
            around[p].push([q, e])
            around[q].push([p, e])
        })
        const order = new Int32Array(pieces).fill(-1)
        const low = new Int32Array(pieces)
        const size = new Int32Array(pieces)
        let count = 0
        let smallest
        const visit = (root) => {
            const stack = [[root, -1, 0]]
            order[root] = low[root] = count++
            size[root] = 1
            while (stack.length > 0) {
                const top = stack[stack.length - 1]
                const [u, via] = top
                if (top[2] < around[u].length) {
                    const [w, e] = around[u][top[2]++]
                    if (e === via) continue
                    if (order[w] < 0) {
                        order[w] = low[w] = count++
                        size[w] = 1
                        stack.push([w, e, 0])
                    } else low[u] = Math.min(low[u], order[w])
                    continue
                }
                stack.pop()
                if (stack.length === 0) continue
                const parent = stack[stack.length - 1][0]
                low[parent] = Math.min(low[parent], low[u])
                size[parent] += size[u]
                if (low[u] > order[parent]) {
                    const cut = Math.min(size[u], pieces - size[u])
                    if (!smallest || cut < smallest.cut) smallest = {cut, below: u, parent}
                }
            }
        }
        visit(0)
        if (!smallest) return undefined
        const below = new Set([smallest.below])
        const queue = [smallest.below]
        while (queue.length > 0) {
            const u = queue.pop()
            for (const [w] of around[u]) {
                if (below.has(w) || (u === smallest.below && w === smallest.parent)) continue
                if (w === smallest.parent) continue
                below.add(w)
                queue.push(w)
            }
        }
        if (below.size <= pieces - below.size) return below
        const rest = new Set()
        for (let p = 0; p < pieces; p++) if (!below.has(p)) rest.add(p)
        return rest
    }
}

/**
 * The pieces of land no bridge reaches from the first tile's: none on a map whose bridges join it.
 * @param {{at: Uint32Array, to: Uint32Array, tileOf: Int32Array}} lattice
 * @param {number} tiles
 * @param {[number, number][]} bridges
 */
export function piecesApart(lattice, tiles, bridges) {
    const {pieceOf, pieces} = piecesOf(tiles, lattice)
    const across = Array.from({length: pieces}, () => [])
    for (const [a, b] of bridges) {
        across[pieceOf[a - 1]].push(pieceOf[b - 1])
        across[pieceOf[b - 1]].push(pieceOf[a - 1])
    }
    const seen = new Uint8Array(pieces)
    const queue = [pieceOf[0]]
    seen[pieceOf[0]] = 1
    while (queue.length > 0) {
        for (const next of across[queue.pop()]) {
            if (!seen[next]) {
                seen[next] = 1
                queue.push(next)
            }
        }
    }
    return seen.reduce((left, joined) => left + (joined ? 0 : 1), 0)
}

function piecesOf(tiles, {at, to, tileOf}) {
    const parent = Int32Array.from({length: tiles}, (_, t) => t)
    const root = (t) => {
        while (parent[t] !== t) {
            parent[t] = parent[parent[t]]
            t = parent[t]
        }
        return t
    }
    const coast = new Uint8Array(tiles)
    for (let v = 0; v < tileOf.length; v++) {
        const t = tileOf[v]
        if (t < 0) continue
        for (let e = at[v]; e < at[v + 1]; e++) {
            const u = tileOf[to[e]]
            if (u < 0) coast[t] = 1
            else parent[root(u)] = root(t)
        }
    }

    const pieceOf = new Int32Array(tiles)
    const named = new Map()
    for (let t = 0; t < tiles; t++) {
        const r = root(t)
        if (!named.has(r)) named.set(r, named.size)
        pieceOf[t] = named.get(r)
    }
    return {pieceOf, pieces: named.size, coast}
}

function snap(positions, landings, point, name, snapKm) {
    const [x, y, z] = positionOf(point)
    let best = -1
    let along = -2
    for (const t of landings) {
        const d = positions[t * 3] * x + positions[t * 3 + 1] * y + positions[t * 3 + 2] * z
        if (d > along) {
            along = d
            best = t
        }
    }
    const km = Math.acos(Math.min(1, along)) * EARTH_KM
    if (best < 0 || km > snapKm) {
        throw new Error(`${name}: [${point}] is ${Math.round(km)} km from the nearest coast, past ${Math.round(snapKm)}`)
    }
    return best
}
