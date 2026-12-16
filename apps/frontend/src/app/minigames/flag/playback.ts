import type {Province} from "../loop/province.ts"
import {shotAt} from "./autoFire.ts"
import {insideWall, wrap} from "./motion.ts"
import {FLAG_HZ, type FlagFrame, type Point, type Ribbon} from "./types.ts"

export function between(province: Province, a: FlagFrame, b: FlagFrame, alpha: number): FlagFrame {
    if (alpha >= 1) return b
    if (a === b || alpha <= 0) return a
    const blend = (from: Point, to: Point) => ({
        x: from.x + (to.x - from.x) * alpha,
        y: from.y + (to.y - from.y) * alpha,
    })
    const pilots = a.pilots.map((p, i) => {
        const next = b.pilots[i]
        if (next.spinUntil > p.spinUntil) return p
        return {...p, ...insideWall(province, p, blend(p, next)), heading: wrap(p.heading + wrap(next.heading - p.heading) * alpha)}
    })
    const ribbon = (from: Ribbon, to?: Ribbon) => {
        const {carrier} = from
        if (carrier < 0) return from
        const target = carrier === to?.carrier ? blend(from.hook, to.hook) : {
            x: from.hook.x + pilots[carrier].x - a.pilots[carrier].x,
            y: from.hook.y + pilots[carrier].y - a.pilots[carrier].y,
        }
        const hook = insideWall(province, from.hook, target)
        return {...from, hook, trail: [...from.trail, hook]}
    }
    const dt = (b.time - a.time) * alpha
    return {
        ...a, ...ribbon(a, b), time: a.time + dt, pilots,
        additional: a.additional?.map((flag, i) => ribbon(flag, b.additional?.[i])),
        shots: a.shots?.map(shot => {
            const next = b.shots?.find(s => s.owner === shot.owner && s.until === shot.until)
            return next ? {...shot, ...blend(shot, next)} : shotAt(shot, dt)
        }),
    }
}

export class Playback {
    private frames: FlagFrame[]
    private samples: number[] = []
    private time: number
    private delay = 0.1
    private target = 0.1
    private offset = -Infinity
    private best = -Infinity

    constructor(private readonly province: Province, frame: FlagFrame) {
        this.frames = [frame]
        this.time = frame.time
    }

    receive(frame: FlagFrame, now: number) {
        this.frames.push(frame)
        if (this.frames.length > 2 * FLAG_HZ) this.frames.shift()
        this.samples.push(frame.time - now)
        if (this.samples.length > 3 * FLAG_HZ) this.samples.shift()
        const offsets = this.samples.slice().sort((a, b) => b - a)
        this.best = offsets[0]
        if (this.offset === -Infinity) this.offset = this.best
        const jitter = this.best - offsets[Math.floor(offsets.length * 0.9)]
        this.target = Math.max(0.05, Math.min(0.3, 1 / FLAG_HZ + jitter))
    }

    draw(now: number, dt: number) {
        if (!this.samples.length) return this.frames[0]
        this.offset += Math.max(-0.05 * dt, Math.min(0.05 * dt, this.best - this.offset))
        this.delay += Math.max(-0.05 * dt, Math.min(0.5 * dt, this.target - this.delay))
        const goal = now + this.offset - this.delay
        const newest = this.frames[this.frames.length - 1].time
        this.time = Math.min(newest, this.time + Math.max(0, Math.min(1.1 * dt, goal - this.time)))
        while (this.frames.length > 1 && this.frames[1].time <= this.time) this.frames.shift()
        const [a, b] = this.frames
        this.time = Math.max(a.time, this.time)
        return b ? between(this.province, a, b, (this.time - a.time) / (b.time - a.time)) : a
    }
}
