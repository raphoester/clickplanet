import type {FlagMatch, LoopCommand, MinigamesBackend, Standing} from "../../../backends/minigames.ts"
import type {Province} from "../loop/province.ts"
import {useMinigames} from "../minigamesStore.ts"
import {InputSender} from "../plane/inputs.ts"
import {claimMatch} from "../plane/oneTab.ts"
import {aim, chart} from "./chart.ts"
import {steerOn} from "./controls.ts"
import {between, Flight} from "./flight.ts"
import {FlagBattle} from "./sim.ts"
import {flagSounds} from "./sounds.ts"
import type {FlagStage} from "./stage.ts"
import {FLAG_HZ, type FlagFrame, type FlagSetup} from "./types.ts"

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
    frame: FlagFrame
    follow: number
    watchers: number
    hint: boolean
}

export type Elsewhere = "tab" | "device"

type Callbacks = {
    hud: (hud: Hud) => void
    elsewhere: (place: Elsewhere) => void
    finished: (standings: Standing[]) => void
}

export type Running = ReturnType<typeof runRound>

export function runRound(arena: Arena, stage: FlagStage, elements: Elements, tell: Callbacks, match?: FlagMatch, backend?: MinigamesBackend) {
    const {setup, province, colours} = arena
    const {surface, stick, minimap, arrow} = elements
    const {teamOf, teams, rules} = setup
    const map = chart(minimap, province, teamOf, colours)
    const audio = flagSounds()
    const watching = match?.watching ?? false
    let inControl = !watching
    function elsewhere(place: Elsewhere) {
        inControl = false
        tell.elsewhere(place)
    }
    const sender = match && backend && !watching ? new InputSender<LoopCommand>(backend, match.matchId,
        () => elsewhere("device"), (id, commands) => backend.sendFlagInputs(id, commands)) : undefined
    const claim = match && sender && claimMatch(match.matchId, () => {
        sender.standDown()
        elsewhere("tab")
    })
    const net = match && new Flight(province, match, (command) => sender?.send(command))
    const local = !net ? new FlagBattle(province, setup, 0, Math.floor(Math.random() * 0x7fffffff)) : undefined
    let current = net?.current ?? {...local!.frame(), time: -3}
    let previous = current
    let follow = watching ? Math.max(0, current.carrier) : match?.pilot ?? 0
    let autoFollow = watching
    let watchers = 0
    let want: number | undefined
    let frameId = 0
    let halted = false
    const records: Standing["flagTrail"][] = []
    const unbind = !watching && steerOn(surface, stick, (angle) => { want = angle })

    // Retain a path only at the end of a run. Replacing it on every tick
    // would copy the longest ribbon at the highest rate in the game.
    function keep(frame: FlagFrame) {
        if (!local || frame.carrier < 0 || !frame.trail.length) return
        const team = teamOf[frame.carrier]
        if (frame.streak === frame.scores[team].best) records[team] = frame.trail
    }

    function accept(next: FlagFrame) {
        if (current.carrier !== next.carrier) {
            keep(current)
            if (autoFollow && next.carrier >= 0) follow = next.carrier
        }
        current = next
        audio.update(current, follow)
    }

    const off = net && useMinigames.getState().listenForTicks((tick) => {
        if (halted || tick.game !== "flag" || !net.receive(tick)) return
        watchers = tick.watchers
        accept(net.current)
    })

    let last = performance.now()
    let lastHud = -Infinity
    let lag = 0
    let draw = current
    let intro = 3 * FLAG_HZ

    function tick() {
        previous = draw
        if (net) {
            if (inControl) net.step(want)
            draw = net.frame()
        } else if (local) {
            if (intro > 0) {
                intro--
                current = {...current, time: -intro / FLAG_HZ}
            } else {
                local.step(want)
                accept(local.frame())
            }
            draw = current
        }
    }

    function animate(now: number) {
        if (halted) return
        const dt = Math.min(0.15, Math.max(0, (now - last) / 1000))
        last = now
        lag += dt * FLAG_HZ
        while (lag >= 1) {
            lag--
            tick()
            if (local && current.time >= rules.roundSeconds) break
        }
        const frame = between(previous, draw, lag)
        stage.draw(frame, follow, dt)
        const gust = follow === frame.carrier && frame.gust
        const target = gust || frame.hook
        arrow.classList.toggle("fc-turbo", !!gust)
        aim(arrow, stage.project(target.x, target.y), surface.clientWidth, surface.clientHeight)
        if (now - lastHud >= 75) {
            lastHud = now
            map(frame, follow)
            tell.hud({frame: current, follow, watchers, hint: want === undefined && !watching && current.time < 8})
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
        keep(current)
        cancelAnimationFrame(frameId)
        if (unbind) unbind()
        off?.()
        claim?.close()
        sender?.stop()
    }

    frameId = requestAnimationFrame(animate)
    return {
        halt(won?: boolean) {
            halt()
            if (won === undefined || !inControl) audio.dispose()
            else audio.finish(won)
        },
        dispose() {
            halt()
            audio.dispose()
            stage.dispose()
        },
        playHere() {
            inControl = true
            want = undefined
            claim?.claim()
            sender?.claim()
        },
        resync(join: FlagMatch) {
            if (!net || halted) return
            net.resync(join)
            current = draw = previous = net.current
            if (autoFollow) follow = Math.max(0, current.carrier)
        },
        follow(team: number) {
            if (!watching) return
            autoFollow = team < 0
            if (autoFollow) follow = Math.max(0, current.carrier)
            else {
                const next = teamOf.findIndex((t, i) => t === team && i > follow)
                follow = next < 0 ? teamOf.indexOf(team) : next
            }
        },
    }
}
