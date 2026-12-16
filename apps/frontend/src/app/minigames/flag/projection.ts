import type {FlagCommand, FlagMatch} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {shotAt} from "./autoFire.ts"
import {spend} from "./charges.ts"
import {commandPilot, flightRules, insideWall, movePilot, wrap} from "./motion.ts"
import {carriedBy, flagsOf} from "./objectives.ts"
import {follow, onRibbon} from "./sim.ts"
import {FLAG_HZ, type FlagFrame, type FlagPilot, type FlagRules, type Point, type Ribbon} from "./types.ts"

export const MAX_PENDING = 60
export const RIVAL_LIMIT = 0.25
const TICK = 1 / FLAG_HZ
const OWN_SMOOTH = 0.1
const RIVAL_SMOOTH = 0.12
const TELEPORT = 8
const MAX_HOLD = 15 * TICK
const PACE_MARGIN = 0.3

export function project(province: Province, rules: FlagRules, frame: FlagFrame, me: number, inputs: FlagCommand[], phase: number, rivalsAt?: number) {
    const lead = Math.min((inputs.length + phase) * TICK, MAX_PENDING * TICK, rules.roundSeconds - frame.time)
    if (frame.time < 0) return frame
    const target = rivalsAt === undefined ? lead : rivalsAt - frame.time
    const others = Math.max(0, Math.min(target, RIVAL_LIMIT, rules.roundSeconds - frame.time))
    const shift = lead - others
    const ribbons = flagsOf(frame).filter(flag => flag.carrier >= 0)
    const result = {...frame, time: frame.time + lead, additional: frame.additional?.map(flag => ({...flag}))}
    result.pilots = frame.pilots.map((source, i) => {
        const p = {...source}
        const flag = carriedBy(result, i)
        const path = flag && [flag.hook]
        if (flag) flag.trail = flag.trail.slice()
        const ahead = i === me ? lead : others
        for (let k = 0; k * TICK < ahead - 1e-9; k++) {
            const dt = Math.min(TICK, ahead - k * TICK)
            const time = frame.time + k * TICK
            const command = i === me ? inputs[k] : undefined
            if (command?.activate) spend(p, command.activate, time)
            commandPilot(p, command?.want ?? p.want, rules)
            if (p.spinUntil > time + 1e-9) {
                p.heading = wrap(p.heading + 2 * Math.PI * dt / rules.spin)
                continue
            }
            const burst = (p.gustUntil ?? 0) > time + 1e-9
            movePilot(province, p, flightRules(rules, !!flag, burst), dt, path)
            if (i === me && !flag) p.boosted = ribbons.some(ribbon => onRibbon(p, ribbon))
            if (flag && path) {
                flag.hook = follow(province, path, p)
                flag.trail.push(flag.hook)
            }
        }
        if (i !== me) {
            if (p.spinUntil) p.spinUntil += shift
            if (p.gustUntil) p.gustUntil += shift
            if (p.shieldUntil) p.shieldUntil += shift
            if (p.fireUntil) p.fireUntil += shift
        }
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
    private catchUpUntil: number[] = []
    private tick = 0

    observe(before: FlagFrame, after: FlagFrame) {
        this.tick = after.time
        if (after.time <= 0) return
        after.pilots.forEach((p, i) => {
            const old = before.pilots[i]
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
            const decay = Math.exp(-dt / (i === pilot ? OWN_SMOOTH : RIVAL_SMOOTH))
            e.x *= decay
            e.y *= decay
            e.heading *= decay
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
    const forward = Math.min(dt, (limit - start) * (1 - Math.exp(-dt / (2 * TICK))))
    return target + (start + forward - target) * Math.exp(-dt / RIVAL_SMOOTH)
}
