import {useEffect} from "react"
import type {LobbiesBackend} from "../../backends/lobbies.ts"
import {useCompact} from "../compact.ts"
import {useScreen} from "../hud/screenStore.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {closeBattle, myLobby, useLobbies} from "./lobbiesStore.ts"
import {lookingAtLobbies, useLobbyDoor} from "./lobbyDoor.ts"
import {useLoaded} from "./useLoaded.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import LobbyStakes from "./LobbyStakes.tsx"
import {sameStage, stageOf} from "./clashStage.ts"
import ClashSplash from "./ClashSplash.tsx"
import type {PlaySound} from "../sound/soundPlayer.ts"

export type LobbiesRuntimeProps = {
    backend: Promise<LobbiesBackend>
    accountId?: string
    ground: () => BoardGround | undefined
    play?: PlaySound
}

// The lobbies' life behind the page: whether they play, the caller's own lobby after a reload, and the stream, open
// only while the player looks at the lobbies or sits in one.
export default function LobbiesRuntime({backend: loading, accountId, ground, play}: LobbiesRuntimeProps) {
    const backend = useLoaded(loading)
    const on = useLobbyDoor((door) => door.on)
    const compact = useCompact()
    const looking = useScreen(lookingAtLobbies(compact))
    const seated = useLobbies((state) => state.mine !== undefined)
    const rereads = useLobbies((state) => state.rereads)
    const mine = useLobbies(myLobby)
    const following = on && (looking || seated)

    useEffect(() => {
        if (!backend) return
        let stopped = false
        backend.rules().then((rules) => {
            if (stopped) return
            useLobbies.getState().setRules(rules)
            useLobbyDoor.getState().serve(true, ground)
        }, (e: unknown) => {
            // The switch is off, or the server does not know the lobbies: the page shows no door.
            console.info("the lobbies are closed", e)
        })
        return () => {
            stopped = true
            useLobbyDoor.getState().serve(false, () => undefined)
        }
    }, [backend, ground])

    useEffect(() => {
        useLobbies.getState().setMe(accountId)
    }, [accountId])

    useEffect(() => {
        useLobbyDoor.getState().seat(seated)
    }, [seated])

    // A reload comes back into the caller's lobby, or its battle.
    useEffect(() => {
        if (!backend || !on || accountId === undefined) return
        backend.mine().then(useLobbies.getState().setMine, (e: unknown) => console.error("could not read the caller's lobby", e))
    }, [backend, on, accountId])

    useEffect(() => {
        if (!backend || !following) return
        return backend.follow(useLobbies.getState().take)
    }, [backend, following])

    // The stream (re)opened or skipped a version: the list and the caller's lobby are read again.
    useEffect(() => {
        if (!backend || !following || rereads === 0) return
        let stopped = false
        backend.list().then((lobbies) => {
            if (!stopped) useLobbies.getState().list(lobbies)
        }, (e: unknown) => console.error("could not list the lobbies", e))
        if (accountId !== undefined) backend.mine().then((lobby) => {
            if (!stopped) useLobbies.getState().setMine(lobby)
        }, (e: unknown) => console.error("could not read the caller's lobby", e))
        return () => {
            stopped = true
        }
    }, [backend, following, rereads, accountId])

    // The plane battle's end card tells the lobby's land, and closing it closes the lobby's end.
    useEffect(() => {
        useLobbyDoor.getState().endBattlesWith({Stakes: LobbyStakes, close: closeBattle})
        return () => useLobbyDoor.getState().endBattlesWith(undefined)
    }, [])

    // The globe is the clash's stage from the form to the result.
    useEffect(() => {
        const publish = () => {
            const door = useLobbyDoor.getState()
            const stage = stageOf(useLobbies.getState(), door.draft, door.preview)
            if (!sameStage(stage, door.stage)) door.setStage(stage)
        }
        publish()
        const unlisten = [useLobbies.subscribe(publish), useLobbyDoor.subscribe(publish)]
        return () => {
            unlisten.forEach((stop) => stop())
            useLobbyDoor.getState().setStage(undefined)
        }
    }, [])

    // The count, the battle's end and a closed room come to the player wherever it looks.
    useEffect(() => useLobbies.subscribe((state, was) => {
        const lobby = myLobby(state)
        if (!lobby) return
        const before = myLobby(was)
        // A result the plane's end card shows needs no second card: the place opens for it only after the battle.
        const told = state.results[lobby.id] !== was.results[lobby.id] && useMinigames.getState().match === undefined
        const ended = told || state.closed[lobby.id] !== was.closed[lobby.id]
        if (ended || (lobby.phase === "locked" && before?.phase !== "locked")) useLobbyDoor.getState().show()
    }), [])

    // The lock's tease comes to the player wherever it looks, as the count does.
    if (mine?.startsAt === undefined || (mine.phase !== "locked" && mine.phase !== "playing")) return null
    return <ClashSplash key={mine.id} lobby={{...mine, startsAt: mine.startsAt}} ground={ground()} accountId={accountId} play={play}/>
}
