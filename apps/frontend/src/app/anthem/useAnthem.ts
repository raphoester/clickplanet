import {useEffect, useRef, useState} from "react";
import {LeaderboardEntry} from "../../domain/leaderboard.ts";
import {AnthemPick, followLeader, NO_PICK} from "../../domain/anthemLeader.ts";
import {CountryOrder} from "../../domain/race.ts";
import {isAnthemAudible} from "../../domain/soundSettings.ts";
import {useSoundSettings} from "../sound/soundSettingsStore.ts";
import {watchWorldAudio} from "../sound/worldAudio.ts";
import {useFlags} from "../flags/flagsStore.ts";
import {AnthemCredit, ANTHEMS} from "./anthemsAsset.ts";
import {AnthemPlayer, createAnthemPlayer} from "./anthemPlayer.ts";

const HOLD_CHECK_MS = 1000

export type Anthem = {
    code: string | undefined
    title: string | undefined
    credit?: AnthemCredit
    unlocked: boolean
    player: AnthemPlayer
}

export function useAnthem(board: readonly LeaderboardEntry[], order: CountryOrder): Anthem {
    const settings = useSoundSettings((sound) => sound.settings)
    const playerRef = useRef<AnthemPlayer | null>(null)
    if (!playerRef.current) playerRef.current = createAnthemPlayer()
    const player = playerRef.current

    const [pick, setPick] = useState<AnthemPick>(NO_PICK)
    const [unlocked, setUnlocked] = useState(false)
    const [hidden, setHidden] = useState(() => typeof document !== "undefined" && document.hidden)

    const leader = board[0]?.country.code
    const leaderRef = useRef(leader)
    leaderRef.current = leader
    const orderRef = useRef(order)
    orderRef.current = order

    useEffect(() => {
        setPick((standing) => followLeader(standing, leader, order, Date.now()))
    }, [leader, order])

    const waiting = pick.challenger !== undefined
    useEffect(() => {
        if (!waiting) return
        const timer = setInterval(
            () => setPick((standing) => followLeader(standing, leaderRef.current, orderRef.current, Date.now())),
            HOLD_CHECK_MS)
        return () => clearInterval(timer)
    }, [waiting])

    // A sold flag plays the recording its holder chose, a flag the game ships with its own.
    const catalog = useFlags((store) => store.catalog)
    const recorded = pick.playing ? catalog.recordingOf(pick.playing) : undefined
    const recording = recorded ? ANTHEMS[recorded] : undefined
    const url = recording?.url
    useEffect(() => player.setTrack(url), [player, url])

    const audible = isAnthemAudible(settings) && !hidden
    useEffect(() => watchWorldAudio((paused) => player.setAudible(audible && !paused, paused)), [player, audible])
    useEffect(() => player.setVolume(settings.anthem.volume), [player, settings.anthem.volume])

    useEffect(() => {
        const onVisibility = () => setHidden(document.hidden)
        document.addEventListener("visibilitychange", onVisibility)
        return () => document.removeEventListener("visibilitychange", onVisibility)
    }, [])

    useEffect(() => {
        const unlock = () => {
            player.unlock()
            setUnlocked(true)
        }
        const options = {capture: true}
        window.addEventListener("pointerdown", unlock, options)
        window.addEventListener("keydown", unlock, options)
        return () => {
            window.removeEventListener("pointerdown", unlock, options)
            window.removeEventListener("keydown", unlock, options)
        }
    }, [player])

    useEffect(() => () => player.dispose(), [player])

    return {code: pick.playing, title: recording?.title, credit: recording?.credit, unlocked, player}
}
