import {useEffect, useState} from "react"
import type {Clash, ClashesBackend} from "../../backends/clashes.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {closeBattle, closedHead, endedAs, myClash, useClashes} from "./clashesStore.ts"
import {markEndsSeen} from "./endsSeen.ts"
import {useClashDoor} from "./clashDoor.ts"
import {useLoaded} from "./useLoaded.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import ClashStakes, {WatchedStakes} from "./ClashStakes.tsx"
import {t} from "../../i18n/page.ts"
import {payoffOf, sameStage, stageOf} from "./clashStage.ts"
import ClashSplash from "./ClashSplash.tsx"
import ClashPins from "./ClashPins.tsx"
import type {PlaySound} from "../sound/soundPlayer.ts"

export type ClashesRuntimeProps = {
    backend: Promise<ClashesBackend>
    accountId?: string
    country: string
    ground: () => BoardGround | undefined
    play?: PlaySound
    onWatch?: (clashId: string) => void
    paused?: boolean
}

export default function ClashesRuntime({backend: loading, accountId, country, ground, play, onWatch, paused = false}: ClashesRuntimeProps) {
    const backend = useLoaded(loading)
    const [available, setAvailable] = useState<ClashesBackend>()
    const seated = useClashes((state) => state.mine !== undefined)
    const rereads = useClashes((state) => state.rereads)
    const lives = useClashes((state) => state.lives)
    const mine = useClashes(myClash)
    // Keep receiving cancellations and results during map freezes and Battles.
    const following = backend !== undefined && available === backend
    const on = following && !paused

    useEffect(() => {
        if (!backend) return
        let stopped = false
        backend.rules().then((rules) => {
            if (stopped) return
            useClashes.getState().setRules(rules)
            setAvailable(backend)
        }, (e: unknown) => {
            console.info("the clashes are closed", e)
        })
        return () => {
            stopped = true
        }
    }, [backend])

    useEffect(() => {
        const door = useClashDoor.getState()
        door.serve(on, ground)
        if (paused) door.watch(undefined)
        return () => useClashDoor.getState().serve(false, () => undefined)
    }, [on, ground, paused])

    useEffect(() => {
        useClashes.getState().setMe(accountId)
    }, [accountId])

    useEffect(() => {
        useClashDoor.getState().seat(seated)
    }, [seated])

    useEffect(() => {
        if (!backend || !following || accountId === undefined) return
        let stopped = false
        backend.mine().then((clash) => {
            if (!stopped) useClashes.getState().setMine(clash)
        }, (e: unknown) => console.error("could not read the caller's clash", e))
        return () => { stopped = true }
    }, [backend, following, accountId])

    useEffect(() => {
        if (!backend || !following || accountId === undefined) return
        let stopped = false
        backend.ended().then((ended) => {
            if (!stopped) useClashes.getState().arrive(ended)
        }, (e: unknown) => console.error("could not read the caller's ended clashes", e))
        return () => {
            stopped = true
        }
    }, [backend, following, accountId, lives])

    useEffect(() => {
        if (!backend || accountId === undefined) return
        return markEndsSeen(backend)
    }, [backend, accountId])

    useEffect(() => {
        if (!backend || !following) return
        return backend.follow(useClashes.getState().take)
    }, [backend, following])

    useEffect(() => {
        if (!backend || !following || rereads === 0) return
        let stopped = false
        backend.list().then((clashes) => {
            if (!stopped) useClashes.getState().list(clashes)
        }, (e: unknown) => console.error("could not list the clashes", e))
        if (accountId !== undefined) backend.mine().then((clash) => {
            if (!stopped) useClashes.getState().setMine(clash)
        }, (e: unknown) => console.error("could not read the caller's clash", e))
        return () => {
            stopped = true
        }
    }, [backend, following, rereads, accountId])

    useEffect(() => {
        useClashDoor.getState().endMatchesWith({Stakes: ClashStakes, Watched: WatchedStakes, close: () => {
            const state = useClashes.getState()
            const clash = myClash(state)
            const result = clash && state.results[clash.id]
            if (clash && state.closed[clash.id]) {
                state.dismiss()
                return true
            }
            if (!closeBattle()) return false
            if (clash && result) useClashDoor.getState().payOff(payoffOf(clash, result, state.me))
            return true
        }})
        const title = () => {
            const closed = endedAs(useClashes.getState(), useMinigames.getState().cut)
            const door = useClashDoor.getState()
            const told = closed === undefined ? undefined : t(closedHead(closed))
            if (door.matchEnd && door.matchEnd.title !== told) door.endMatchesWith({...door.matchEnd, title: told})
        }
        title()
        const unlisten = [useClashes.subscribe(title), useMinigames.subscribe(title)]
        return () => {
            unlisten.forEach((stop) => stop())
            useClashDoor.getState().endMatchesWith(undefined)
        }
    }, [])

    useEffect(() => {
        const publish = () => {
            const door = useClashDoor.getState()
            const stage = door.on ? stageOf(useClashes.getState(), door.draft, door.preview, country) : undefined
            if (!sameStage(stage, door.stage)) door.setStage(stage)
        }
        publish()
        const unlisten = [useClashes.subscribe(publish), useClashDoor.subscribe(publish)]
        return () => {
            unlisten.forEach((stop) => stop())
            useClashDoor.getState().setStage(undefined)
        }
    }, [country])

    useEffect(() => {
        // A finished room leaves the public list and its pin can expire while the score is still up.
        let watched: Clash | undefined
        const payoff = () => {
            const door = useClashDoor.getState()
            const state = useClashes.getState()
            const id = door.watching?.clashId
            if (!door.on || state.mine !== undefined) {
                watched = undefined
                return
            }
            if (id) {
                watched = state.clashes[id] ?? state.endings[id]?.clash ?? (watched?.id === id ? watched : undefined)
                return
            }
            if (!watched) return
            const clash = watched
            const result = state.results[clash.id]
            // Leaving during play is an exit. Closing during settlement waits for the transfer.
            if (!result && clash.phase === "settling" && !state.closed[clash.id]) return
            watched = undefined
            if (result && !clash.test) door.payOff(payoffOf(clash, result, undefined))
        }
        payoff()
        const unlisten = [useClashes.subscribe(payoff), useClashDoor.subscribe(payoff)]
        return () => unlisten.forEach((stop) => stop())
    }, [])

    useEffect(() => {
        const started = () => {
            const door = useClashDoor.getState()
            const watched = door.watching
            if (!watched || watched.live) return
            if (useClashes.getState().clashes[watched.clashId]?.phase !== "locked") door.watch({...watched, live: true})
        }
        started()
        const unlisten = [useClashes.subscribe(started), useClashDoor.subscribe(started)]
        return () => unlisten.forEach((stop) => stop())
    }, [])

    useEffect(() => useClashes.subscribe((state, was) => {
        const clash = myClash(state)
        if (!clash) return
        const before = myClash(was)
        const told = state.results[clash.id] !== was.results[clash.id] && useMinigames.getState().match === undefined
        const ended = told || state.closed[clash.id] !== was.closed[clash.id]
        const door = useClashDoor.getState()
        if (door.on && (ended || (clash.phase === "locked" && before?.phase !== "locked"))) door.show()
    }), [])

    const pins = on && backend && <ClashPins backend={backend} accountId={accountId} country={country} ground={ground} onWatch={onWatch}/>
    if (!on || mine?.startsAt === undefined || (mine.phase !== "locked" && mine.phase !== "playing")) return pins
    return <>
        {pins}
        <ClashSplash key={mine.id} clash={{...mine, startsAt: mine.startsAt}} ground={ground()} accountId={accountId} play={play}/>
    </>
}
