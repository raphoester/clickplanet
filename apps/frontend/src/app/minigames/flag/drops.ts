import type {Province} from "../loop/province.ts"
import {hasRoom} from "./charges.ts"
import {flagsOf} from "./objectives.ts"
import {GUST_RADIUS, SHIELD_RADIUS, type FlagBonus, type FlagFrame, type Point, type Ribbon} from "./types.ts"

// Offer a choice the carrier can see and reach in about a second. A pickup
// across water or immediately before a cliff would be a trap.
function place(province: Province, f: FlagFrame, flag: Ribbon, random: () => number): Point | undefined {
    const p = f.pilots[flag.carrier]
    const side = random() < 0.5 ? -1 : 1
    const bend = 0.22 + random() * 0.55
    const distance = 12 + random() * 4
    for (const turn of [side * bend, -side * bend, 0, side * 1.15, -side * 1.15]) {
        const dx = Math.cos(p.heading + turn), dy = Math.sin(p.heading + turn)
        let d = 1
        for (; d <= distance + 4; d++) {
            if (province.tileAt(p.x + d * dx, p.y + d * dy) < 0) break
        }
        const q = {x: p.x + distance * dx, y: p.y + distance * dy}
        if (f.volley && Math.hypot(f.volley.x - q.x, f.volley.y - q.y) < 6) continue
        if (f.shields?.some(s => Math.hypot(s.x - q.x, s.y - q.y) < 6)) continue
        if (flagsOf(f).some(a => a.gust && Math.hypot(a.gust.x - q.x, a.gust.y - q.y) < 6)) continue
        if (d > distance + 4 && province.tileAt(q.x, q.y) >= 0) return q
    }
}

// Everyone can contest a drop, including a carrier with an active effect.
// Use the same tie-breaker as the hook. A spin ends on its deadline.
function collect(f: FlagFrame, order: number[], drop: Point, kind: FlagBonus, tick: number) {
    const radius = kind === "gust" ? GUST_RADIUS : SHIELD_RADIUS
    let closest = -1, best = Infinity
    for (const i of order) {
        const p = f.pilots[i]
        if (p.spinUntil > f.time || !hasRoom(p, kind)) continue
        const d = (p.x - drop.x) ** 2 + (p.y - drop.y) ** 2
        if (d <= radius * radius && d < best - 1e-9) {
            closest = i
            best = d
        }
    }
    if (closest < 0) return false
    const pilot = f.pilots[closest]
    pilot.pickupKind = kind
    pilot.pickupTick = tick
    const key = `${kind}Charges` as const
    pilot[key] = (pilot[key] ?? 0) + 1
    return true
}

export class Gusts {
    private next = 0

    constructor(private readonly province: Province, private readonly random: () => number) {}

    update(f: FlagFrame, tick: number, order: number[], flag: Ribbon = f) {
        if (flag.gust) {
            if (!collect(f, order, flag.gust, "gust", tick) && tick < this.next) return
            flag.gust = undefined
            this.next = tick + 105 + Math.floor(this.random() * 75)
        } else if (flag.streak === 1) {
            this.next = tick + 9 + Math.floor(this.random() * 18)
        } else if (tick >= this.next) {
            flag.gust = place(this.province, f, flag, this.random)
            this.next = tick + (flag.gust ? 78 : 15)
        }
    }
}

// These are fixed on the map across steals. A pilot who breaks off from
// the chase can finish the detour even when someone else takes the flag.
export class Supplies {
    private next = 0
    private offerFire = false
    private wave = 0

    constructor(private readonly field: Province, private readonly random: () => number) {}

    update(f: FlagFrame, tick: number, order: number[]) {
        if (f.carrier < 0 && !f.additional?.some(flag => flag.carrier >= 0)) return
        if (!this.next) this.next = tick + 18
        if (tick >= this.next) {
            const held = flagsOf(f).filter(flag => flag.carrier >= 0)
            const flag = held[this.wave++ % held.length]
            const side = this.random() < 0.5 ? -1 : 1
            const drops: Point[] = []
            f.volley = undefined
            for (const sign of [side, -side]) {
                const q = this.flank(f, flag, sign)
                if (!q) continue
                if (this.offerFire && !f.volley) f.volley = q
                else drops.push(q)
                if (f.pilots.length < 6) break
            }
            f.shields = drops
            this.next = tick + 18
            if (drops.length || f.volley) {
                this.offerFire = !this.offerFire
                this.next = tick + 78 + Math.floor(this.random() * 48)
            }
        }
        if (f.volley && collect(f, order, f.volley, "fire", tick)) f.volley = undefined
        if (f.shields?.length) f.shields = f.shields.filter(drop => !collect(f, order, drop, "shield", tick))
    }

    private flank(f: FlagFrame, flag: Ribbon, side: number) {
        const p = f.pilots[flag.carrier]
        const dx = Math.cos(p.heading), dy = Math.sin(p.heading)
        for (let k = 0; k < 10; k++) {
            const along = k < 5 ? -5 + this.random() * 12 : -this.random() * 12
            const across = side * (8 + this.random() * 6)
            const x = p.x + dx * along - dy * across, y = p.y + dy * along + dx * across
            const tile = this.field.tileAt(x, y)
            if (tile < 0 || this.field.depth[tile] < 2) continue
            if (flagsOf(f).some(a => a.gust && Math.hypot(x - a.gust.x, y - a.gust.y) < 6)) continue
            if (f.pilots.some(q => Math.hypot(x - q.x, y - q.y) < 4)) continue
            if (flagsOf(f).some(a => a.trail.some(q => Math.hypot(x - q.x, y - q.y) < 6))) continue
            return {x, y}
        }
    }
}
