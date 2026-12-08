import {Synth, SynthOptions} from "./synths.ts"

export type PlaySound<Name extends string> = (name: Name, options?: Partial<SynthOptions>) => void

const LATE_MS = 300

// Longer than the longest sound: a bomb's fall, its 4.5 s tail and the room's echo.
export const SILENCE_MS = 10_000

export type SoundPlayerOptions<Name extends string> = {
    synths: Record<Name, Synth>
    minGapMs: Record<Name, number>
    isAudible: (name: Name) => boolean
    createContext?: () => AudioContext | undefined
    now?: () => number
    isHidden?: () => boolean
}

export type SoundPlayer<Name extends string> = {
    play: PlaySound<Name>
    preview: (name: Name) => void
    unlock: () => void
    dispose: () => void
}

export function createSoundPlayer<Name extends string>(options: SoundPlayerOptions<Name>): SoundPlayer<Name> {
    const {
        synths,
        minGapMs,
        isAudible,
        createContext = defaultContext,
        now = () => performance.now(),
        isHidden = () => document.hidden,
    } = options
    const names = Object.keys(synths) as Name[]

    let ctx: AudioContext | undefined
    let resting: ReturnType<typeof setTimeout> | undefined
    let suspending: Promise<void> | undefined
    const lastPlayed = new Map<Name, number>()

    // A running context keeps the audio hardware awake, sound or not.
    const restLater = () => {
        clearTimeout(resting)
        resting = setTimeout(() => {
            const context = ctx
            if (!context || context.state !== "running") return
            const done: Promise<void> = context.suspend()
                .catch(() => {
                })
                .then(() => {
                    if (suspending === done) suspending = undefined
                })
            suspending = done
        }, SILENCE_MS)
    }

    // Called at once when it can be: iOS lets a context start only inside a gesture.
    const wake = (context: AudioContext): Promise<void> =>
        suspending ? suspending.then(() => context.resume()) : context.resume()

    const awake = (context: AudioContext) => context.state === "running" && !suspending

    const start = (name: Name, options: SynthOptions) => {
        if (!ctx) return
        const context = ctx
        restLater()

        if (awake(context)) {
            synths[name](context, context.currentTime, options)
            return
        }

        const asked = now()
        wake(context)
            .then(() => {
                if (context.state === "running" && now() - asked <= LATE_MS) {
                    synths[name](context, context.currentTime, options)
                }
            })
            .catch(() => {
            })
    }

    return {
        play: (name, {volume = 1, onWater = false, pitch = 1} = {}) => {
            if (!ctx || !isAudible(name) || isHidden()) return

            const t = now()
            const last = lastPlayed.get(name)
            if (last !== undefined && t - last < minGapMs[name]) return
            lastPlayed.set(name, t)

            start(name, {volume, onWater, pitch})
        },
        preview: (name) => {
            if (!ctx) ctx = createContext()
            start(name, {volume: 1, onWater: false, pitch: 1})
        },
        unlock: () => {
            if (!names.some(isAudible)) return
            if (!ctx) ctx = createContext()
            if (!ctx) return
            restLater()
            if (!awake(ctx)) wake(ctx).catch(() => {
            })
        },
        dispose: () => {
            clearTimeout(resting)
            ctx?.close().catch(() => {
            })
            ctx = undefined
        },
    }
}

function defaultContext(): AudioContext | undefined {
    if (typeof AudioContext === "undefined") return undefined
    try {
        return new AudioContext()
    } catch {
        return undefined
    }
}
