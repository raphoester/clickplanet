import {useCallback, useEffect, useRef} from "react";
import {isAudible, SoundName} from "../../domain/soundSettings.ts";
import {createSoundPlayer, PlaySound, SoundPlayer} from "./soundPlayer.ts";
import {useSoundSettings} from "./soundSettingsStore.ts";
import {listenForInterfaceSounds} from "./interfaceSounds.ts";
import {watchWorldAudio} from "./worldAudio.ts";

export function useSound() {
    const playerRef = useRef<SoundPlayer | null>(null)
    useEffect(() => {
        let unlocked = false
        const stopWatching = watchWorldAudio((paused) => {
            if (paused) {
                // Closing drops sounds already scheduled, including the rest
                // of a falling bomb. Suspending would play them on return.
                playerRef.current?.dispose()
                playerRef.current = null
                return
            }
            playerRef.current = createSoundPlayer({
                isAudible: (name) => isAudible(useSoundSettings.getState().settings, name),
            })
            if (unlocked) playerRef.current.unlock()
        })
        const unlock = () => {
            unlocked = true
            playerRef.current?.unlock()
        }
        // Capture, so a listener that stops propagation cannot keep the audio locked.
        const options = {capture: true}
        window.addEventListener("pointerdown", unlock, options)
        window.addEventListener("keydown", unlock, options)
        // After the unlock, so a button's first press has a context to play in.
        const stopInterface = listenForInterfaceSounds((name, playOptions) => playerRef.current?.play(name, playOptions))
        return () => {
            window.removeEventListener("pointerdown", unlock, options)
            window.removeEventListener("keydown", unlock, options)
            stopInterface()
            stopWatching()
            playerRef.current?.dispose()
            playerRef.current = null
        }
    }, [])

    const play: PlaySound = useCallback((name, options) => playerRef.current?.play(name, options), [])
    const preview = useCallback((name: SoundName) => playerRef.current?.preview(name), [])

    return {play, preview}
}
