import {heartOf} from "./camera.ts"
import {ranked, tally, TileChange} from "./changes.ts"
import {Counts, top} from "./findings.ts"
import {angleBetween, dot, meanOf, Point} from "./geometry.ts"

// A stretch of a front where one flag did most of the taking, in one country: what a war report in phases tells in one
// sentence, and plays while that sentence is said.
export type Phase = {
    since: number
    until: number
    // The flag that took the most in it, what it took from another flag, from whom, and on whose ground.
    leader: string
    took: number
    tookFrom: Counts
    countries: Counts
    // What the leader lost in it, and the other flags that took.
    lost: number
    others: Counts
    // The front's changes in it, by their place in the front's.
    first: number
    last: number
    // The arrows: one for each place the leader pushed in, the way its takes went.
    thrusts: Thrust[]
    // The tiles it took, where the camera frames the phase.
    won: number[]
}

// Where a push went: one smooth curve on the ground from where its first takes landed to where its last did, over
// ground the leader holds at the phase's end, as points from its tail to its tip.
export type Thrust = {curve: Point[]}

// Bins of as many changes each: a quiet hour weighs nothing, as the clip's pace spends nothing on it.
const BINS = 16

// A phase smaller than this share of the front's changes joins its neighbour.
const LEAST_SHARE = 0.12

// Three or four sentences fit the writer's 45 to 65 words.
const MOST_PHASES = 4

// The leader's tiles nearest to what it took, whose middle the arrow starts from, outside the ground it took: most of
// what it took is within this share of its tiles from their heart.
const ORIGIN_TILES = 40

const TAKEN_QUANTILE = 0.8

const MOST_COUNTRIES = 3

// A phase pushes in 3 places at most, each at least this share of what it took.
const MOST_THRUSTS = 3

const LEAST_THRUST = 0.15

// Two takes are in one push when a chain of takes links them, each within this many times the takes' spacing (the
// median distance from a take to its nearest) of the next.
const TOUCHING = 2.5

// A curve goes only over ground within this many spacings of a tile the leader holds at the phase's end.
const ON_GROUND = 3

const SPACING_SAMPLES = 300

// A push's curve: through the hearts of its takes in as many stretches of time, the first its tail, the last its tip.
const STRETCHES = 5

// A push whose two ends are closer than this share of its spread went no way: it took all over at once, and comes from
// the leader's land.
const CLEAR_WAY = 0.35

// A curve bends at most this share of its chord off it.
const MOST_BEND = 0.35

const CURVE_STEPS = 32

type Run = {first: number, last: number}

// changes: the front's, in time. opening: who held each tile before the first. groundOf: the country a tile is on.
export function phasesOf(
    changes: readonly TileChange[],
    opening: ReadonlyMap<number, string>,
    pointOf: (tile: number) => Point,
    groundOf: (tile: number) => string | undefined,
): Phase[] {
    const taken = (change: TileChange) => change.to !== undefined && change.to !== change.from
    if (!changes.some(taken)) return []

    const size = Math.ceil(changes.length / BINS)
    const bins: Run[] = []
    for (let first = 0; first < changes.length; first += size) bins.push({first, last: Math.min(changes.length, first + size) - 1})

    const leaderOf = ({first, last}: Run) => ranked(tally(changes.slice(first, last + 1).filter(taken).map(({to}) => to!)))[0]?.[0]
    const countryOf = ({first, last}: Run, leader: string | undefined) => ranked(tally(changes.slice(first, last + 1)
        .flatMap((change) => change.to === leader && taken(change) ? [groundOf(change.tile) ?? ""] : [])))[0]?.[0]
    const keyOf = (run: Run) => {
        const leader = leaderOf(run)
        return `${leader}/${countryOf(run, leader)}`
    }

    let runs: Run[] = []
    for (const bin of bins) {
        const previous = runs.at(-1)
        if (previous !== undefined && keyOf(previous) === keyOf(bin)) previous.last = bin.last
        else runs.push({...bin})
    }

    const least = changes.length * LEAST_SHARE
    const lengthOf = ({first, last}: Run) => last - first + 1
    // The smallest joins the neighbour that shares its leader, else the smaller one, until each is big enough and they
    // are few enough to tell.
    while (runs.length > 1) {
        const smallest = runs.reduce((best, run, i) => lengthOf(run) < lengthOf(runs[best]) ? i : best, 0)
        if (lengthOf(runs[smallest]) >= least && runs.length <= MOST_PHASES) break
        const leader = leaderOf(runs[smallest])
        const before = runs[smallest - 1]
        const after = runs[smallest + 1]
        const into = before === undefined ? smallest + 1 : after === undefined ? smallest - 1
            : leaderOf(before) === leader && leaderOf(after) !== leader ? smallest - 1
            : leaderOf(after) === leader && leaderOf(before) !== leader ? smallest + 1
            : lengthOf(before) <= lengthOf(after) ? smallest - 1 : smallest + 1
        const merged = {first: Math.min(runs[into].first, runs[smallest].first), last: Math.max(runs[into].last, runs[smallest].last)}
        runs = runs.flatMap((run, i) => i === Math.min(into, smallest) ? [merged] : i === Math.max(into, smallest) ? [] : [run])
    }
    // Two neighbours told the same way are one phase.
    runs = runs.reduce<Run[]>((joined, run) => {
        const previous = joined.at(-1)
        if (previous !== undefined && keyOf(previous) === keyOf(run)) previous.last = run.last
        else joined.push({...run})
        return joined
    }, [])

    const owners = new Map(opening)
    return runs.flatMap((run) => {
        const inside = changes.slice(run.first, run.last + 1)
        const leader = leaderOf(run)
        const before = new Map(owners)
        for (const {tile, to} of inside) {
            if (to === undefined) owners.delete(tile)
            else owners.set(tile, to)
        }
        const held = () => [...owners].flatMap(([tile, owner]) => owner === leader ? [pointOf(tile)] : [])
        if (leader === undefined) return []
        const took = inside.filter((change) => change.to === leader && change.from !== undefined && change.from !== leader)
        const won = inside.filter((change) => change.to === leader && change.from !== leader)
        const points = won.map(({tile}) => pointOf(tile))
        if (heartOf(points) === undefined) return []
        const others = tally(inside.flatMap(({to, from}) => to !== undefined && to !== leader && to !== from ? [to] : []))
        return [{
            since: inside[0].at, until: inside.at(-1)!.at, leader, took: took.length,
            tookFrom: top(tally(took.map(({from}) => from!)), MOST_COUNTRIES),
            countries: top(tally(won.flatMap(({tile}) => groundOf(tile) ?? [])), MOST_COUNTRIES),
            lost: inside.filter(({from, to}) => from === leader && to !== leader).length,
            others: top(others, MOST_COUNTRIES),
            first: run.first, last: run.last,
            thrusts: thrustsOf(won.map(({at}, i) => ({point: points[i], at})), before, leader, pointOf, held()),
            won: won.map(({tile}) => tile),
        }]
    })
}

// The middle of the leader's tiles nearest to where it struck, as the map stood before, outside the ground it took
// there: where it came from. A flag that held some of that ground already strikes from its land around it, not from
// the tiles it held in the middle; one with no land around comes from where it is closest.
function originOf(
    owners: ReadonlyMap<number, string>, leader: string, target: Point, taken: readonly Point[], pointOf: (tile: number) => Point,
): Point {
    const angles = taken.map((point) => Math.acos(Math.min(1, dot(point, target)))).sort((a, b) => a - b)
    const outside = Math.cos(angles[Math.min(angles.length - 1, Math.floor(angles.length * TAKEN_QUANTILE))])
    const held: {point: Point, near: number}[] = []
    for (const [tile, owner] of owners) {
        if (owner !== leader) continue
        const point = pointOf(tile)
        const near = dot(point, target)
        if (near < outside) held.push({point, near})
    }
    if (held.length === 0) return target
    held.sort((a, b) => b.near - a.near)
    return heartOf(held.slice(0, ORIGIN_TILES).map(({point}) => point)) ?? held[0].point
}

// The places a phase pushed in, each a run of takes that touch, and the curve each went along: from where its first
// takes landed to where its last did, kept only where it stays on ground the leader holds at the end.
function thrustsOf(
    taken: readonly {point: Point, at: number}[], owners: ReadonlyMap<number, string>, leader: string,
    pointOf: (tile: number) => Point, heldAtEnd: readonly Point[],
): Thrust[] {
    const spacing = spacingOf(taken.map(({point}) => point))
    const places = placesOf(taken.map(({point}) => point), spacing * TOUCHING)
    const groups = new Map<number, {point: Point, at: number}[]>()
    taken.forEach((take, i) => {
        const group = groups.get(places[i])
        if (group === undefined) groups.set(places[i], [take])
        else group.push(take)
    })
    const ground = new Grid(heldAtEnd, spacing * ON_GROUND)
    return [...groups.values()]
        .filter((members) => members.length >= taken.length * LEAST_THRUST)
        .sort((a, b) => b.length - a.length)
        .slice(0, MOST_THRUSTS)
        .flatMap((members) => {
            const inTime = [...members].sort((a, b) => a.at - b.at)
            const points = inTime.map(({point}) => point)
            const hearts = Array.from({length: STRETCHES}, (_, k) =>
                meanOf(points.slice(Math.floor(k * points.length / STRETCHES), Math.max(Math.floor(k * points.length / STRETCHES) + 1, Math.floor((k + 1) * points.length / STRETCHES))))!)
            const way = angleBetween(hearts[0], hearts.at(-1)!) >= CLEAR_WAY * spreadOf(points) ? curveThrough(hearts) : (() => {
                const heart = heartOf(points) ?? points[0]
                return curveThrough([originOf(owners, leader, heart, points, pointOf), heart])
            })()
            if (angleBetween(way[0], way.at(-1)!) < 1e-4) return []
            return way.every((point) => ground.near(point)) ? [{curve: way}] : []
        })
}

// A quadratic curve from the first point to the last, bent toward the ones between as far as MOST_BEND lets it.
function curveThrough(points: readonly Point[]): Point[] {
    const first = points[0]
    const last = points.at(-1)!
    const middle = points.slice(1, -1)
    let bend = {x: (first.x + last.x) / 2, y: (first.y + last.y) / 2, z: (first.z + last.z) / 2}
    if (middle.length > 0) {
        // The control point that brings the curve nearest the middle points, by least squares.
        let sum = {x: 0, y: 0, z: 0}
        let weight = 0
        middle.forEach((point, i) => {
            const t = (i + 1) / (points.length - 1)
            const a = (1 - t) ** 2
            const b = 2 * t * (1 - t)
            const c = t ** 2
            sum = {x: sum.x + b * (point.x - a * first.x - c * last.x), y: sum.y + b * (point.y - a * first.y - c * last.y), z: sum.z + b * (point.z - a * first.z - c * last.z)}
            weight += b * b
        })
        const fitted = {x: sum.x / weight, y: sum.y / weight, z: sum.z / weight}
        const chord = Math.hypot(last.x - first.x, last.y - first.y, last.z - first.z)
        const off = {x: fitted.x - bend.x, y: fitted.y - bend.y, z: fitted.z - bend.z}
        const scale = Math.min(1, MOST_BEND * chord / (Math.hypot(off.x, off.y, off.z) || 1))
        bend = {x: bend.x + off.x * scale, y: bend.y + off.y * scale, z: bend.z + off.z * scale}
    }
    return Array.from({length: CURVE_STEPS + 1}, (_, i) => {
        const t = i / CURVE_STEPS
        const a = (1 - t) ** 2
        const b = 2 * t * (1 - t)
        const c = t ** 2
        return meanOf([{x: a * first.x + b * bend.x + c * last.x, y: a * first.y + b * bend.y + c * last.y, z: a * first.z + b * bend.z + c * last.z}])!
    })
}

// The takes' spacing: the median distance from one to its nearest.
function spacingOf(points: readonly Point[]): number {
    if (points.length < 2) return 1e-3
    const step = Math.max(1, Math.floor(points.length / SPACING_SAMPLES))
    const nearest: number[] = []
    for (let i = 0; i < points.length; i += step) {
        let best = Infinity
        points.forEach((point, j) => {
            if (j !== i) best = Math.min(best, chordOf(points[i], point))
        })
        nearest.push(best)
    }
    nearest.sort((a, b) => a - b)
    return Math.max(nearest[Math.floor(nearest.length / 2)], 1e-5)
}

// Which place each point is in: a chain of points each within reach of the next is one place.
function placesOf(points: readonly Point[], reach: number): number[] {
    const grid = new Grid(points, reach)
    const place = points.map(() => -1)
    let places = 0
    points.forEach((_, start) => {
        if (place[start] !== -1) return
        place[start] = places
        const open = [start]
        while (open.length > 0) {
            for (const j of grid.within(points[open.pop()!])) {
                if (place[j] !== -1) continue
                place[j] = places
                open.push(j)
            }
        }
        places++
    })
    return place
}

// Points in cubes of a side, to find those within that distance of a point.
class Grid {
    private readonly cells = new Map<string, number[]>()

    constructor(private readonly points: readonly Point[], private readonly reach: number) {
        points.forEach((point, i) => {
            const key = this.keyOf(point, 0, 0, 0)
            const cell = this.cells.get(key)
            if (cell === undefined) this.cells.set(key, [i])
            else cell.push(i)
        })
    }

    within(point: Point): number[] {
        const found: number[] = []
        for (let dx = -1; dx <= 1; dx++) for (let dy = -1; dy <= 1; dy++) for (let dz = -1; dz <= 1; dz++) {
            for (const i of this.cells.get(this.keyOf(point, dx, dy, dz)) ?? []) {
                if (chordOf(point, this.points[i]) <= this.reach) found.push(i)
            }
        }
        return found
    }

    near(point: Point): boolean {
        return this.within(point).length > 0
    }

    private keyOf({x, y, z}: Point, dx: number, dy: number, dz: number): string {
        return `${Math.floor(x / this.reach) + dx},${Math.floor(y / this.reach) + dy},${Math.floor(z / this.reach) + dz}`
    }
}

function chordOf(a: Point, b: Point): number {
    return Math.hypot(a.x - b.x, a.y - b.y, a.z - b.z)
}

// How far most points are from their heart.
function spreadOf(points: readonly Point[]): number {
    const heart = heartOf(points)
    if (heart === undefined) return 0
    const angles = points.map((point) => angleBetween(point, heart)).sort((a, b) => a - b)
    return angles[Math.min(angles.length - 1, Math.floor(angles.length * TAKEN_QUANTILE))]
}
