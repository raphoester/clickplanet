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

// Where a push went: one way for the whole push, drawn as arrows side by side across its front, all growing together
// as its takes are made. reach: the times by which each tenth of its takes was made, from the first take to the last.
export type Thrust = {lanes: Lane[], reach: number[]}

export type Lane = {from: Point, to: Point}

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

// Two places are apart when no take of one is within this share of the phase's spread of a take of the other.
const APART = 0.25

const MOST_SAMPLES = 600

// A push's way: from the heart of its first takes, this share of them, to the heart of its last.
const ENDS = 0.25

// A push whose two ends are closer than this share of its spread went no way: it took all over at once, and comes from
// the leader's land.
const CLEAR_WAY = 0.35

// Arrows side by side, 3 at most, one more for each time the front is this share of the way's length wide.
const MOST_LANES = 3

const LANE_WIDTH = 0.8

// The front's width: between these quantiles of the takes across the way.
const FRONT_QUANTILE = 0.15

const REACH_STEPS = 10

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
            thrusts: thrustsOf(won.map(({at}, i) => ({point: points[i], at})), before, leader, pointOf),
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

// The places a phase pushed in, apart from each other, and the way each went: from where its first takes landed to
// where its last did.
function thrustsOf(
    taken: readonly {point: Point, at: number}[], owners: ReadonlyMap<number, string>, leader: string, pointOf: (tile: number) => Point,
): Thrust[] {
    const spread = spreadOf(taken.map(({point}) => point))
    const step = Math.max(1, Math.ceil(taken.length / MOST_SAMPLES))
    const samples = taken.filter((_, i) => i % step === 0).map(({point}) => point)
    const placeOfSample = placesOf(samples, Math.cos(Math.max(spread * APART, 1e-4)))
    const places = new Map<number, {point: Point, at: number}[]>()
    for (const take of taken) {
        let nearest = 0
        samples.forEach((sample, i) => {
            if (dot(sample, take.point) > dot(samples[nearest], take.point)) nearest = i
        })
        const place = places.get(placeOfSample[nearest])
        if (place === undefined) places.set(placeOfSample[nearest], [take])
        else place.push(take)
    }
    return [...places.values()]
        .filter((members) => members.length >= taken.length * LEAST_THRUST)
        .sort((a, b) => b.length - a.length)
        .slice(0, MOST_THRUSTS)
        .flatMap((members) => {
            const inTime = [...members].sort((a, b) => a.at - b.at)
            const points = inTime.map(({point}) => point)
            const reach = Array.from({length: REACH_STEPS + 1}, (_, k) => inTime[Math.round(k * (inTime.length - 1) / REACH_STEPS)].at)
            const ends = Math.max(1, Math.round(inTime.length * ENDS))
            const first = meanOf(points.slice(0, ends))!
            const last = meanOf(points.slice(-ends))!
            if (angleBetween(first, last) >= CLEAR_WAY * spreadOf(points)) return [{lanes: lanesOf(first, last, points), reach}]
            const heart = heartOf(points) ?? last
            const origin = originOf(owners, leader, heart, points, pointOf)
            return angleBetween(origin, heart) < 1e-4 ? [] : [{lanes: [{from: origin, to: heart}], reach}]
        })
}

// Which place each point is in: two points closer than near (a cosine) are in the same.
function placesOf(points: readonly Point[], near: number): number[] {
    const place = points.map(() => -1)
    let places = 0
    points.forEach((_, start) => {
        if (place[start] !== -1) return
        place[start] = places
        const open = [start]
        while (open.length > 0) {
            const i = open.pop()!
            points.forEach((point, j) => {
                if (place[j] === -1 && dot(points[i], point) >= near) {
                    place[j] = places
                    open.push(j)
                }
            })
        }
        places++
    })
    return place
}

// The way from first to last, as lanes side by side across the front the takes spread over.
function lanesOf(first: Point, last: Point, points: readonly Point[]): Lane[] {
    const length = angleBetween(first, last)
    const middle = meanOf([first, last])!
    const across = normalized(cross(middle, {x: last.x - first.x, y: last.y - first.y, z: last.z - first.z}))
    const offsets = points.map((point) => dot(point, across)).sort((a, b) => a - b)
    const low = offsets[Math.floor(offsets.length * FRONT_QUANTILE)]
    const high = offsets[Math.min(offsets.length - 1, Math.floor(offsets.length * (1 - FRONT_QUANTILE)))]
    const lanes = Math.min(MOST_LANES, 1 + Math.floor((high - low) / (LANE_WIDTH * length)))
    const shift = (point: Point, by: number) => meanOf([point, {x: across.x * by, y: across.y * by, z: across.z * by}])!
    return Array.from({length: lanes}, (_, k) => {
        const by = lanes === 1 ? 0 : low + (high - low) * (k + 0.5) / lanes
        return {from: shift(first, by), to: shift(last, by)}
    })
}

function cross(a: Point, b: Point): Point {
    return {x: a.y * b.z - a.z * b.y, y: a.z * b.x - a.x * b.z, z: a.x * b.y - a.y * b.x}
}

function normalized(point: Point): Point {
    const length = Math.hypot(point.x, point.y, point.z) || 1
    return {x: point.x / length, y: point.y / length, z: point.z / length}
}

// How far most points are from their heart.
function spreadOf(points: readonly Point[]): number {
    const heart = heartOf(points)
    if (heart === undefined) return 0
    const angles = points.map((point) => angleBetween(point, heart)).sort((a, b) => a - b)
    return angles[Math.min(angles.length - 1, Math.floor(angles.length * TAKEN_QUANTILE))]
}
