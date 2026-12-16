import type {Province} from "../loop/province.ts"
import {flagCount, type FlagFrame, type FlagSetup, type Point, type Ribbon} from "./types.ts"

// The centroid can fall in a bay. Keep the original open, central start for
// a single race. With several, spread them apart without hugging the coast.
function sites(province: Province, n: number, radius: number) {
    const {count, xs, ys, depth} = province
    const x = xs.reduce((sum, v) => sum + v, 0) / count
    const y = ys.reduce((sum, v) => sum + v, 0) / count
    const centres: number[] = []
    const nearest = new Float64Array(count).fill(Infinity)
    for (let k = 0; k < n; k++) {
        let centre = 0, best = -Infinity
        for (let i = 0; i < count; i++) {
            const score = n === 1 ? -province.distance(i, x, y) - 2.5 * Math.max(0, radius - depth[i])
                : Math.min(nearest[i], depth[i] * 2.5)
            if (score > best) {
                best = score
                centre = i
            }
        }
        centres.push(centre)
        if (n > 1) {
            for (let i = 0; i < count; i++) nearest[i] = Math.min(nearest[i], province.distance(i, xs[centre], ys[centre]))
        }
    }
    return centres.map(i => {
        const hook = {x: xs[i], y: ys[i]}
        const rim = depth[i] * (n === 1 ? 0.8 : Math.sqrt(3) / 2) + 0.25
        const gap = Math.min(...centres.filter(j => i !== j).map(j => province.distance(j, hook.x, hook.y)))
        return {hook, distance: Math.min(radius, rim, 0.42 * gap)}
    })
}

function neutral(hook: Point): Ribbon {
    return {carrier: -1, hook, safeUntil: 0, streak: 0, halfWidth: 0.95, trail: [], trailCount: 0}
}

export function start(province: Province, setup: FlagSetup, random: () => number): FlagFrame {
    const {teamOf} = setup
    const n = flagCount(teamOf.length, setup.playersPerFlag)
    const radius = n === 1 ? Math.min(21, Math.sqrt(province.count) * 0.29) : 0.3 * Math.sqrt(province.count / n)
    const races = sites(province, n, radius)
    // Deal each country's pilots around the starts in turn, even when seats
    // are interleaved. Each race starts on a ring with equal flight times.
    const seats = teamOf.map((_, i) => i)
    if (n > 1) seats.sort((a, b) => teamOf[a] - teamOf[b])
    const rotations = races.map(() => random() * 2 * Math.PI)
    const pilots = teamOf.map((_, i) => {
        const seat = seats.indexOf(i), slot = seat % n
        const {hook, distance} = races[slot]
        const atStart = Math.ceil((seats.length - slot) / n)
        const angle = rotations[slot] + Math.floor(seat / n) * 2 * Math.PI / atStart
        const x = hook.x + distance * Math.cos(angle), y = hook.y + distance * Math.sin(angle)
        const heading = Math.atan2(hook.y - y, hook.x - x)
        return {x, y, heading, want: heading, boosted: false, spinUntil: 0, interceptions: 0, steals: 0, side: 0}
    })
    return {
        time: 0, pilots, ...neutral(races[0].hook), additional: races.slice(1).map(({hook}) => neutral(hook)),
        scores: setup.teams.map(() => ({ticks: 0, best: 0, interceptions: 0})),
    }
}
