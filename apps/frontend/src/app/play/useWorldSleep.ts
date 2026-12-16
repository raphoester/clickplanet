import {useCallback, useEffect, useRef, useState} from "react"
import {setWorldAudioPaused} from "../sound/worldAudio.ts"

type Pause = (asleep: boolean) => void

// The map stays mounted so flight transitions and the camera survive. A
// replacement match can overlap another layer while its portal is closing.
export function useWorldSleep(render: Pause, streams?: Pause) {
    const [asleep, setAsleep] = useState(false)
    const layers = useRef(0)
    const sleep = useCallback((on: boolean) => {
        const wasAsleep = layers.current > 0
        layers.current = Math.max(0, layers.current + (on ? 1 : -1))
        if (wasAsleep === (layers.current > 0)) return
        setWorldAudioPaused(on)
        render(on)
        streams?.(on)
        setAsleep(on)
    }, [render, streams])

    useEffect(() => () => {
        if (!layers.current) return
        layers.current = 0
        setWorldAudioPaused(false)
        streams?.(false)
    }, [streams])

    return {sleep, asleep}
}
