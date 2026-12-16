import type {Province} from "../loop/province.ts"
import {FLAG_HZ, type FlagPilot, type FlagRules, type Point} from "./types.ts"

// Keep solo flight and online prediction in lockstep with flags/flight.go.
// Side remembers the way around a corner until the pilot changes course.
export const SUBSTEP = 0.1
export const PATH_LENGTH = 32

export function wrap(angle: number) {
    return Math.atan2(Math.sin(angle), Math.cos(angle))
}

export function insideWall(province: Province, from: Point, to: Point): Point {
    if (province.tileAt(to.x, to.y) >= 0) return to
    const dx = to.x - from.x, dy = to.y - from.y
    let low = 0, high = 1
    for (let k = 0; k < 8; k++) {
        const f = (low + high) / 2
        if (province.tileAt(from.x + f * dx, from.y + f * dy) < 0) high = f
        else low = f
    }
    return {x: from.x + low * dx, y: from.y + low * dy}
}

export function commandPilot(p: FlagPilot, want: number, rules: FlagRules) {
    want = wrap(want)
    if (Math.abs(wrap(want - p.want)) > rules.turnRate / FLAG_HZ) p.side = 0
    p.want = want
}

export function advance(p: FlagPilot, dx: number, dy: number, path?: Point[]) {
    if (path) {
        path.unshift({x: p.x, y: p.y})
        if (path.length > PATH_LENGTH) path.pop()
    }
    p.x += dx
    p.y += dy
}

// The carrier can turn inside a chaser. Keep the radius manageable even
// during the faster lightning burst. Mirrored by flags/flight.go.
export function flightRules(rules: FlagRules, carrier: boolean, gust: boolean): FlagRules {
    if (!carrier && !gust) return rules
    if (gust) return {...rules, speed: rules.speed * 1.55, turnRate: rules.turnRate * 1.6, boost: 1}
    return {...rules, turnRate: rules.turnRate * 1.25}
}

export function movePilot(province: Province, p: FlagPilot, rules: FlagRules, dt: number, path?: Point[]) {
    const turn = rules.turnRate * dt
    let pull = wrap(p.want - p.heading)
    if (Math.abs(pull) <= turn || (pull * p.side > 0 && Math.abs(pull) < Math.PI / 2)) p.side = 0
    if (pull * p.side > 0) pull = -p.side * turn
    p.heading = wrap(p.heading + Math.max(-turn, Math.min(turn, pull)))
    const distance = rules.speed * dt * (p.boosted ? rules.boost : 1)
    const steps = Math.max(1, Math.ceil(distance / SUBSTEP))
    const step = distance / steps
    let dx = Math.cos(p.heading) * step, dy = Math.sin(p.heading) * step
    for (let i = 0; i < steps; i++) {
        if (province.tileAt(p.x + dx, p.y + dy) < 0) {
            slide(province, p, step)
            dx = Math.cos(p.heading) * step
            dy = Math.sin(p.heading) * step
        }
        advance(p, dx, dy, path)
    }
}

function slide(province: Province, p: FlagPilot, step: number) {
    const signs = p.side ? [p.side] : [1, -1]
    let best = Infinity, heading = p.heading, side = 0
    for (let k = 1; k <= (p.side ? 48 : 24); k++) {
        for (const sign of signs) {
            const angle = p.heading + sign * k * 0.13
            const dx = Math.cos(angle), dy = Math.sin(angle)
            if (province.tileAt(p.x + dx * step, p.y + dy * step) < 0) continue
            if (p.side) {
                p.heading = wrap(angle)
                return
            }
            const cost = Math.abs(wrap(angle - p.want)) + (province.tileAt(p.x + dx * 1.2, p.y + dy * 1.2) < 0 ? 2 : 0)
            if (cost < best) {
                best = cost
                heading = angle
                side = sign
            }
        }
    }
    p.heading = wrap(heading)
    p.side = side
}

export function fly(province: Province, rules: FlagRules, p: FlagPilot, carrier: boolean, time: number, dt: number, path?: Point[]) {
    if (p.spinUntil > time + 1e-9) {
        p.heading = wrap(p.heading + 2 * Math.PI * dt / rules.spin)
        return
    }
    const burst = (p.gustUntil ?? 0) > time + 1e-9
    movePilot(province, p, flightRules(rules, carrier, burst), dt, path)
}
