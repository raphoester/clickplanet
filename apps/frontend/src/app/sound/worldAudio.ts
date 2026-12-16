// World events keep arriving while a match covers the globe. Stop only the
// world's players, synchronously, without touching saved sound preferences.
let paused = false
const listeners = new Set<(paused: boolean) => void>()

export function setWorldAudioPaused(value: boolean) {
    if (paused === value) return
    paused = value
    for (const listener of listeners) listener(value)
}

export const isWorldAudioPaused = () => paused

export function watchWorldAudio(listener: (paused: boolean) => void) {
    listeners.add(listener)
    listener(paused)
    return () => { listeners.delete(listener) }
}
