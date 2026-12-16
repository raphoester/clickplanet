import * as THREE from "three"
import {terrainColours} from "@clickplanet/globe/terrain.ts"
import {type MatchClock, secondsLeft} from "@clickplanet/ui/matchClock.ts"
import type {Field, Framing} from "./field.ts"
import {buzz, sound} from "./sound.ts"
import {matchSounds} from "../matchSounds.ts"
import {showStick} from "../steering.ts"
import {type Dogfight, FLAK, type Bomb, type Fort, type Plane, type Shell} from "./dogfight.ts"
import {FlagFrames} from "./flagFrames.ts"
import {CREAM, type Floater, GOLD, IDENTITY, INK, loadAtlas, LOSS} from "./draw.ts"
import type {Province} from "./province.ts"
import {PLANE_SPAN, Stage} from "./stage.ts"
import {type Tuning, tuningOf} from "./tuning.ts"
import {type Link, NetPlay} from "./play.ts"
import type {MatchOver, PlaneMatch, PlaneTick} from "../../../backends/minigames.ts"
import {shownShares, type TieBreak, tieBreakOf} from "./standings.ts"
import {ringOnScreen} from "./comeback.ts"
import {acrossWidth} from "../screenArea.ts"
import {netStats} from "../netStats.ts"
import atlasRegions from "@flag-atlas/atlas.json"

export type Phase = "loading" | "intro" | "play" | "over"

export type Result = {
    won: boolean
    rows: {flag: string, share: number, kills: number, player: boolean, colour: string, tie?: TieBreak}[]
    digits: number
    kills: number
    deaths: number
}

export type Hud = {
    root: HTMLElement
    timer: (clock: MatchClock) => void
    stick: HTMLElement
    shares: HTMLElement
    kills: HTMLElement
    health: HTMLElement
    bombs: HTMLElement
    bombButton: HTMLElement
    loopButton: HTMLElement
    banner: HTMLElement
    hint: HTMLElement
    share: (share: number, digits: number) => string
    signed: (count: number) => string
}

const REGIONS: Record<string, {x: number, y: number, width: number, height: number} | undefined> = atlasRegions

const INTRO_SECONDS = 2.2
const LEAD_X = 0.36
const LEAD_Y = 0.4
const LEAD_FOLLOW = 2.4
const MENU_TILT = 30
const OVER_TILT = 35
const STEER_PX = 14
const TAP_MS = 260
const TAP_PX = 12
const PICK_PX = 48
const FIGHT_IN = 0.5
const FIGHT_OUT = 0.75
const FIGHT_EASE = 2.5
const FLOATER_MERGE = 6
const EDGE = {side: 24, top: 104, bottom: 150}
const MINIMAP = {left: 12, bottom: 54, most: 112}
const OUT_HOLD = 0.7
const OUT_MOVE = 1.6
const COMEBACK_RING = 2.8

type Pointer = {id: number, x: number, y: number, anchorX: number, anchorY: number, downAt: number, travel: number}
type Pulse = {x: number, y: number, at: number, until: number}

export class Game {
    phase: Phase = "loading"
    dogfight: Dogfight | undefined
    private province: Province | undefined
    private flagFrames: FlagFrames | undefined
    private repairTick = 0
    private readonly ctx: CanvasRenderingContext2D
    private readonly stage: Stage
    private atlas: HTMLImageElement | undefined
    private floaters: Floater[] = []
    private pulses: Pulse[] = []
    private view: Framing = {x: 0, y: 0, z: 0, ax: 0, ay: 0, width: 100, tilt: MENU_TILT}
    private menuView: Framing = {x: 0, y: 0, z: 0, ax: 0, ay: 0, width: 100, tilt: MENU_TILT}
    private leadX = 0
    private leadY = -LEAD_Y
    private fight = 0
    private fighting = false
    private fightX = 0
    private fightY = 0
    private fightWidth = 18
    private downX = 0
    private downY = 0
    private introAt = 0
    private readonly listening = new AbortController()
    private readonly font = getComputedStyle(document.documentElement).getPropertyValue("--font-display") || "sans-serif"
    private last = 0
    private clock = 0
    private steering: Pointer | undefined
    private readonly fingers = new Map<number, Pointer>()
    private keys = new Set<string>()
    private hudAt = 0
    private shownSecond?: number
    private readonly audio: ReturnType<typeof matchSounds>
    private bannerUntil = 0
    private readonly at = {x: 0, y: 0, front: true as boolean | undefined}
    private raf = 0
    private fps = {frames: 0, since: 0, value: 0, worst: 0, longest: 0}
    private minimap: {canvas: HTMLCanvasElement, image: ImageData, i0: number, j0: number, cols: number, rows: number, colours: number[][]} | undefined
    private overAt = 0
    private onPhase: (phase: Phase, result?: Result) => void = () => {
    }
    net: NetPlay | undefined
    private tuning: Tuning
    private readonly handlers: ReturnType<Game["events"]>
    private readonly watching: boolean
    private netArgs: {match: PlaneMatch, province: Province, link: Link} | undefined
    private colourSeat: number | undefined
    picked: (seat: number) => void = () => {
    }

    constructor(
        private readonly field: Field,
        private readonly overlay: HTMLCanvasElement,
        private readonly hud: Hud,
        match: PlaneMatch,
    ) {
        this.ctx = overlay.getContext("2d")!
        this.watching = match.watching
        const tuning = tuningOf(match.rules)
        this.tuning = tuning
        this.handlers = this.events()
        field.setFlat(tuning.flat)
        this.stage = new Stage(field.scene, {
            crashed: (x, y) => {
                sound.play("mine", {volume: Math.max(0.3, this.nearness(x, y))})
            },
        })
        this.stage.setAltitude(tuning.height)
        this.audio = matchSounds(sound)
        this.listen()
        void loadAtlas().then((image) => {
            this.atlas = image
        })
        this.raf = requestAnimationFrame(this.tick)
    }

    subscribe(onPhase: (phase: Phase, result?: Result) => void) {
        this.onPhase = onPhase
    }

    get fpsNow(): number {
        return this.fps.value
    }

    takeFrameStats(): {fps: number, worst: number, longest: number, drawCalls: number} {
        const out = {fps: this.fps.value, worst: this.fps.worst, longest: this.fps.longest, drawCalls: this.field.drawCalls()}
        this.fps.worst = 0
        this.fps.longest = 0
        return out
    }

    private setField(province: Province) {
        const dogfight = this.dogfight!
        this.province = province
        this.stage.setRound(dogfight, IDENTITY)
        this.field.setMap(province, dogfight.flags, this.stage.colours)
        this.flagFrames = new FlagFrames(province, dogfight.flags, dogfight.owner)
        this.field.setFlagFrames(this.flagFrames.shown)
        this.paintAll()
        this.menuView = this.wholeView(MENU_TILT, 0.3)
        this.view = {...this.menuView}
        this.floaters = []
        this.pulses = []
        this.fight = 0
        this.fighting = false
    }

    startNet(match: PlaneMatch, province: Province, link: Link) {
        if (this.net && this.net.matchId === match.matchId && this.net.seat === match.plane) {
            this.netArgs = {match, province, link}
            if (this.phase === "intro") this.introAt = this.clock - match.time - INTRO_SECONDS
            this.audio.resync()
            this.net.resync(match)
            this.net.paintAll()
            return
        }
        const previous = this.net
        if (this.colourSeat === undefined || !this.watching) this.colourSeat = match.plane
        const net = new NetPlay(province, match, link, this.handlers, (tiles, faction) => this.paintTiles(tiles, faction), this.colourSeat)
        if (previous && previous.matchId === match.matchId) net.adopt(previous)
        this.net = net
        this.netArgs = {match, province, link}
        this.dogfight = net.mirror
        this.setField(province)
        const p = this.dogfight.player
        this.leadX = -Math.cos(p.heading) * LEAD_X
        this.leadY = -Math.sin(p.heading) * LEAD_Y
        if (match.time >= 0) {
            net.playing = true
            this.setPhase("play")
            return
        }
        this.introAt = this.clock - match.time - INTRO_SECONDS
        this.hud.hint.classList.add("on")
        this.setPhase("intro")
    }

    receive(tick: PlaneTick) {
        this.net?.receive(tick)
    }

    takeOver() {
        this.net?.takeOver()
    }

    follow(seat: number) {
        const net = this.net, args = this.netArgs
        if (!net || !args || seat === net.seat || this.phase === "over" || this.phase === "loading") return
        const now = net.serverNow()
        const match = {...args.match, plane: seat, owners: net.serverOwners(), time: Number.isNaN(now) ? args.match.time : now}
        const phase = this.phase
        this.startNet(match, args.province, args.link)
        if (phase === "play" && this.phase !== "play") {
            if (this.net) this.net.playing = true
            this.setPhase("play")
        }
    }

    // A server seat, not a plane's index here.
    private pick(clientX: number, clientY: number): number | undefined {
        const net = this.net, dogfight = this.dogfight
        if (!net || !dogfight) return undefined
        const rect = this.overlay.getBoundingClientRect()
        const x = clientX - rect.left, y = clientY - rect.top
        let best: number | undefined, bestD = PICK_PX
        dogfight.planes.forEach((plane, k) => {
            if (!plane.alive) return
            const at = this.screen(plane.x, plane.y, this.tuning.height)
            const d = Math.hypot(at.x - x, at.y - y)
            if (at.front !== false && d < bestD) {
                best = net.seatOf(k)
                bestD = d
            }
        })
        return best
    }

    finishNet(over: MatchOver, announce: boolean) {
        const net = this.net, dogfight = this.dogfight
        if (!net || !dogfight || this.phase === "over") return
        net.playing = false
        const total = dogfight.province.count
        const standings = over.standings
        const {percents, digits} = shownShares(standings.map((standing) => standing.tiles), total)
        const rows = standings.map((standing, k) => {
            const player = !this.watching && standing.country === dogfight.flags[0]
            const next = standings[k + 1]
            const tie = next === undefined ? undefined : tieBreakOf(standing, next)
            return {flag: standing.country, share: percents[k] / 100, kills: standing.kills, player, colour: IDENTITY[Math.max(0, dogfight.flags.indexOf(standing.country))], tie}
        })
        const mine = over.standings.find((standing) => standing.country === dogfight.flags[0])
        const won = !this.watching && over.standings[0]?.country === dogfight.flags[0]
        if (announce && mine && !this.watching) {
            this.audio.finish(won)
            buzz(won ? [30, 40, 30, 40, 120] : [200])
        }
        this.overAt = this.clock
        this.resetInput()
        this.setPhase("over", {won, rows, digits, kills: mine?.kills ?? 0, deaths: mine?.deaths ?? 0})
    }

    paintTiles(tiles: number[], faction: number) {
        const dogfight = this.dogfight
        if (!dogfight || faction === 0) return
        const {cells} = dogfight.province
        this.field.setOwners(tiles.map((i) => cells[i]), faction)
        this.flagFrames?.set(tiles, faction)
        this.paintMinimap(tiles, faction)
    }

    halt() {
        if (this.net) this.net.playing = false
        this.resetInput()
        this.audio.dispose()
        cancelAnimationFrame(this.raf)
        this.listening.abort()
    }

    dispose() {
        this.halt()
        this.stage.dispose()
        this.field.dispose()
    }

    private setPhase(phase: Phase, result?: Result) {
        this.phase = phase
        this.hud.root.dataset.phase = phase
        this.onPhase(phase, result)
    }

    private paintAll() {
        const dogfight = this.dogfight!
        const {cells} = dogfight.province
        dogfight.flags.forEach((_, k) => {
            const mine: number[] = []
            for (let i = 0; i < dogfight.owner.length; i++) if (dogfight.owner[i] === k + 1) mine.push(cells[i])
            this.field.setOwners(mine, k + 1)
        })
        this.buildMinimap()
    }

    private wholeView(tilt: number, ay: number): Framing {
        const p = this.province!
        const aspect = this.overlay.clientWidth / Math.max(1, this.overlay.clientHeight)
        const width = Math.max(p.maxX - p.minX, (p.maxY - p.minY) * aspect * 1.6) * 1.25
        return {x: (p.minX + p.maxX) / 2, y: (p.minY + p.maxY) / 2, z: 0, ax: 0, ay, width, tilt}
    }

    private viewAcross(): number {
        return acrossWidth(this.tuning.across, this.overlay.clientWidth, this.overlay.clientHeight)
    }

    private focus(): {x: number, y: number} {
        const dogfight = this.dogfight!
        const p = dogfight.player
        if (p.alive) return p
        const k = smooth((dogfight.time - p.downAt - OUT_HOLD) / OUT_MOVE)
        return {x: this.downX + (p.comebackX - this.downX) * k, y: this.downY + (p.comebackY - this.downY) * k}
    }

    private playView(): Framing {
        const p = this.focus()
        const close: Framing = {x: p.x, y: p.y, z: this.tuning.height * 0.5, ax: this.leadX, ay: this.leadY + 0.06, width: this.viewAcross(), tilt: this.tuning.tilt}
        if (this.fight <= 0.001) return close
        const fight: Framing = {x: this.fightX, y: this.fightY, z: this.tuning.height * 0.5, ax: 0, ay: 0.08, width: this.fightWidth, tilt: this.tuning.tilt}
        return blend(close, fight, this.fight)
    }

    private aimFight(dt: number) {
        const dogfight = this.dogfight!
        const p = dogfight.player
        let near: Plane | undefined, nearD = Infinity
        for (const other of dogfight.planes) {
            if (other.player || !other.alive) continue
            const d = Math.hypot(other.x - p.x, other.y - p.y)
            if (d < nearD) {
                nearD = d
                near = other
            }
        }
        const across = this.viewAcross()
        const on = this.tuning.fightCamera && p.alive && near !== undefined
        this.fighting = on && (nearD < across * FIGHT_IN || (this.fighting && nearD < across * FIGHT_OUT))
        this.fight += ((this.fighting ? 1 : 0) - this.fight) * (1 - Math.exp(-dt * (this.fighting ? FIGHT_EASE : FIGHT_EASE * 1.6)))
        const tx = near && nearD < across * 1.2 ? (p.x + near.x) / 2 : p.x
        const ty = near && nearD < across * 1.2 ? (p.y + near.y) / 2 : p.y
        const want = near && nearD < across * 1.2 ? Math.min(across * 2, Math.max(across * 1.35, nearD * 1.9 + 6)) : across * 1.35
        if (this.fight < 0.01) {
            this.fightX = tx
            this.fightY = ty
            this.fightWidth = want
            return
        }
        const k = 1 - Math.exp(-dt * 10)
        this.fightX += (tx - this.fightX) * k
        this.fightY += (ty - this.fightY) * k
        this.fightWidth += (want - this.fightWidth) * k
    }

    private events() {
        return {
            shot: (plane: Plane) => {
                const near = this.nearness(plane.x, plane.y)
                if (near > 0.1) sound.play("gun", {volume: plane.player ? 0.8 : 0.5 * near})
            },
            hit: (plane: Plane, by: number) => {
                if (plane.player) {
                    sound.play("hurt", {volume: 0.9})
                    buzz(12)
                } else if (by === 0) sound.play("click", {volume: 0.35, pitch: 1.6})
            },
            killed: (plane: Plane, by: Plane | undefined) => {
                const dogfight = this.dogfight!
                this.stage.wreck(dogfight, plane.id, this.matchTime())
                if (by?.player) {
                    sound.play("shatter", {volume: 1})
                    buzz([40, 30, 90])
                    this.banner(dogfight.flags[plane.faction - 1], "kill")
                    this.hud.bombs.animate?.([{transform: "scale(1.5)"}, {transform: "scale(1)"}], {duration: 380, easing: "ease-out"})
                }
                if (plane.player) {
                    this.downX = plane.x
                    this.downY = plane.y
                }
                if (!by?.player && plane.player) {
                    buzz([80, 40, 160])
                    this.banner(dogfight.flags[plane.faction - 1], "crash")
                }
            },
            looped: (plane: Plane) => {
                const near = this.nearness(plane.x, plane.y)
                if (plane.player || near > 0.2) sound.play("loop", {volume: plane.player ? 0.9 : 0.5 * near})
                if (plane.player) buzz(15)
            },
            boosted: (plane: Plane) => {
                if (plane.player) {
                    sound.play("boost", {volume: 0.8})
                    buzz(20)
                }
            },
            respawned: (plane: Plane) => {
                const t = this.matchTime()
                this.stage.ring(plane.x, plane.y, 0.7, 4, 0.5, "#FFF7E6", 0.9, t)
            },
            bombDropped: (bomb: Bomb) => {
                const dogfight = this.dogfight!
                const own = bomb.owner === 0
                this.stage.falling(bomb.x, bomb.y, this.tuning.bombRadius, bomb.lands - bomb.at, dogfight.time)
                const near = this.nearness(bomb.x, bomb.y)
                if (own || near > 0.15) sound.play("bomb", {volume: own ? 1 : 0.45 * near})
                if (own) buzz(10)
                if (bomb.faction !== dogfight.player.faction && dogfight.ownerAt(bomb.x, bomb.y) === dogfight.player.faction) {
                    this.pulses.push({x: bomb.x, y: bomb.y, at: dogfight.time, until: bomb.lands + 0.7})
                }
            },
            bombLanded: (bomb: Bomb, changed: number[], previous: number[]) => {
                const dogfight = this.dogfight!
                const {cells} = dogfight.province
                this.field.setOwners(changed.map((i) => cells[i]), bomb.faction)
                this.flagFrames?.set(changed, bomb.faction)
                this.paintMinimap(changed, bomb.faction)
                const t = this.matchTime()
                this.stage.landed(dogfight, bomb.x, bomb.y, this.tuning.bombRadius, bomb.faction, changed, previous, t)
                if (bomb.owner === 0) {
                    buzz(35)
                    if (changed.length > 0) this.floater(bomb.x, bomb.y, changed.length, 1, t)
                } else {
                    const lost = previous.filter((o) => o === dogfight.player.faction).length
                    if (lost > 0) this.floater(bomb.x, bomb.y, lost, -1, t)
                }
            },
            shellFired: (shell: Shell) => {
                const dogfight = this.dogfight!
                if (shell.faction !== dogfight.player.faction) this.stage.spot(shell.x, shell.y, FLAK.burst * 1.5, FLAK.burst, shell.bursts - shell.at, "#FF6B5B", 0.6, dogfight.time)
            },
            shellBurst: (shell: Shell) => {
                const near = this.nearness(shell.x, shell.y)
                if (near > 0.2) sound.play("flak", {volume: 0.6 * near})
                const t = this.matchTime()
                this.stage.flash(shell.x, shell.y, this.tuning.height, FLAK.burst * 0.8, 0.16, "#FFB13F", t)
                this.stage.smoke(shell.x, shell.y, this.tuning.height, 5, 1.6, 0.6, 0.8, "#2B2B33", t)
            },
            fortTaken: (fort: Fort, from: number) => {
                const dogfight = this.dogfight!
                this.stage.fortTaken(dogfight, fort, this.matchTime())
                const near = this.nearness(fort.x, fort.y)
                const mine = dogfight.holderOf(fort) === dogfight.player.faction, lost = from === dogfight.player.faction
                if (mine || lost || near > 0.2) sound.play(mine ? "spread" : "refused", {volume: mine || lost ? 0.9 : 0.5 * near})
                if (mine) buzz([20, 30, 40])
                else if (lost) buzz(60)
            },
            reloaded: (plane: Plane) => {
                if (!plane.player) return
                sound.play("click", {volume: 0.4, pitch: 1.3 + 0.1 * plane.bombs})
            },
        }
    }

    private floater(x: number, y: number, count: number, sign: 1 | -1, t: number) {
        const same = this.floaters.find((f) => f.sign === sign && t - f.at < 0.7 && Math.hypot(f.x - x, f.y - y) < FLOATER_MERGE)
        if (same) {
            same.count += count
            same.x = (same.x + x) / 2
            same.y = (same.y + y) / 2
            same.at = t
            same.until = t + 1
            return
        }
        this.floaters.push({x, y, at: t, until: t + 1, count, sign, colour: sign > 0 ? GOLD : LOSS})
    }

    private matchTime() {
        return this.dogfight?.time ?? 0
    }

    private nearness(x: number, y: number): number {
        const p = this.dogfight?.player
        if (!p) return 0
        const d = Math.hypot(x - p.x, y - p.y)
        return Math.max(0, Math.min(1, 1.3 - d / (this.tuning.across * 1.4)))
    }

    private banner(flag: string, kind: string) {
        const el = this.hud.banner
        el.dataset.kind = kind
        el.dataset.flag = flag
        el.classList.remove("on")
        void el.offsetWidth
        el.classList.add("on")
        this.bannerUntil = this.clock + 1.1
        el.dispatchEvent(new CustomEvent("flag", {detail: flag}))
    }

    private readonly resetInput = () => {
        this.keys.clear()
        this.fingers.clear()
        this.steering = undefined
        this.hud.stick.hidden = true
    }

    private listen() {
        const el = this.overlay
        const {signal} = this.listening
        if (this.watching) {
            el.addEventListener("pointerup", (e) => {
                const seat = this.phase === "play" || this.phase === "intro" ? this.pick(e.clientX, e.clientY) : undefined
                if (seat !== undefined) this.picked(seat)
            }, {signal})
            return
        }
        el.addEventListener("pointerdown", (e) => {
            e.preventDefault()
            if (this.phase !== "play") return
            const p: Pointer = {id: e.pointerId, x: e.clientX, y: e.clientY, anchorX: e.clientX, anchorY: e.clientY, downAt: e.timeStamp, travel: 0}
            this.fingers.set(e.pointerId, p)
            if (this.steering && this.steering.id !== e.pointerId) {
                this.bomb()
                return
            }
            this.steering = p
            showStick(this.hud.stick, p.x, p.y, 0, 0)
            el.setPointerCapture?.(e.pointerId)
        }, {signal})
        el.addEventListener("pointermove", (e) => {
            const p = this.fingers.get(e.pointerId)
            if (!p) return
            p.travel += Math.hypot(e.clientX - p.x, e.clientY - p.y)
            p.x = e.clientX
            p.y = e.clientY
            if (this.steering !== p || !this.dogfight) return
            const dx = p.x - p.anchorX, dy = p.y - p.anchorY
            const d = Math.hypot(dx, dy)
            if (d >= STEER_PX) {
                this.hud.hint.classList.remove("on")
                this.dogfight.steer(this.screenToHeading(dx, dy))
                p.anchorX = p.x - dx / d * STEER_PX
                p.anchorY = p.y - dy / d * STEER_PX
            }
            showStick(this.hud.stick, p.anchorX, p.anchorY, p.x - p.anchorX, p.y - p.anchorY)
        }, {signal})
        const end = (e: PointerEvent) => {
            const p = this.fingers.get(e.pointerId)
            if (!p) return
            this.fingers.delete(e.pointerId)
            if (this.steering === p) {
                this.steering = undefined
                this.hud.stick.hidden = true
                const quick = e.timeStamp - p.downAt < TAP_MS && p.travel < TAP_PX
                if (quick && e.type === "pointerup" && this.phase === "play") this.bomb()
            }
        }
        window.addEventListener("pointerup", end, {signal, capture: true})
        window.addEventListener("pointercancel", end, {signal, capture: true})
        el.addEventListener("lostpointercapture", end, {signal})
        this.hud.bombButton.addEventListener("pointerdown", (e) => {
            e.preventDefault()
            e.stopPropagation()
            if (this.phase === "play") this.bomb()
        }, {signal})
        this.hud.loopButton.addEventListener("pointerdown", (e) => {
            e.preventDefault()
            e.stopPropagation()
            if (this.phase === "play") this.loopBack()
        }, {signal})
        window.addEventListener("keydown", (e) => {
            if (e.repeat) return
            if (e.key === " " && e.target instanceof HTMLButtonElement && e.target.closest(".match-tools")) return
            this.keys.add(e.key)
            if (e.key === " " && this.phase === "play") {
                e.preventDefault()
                this.bomb()
            }
            if ((e.key === "ArrowDown" || e.key === "s") && this.phase === "play") {
                e.preventDefault()
                this.loopBack()
            }
        }, {signal})
        window.addEventListener("keyup", (e) => this.keys.delete(e.key), {signal})
        window.addEventListener("blur", this.resetInput, {signal})
        window.addEventListener("pagehide", this.resetInput, {signal})
        document.addEventListener("visibilitychange", this.resetInput, {signal})
    }

    private screenToHeading(dx: number, dy: number): number {
        const p = this.dogfight!.player
        const o = this.at
        this.field.project(p.x, p.y, 0, o)
        const ox = o.x, oy = o.y
        this.field.project(p.x + 1, p.y, 0, o)
        const ex = o.x - ox, ey = o.y - oy
        this.field.project(p.x, p.y + 1, 0, o)
        const nx = o.x - ox, ny = o.y - oy
        const det = ex * ny - nx * ey
        if (Math.abs(det) < 1e-9) return Math.atan2(-dy, dx)
        const gx = (ny * dx - nx * dy) / det
        const gy = (-ey * dx + ex * dy) / det
        return Math.atan2(gy, gx)
    }

    bomb() {
        const dogfight = this.dogfight
        if (!dogfight) return
        if (!dogfight.dropBomb(dogfight.player)) {
            sound.play("refused", {volume: 0.5})
            this.hud.bombButton.animate?.([{transform: "translateX(-4px)"}, {transform: "translateX(4px)"}, {transform: "none"}], {duration: 140})
        }
    }

    loopBack() {
        const dogfight = this.dogfight
        if (!dogfight) return
        const p = dogfight.player
        if (dogfight.looping(p)) return
        if (!dogfight.loop(p, p.heading + Math.PI)) {
            sound.play("refused", {volume: 0.5})
            this.hud.loopButton.animate?.([{translate: "-4px 0"}, {translate: "4px 0"}, {translate: "0 0"}], {duration: 140})
        }
    }

    private tick = (now: number) => {
        this.raf = requestAnimationFrame(this.tick)
        if (this.net) netStats.frame(now)
        const raw = this.last ? (now - this.last) / 1000 : 0
        const dt = Math.min(0.05, raw)
        this.last = now
        this.clock += dt
        this.fps.frames++
        this.fps.longest = Math.max(this.fps.longest, raw * 1000)
        if (now - this.fps.since > 1000) {
            this.fps.value = this.fps.frames * 1000 / (now - this.fps.since)
            this.fps.worst = this.fps.worst === 0 ? this.fps.value : Math.min(this.fps.worst, this.fps.value)
            this.fps.frames = 0
            this.fps.since = now
        }
        this.resize()
        const dogfight = this.dogfight
        if (dogfight && this.phase === "play") {
            const rate = this.tuning.turnRate
            if (this.keys.has("ArrowLeft") || this.keys.has("a")) dogfight.steer(dogfight.player.heading + rate * 0.2)
            if (this.keys.has("ArrowRight") || this.keys.has("d")) dogfight.steer(dogfight.player.heading - rate * 0.2)
            this.net?.frame()
            const me = dogfight.player
            if (!me.repairing || !me.alive) this.repairTick = me.hp
            else if (me.hp - this.repairTick >= 10) {
                this.repairTick = me.hp
                sound.play("click", {volume: 0.22, pitch: 2.2})
            }
            this.floaters = this.floaters.filter((f) => dogfight.time < f.until)
            this.pulses = this.pulses.filter((p) => dogfight.time < p.until)
        } else if (dogfight && this.phase === "intro") {
            this.net?.frame()
            const now = this.net?.serverNow() ?? NaN
            if (!Number.isNaN(now)) this.introAt = this.clock - now - INTRO_SECONDS
            const k = Math.min(1, (this.clock - this.introAt) / INTRO_SECONDS)
            if (k >= 1) {
                if (this.net) this.net.playing = true
                this.setPhase("play")
            }
        }
        if (this.flagFrames && dogfight) {
            this.flagFrames.update(dt)
            this.field.setFlagFrames(this.flagFrames.shown)
        }
        this.moveCamera(dt)
        const t = dogfight ? dogfight.time + (this.phase === "over" ? this.clock - this.overAt : 0) : 0
        this.stage.update(dogfight, t, dt, this.clock, this.phase !== "loading", this.tuning.bombRadius, dogfight?.bombAhead ?? 0)
        this.field.render()
        this.draw()
        if (this.clock - this.hudAt > 0.08 || this.phase !== "play") {
            this.hudAt = this.clock
            this.updateHud()
        }
    }

    private moveCamera(dt: number) {
        const dogfight = this.dogfight
        if (!dogfight || !this.province) return
        if (this.phase === "over") {
            this.view = blend(this.view, this.wholeView(OVER_TILT, 0.32), 1 - Math.exp(-dt * 2.5))
        } else if (this.phase === "play" || this.phase === "intro") {
            const p = dogfight.player
            if (this.phase === "play") this.aimFight(dt)
            const follow = 1 - Math.exp(-dt * LEAD_FOLLOW)
            this.leadX += (-Math.cos(p.heading) * LEAD_X - this.leadX) * follow
            this.leadY += (-Math.sin(p.heading) * LEAD_Y - this.leadY) * follow
            if (this.phase === "intro") {
                const k = Math.min(1, (this.clock - this.introAt) / INTRO_SECONDS)
                const e = k < 0.5 ? 4 * k * k * k : 1 - (-2 * k + 2) ** 3 / 2
                this.view = blend(this.menuView, this.playView(), e)
            } else {
                this.view = this.playView()
            }
        } else {
            this.view = blend(this.view, this.menuView, 1 - Math.exp(-dt * 4))
        }
        this.field.frame(this.view)
    }

    private resize() {
        const dpr = Math.min(2, window.devicePixelRatio || 1)
        const w = Math.round(this.overlay.clientWidth * dpr)
        const h = Math.round(this.overlay.clientHeight * dpr)
        if (this.overlay.width !== w || this.overlay.height !== h) {
            this.overlay.width = w
            this.overlay.height = h
        }
    }

    private screen(x: number, y: number, z = 0): {x: number, y: number, front?: boolean} {
        this.field.project(x, y, z, this.at)
        return this.at
    }

    private buildMinimap() {
        const p = this.province!
        const dogfight = this.dogfight!
        const i0 = Math.max(0, Math.floor((p.minX - p.x0) / p.s) - 3), i1 = Math.min(p.cols - 1, Math.ceil((p.maxX - p.x0) / p.s) + 3)
        const j0 = Math.max(0, Math.floor((p.minY - p.y0) / p.h) - 3), j1 = Math.min(p.rows - 1, Math.ceil((p.maxY - p.y0) / p.h) + 3)
        const cols = i1 - i0 + 1, rows = j1 - j0 + 1
        const canvas = document.createElement("canvas")
        canvas.width = cols
        canvas.height = rows
        const image = new ImageData(cols, rows)
        const ground = terrainColours().map((c) => hexBytes(`#${c.getHexString(THREE.LinearSRGBColorSpace)}`))
        const colours = [[0, 0, 0], ...this.stage.colours.map((c) => hexBytes(`#${c.getHexString()}`))]
        for (let j = 0; j < rows; j++) {
            for (let i = 0; i < cols; i++) {
                const cell = (j0 + j) * p.cols + i0 + i
                const tile = p.tileOf[cell]
                const rgb = tile >= 0 ? colours[dogfight.owner[tile]] : ground[p.kind[cell]].map((v) => v * (p.kind[cell] < 8 ? 0.8 : 1))
                const at = ((rows - 1 - j) * cols + i) * 4
                image.data[at] = rgb[0]
                image.data[at + 1] = rgb[1]
                image.data[at + 2] = rgb[2]
                image.data[at + 3] = 255
            }
        }
        canvas.getContext("2d")!.putImageData(image, 0, 0)
        this.minimap = {canvas, image, i0, j0, cols, rows, colours}
    }

    private paintMinimap(changed: number[], faction: number) {
        const m = this.minimap
        const p = this.province
        if (!m || !p) return
        const rgb = m.colours[faction]
        for (const tile of changed) {
            const cell = p.cells[tile]
            const i = cell % p.cols - m.i0, j = Math.floor(cell / p.cols) - m.j0
            const at = ((m.rows - 1 - j) * m.cols + i) * 4
            m.image.data[at] = rgb[0]
            m.image.data[at + 1] = rgb[1]
            m.image.data[at + 2] = rgb[2]
        }
        m.canvas.getContext("2d")!.putImageData(m.image, 0, 0)
    }

    private drawMinimap(dogfight: Dogfight, H: number) {
        const m = this.minimap
        const p = this.province
        if (!m || !p) return
        const ctx = this.ctx
        const aspect = m.cols * p.s / (m.rows * p.h)
        const w = aspect >= 1 ? MINIMAP.most : MINIMAP.most * aspect
        const h = aspect >= 1 ? MINIMAP.most / aspect : MINIMAP.most
        const x0 = MINIMAP.left, y0 = H - MINIMAP.bottom - h
        ctx.save()
        ctx.fillStyle = "rgba(5,7,13,0.55)"
        roundRect(ctx, x0 - 4, y0 - 4, w + 8, h + 8, 8)
        ctx.fill()
        ctx.imageSmoothingEnabled = false
        ctx.globalAlpha = 0.92
        ctx.drawImage(m.canvas, x0, y0, w, h)
        ctx.globalAlpha = 1
        const toX = (x: number) => x0 + ((x - p.x0) / p.s - m.i0 + 0.5) / m.cols * w
        const toY = (y: number) => y0 + h - ((y - p.y0) / p.h - m.j0 + 0.5) / m.rows * h
        dogfight.pads.forEach((pad, k) => {
            ctx.beginPath()
            ctx.arc(toX(pad.x), toY(pad.y), 2.6, 0, Math.PI * 2)
            ctx.fillStyle = dogfight.clockOf(dogfight.player) < dogfight.player.padReady[k] ? "rgba(255,201,60,0.35)" : GOLD
            ctx.fill()
            ctx.lineWidth = 1.5
            ctx.strokeStyle = INK
            ctx.stroke()
        })
        for (const plane of dogfight.planes) {
            if (plane.alive) continue
            const x = toX(plane.comebackX), y = toY(plane.comebackY)
            ctx.beginPath()
            ctx.arc(x, y, 5, 0, Math.PI * 2)
            ctx.lineWidth = 4.5
            ctx.strokeStyle = INK
            ctx.stroke()
            ctx.beginPath()
            ctx.arc(x, y, 5, -Math.PI / 2, -Math.PI / 2 + dogfight.knockout(plane) * Math.PI * 2)
            ctx.lineWidth = 2.5
            ctx.strokeStyle = plane.player ? CREAM : this.stage.colourCss(plane.faction)
            ctx.stroke()
        }
        for (const plane of dogfight.planes) {
            if (!plane.alive) continue
            const x = toX(plane.x), y = toY(plane.y)
            ctx.beginPath()
            ctx.arc(x, y, plane.player ? 4.5 : 3.5, 0, Math.PI * 2)
            ctx.fillStyle = plane.player ? CREAM : this.stage.colourCss(plane.faction)
            ctx.fill()
            ctx.lineWidth = 2
            ctx.strokeStyle = INK
            ctx.stroke()
            if (plane.player) {
                ctx.beginPath()
                ctx.moveTo(x + Math.cos(plane.heading) * 4.5, y - Math.sin(plane.heading) * 4.5)
                ctx.lineTo(x + Math.cos(plane.heading) * 10, y - Math.sin(plane.heading) * 10)
                ctx.lineWidth = 2.5
                ctx.strokeStyle = CREAM
                ctx.stroke()
            }
        }
        ctx.restore()
    }

    private draw() {
        const ctx = this.ctx
        const dpr = this.overlay.width / Math.max(1, this.overlay.clientWidth)
        ctx.setTransform(1, 0, 0, 1, 0, 0)
        ctx.clearRect(0, 0, this.overlay.width, this.overlay.height)
        const dogfight = this.dogfight
        if (!dogfight || this.phase === "loading") return
        ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
        const t = dogfight.time
        const W = this.overlay.clientWidth, H = this.overlay.clientHeight
        const intro = this.phase === "intro" ? Math.min(1, (this.clock - this.introAt) / INTRO_SECONDS) : 1
        ctx.globalAlpha = intro < 0.6 ? 0 : (intro - 0.6) / 0.4
        const playing = this.phase === "play" || this.phase === "intro"
        const altitude = this.tuning.height

        ctx.textAlign = "center"
        ctx.textBaseline = "middle"
        const placed: {x: number, y: number}[] = []
        for (const f of this.floaters) {
            const k = (t - f.at) / (f.until - f.at)
            ctx.globalAlpha = k < 0.7 ? 1 : 1 - (k - 0.7) / 0.3
            const s = this.screen(f.x, f.y, 1.5)
            if (s.front === false) continue
            const x = s.x
            let y = s.y - k * 26
            while (placed.some((o) => Math.abs(o.x - x) < 56 && Math.abs(o.y - y) < 28)) y -= 30
            placed.push({x, y})
            const text = this.hud.signed(f.sign * f.count)
            ctx.font = `${Math.round(24 + 8 * Math.max(0, 1 - k * 5))}px ${this.font}`
            ctx.lineWidth = 5
            ctx.strokeStyle = INK
            ctx.strokeText(text, x, y)
            ctx.fillStyle = f.colour
            ctx.fillText(text, x, y)
        }
        ctx.globalAlpha = 1
        if (!playing) return

        for (const plane of dogfight.planes) {
            if (plane.faction === dogfight.player.faction || !plane.alive) continue
            const a = this.screen(plane.x - PLANE_SPAN / 2, plane.y, altitude + 1.3)
            const ax = a.x, aFront = a.front
            const b = this.screen(plane.x + PLANE_SPAN / 2, plane.y, altitude + 1.3)
            if (aFront === false || b.front === false) continue
            const x = (ax + b.x) / 2, y = b.y
            const w = Math.max(26, b.x - ax)
            if (x < 0 || x > W || y < EDGE.top - 20 || y > H) continue
            ctx.fillStyle = "rgba(5,7,13,0.75)"
            ctx.fillRect(x - w / 2, y, w, 6)
            ctx.fillStyle = plane.hp / plane.maxHp > 0.35 ? "#3BD16F" : LOSS
            ctx.fillRect(x - w / 2 + 1, y + 1, (w - 2) * Math.max(0, plane.hp / plane.maxHp), 4)
        }

        const left = EDGE.side, right = W - EDGE.side, top = EDGE.top, bottom = H - EDGE.bottom
        const cx = (left + right) / 2, cy = (top + bottom) / 2
        const edgeOf = (x: number, y: number) => {
            const dx = x - cx, dy = y - cy
            const k = Math.min(dx > 0 ? (right - cx) / dx : dx < 0 ? (left - cx) / dx : Infinity, dy > 0 ? (bottom - cy) / dy : dy < 0 ? (top - cy) / dy : Infinity)
            return {x: cx + dx * k, y: cy + dy * k, a: Math.atan2(dy, dx)}
        }
        const inside = (x: number, y: number, m: number) => x > left + m && x < right - m && y > top + m && y < bottom - m

        const pulsed: number[] = []
        for (const pulse of [...this.pulses].reverse()) {
            const s = this.screen(pulse.x, pulse.y)
            if (s.front && inside(s.x, s.y, 0)) continue
            const e = edgeOf(s.x, s.y)
            if (pulsed.some((a) => Math.abs(Math.atan2(Math.sin(a - e.a), Math.cos(a - e.a))) < 0.5)) continue
            pulsed.push(e.a)
            const beat = 0.5 + 0.5 * Math.sin((t - pulse.at) * 14)
            ctx.save()
            ctx.translate(e.x, e.y)
            ctx.rotate(e.a)
            ctx.beginPath()
            ctx.arc(-4, 0, 13 + 4 * beat, 0, Math.PI * 2)
            ctx.lineWidth = 3
            ctx.strokeStyle = `rgba(255,107,91,${0.5 + 0.4 * beat})`
            ctx.stroke()
            ctx.beginPath()
            ctx.moveTo(4, 0)
            ctx.lineTo(-10, -11)
            ctx.lineTo(-10, 11)
            ctx.closePath()
            ctx.fillStyle = LOSS
            ctx.fill()
            ctx.lineWidth = 2.5
            ctx.strokeStyle = INK
            ctx.stroke()
            ctx.restore()
        }

        for (const plane of dogfight.planes) {
            if (plane.player || !plane.alive) continue
            const s = this.screen(plane.x, plane.y, altitude)
            if (s.front && inside(s.x, s.y, -10)) continue
            const e = edgeOf(s.x, s.y)
            const ax = e.x - Math.cos(e.a) * 18, ay = e.y - Math.sin(e.a) * 18
            ctx.save()
            ctx.translate(ax, ay)
            ctx.rotate(e.a)
            ctx.beginPath()
            ctx.moveTo(20, 0)
            ctx.lineTo(2, -13)
            ctx.lineTo(2, 13)
            ctx.closePath()
            ctx.fillStyle = this.stage.colourCss(plane.faction)
            ctx.fill()
            ctx.lineWidth = 3
            ctx.strokeStyle = INK
            ctx.stroke()
            ctx.restore()
            const region = REGIONS[dogfight.flags[plane.faction - 1]]
            if (this.atlas && region) {
                const fx = ax - Math.cos(e.a) * 18, fy = ay - Math.sin(e.a) * 18
                ctx.fillStyle = INK
                ctx.fillRect(fx - 15, fy - 10.5, 30, 21)
                ctx.drawImage(this.atlas, region.x, region.y, region.width, region.height, fx - 13, fy - 8.5, 26, 17)
            }
        }

        // A pilot awaiting the first snapshot has no comeback time yet.
        for (const plane of dogfight.planes) {
            if (!plane.alive && plane.respawnAt > 0 && plane.respawnAt < Infinity) this.drawComeback(dogfight, plane, t)
        }

        this.drawMinimap(dogfight, H)

        const me = dogfight.player
        if (this.tuning.loop && me.alive && !dogfight.loopReady(me)) {
            const charge = dogfight.loopCharge(me)
            const s = {...this.screen(me.x, me.y, altitude)}
            const r = this.screen(me.x + PLANE_SPAN * 0.75, me.y, altitude).x - s.x
            ctx.save()
            ctx.lineCap = "round"
            ctx.beginPath()
            ctx.arc(s.x, s.y, r, 0, Math.PI * 2)
            ctx.lineWidth = 4
            ctx.strokeStyle = "rgba(5,7,13,0.35)"
            ctx.stroke()
            if (charge > 0) {
                ctx.beginPath()
                ctx.arc(s.x, s.y, r, -Math.PI / 2, -Math.PI / 2 + charge * Math.PI * 2)
                ctx.lineWidth = 2.5
                ctx.strokeStyle = CREAM
                ctx.stroke()
            }
            ctx.restore()
        }
    }

    private drawComeback(dogfight: Dogfight, plane: Plane, t: number) {
        const ctx = this.ctx
        const k = dogfight.knockout(plane)
        const colour = plane.player ? CREAM : this.stage.colourCss(plane.faction)
        const last = Math.max(0, plane.respawnAt - t)
        const beat = last < 1 ? 0.5 + 0.5 * Math.sin(t * 18) : 0
        const r = COMEBACK_RING * (1 + 0.08 * beat)
        const steps = 48
        const project = (x: number, y: number) => this.screen(x, y)
        if (!ringOnScreen(project, plane.comebackX, plane.comebackY, r, 0, 1, steps)) return
        const path = (from: number, to: number) => {
            ctx.beginPath()
            ringOnScreen(project, plane.comebackX, plane.comebackY, r, from, to, steps)?.forEach((s, i) => i === 0 ? ctx.moveTo(s.x, s.y) : ctx.lineTo(s.x, s.y))
        }
        ctx.save()
        ctx.lineCap = "round"
        ctx.lineJoin = "round"
        path(0, 1)
        ctx.fillStyle = "rgba(5,7,13,0.28)"
        ctx.fill()
        ctx.lineWidth = 9
        ctx.strokeStyle = "rgba(5,7,13,0.75)"
        ctx.stroke()
        if (k > 0.005) {
            path(0, k)
            ctx.lineWidth = 5
            ctx.strokeStyle = colour
            ctx.stroke()
        }
        const c = this.screen(plane.comebackX, plane.comebackY - r)
        ctx.beginPath()
        ctx.arc(c.x, c.y, plane.player ? 17 : 13, 0, Math.PI * 2)
        ctx.fillStyle = INK
        ctx.fill()
        ctx.font = `${plane.player ? 24 : 18}px ${this.font}`
        ctx.textAlign = "center"
        ctx.textBaseline = "middle"
        ctx.lineWidth = 5
        ctx.strokeStyle = INK
        const text = String(Math.ceil(last))
        ctx.strokeText(text, c.x, c.y + 2)
        ctx.fillStyle = colour
        ctx.fillText(text, c.x, c.y + 2)
        ctx.restore()
    }

    private updateHud() {
        const dogfight = this.dogfight
        if (!dogfight) return
        if (this.net && this.netArgs && (this.phase === "intro" || this.phase === "play")) {
            // Rivals are drawn a jitter buffer behind the match. The clock
            // follows the same server time that starts play, even when watching.
            const now = this.net.serverNow()
            const elapsed = this.phase === "intro" ? this.clock - this.introAt - INTRO_SECONDS
                : Math.max(0, Number.isNaN(now) ? this.netArgs.match.time : now)
            const clock = {duration: this.tuning.roundSeconds, elapsed}
            if (elapsed >= 2.6) this.hud.hint.classList.remove("on")
            this.audio.countdown(clock)
            const second = elapsed < 0 ? Math.floor(elapsed) : secondsLeft(clock)
            if (second !== this.shownSecond) {
                this.shownSecond = second
                this.hud.timer(clock)
            }
        }
        const total = dogfight.province.count
        const segments = this.hud.shares.children
        const {percents, digits} = shownShares(dogfight.held.slice(1), total)
        dogfight.flags.forEach((_, k) => {
            const el = segments[k] as HTMLElement | undefined
            if (el) {
                el.style.flexGrow = String(dogfight.held[k + 1] / total)
                const label = el.querySelector(".plane-share-pct")
                if (label) label.textContent = this.hud.share(percents[k] / 100, digits)
            }
        })
        this.hud.kills.textContent = String(dogfight.player.kills)
        const p = dogfight.player
        this.hud.health.style.setProperty("--hp", String(p.alive ? p.hp / p.maxHp : 0))
        this.hud.health.classList.toggle("low", p.alive && p.hp / p.maxHp < 0.35)
        this.hud.health.classList.toggle("repairing", p.alive && p.repairing)
        const pips = this.hud.bombs.children
        for (let k = 0; k < pips.length; k++) pips[k].classList.toggle("on", k < p.bombs)
        const reloading = p.bombs < dogfight.maxBombs && dogfight.ownerAt(p.x, p.y) === p.faction
        this.hud.bombButton.classList.toggle("reloading", reloading)
        this.hud.bombButton.classList.toggle("empty", p.bombs === 0)
        this.hud.bombButton.style.setProperty("--reload", String(p.reload / this.tuning.reload))
        const ready = dogfight.loopReady(p)
        this.hud.loopButton.hidden = !this.tuning.loop
        this.hud.loopButton.classList.toggle("ready", ready)
        this.hud.loopButton.classList.toggle("urgent", ready && this.phase === "play" && dogfight.tailed(p))
        this.hud.loopButton.style.setProperty("--charge", String(p.alive ? dogfight.loopCharge(p) : 0))
        if (this.clock > this.bannerUntil) this.hud.banner.classList.remove("on")
    }
}

function blend(a: Framing, b: Framing, k: number): Framing {
    const mix = (x: number, y: number) => x + (y - x) * k
    return {
        x: mix(a.x, b.x), y: mix(a.y, b.y), z: mix(a.z, b.z), ax: mix(a.ax, b.ax), ay: mix(a.ay, b.ay),
        width: Math.exp(mix(Math.log(a.width), Math.log(b.width))), tilt: mix(a.tilt, b.tilt),
    }
}

function smooth(k: number): number {
    const c = Math.max(0, Math.min(1, k))
    return c * c * (3 - 2 * c)
}

function hexBytes(hex: string): number[] {
    return [1, 3, 5].map((k) => parseInt(hex.slice(k, k + 2), 16))
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
    ctx.beginPath()
    ctx.moveTo(x + r, y)
    ctx.arcTo(x + w, y, x + w, y + h, r)
    ctx.arcTo(x + w, y + h, x, y + h, r)
    ctx.arcTo(x, y + h, x, y, r)
    ctx.arcTo(x, y, x + w, y, r)
    ctx.closePath()
}
