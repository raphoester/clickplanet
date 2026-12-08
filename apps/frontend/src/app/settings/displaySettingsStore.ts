import {create} from "zustand"
import {
    DISPLAY_SETTINGS_STORAGE_KEY,
    DisplaySettings,
    parseDisplaySettings,
} from "../../domain/displaySettings.ts"
import type {MapView, Rendering} from "@clickplanet/globe/domain/display.ts"

type DisplaySettingsStore = DisplaySettings & {
    setMapView: (mapView: MapView) => void
    setRendering: (rendering: Rendering) => void
    setClickEffects: (clickEffects: boolean) => void
}

function readStoredSettings(): string | null {
    try {
        return window.localStorage.getItem(DISPLAY_SETTINGS_STORAGE_KEY)
    } catch {
        return null
    }
}

export const useDisplaySettings = create<DisplaySettingsStore>()((set) => ({
    ...parseDisplaySettings(readStoredSettings()),
    setMapView: (mapView) => set({mapView}),
    setRendering: (rendering) => set({rendering}),
    setClickEffects: (clickEffects) => set({clickEffects}),
}))

useDisplaySettings.subscribe(({mapView, rendering, clickEffects}) => {
    const settings: DisplaySettings = {mapView, rendering, clickEffects}
    try {
        window.localStorage.setItem(DISPLAY_SETTINGS_STORAGE_KEY, JSON.stringify(settings))
    } catch (e) {
        console.error("Could not persist the display settings", e)
    }
})
