import {useCallback, useEffect, useRef} from "react"
import {createSoundPlayer, type PlaySound, type SoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {bomb, enclose, spread} from "@clickplanet/globe/synths.ts"
import type {GlobeSound} from "./viewer/globe.ts"

// ClickPlanet's gap under which a sound played again is dropped.
const MIN_GAP_MS: Record<GlobeSound, number> = {bomb: 150, spread: 60, enclose: 200}

// ClickPlanet's player, for the sounds this page plays: the bomb, the spread click and the closed shape. The page has no sound setting: it always plays.
export function useSound(): PlaySound<GlobeSound> {
    const playerRef = useRef<SoundPlayer<GlobeSound> | null>(null)
    if (!playerRef.current) {
        playerRef.current = createSoundPlayer({synths: {bomb, spread, enclose}, minGapMs: MIN_GAP_MS, isAudible: () => true})
    }

    useEffect(() => {
        const unlock = () => playerRef.current?.unlock()
        // Capture, so a listener that stops propagation cannot keep the audio locked.
        const options = {capture: true}
        window.addEventListener("pointerdown", unlock, options)
        window.addEventListener("keydown", unlock, options)
        return () => {
            window.removeEventListener("pointerdown", unlock, options)
            window.removeEventListener("keydown", unlock, options)
        }
    }, [])

    useEffect(() => () => playerRef.current?.dispose(), [])

    return useCallback((name, options) => playerRef.current?.play(name, options), [])
}
