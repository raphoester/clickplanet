import {create} from "zustand"
import {isLocalHost} from "@clickplanet/globe/localHost.ts"
import {
    DEFAULT_SOUND_SETTINGS,
    MUTED_SOUND_SETTINGS,
    parseSoundSettings,
    SOUND_SETTINGS_STORAGE_KEY,
    SoundSettings,
} from "../../domain/soundSettings.ts"

const LOCAL = import.meta.env.DEV || (typeof location !== "undefined" && isLocalHost(location.hostname))
const STORAGE_KEY = LOCAL ? `${SOUND_SETTINGS_STORAGE_KEY}-local` : SOUND_SETTINGS_STORAGE_KEY
const WHEN_UNSET = LOCAL ? MUTED_SOUND_SETTINGS : DEFAULT_SOUND_SETTINGS

type SoundSettingsStore = {
    settings: SoundSettings
    setSettings: (settings: SoundSettings) => void
}

function readStoredSettings(): string | null {
    try {
        return window.localStorage.getItem(STORAGE_KEY)
    } catch {
        return null
    }
}

export const useSoundSettings = create<SoundSettingsStore>()((set) => ({
    settings: parseSoundSettings(readStoredSettings(), WHEN_UNSET),
    setSettings: (settings) => set({settings}),
}))

// A recording the player asks to hear plays on the live site whatever the switch says, and on a local page only once
// sound is on.
export function previewMuted(): boolean {
    return LOCAL && !useSoundSettings.getState().settings.enabled
}

useSoundSettings.subscribe(({settings}) => {
    try {
        window.localStorage.setItem(STORAGE_KEY, JSON.stringify(settings))
    } catch (e) {
        console.error("Could not persist the sound settings", e)
    }
})
