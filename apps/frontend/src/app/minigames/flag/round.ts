import type {FlagMatch, FlagCommand, MinigamesBackend, Standing} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {useMinigames} from "../minigamesStore.ts"
import {netStats} from "../netStats.ts"
import type {Pinger} from "../PingChip.tsx"
import {InputSender} from "../plane/inputs.ts"
import {claimMatch} from "../plane/oneTab.ts"
import {STEER_HINT_SECONDS} from "../steering.ts"
import {aim, chart} from "./chart.ts"
import {steerOn} from "./controls.ts"
import {Flight} from "./flight.ts"
import {between} from "./playback.ts"
import {RIVAL_LIMIT} from "./projection.ts"
import {FlagBattle} from "./sim.ts"
import {flagSounds} from "./sounds.ts"
import type {FlagStage} from "./stage.ts"
import {canActivate, hasRoom} from "./charges.ts"
import {flagsOf, focusOf} from "./objectives.ts"
import {FLAG_HZ, type FlagBonus, type FlagFrame, type FlagSetup, type Ribbon} from "./types.ts"

export type Arena = {
    setup: FlagSetup
    province: Province
    name: string
    colours: string[]
}

type Elements = {
    surface: HTMLElement
    arrow: HTMLElement
    stick: HTMLElement
    minimap: HTMLCanvasElement
}

export type Hud = {
    board: FlagFrame
    frame: FlagFrame
    follow: number
    watchers: number
    pinger?: Pinger
    hint: boolean
}

export type Elsewhere = "tab" | "device"

type Callbacks = {
    hud: (hud: Hud) => void
    elsewhere: (place: Elsewhere | undefined) => void
    finished: (standings: Standing[]) => void
}

export type Running = ReturnType<typeof runRound>

export function runRound(arena: Arena, stage: FlagStage, elements: Elements, tell: Callbacks, match?: FlagMatch, backend?: MinigamesBackend) {
    const {setup, province, colours} = arena
    const {surface, stick, minimap, arrow} = elements
    const {teamOf, teams, rules} = setup
    const map = chart(minimap, province, teamOf, colours)
    const audio = flagSounds(rules.roundSeconds)
    const watching = match?.watching ?? false
    const queued: FlagBonus[] = []
    const sender = match && backend && !watching ? new InputSender<FlagCommand>(backend, match.matchId,
        () => elsewhere("device"), (id, commands) => {
            net?.posted(commands)
            return backend.sendFlagInputs(id, commands)
        }) : undefined
    const net = match && new Flight(province, match, (command) => sender?.send(command))
    const local = !net ? new FlagBattle(province, setup, 0, Math.floor(Math.random() * 0x7fffffff)) : undefined
    let current = net?.current ?? {...local!.frame(), time: -3}
    let previous = current
    let follow = watching ? (flagsOf(current).find(flag => flag.carrier >= 0)?.carrier ?? 0) : match?.pilot ?? 0
    let autoFollow = watching
    let watchers = 0
    let want: number | undefined
    let frameId = 0
    let halted = false
    const records: Standing["flagTrail"][] = []
    function activate(kind: FlagBonus) {
        if (halted || (net && !net.flies) || queued.includes(kind) || current.time >= rules.roundSeconds) return
        if (canActivate(current.pilots[follow], kind, current.time)) queued.push(kind)
    }
    const bind = () => steerOn(surface, stick, (angle) => { want = angle }, activate)
    let unbind = watching ? undefined : bind()

    function elsewhere(place: Elsewhere) {
        net?.land()
        queued.length = 0
        want = undefined
        unbind?.()
        unbind = undefined
        tell.elsewhere(place)
    }

    function takeOver() {
        if (halted || !sender || !net) return
        sender.claim()
        net.fly()
        unbind ??= bind()
        tell.elsewhere(undefined)
    }

    const claim = match && sender && claimMatch(match.matchId, () => {
        sender.standDown()
        elsewhere("tab")
    }, takeOver)

    // Retain a path only at the end of a run. Replacing it on every tick
    // would copy the longest ribbon at the highest rate in the game.
    function keep(frame: Ribbon) {
        if (!local || frame.carrier < 0 || !frame.trail.length) return
        const team = teamOf[frame.carrier]
        if (frame.streak === current.scores[team].best) records[team] = frame.trail
    }

    function accept(next: FlagFrame) {
        const flags = flagsOf(next)
        if (local) flagsOf(current).forEach((flag, i) => {
            if (flag.carrier !== flags[i].carrier) keep(flag)
        })
        if (autoFollow) follow = flags.find(flag => flag.carrier >= 0)?.carrier ?? 0
        current = next
        const focus = focusOf(current, follow, teamOf)
        audio.update(focus, follow, flags.findIndex(flag => flag.hook === focus.hook))
    }

    let heardAt = NaN
    const off = net && useMinigames.getState().listenForTicks((tick) => {
        if (halted || tick.game !== "flag" || !net.receive(tick)) return
        heardAt = performance.now()
        watchers = tick.watchers
        if (!watching) accept(net.current)
    })

    let last = performance.now()
    let lastHud = -Infinity
    let lag = 0
    let intro = 3 * FLAG_HZ

    function tick() {
        if (net) {
            net.step(want, queued.shift())
        } else if (local) {
            previous = current
            if (intro > 0) {
                intro--
                current = {...current, time: -intro / FLAG_HZ}
            } else {
                local.step(want, queued.shift())
                accept(local.frame())
            }
        }
    }

    function animate(now: number) {
        if (halted) return
        if (net) netStats.frame(now)
        const dt = Math.min(0.15, Math.max(0, (now - last) / 1000))
        last = now
        lag += dt * FLAG_HZ
        while (lag >= 1) {
            lag--
            tick()
            if (local && current.time >= rules.roundSeconds) break
        }
        const frame = net ? net.draw(lag, dt, now / 1000) : between(province, previous, current, lag)
        if (watching) accept(frame)
        if (net && netStats.measuring && !Number.isNaN(heardAt)) {
            const ahead = (net.rivalsAt ?? frame.time) - net.current.time
            const frozen = net.flies ? ahead >= RIVAL_LIMIT - 0.001 : ahead >= 0
            netStats.drawn(Math.max(0, now - heardAt - 1000 * ahead), frozen ? "frozen" : ahead > 0 ? "extrapolated" : "interpolated")
        }
        stage.draw(frame, follow, dt)
        const focus = focusOf(frame, follow, teamOf)
        const gust = follow === focus.carrier && hasRoom(frame.pilots[follow], "gust") && focus.gust
        const target = gust || focus.hook
        arrow.classList.toggle("fc-turbo", !!gust)
        aim(arrow, stage.project(target.x, target.y), surface.clientWidth, surface.clientHeight)
        if (now - lastHud >= 75) {
            lastHud = now
            map(frame, follow)
            tell.hud({board: current, frame: focusOf(current, follow, teamOf), follow, watchers, pinger: sender,
                hint: want === undefined && !watching && current.time < STEER_HINT_SECONDS})
        }
        if (local && current.time >= rules.roundSeconds) {
            halt()
            tell.finished(local.rank().map((team) => {
                const {ticks, best, interceptions} = current.scores[team]
                return {country: teams[team], tiles: ticks, kills: best, deaths: interceptions, flagTrail: records[team]}
            }))
            return
        }
        frameId = requestAnimationFrame(animate)
    }

    function halt() {
        if (halted) return
        halted = true
        flagsOf(current).forEach(keep)
        cancelAnimationFrame(frameId)
        unbind?.()
        off?.()
        claim?.close()
        sender?.stop()
    }

    frameId = requestAnimationFrame(animate)
    return {
        activate,
        halt(won?: boolean) {
            halt()
            if (won === undefined || (net && !net.flies)) audio.dispose()
            else audio.finish(won)
        },
        dispose() {
            halt()
            audio.dispose()
            stage.dispose()
        },
        playHere() {
            if (halted) return
            claim?.claim()
            takeOver()
        },
        resync(join: FlagMatch) {
            if (!net || halted) return
            audio.resync()
            queued.length = 0
            net.resync(join)
            heardAt = NaN
            current = previous = net.current
            if (autoFollow) follow = (flagsOf(current).find(flag => flag.carrier >= 0)?.carrier ?? 0)
        },
        follow(team: number) {
            if (!watching) return
            autoFollow = team < 0
            if (autoFollow) follow = (flagsOf(current).find(flag => flag.carrier >= 0)?.carrier ?? 0)
            else {
                const next = teamOf.findIndex((t, i) => t === team && i > follow)
                follow = next < 0 ? teamOf.indexOf(team) : next
            }
        },
    }
}
