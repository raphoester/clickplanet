import type {FlagCommand} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {shotAt} from "./autoFire.ts"
import {spend} from "./charges.ts"
import {commandPilot, flightRules, movePilot, wrap} from "./motion.ts"
import {carriedBy, flagsOf} from "./objectives.ts"
import {follow} from "./sim.ts"
import {FLAG_HZ, type FlagFrame, type FlagRules, type Point} from "./types.ts"

export const MAX_PENDING = FLAG_HZ / 2
const RIVAL_LIMIT = 0.25
const TICK = 1 / FLAG_HZ
const OWN_SMOOTH = 0.1
const RIVAL_SMOOTH = 0.12
const TELEPORT = 8

export function project(province: Province, rules: FlagRules, frame: FlagFrame, me: number, inputs: FlagCommand[], phase: number, rivalsAt?: number) {
    const lead = Math.min((inputs.length + phase) * TICK, MAX_PENDING * TICK, rules.roundSeconds - frame.time)
    if (frame.time < 0) return frame
    const target = rivalsAt === undefined ? lead : rivalsAt - frame.time
    const others = Math.max(0, Math.min(target, RIVAL_LIMIT, rules.roundSeconds - frame.time))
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
            if (flag && path) {
                flag.hook = follow(province, path, p)
                flag.trail.push(flag.hook)
            }
        }
        return p
    })
    result.shots = frame.shots?.filter(s => s.until > frame.time + others).map(s => ({
        ...shotAt(s, others), until: s.until + lead - others,
    }))
    return result
}

type Offset = Point & {heading: number}

export class Corrections {
    private errors: Offset[] = []

    reconcile(before: FlagFrame, after: FlagFrame) {
        this.errors = after.pilots.map((p, i) => {
            const old = before.pilots[i]
            const x = old.x - p.x, y = old.y - p.y
            if (Math.hypot(x, y) > TELEPORT) return {x: 0, y: 0, heading: 0}
            return {x, y, heading: wrap(old.heading - p.heading)}
        })
    }

    apply(frame: FlagFrame, me: number, dt: number) {
        if (frame.time < 0) return frame
        const pilots = frame.pilots.map((p, i) => {
            const e = this.errors[i]
            if (!e) return p
            const decay = Math.exp(-dt / (i === me ? OWN_SMOOTH : RIVAL_SMOOTH))
            e.x *= decay
            e.y *= decay
            e.heading *= decay
            return {...p, x: p.x + e.x, y: p.y + e.y, heading: wrap(p.heading + e.heading)}
        })
        for (const flag of flagsOf(frame)) {
            const e = this.errors[flag.carrier]
            if (!e) continue
            const p = frame.pilots[flag.carrier], drawn = pilots[flag.carrier]
            const dx = flag.hook.x - p.x, dy = flag.hook.y - p.y
            const c = Math.cos(e.heading), s = Math.sin(e.heading)
            const hook = {x: drawn.x + dx * c - dy * s, y: drawn.y + dx * s + dy * c}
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
        return {...frame, pilots}
    }
}

export function rivalTime(time: number, pending: number, previous: number | undefined, dt: number) {
    const limit = time + RIVAL_LIMIT
    const target = Math.min(limit, time + pending * TICK)
    if (previous === undefined) return target
    const start = Math.max(time, previous)
    const forward = Math.min(dt, (limit - start) * (1 - Math.exp(-dt / TICK)))
    return target + (start + forward - target) * Math.exp(-dt / RIVAL_SMOOTH)
}
