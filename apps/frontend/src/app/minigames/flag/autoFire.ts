import {carriedBy, flagsOf} from "./objectives.ts"
import {wrap} from "./motion.ts"
import {FLAG_HZ, RECOVERY, type FlagFrame, type FlagPilot, type FlagSetup, type FlagShot} from "./types.ts"

export function recovering(p: FlagPilot, time: number) {
    return p.spinUntil > 0 && p.spinUntil + RECOVERY > time + 1e-9
}

// Dogfight's forward auto-fire, spaced out because one hit is a full KO.
// The carrier and allies are transparent to shots even after launch.
export class AutoFire {
    private readonly ready: number[]

    constructor(private readonly setup: FlagSetup) {
        this.ready = setup.teamOf.map(() => 0)
    }

    private rival(f: FlagFrame, owner: number, i: number) {
        const {teamOf} = this.setup
        return !carriedBy(f, i) && teamOf[owner] !== teamOf[i] && !recovering(f.pilots[i], f.time)
    }

    launch(f: FlagFrame, tick: number) {
        for (let i = 0; i < f.pilots.length; i++) {
            const p = f.pilots[i]
            if ((p.fireUntil ?? 0) <= f.time + 1e-9 || p.spinUntil > f.time || tick < this.ready[i]) continue
            let best = 10.7, heading: number | undefined
            f.pilots.forEach((q, j) => {
                if (!this.rival(f, i, j)) return
                const dx = q.x - p.x, dy = q.y - p.y
                const d = Math.hypot(dx, dy), angle = Math.atan2(dy, dx)
                if (d >= best || Math.abs(wrap(angle - p.heading)) > 0.42) return
                heading = angle
                best = d
            })
            if (heading === undefined) continue
            this.ready[i] = tick + 12
            const shot = {
                x: p.x + 1.2 * Math.cos(p.heading), y: p.y + 1.2 * Math.sin(p.heading),
                heading, owner: i, until: f.time + 0.32,
            }
            f.shots = [...f.shots ?? [], shot]
        }
    }

    advance(f: FlagFrame, tick: number, knock: (pilot: number, dx: number, dy: number) => void) {
        if (!f.shots?.length) return
        const live: FlagShot[] = []
        const {teamOf} = this.setup
        for (const shot of f.shots) {
            if (shot.until <= tick / FLAG_HZ) continue
            const dx = Math.cos(shot.heading), dy = Math.sin(shot.heading)
            const x = shot.x + dx * 41 / FLAG_HZ, y = shot.y + dy * 41 / FLAG_HZ
            const i = f.pilots.findIndex((p, j) => this.rival(f, shot.owner, j) && (p.x - x) ** 2 + (p.y - y) ** 2 <= 1.1 ** 2)
            if (i < 0) {
                live.push({...shot, x, y})
                continue
            }
            knock(i, dx, dy)
            const team = teamOf[shot.owner]
            if (f.pilots[i].spinUntil > f.time && flagsOf(f).some(flag => team === teamOf[flag.carrier])) {
                f.pilots[shot.owner].interceptions++
                f.scores[team].interceptions++
            }
        }
        f.shots = live
    }
}
