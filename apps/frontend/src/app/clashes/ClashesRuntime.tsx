import {useEffect} from "react"
import type {ClashesBackend} from "../../backends/clashes.ts"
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
    // The page's flag: the form's bet is under it.
    country: string
    ground: () => BoardGround | undefined
    play?: PlaySound
    // Opens the watch of a clash being fought, from its pin's card.
    onWatch?: (clashId: string) => void
}

// The clashes' life behind the page: whether they play, the caller's own clash after a reload, the stream, open while
// the clashes play (every clash has its pin on the map), and the pins.
export default function ClashesRuntime({backend: loading, accountId, country, ground, play, onWatch}: ClashesRuntimeProps) {
    const backend = useLoaded(loading)
    const on = useClashDoor((door) => door.on)
    const seated = useClashes((state) => state.mine !== undefined)
    const rereads = useClashes((state) => state.rereads)
    const lives = useClashes((state) => state.lives)
    const mine = useClashes(myClash)
    // Every clash's pin needs every clash: the stream is open while the clashes play, not only while the place shows.
    const following = on

    useEffect(() => {
        if (!backend) return
        let stopped = false
        backend.rules().then((rules) => {
            if (stopped) return
            useClashes.getState().setRules(rules)
            useClashDoor.getState().serve(true, ground)
        }, (e: unknown) => {
            // The switch is off, or the server does not know the clashes: the page shows no door.
            console.info("the clashes are closed", e)
        })
        return () => {
            stopped = true
            useClashDoor.getState().serve(false, () => undefined)
        }
    }, [backend, ground])

    useEffect(() => {
        useClashes.getState().setMe(accountId)
    }, [accountId])

    useEffect(() => {
        useClashDoor.getState().seat(seated)
    }, [seated])

    // A reload comes back into the caller's clash, or its match.
    useEffect(() => {
        if (!backend || !on || accountId === undefined) return
        backend.mine().then(useClashes.getState().setMine, (e: unknown) => console.error("could not read the caller's clash", e))
    }, [backend, on, accountId])

    // The ends the caller has not seen, its page closed or its stream down: read when the page opens and each time the
    // stream opens again. The server answers each until the caller saw it, on any device (the mark below).
    useEffect(() => {
        if (!backend || !on || accountId === undefined) return
        let stopped = false
        backend.ended().then((ended) => {
            if (!stopped) useClashes.getState().arrive(ended)
        }, (e: unknown) => console.error("could not read the caller's ended clashes", e))
        return () => {
            stopped = true
        }
    }, [backend, on, accountId, lives])

    // The server keeps which ends the caller saw, for every device.
    useEffect(() => {
        if (!backend || accountId === undefined) return
        return markEndsSeen(backend)
    }, [backend, accountId])

    useEffect(() => {
        if (!backend || !following) return
        return backend.follow(useClashes.getState().take)
    }, [backend, following])

    // The stream (re)opened or skipped a version: the list and the caller's clash are read again.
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

    // The plane match's end card tells the clash's land, and closing it closes the clash's end.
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
        // A clash called off during or after its match, the winner's flag closed at the settle: the end card says so.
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

    // The globe is the clash's stage from the form to the result.
    useEffect(() => {
        const publish = () => {
            const door = useClashDoor.getState()
            const stage = stageOf(useClashes.getState(), door.draft, door.preview, country)
            if (!sameStage(stage, door.stage)) door.setStage(stage)
        }
        publish()
        const unlisten = [useClashes.subscribe(publish), useClashDoor.subscribe(publish)]
        return () => {
            unlisten.forEach((stop) => stop())
            useClashDoor.getState().setStage(undefined)
        }
    }, [country])

    // A watched clash's match is watched once it started: until then the page waits for it.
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

    // The count, the match's end and a closed room come to the player wherever it looks.
    useEffect(() => useClashes.subscribe((state, was) => {
        const clash = myClash(state)
        if (!clash) return
        const before = myClash(was)
        // A result the plane's end card shows needs no second card: the place opens for it only after the match.
        const told = state.results[clash.id] !== was.results[clash.id] && useMinigames.getState().match === undefined
        const ended = told || state.closed[clash.id] !== was.closed[clash.id]
        if (ended || (clash.phase === "locked" && before?.phase !== "locked")) useClashDoor.getState().show()
    }), [])

    const pins = on && backend && <ClashPins backend={backend} accountId={accountId} country={country} ground={ground} onWatch={onWatch}/>
    // The lock's tease comes to the player wherever it looks, as the count does.
    if (mine?.startsAt === undefined || (mine.phase !== "locked" && mine.phase !== "playing")) return pins
    return <>
        {pins}
        <ClashSplash key={mine.id} clash={{...mine, startsAt: mine.startsAt}} ground={ground()} accountId={accountId} play={play}/>
    </>
}
