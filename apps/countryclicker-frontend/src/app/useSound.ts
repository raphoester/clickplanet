import {useCallback, useEffect, useRef} from "react"
import {isLocalHost} from "@clickplanet/globe/localHost.ts"
import {createSoundPlayer, type PlaySound, type SoundPlayer} from "@clickplanet/globe/soundPlayer.ts"
import {bomb, bonusCaught, click, enclose, refused, shatter, spread} from "@clickplanet/globe/synths.ts"
import type {GlobeSound} from "./viewer/globe.ts"

// ClickPlanet's gap under which a sound played again is dropped.
const MIN_GAP_MS: Record<GlobeSound, number> = {bomb: 150, spread: 60, enclose: 200, click: 35, refused: 250, shatter: 60, bonusCaught: 0}

const LOCAL = import.meta.env.DEV || (typeof location !== "undefined" && isLocalHost(location.hostname))

// ClickPlanet's player, for the sounds this page plays: the bomb, the spread click, the closed shape, the tile click,
// the refused click, a tile's last shield breaking and a box caught. The page has no sound setting: it plays everywhere
// but on a local page, which is silent.
export function useSound(): PlaySound<GlobeSound> {
    const playerRef = useRef<SoundPlayer<GlobeSound> | null>(null)
    if (!playerRef.current) {
        playerRef.current = createSoundPlayer({synths: {bomb, spread, enclose, click, refused, shatter, bonusCaught}, minGapMs: MIN_GAP_MS, isAudible: () => !LOCAL})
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
