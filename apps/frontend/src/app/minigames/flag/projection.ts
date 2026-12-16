import type {FlagMatch} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {shotAt} from "./autoFire.ts"
import {spend} from "./charges.ts"
import {commandPilot, flightRules, fly, insideWall, wrap} from "./motion.ts"
import {carriedBy, flagsOf} from "./objectives.ts"
import {MAX_HELD, MAX_PENDING, type Plan} from "./replay.ts"
import {closest, extend, follow, onRibbon} from "./sim.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type Point, type Ribbon} from "./types.ts"

export const RIVAL_LIMIT = 0.25
const TICK = 1 / FLAG_HZ
const OWN_SMOOTH = 0.1
const RIVAL_SMOOTH = 0.12
const TELEPORT = 8
const MAX_HOLD = MAX_HELD * TICK
const PACE_MARGIN = 0.3
const THROW_DURATION = 0.1

function drawHook(province: Province, flag: Ribbon, path: Point[], pilot: FlagPilot, dt: number) {
    const hook = follow(province, path, pilot)
    if (dt >= TICK - 1e-9) extend(flag, hook)
    else {
        flag.hook = hook
        flag.trail.push(hook)
    }
}

function predict(province: Province, match: FlagMatch, frame: FlagFrame, history: Point[][], {inputs, clockOffset}: Plan, lead: number, drawn?: Ribbon) {
    const {rules, pilot: me} = match
    const ribbons = drawn ? [] : flagsOf(frame).filter(r => r.carrier >= 0).map(r => ({...r, trail: r.trail.slice()}))
    const pilots = frame.pilots.map(p => ({...p}))
    const player = pilots[me]
    const reach = rules.reach + 2 * lead * flightRules(rules, false, true).speed
    const order = pilots.map((_, i) => i).filter(i => i === me || ribbons.some(r =>
        r.carrier === i || (r.safeUntil <= frame.time + lead && Math.hypot(pilots[i].x - r.hook.x, pilots[i].y - r.hook.y) <= reach)))
    const paths: Point[][] = []
    for (const i of order) paths[i] = history[i]?.slice() ?? []
    const setup = {rules, teamOf: match.pilots.map(p => p.team)}
    const reserved = new Set<number>()
    if (drawn) paths[me].push(drawn.hook)
    for (const flag of ribbons) paths[flag.carrier].push(flag.hook)
    for (let k = Math.min(0, clockOffset); k * TICK < lead - 1e-9; k++) {
        const dt = Math.min(TICK, lead - k * TICK)
        const time = frame.time + Math.max(0, k - clockOffset) * TICK
        const held = k < 0
        const extra = k === 0 && clockOffset > 0
        reserved.clear()
        for (const r of ribbons) reserved.add(r.carrier)
        if (!held) {
            const command = inputs[k]
            if (command) commandPilot(player, command.want, rules)
            if (command?.activate) spend(player, command.activate, time)
            fly(province, rules, player, !!drawn || reserved.has(me), time, dt, paths[me])
        }
        if (extra) continue
        if (drawn) {
            drawHook(province, drawn, paths[me], player, dt)
            continue
        }
        for (const i of order) {
            if (i !== me) fly(province, rules, pilots[i], reserved.has(i), time, dt, paths[i])
        }
        if (dt < TICK - 1e-9) break
        const end = time + TICK
        for (const r of ribbons) {
            if (r.carrier === me) continue
            const holder = pilots[r.carrier]
            extend(r, follow(province, paths[r.carrier], holder))
            if (r.safeUntil > end + 1e-9 || (holder.shieldUntil ?? 0) > end + 1e-9) continue
            const winner = closest(r, pilots, end, setup, order, reserved)
            if (winner < 0) continue
            reserved.add(winner)
            r.carrier = winner
            r.trail.length = r.streak = 0
            r.safeUntil = end + rules.grace
            extend(r, follow(province, paths[winner], pilots[winner]))
        }
        for (const i of order) {
            const p = pilots[i]
            p.boosted = p.spinUntil <= end + 1e-9 && !ribbons.some(r => r.carrier === i) && ribbons.some(r => onRibbon(p, r))
        }
    }
    return player
}

export function project(province: Province, match: FlagMatch, frame: FlagFrame, history: Point[][], plan: Plan, rivalsAt?: number) {
    if (frame.time < 0) return frame
    const {rules, pilot: me} = match
    const lead = Math.min(plan.steps * TICK, MAX_PENDING * TICK, rules.roundSeconds - frame.time)
    const target = rivalsAt === undefined ? lead : rivalsAt - frame.time
    const others = Math.max(0, Math.min(target, RIVAL_LIMIT, rules.roundSeconds - frame.time))
    const shift = lead - others
    const result = {...frame, time: frame.time + lead, additional: frame.additional?.map(flag => ({...flag}))}
    result.pilots = frame.pilots.map((source, i) => {
        const flag = carriedBy(result, i)
        if (flag) flag.trail = flag.trail.slice()
        if (i === me) return predict(province, match, frame, history, plan, lead, flag)
        const p = {...source}
        const path = flag && [...(history[i] ?? []), flag.hook]
        for (let k = 0; k * TICK < others - 1e-9; k++) {
            const dt = Math.min(TICK, others - k * TICK)
            fly(province, rules, p, !!flag, frame.time + k * TICK, dt, path)
            if (flag && path) drawHook(province, flag, path, p, dt)
        }
        if (p.spinUntil) p.spinUntil += shift
        if (p.gustUntil) p.gustUntil += shift
        if (p.shieldUntil) p.shieldUntil += shift
        if (p.fireUntil) p.fireUntil += shift
        return p
    })
    result.shots = frame.shots?.filter(s => s.until > frame.time + others).map(s => ({
        ...shotAt(s, others), until: s.until + shift,
    }))
    return result
}

type Offset = Point & {heading: number}

function easeCatchUp(p: FlagPilot, old: FlagPilot, error: Offset, speed: number, dt: number, progress: number) {
    const c = Math.cos(p.heading + error.heading), s = Math.sin(p.heading + error.heading)
    const travel = (p.x + error.x - old.x) * c + (p.y + error.y - old.y) * s
    const minimum = speed * Math.min((1 - PACE_MARGIN) * dt, Math.max(0, progress))
    const maximum = speed * (1 + PACE_MARGIN) * dt
    const adjust = Math.max(minimum, Math.min(maximum, travel)) - travel
    error.x += adjust * c
    error.y += adjust * s
}

function attach(province: Province, flag: Ribbon, p: FlagPilot, drawn: FlagPilot, turn: number) {
    const dx = flag.hook.x - p.x, dy = flag.hook.y - p.y
    const c = Math.cos(turn), s = Math.sin(turn)
    const hook = insideWall(province, drawn, {x: drawn.x + dx * c - dy * s, y: drawn.y + dx * s + dy * c})
    const shiftX = hook.x - flag.hook.x, shiftY = hook.y - flag.hook.y
    const {trail} = flag
    const span = Math.ceil(FLAG_HZ * RIVAL_LIMIT)
    for (let j = 1; j < Math.min(span, trail.length); j++) {
        const k = trail.length - 1 - j
        const weight = 1 - j / span
        trail[k] = {x: trail[k].x + shiftX * weight, y: trail[k].y + shiftY * weight}
    }
    flag.hook = hook
    if (trail.length) trail[trail.length - 1] = hook
}

export class Corrections {
    private errors: Offset[] = []
    private readonly throws: number[] = []
    private catchUpUntil: number[] = []
    private tick = 0

    observe(before: FlagFrame, after: FlagFrame) {
        this.tick = after.time
        if (after.time <= 0) return
        after.pilots.forEach((p, i) => {
            const old = before.pilots[i]
            if (p.spinUntil > old.spinUntil) this.throws[i] = THROW_DURATION
            if (p.spinUntil > before.time) this.catchUpUntil[i] = 0
            else if (p.x === old.x && p.y === old.y) this.catchUpUntil[i] = after.time + MAX_HOLD + RIVAL_SMOOTH
        })
    }

    reconcile(before: FlagFrame, after: FlagFrame) {
        this.errors = after.pilots.map((p, i) => {
            const old = before.pilots[i]
            const x = old.x - p.x, y = old.y - p.y
            if (Math.hypot(x, y) > TELEPORT) {
                this.catchUpUntil[i] = 0
                return {x: 0, y: 0, heading: 0}
            }
            return {x, y, heading: wrap(old.heading - p.heading)}
        })
    }

    apply(province: Province, frame: FlagFrame, {pilot, rules}: FlagMatch, dt: number, previous: FlagFrame | undefined, progress: number) {
        if (frame.time < 0) return frame
        const pilots = frame.pilots.map((p, i) => {
            const e = this.errors[i]
            if (!e) return p
            const remaining = this.throws[i]
            const decay = remaining > 0 ? Math.max(0, 1 - dt / remaining) : Math.exp(-dt / (i === pilot ? OWN_SMOOTH : RIVAL_SMOOTH))
            if (remaining > 0) this.throws[i] = Math.max(0, remaining - dt)
            e.x *= decay
            e.y *= decay
            e.heading = remaining > 0 ? 0 : e.heading * decay
            if (previous && i !== pilot && this.catchUpUntil[i] > this.tick) {
                const burst = (p.gustUntil ?? 0) > frame.time
                const flight = flightRules(rules, false, burst)
                const speed = flight.speed * (p.boosted ? flight.boost : 1)
                easeCatchUp(p, previous.pilots[i], e, speed, dt, progress)
            }
            const at = insideWall(province, p, {x: p.x + e.x, y: p.y + e.y})
            e.x = at.x - p.x
            e.y = at.y - p.y
            return {...p, ...at, heading: wrap(p.heading + e.heading)}
        })
        for (const flag of flagsOf(frame)) {
            const e = this.errors[flag.carrier]
            if (e) attach(province, flag, frame.pilots[flag.carrier], pilots[flag.carrier], e.heading)
        }
        return {...frame, pilots}
    }
}

export function rivalTime(time: number, pending: number, previous: number | undefined, dt: number) {
    const limit = time + RIVAL_LIMIT
    const target = Math.min(limit, time + pending * TICK)
    if (previous === undefined) return target
    const start = Math.max(time, previous)
    const forward = Math.min(dt, (limit - start) * (1 - Math.exp(-dt / (2.5 * TICK))))
    return target + (start + forward - target) * Math.exp(-dt / RIVAL_SMOOTH)
}
