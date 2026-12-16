import type {Province} from "../loop/province.ts"
import {FIRE_DURATION, FLAG_HZ, GUST_DURATION, GUST_RADIUS, SHIELD_DURATION, SHIELD_RADIUS, type FlagFrame, type Point} from "./types.ts"

// Offer a choice the carrier can see and reach in about a second. A pickup
// across water or immediately before a cliff would be a trap.
function place(province: Province, f: FlagFrame, random: () => number): Point | undefined {
    const p = f.pilots[f.carrier]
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
        if (d > distance + 4 && province.tileAt(q.x, q.y) >= 0) return q
    }
}

// One lightning pickup for the current flight. The draw has its own stream
// so steering frequency and contested pickups don't reroll the next drop.
export class Gusts {
    private next = 0

    constructor(private readonly province: Province, private readonly random: () => number) {}

    update(f: FlagFrame, tick: number) {
        const p = f.pilots[f.carrier]
        if (f.streak === 1) {
            f.gust = undefined
            f.gustUntil = 0
            this.next = tick + 9 + Math.floor(this.random() * 18)
        } else if (f.gust) {
            if (Math.hypot(p.x - f.gust.x, p.y - f.gust.y) <= GUST_RADIUS) {
                f.gustUntil = (tick + GUST_DURATION * FLAG_HZ) / FLAG_HZ
            } else if (tick < this.next) return
            f.gust = undefined
            this.next = tick + 105 + Math.floor(this.random() * 75)
        } else if (tick >= this.next) {
            f.gust = place(this.province, f, this.random)
            this.next = tick + (f.gust ? 78 : 15)
        }
        if (f.gustUntil && f.time >= f.gustUntil) f.gustUntil = 0
    }
}

// These are fixed on the map across steals. A pilot who breaks off from
// the chase can finish the detour even when someone else takes the flag.
export class Supplies {
    private next = 0
    private offerFire = false

    constructor(private readonly field: Province, private readonly random: () => number) {}

    update(f: FlagFrame, tick: number, order: number[]) {
        if (f.carrier < 0) return
        if (!this.next) this.next = tick + 18
        if (tick >= this.next) {
            const side = this.random() < 0.5 ? -1 : 1
            const drops: Point[] = []
            f.volley = undefined
            for (const sign of [side, -side]) {
                const q = this.flank(f, sign)
                if (!q) continue
                // Alternate the first pickup. In a duel there is nobody
                // to fire at because the other pilot carries the flag.
                if (this.offerFire && f.pilots.length > 2 && !f.volley) f.volley = q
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
        if (f.volley) {
            const i = this.closest(f, order, f.volley)
            if (i >= 0) {
                f.pilots[i].fireUntil = (tick + FIRE_DURATION * FLAG_HZ) / FLAG_HZ
                f.volley = undefined
            }
        }
        if (f.shields?.length) {
            f.shields = f.shields.filter(drop => {
                const i = this.closest(f, order, drop)
                if (i < 0) return true
                f.pilots[i].shieldUntil = (tick + SHIELD_DURATION * FLAG_HZ) / FLAG_HZ
                return false
            })
        }
    }

    private closest(f: FlagFrame, order: number[], drop: Point) {
        let closest = -1, best = Infinity
        for (const i of order) {
            const p = f.pilots[i]
            if (i === f.carrier || p.spinUntil > f.time || (p.shieldUntil ?? 0) > f.time || (p.fireUntil ?? 0) > f.time) continue
            const d = Math.hypot(p.x - drop.x, p.y - drop.y)
            if (d <= SHIELD_RADIUS && d < best - 1e-9) {
                closest = i
                best = d
            }
        }
        return closest
    }

    private flank(f: FlagFrame, side: number) {
        const p = f.pilots[f.carrier]
        const dx = Math.cos(p.heading), dy = Math.sin(p.heading)
        for (let k = 0; k < 10; k++) {
            const along = k < 5 ? -5 + this.random() * 12 : -this.random() * 12
            const across = side * (8 + this.random() * 6)
            const x = p.x + dx * along - dy * across, y = p.y + dy * along + dx * across
            const tile = this.field.tileAt(x, y)
            if (tile < 0 || this.field.depth[tile] < 2) continue
            if (f.gust && Math.hypot(x - f.gust.x, y - f.gust.y) < 6) continue
            if (f.pilots.some(q => Math.hypot(x - q.x, y - q.y) < 4)) continue
            if (f.trail.some(q => Math.hypot(x - q.x, y - q.y) < 6)) continue
            return {x, y}
        }
    }
}
